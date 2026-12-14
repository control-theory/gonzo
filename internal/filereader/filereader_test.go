package filereader

import (
	"errors"
	"os"
	"path/filepath"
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

// An application can flush half a line before the rest; the follower must
// deliver it as one line once the newline arrives, not as two fragments.
func TestFollowJoinsLineFlushedInTwoWrites(t *testing.T) {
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
	nextLine := func() string {
		t.Helper()
		select {
		case line := <-lines:
			return line
		case <-time.After(3 * time.Second):
			t.Fatal("line was not delivered")
			return ""
		}
	}
	if line := nextLine(); line != "initial" {
		t.Fatalf("initial line = %q, want initial", line)
	}

	waitFor(t, "file watch to be registered", func() bool {
		reader.mu.Lock()
		defer reader.mu.Unlock()
		watcher := reader.watchers[path]
		return watcher != nil && len(watcher.WatchList()) > 0
	})

	appendText := func(text string) {
		t.Helper()
		file, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND, 0600)
		if err != nil {
			t.Fatal(err)
		}
		_, writeErr := file.WriteString(text)
		if err := errors.Join(writeErr, file.Close()); err != nil {
			t.Fatal(err)
		}
	}
	const firstHalf = "2026-12-14 ERROR failed to "
	appendText(firstHalf)
	// The follower has consumed the first half once its offset moves past it
	waitFor(t, "first half to be read", func() bool {
		reader.mu.Lock()
		defer reader.mu.Unlock()
		return reader.fileStates[path].size == int64(len("initial\n")+len(firstHalf))
	})
	appendText("connect\r\n")

	if line := nextLine(); line != "2026-12-14 ERROR failed to connect" {
		t.Fatalf("line = %q, want the two writes joined", line)
	}
}

// A followed file that never writes a newline must not grow memory without
// bound: the tail is emitted once it reaches the 1 MB line cap
func TestFollowCapsLineWithoutNewline(t *testing.T) {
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
	nextLine := func() string {
		t.Helper()
		select {
		case line := <-lines:
			return line
		case <-time.After(5 * time.Second):
			t.Fatal("line was not delivered")
			return ""
		}
	}
	if line := nextLine(); line != "initial" {
		t.Fatalf("initial line = %q, want initial", line)
	}
	waitFor(t, "file watch to be registered", func() bool {
		reader.mu.Lock()
		defer reader.mu.Unlock()
		watcher := reader.watchers[path]
		return watcher != nil && len(watcher.WatchList()) > 0
	})

	file, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND, 0600)
	if err != nil {
		t.Fatal(err)
	}
	_, writeErr := file.WriteString(strings.Repeat("x", maxLineBytes+10) + "\nnext\n")
	if err := errors.Join(writeErr, file.Close()); err != nil {
		t.Fatal(err)
	}

	if line := nextLine(); len(line) < maxLineBytes {
		t.Fatalf("first piece has %d bytes, want at least the %d byte cap", len(line), maxLineBytes)
	}
	// The remainder of the long line and the next line still arrive
	got := nextLine() + "|" + nextLine()
	if !strings.HasSuffix(got, "|next") {
		t.Fatalf("follower did not continue after the capped line: %q", got)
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
