package filereader

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestFollowStopWhileOutputIsFull(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.log")
	if err := os.WriteFile(path, []byte("initial\n"), 0600); err != nil {
		t.Fatal(err)
	}

	reader, err := New([]string{path}, true)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(reader.Stop)
	lines := reader.Start()
	select {
	case line := <-lines:
		if line != "initial" {
			t.Fatalf("initial line = %q, want initial", line)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("initial line was not delivered")
	}

	var watchedFile *os.File
	waitFor(t, "file watch to be registered", func() bool {
		reader.mu.Lock()
		defer reader.mu.Unlock()
		watcher := reader.watchers[path]
		if watcher == nil || len(watcher.WatchList()) == 0 {
			return false
		}
		watchedFile = reader.fileStates[path].file
		return true
	})

	file, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND, 0600)
	if err != nil {
		t.Fatal(err)
	}
	_, writeErr := file.WriteString(strings.Repeat("appended\n", 2*cap(lines)))
	closeErr := file.Close()
	if err := errors.Join(writeErr, closeErr); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "appended lines to fill the output channel", func() bool {
		return len(lines) == cap(lines)
	})

	reader.Stop()
	done := make(chan struct{})
	go func() {
		reader.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("follow mode did not stop with a full output channel")
	}

	for range cap(lines) {
		if line := <-lines; line != "appended" {
			t.Fatalf("buffered line = %q, want appended", line)
		}
	}
	select {
	case _, open := <-lines:
		if open {
			t.Fatal("reader delivered a line after shutdown")
		}
	default:
		t.Fatal("reader did not close the output channel")
	}
	if _, err := watchedFile.Stat(); !errors.Is(err, os.ErrClosed) {
		t.Fatalf("followed file stat error = %v, want closed file", err)
	}
}

// followedFile returns a reader following a file holding "initial\n", in the
// state setupFileWatcher leaves it, and a function that appends to the file
// and delivers the write event synchronously.
func followedFile(t *testing.T) (reader *FileReader, path string, write func(string)) {
	t.Helper()
	path = filepath.Join(t.TempDir(), "test.log")
	if err := os.WriteFile(path, []byte("initial\n"), 0600); err != nil {
		t.Fatal(err)
	}
	reader, err := New([]string{path}, true)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(reader.Stop)
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = file.Close() })
	size, err := file.Seek(0, io.SeekEnd)
	if err != nil {
		t.Fatal(err)
	}
	reader.fileStates[path] = &fileState{file: file, size: size}

	write = func(text string) {
		t.Helper()
		out, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND, 0600)
		if err != nil {
			t.Fatal(err)
		}
		_, writeErr := out.WriteString(text)
		if err := errors.Join(writeErr, out.Close()); err != nil {
			t.Fatal(err)
		}
		reader.handleFileWrite(path)
	}
	return reader, path, write
}

// wantLines fails unless exactly these lines are waiting on the reader
func wantLines(t *testing.T, reader *FileReader, want ...string) {
	t.Helper()
	if got := len(reader.lineChan); got != len(want) {
		t.Fatalf("%d lines delivered, want %d", got, len(want))
	}
	for i, w := range want {
		if got := <-reader.lineChan; got != w {
			t.Fatalf("line %d = %.40q (%d bytes), want %.40q (%d bytes)", i, got, len(got), w, len(w))
		}
	}
}

// An application can flush half a line before the rest; the follower must
// deliver it as one line once the newline arrives, not as two fragments.
func TestFollowJoinsLineFlushedInTwoWrites(t *testing.T) {
	reader, _, write := followedFile(t)

	write("2026-12-14 ERROR failed to ")
	wantLines(t, reader)
	write("connect\r\nwhole\nhalf")
	wantLines(t, reader, "2026-12-14 ERROR failed to connect", "whole")
	write(" done\n")
	wantLines(t, reader, "half done")
}

// A line longer than the 1 MB buffer is delivered in 1 MB pieces and the
// follower carries on with the lines after it.
func TestFollowSplitsOverlongLine(t *testing.T) {
	const mb = 1024 * 1024
	reader, _, write := followedFile(t)

	write(strings.Repeat("x", 2*mb+10) + "\nnext\n")
	wantLines(t, reader, strings.Repeat("x", mb), strings.Repeat("x", mb), strings.Repeat("x", 10), "next")
}

// The terminator of a line emitted in 1 MB pieces must not become an empty
// entry: exact multiples, a CRLF split by the piece boundary, and a newline
// that arrives in a later write.
func TestFollowOverlongLineTerminatorIsNotAnEntry(t *testing.T) {
	const mb = 1024 * 1024
	reader, _, write := followedFile(t)

	write(strings.Repeat("x", 2*mb) + "\nnext\n")
	wantLines(t, reader, strings.Repeat("x", mb), strings.Repeat("x", mb), "next")

	write(strings.Repeat("y", mb-1) + "\r\nnext\n")
	wantLines(t, reader, strings.Repeat("y", mb-1), "next")

	write(strings.Repeat("z", mb))
	wantLines(t, reader, strings.Repeat("z", mb))
	write("\r")
	wantLines(t, reader)
	write("\nnext\n")
	wantLines(t, reader, "next")
}

// A writer that never sends a newline, in pieces far smaller than the buffer,
// must not make the follower hold more than 1 MB.
func TestFollowCapsLineWithoutNewline(t *testing.T) {
	const mb = 1024 * 1024
	reader, path, write := followedFile(t)

	piece := strings.Repeat("x", 32*1024)
	for range 31 {
		write(piece)
	}
	wantLines(t, reader)
	write(piece)
	wantLines(t, reader, strings.Repeat("x", mb))
	if got, want := reader.fileStates[path].size, int64(len("initial\n")+mb); got != want {
		t.Fatalf("offset = %d, want %d", got, want)
	}
	write(piece + "\nnext\n")
	wantLines(t, reader, piece, "next")
}

// Truncation drops the unfinished line of the old content and starts over
func TestFollowTruncatedFileWithUnfinishedLine(t *testing.T) {
	reader, path, write := followedFile(t)

	write("a\nunfinished")
	wantLines(t, reader, "a")
	if err := os.WriteFile(path, []byte("new\n"), 0600); err != nil {
		t.Fatal(err)
	}
	reader.handleFileWrite(path) // reopens
	t.Cleanup(func() { _ = reader.fileStates[path].file.Close() })
	write("more\n")
	wantLines(t, reader, "new", "more")
}

// Log rotation replaces the file: the follower reads the old one to its end and
// carries on with the new one.
func TestFollowRotatedFile(t *testing.T) {
	for name, rotate := range map[string]func(path string) error{
		"renamed": func(path string) error { return os.Rename(path, path+".1") },
		"removed": os.Remove,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			path := filepath.Join(t.TempDir(), "test.log")
			write := func(text string) {
				t.Helper()
				file, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0600)
				if err != nil {
					t.Fatal(err)
				}
				_, writeErr := file.WriteString(text)
				if err := errors.Join(writeErr, file.Close()); err != nil {
					t.Fatal(err)
				}
			}
			write("initial\n")
			reader, err := New([]string{path}, true)
			if err != nil {
				t.Fatal(err)
			}
			lines := reader.Start()
			t.Cleanup(func() {
				reader.Stop()
				reader.Wait()
			})
			want := func(want string) {
				t.Helper()
				select {
				case got := <-lines:
					if got != want {
						t.Fatalf("line = %q, want %q", got, want)
					}
				case <-time.After(5 * time.Second):
					t.Fatalf("no line, want %q", want)
				}
			}
			want("initial")
			waitFor(t, "the file watcher", func() bool {
				reader.mu.Lock()
				defer reader.mu.Unlock()
				watcher := reader.watchers[path]
				return watcher != nil && len(watcher.WatchList()) == 1
			})

			// Twice, since the watch on the second file is set up differently
			for _, n := range []string{"1", "2"} {
				write("last line " + n + "\n")
				if err := rotate(path); err != nil {
					if runtime.GOOS == "windows" {
						t.Skipf("cannot rotate an open file: %v", err)
					}
					t.Fatal(err)
				}
				write("new file " + n + "\n")
				want("last line " + n)
				want("new file " + n)
				write("more " + n + "\n")
				want("more " + n)
			}
		})
	}
}

// Helpers

func waitFor(t *testing.T, description string, ready func() bool) {
	t.Helper()
	deadline := time.After(3 * time.Second)
	tick := time.NewTicker(5 * time.Millisecond)
	defer tick.Stop()
	for !ready() {
		select {
		case <-deadline:
			t.Fatalf("timed out waiting for %s", description)
		case <-tick.C:
		}
	}
}

// End helpers
