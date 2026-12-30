package filereader

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"

	"github.com/fsnotify/fsnotify"
)

// rotationCheckInterval is how often follow mode looks for a new file at the followed path
const rotationCheckInterval = time.Second

// FileReader manages reading from multiple files with optional follow mode
type FileReader struct {
	filePaths  []string
	follow     bool
	ctx        context.Context
	cancel     context.CancelFunc
	lineChan   chan string
	wg         sync.WaitGroup
	mu         sync.Mutex
	watchers   map[string]*fsnotify.Watcher // Track file watchers for follow mode
	fileStates map[string]*fileState        // Track file states for follow mode
}

// fileState tracks the current position and state of a file being followed
type fileState struct {
	file     *os.File
	size     int64
	modified time.Time
	// inLine is set after a line was emitted in pieces and its newline has not been read yet
	inLine bool
}

// New creates a new FileReader with the given file paths and options
func New(filePaths []string, follow bool) (*FileReader, error) {
	if len(filePaths) == 0 {
		return nil, fmt.Errorf("no file paths provided")
	}

	// Expand glob patterns
	expandedPaths, err := expandGlobs(filePaths)
	if err != nil {
		return nil, fmt.Errorf("error expanding file globs: %w", err)
	}

	if len(expandedPaths) == 0 {
		return nil, fmt.Errorf("no files found matching the provided patterns")
	}

	// Verify files exist and are readable
	var validPaths []string
	for _, path := range expandedPaths {
		if info, err := os.Stat(path); err == nil && !info.IsDir() {
			validPaths = append(validPaths, path)
		} else {
			log.Printf("Warning: skipping file %s: %v", path, err)
		}
	}

	if len(validPaths) == 0 {
		return nil, fmt.Errorf("no valid readable files found")
	}

	ctx, cancel := context.WithCancel(context.Background())

	fr := &FileReader{
		filePaths:  validPaths,
		follow:     follow,
		ctx:        ctx,
		cancel:     cancel,
		lineChan:   make(chan string, 100),
		watchers:   make(map[string]*fsnotify.Watcher),
		fileStates: make(map[string]*fileState),
	}

	return fr, nil
}

// expandGlobs expands glob patterns and returns sorted list of matching files
func expandGlobs(patterns []string) ([]string, error) {
	var allPaths []string
	pathSet := make(map[string]bool) // Use set to avoid duplicates

	for _, pattern := range patterns {
		matches, err := filepath.Glob(pattern)
		if err != nil {
			return nil, fmt.Errorf("invalid glob pattern '%s': %w", pattern, err)
		}

		for _, match := range matches {
			// Get absolute path for consistency
			absPath, err := filepath.Abs(match)
			if err == nil {
				pathSet[absPath] = true
			}
		}
	}

	// Convert set to sorted slice
	for path := range pathSet {
		allPaths = append(allPaths, path)
	}
	sort.Strings(allPaths)

	return allPaths, nil
}

// Start begins reading from the files
func (fr *FileReader) Start() <-chan string {
	if fr.follow {
		fr.startFollowMode()
	} else {
		fr.startReadMode()
	}
	return fr.lineChan
}

// startReadMode reads files once from beginning to end
func (fr *FileReader) startReadMode() {
	fr.wg.Go(func() {
		defer close(fr.lineChan)

		for _, filePath := range fr.filePaths {
			if err := fr.readFile(filePath); err != nil {
				log.Printf("Error reading file %s: %v", filePath, err)
				continue
			}
		}
	})
}

// startFollowMode reads files and then watches for new content
func (fr *FileReader) startFollowMode() {
	fr.wg.Go(func() {
		defer close(fr.lineChan)
		var followWorkers sync.WaitGroup

		// First, read existing content of all files
		for _, filePath := range fr.filePaths {
			if err := fr.readFile(filePath); err != nil {
				log.Printf("Error reading file %s: %v", filePath, err)
				continue
			}
		}

		// Then set up watchers for follow mode
		for _, filePath := range fr.filePaths {
			if fr.ctx.Err() != nil {
				break
			}
			if err := fr.setupFileWatcher(filePath, &followWorkers); err != nil {
				log.Printf("Error setting up watcher for %s: %v", filePath, err)
			}
		}

		<-fr.ctx.Done()
		// A watcher can still be sending a line when cancellation arrives.
		followWorkers.Wait()
	})
}

// readFile reads a file from beginning to end
func (fr *FileReader) readFile(filePath string) error {
	file, err := os.Open(filePath)
	if err != nil {
		return err
	}
	defer func() { _ = file.Close() }()

	scanner := bufio.NewScanner(file)
	// Set larger buffer size for long log lines
	const maxScanTokenSize = 1024 * 1024 // 1MB
	buf := make([]byte, maxScanTokenSize)
	scanner.Buffer(buf, maxScanTokenSize)

	for scanner.Scan() {
		select {
		case <-fr.ctx.Done():
			return nil
		case fr.lineChan <- scanner.Text():
		}
	}

	return scanner.Err()
}

// setupFileWatcher sets up a file system watcher for follow mode
func (fr *FileReader) setupFileWatcher(filePath string, followWorkers *sync.WaitGroup) error {
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return err
	}

	// Get initial file info
	info, err := os.Stat(filePath)
	if err != nil {
		_ = watcher.Close()
		return err
	}

	// Open file and position at end
	file, err := os.Open(filePath)
	if err != nil {
		_ = watcher.Close()
		return err
	}

	// Seek to end of file
	currentSize, err := file.Seek(0, io.SeekEnd)
	if err != nil {
		_ = file.Close()
		_ = watcher.Close()
		return err
	}

	// Store file state
	fr.mu.Lock()
	fr.watchers[filePath] = watcher
	fr.fileStates[filePath] = &fileState{
		file:     file,
		size:     currentSize,
		modified: info.ModTime(),
	}
	fr.mu.Unlock()

	// Add file to watcher
	if err := watcher.Add(filePath); err != nil {
		fr.cleanupFile(filePath)
		return err
	}

	// Start watching for changes
	followWorkers.Go(func() {
		defer fr.cleanupFile(filePath)
		fr.watchFile(filePath, watcher)
	})

	return nil
}

// watchFile watches a single file for changes
func (fr *FileReader) watchFile(filePath string, watcher *fsnotify.Watcher) {
	rotationCheck := time.NewTicker(rotationCheckInterval)
	defer rotationCheck.Stop()

	for {
		select {
		case <-fr.ctx.Done():
			return

		case event, ok := <-watcher.Events:
			if !ok {
				return
			}

			if event.Op&fsnotify.Write == fsnotify.Write {
				fr.handleFileWrite(filePath)
			}

		case err, ok := <-watcher.Errors:
			if !ok {
				return
			}
			log.Printf("Watcher error for %s: %v", filePath, err)

		case <-rotationCheck.C:
			fr.followRotation(filePath, watcher)
		}
	}
}

// handleFileWrite handles when a file is written to
func (fr *FileReader) handleFileWrite(filePath string) {
	fr.mu.Lock()
	state, exists := fr.fileStates[filePath]
	fr.mu.Unlock()

	if !exists {
		return
	}

	// Check if file was truncated (common with log rotation)
	info, err := state.file.Stat()
	if err != nil {
		return
	}

	// shortcut: state.size is the end of the last complete line, so a truncate
	// and rewrite to at least that size goes unnoticed; track the read end too
	// if copytruncate rotation shows up as garbled lines.
	if info.Size() < state.size {
		// File was truncated, reopen from beginning
		fr.reopenFile(filePath)
	}

	// Create a fresh scanner each time — bufio.Scanner caches EOF internally
	// and once it returns false, subsequent Scan() calls always return false
	// even if new data has been appended to the underlying file.
	scanner := bufio.NewScanner(state.file)
	const maxScanTokenSize = 1024 * 1024 // 1MB
	buf := make([]byte, maxScanTokenSize)
	scanner.Buffer(buf, maxScanTokenSize)

	// Only newline-terminated lines are tokens: a line the writer has not
	// finished yet stays in the file and is re-read on the next event. A line
	// that fills the buffer is emitted in maxScanTokenSize pieces so that the
	// follower cannot stall on it.
	// A line that never gets its newline is not delivered in follow mode, like tail -f.
	var consumed int64
	scanner.Split(func(data []byte, _ bool) (int, []byte, error) {
		if state.inLine {
			// The last token was a forced piece: its line's terminator must
			// not become an empty entry.
			switch {
			case len(data) == 0 || (len(data) == 1 && data[0] == '\r'):
				return 0, nil, nil // wait to see what follows
			case data[0] == '\n':
				state.inLine = false
				consumed++
				return 1, nil, nil
			case len(data) >= 2 && data[0] == '\r' && data[1] == '\n':
				state.inLine = false
				consumed += 2
				return 2, nil, nil
			}
			state.inLine = false
		}
		advance, token, err := bufio.ScanLines(data, false)
		if advance == 0 && len(data) >= maxScanTokenSize {
			// Keep a trailing \r for the next call: it may start a CRLF
			advance = len(data)
			if data[advance-1] == '\r' {
				advance--
			}
			token = data[:advance]
			state.inLine = true
		}
		consumed += int64(advance)
		return advance, token, err
	})

	// Read new lines
	for scanner.Scan() {
		select {
		case <-fr.ctx.Done():
			return
		case fr.lineChan <- scanner.Text():
		}
	}

	// Update file state: rewind to the end of the last complete line
	fr.mu.Lock()
	if state.file != nil {
		if pos, err := state.file.Seek(state.size+consumed, io.SeekStart); err == nil {
			state.size = pos
		}
		state.modified = info.ModTime()
	}
	fr.mu.Unlock()
}

// followRotation switches to the new file when the followed one was renamed or removed
// and its path now leads to another file. The watcher does not report this: it watches
// the old file, wherever that is.
func (fr *FileReader) followRotation(filePath string, watcher *fsnotify.Watcher) {
	fr.mu.Lock()
	state, exists := fr.fileStates[filePath]
	fr.mu.Unlock()
	if !exists {
		return
	}

	current, err := os.Stat(filePath)
	if err != nil {
		return // the new file is not there yet
	}
	followed, err := state.file.Stat()
	if err != nil || os.SameFile(current, followed) {
		return
	}

	fr.handleFileWrite(filePath) // the last lines of the old file
	_ = watcher.Remove(filePath) // fails if the watch ended with the old file
	fr.reopenFile(filePath)
	if err := watcher.Add(filePath); err != nil {
		log.Printf("Error watching %s after rotation: %v", filePath, err)
	}
	fr.handleFileWrite(filePath)
}

// reopenFile reopens a file that may have been rotated
func (fr *FileReader) reopenFile(filePath string) {
	fr.mu.Lock()
	defer fr.mu.Unlock()

	state, exists := fr.fileStates[filePath]
	if !exists {
		return
	}

	// Open new file
	file, err := os.Open(filePath)
	if err != nil {
		log.Printf("Error reopening file %s: %v", filePath, err)
		return
	}

	// Close old file
	if state.file != nil {
		_ = state.file.Close()
	}

	// Update state
	state.file = file
	state.size = 0
	state.inLine = false

	log.Printf("Reopened file %s (likely rotated)", filePath)
}

// cleanupFile closes and removes tracking for a file
func (fr *FileReader) cleanupFile(filePath string) {
	fr.mu.Lock()
	defer fr.mu.Unlock()

	if state, exists := fr.fileStates[filePath]; exists {
		if state.file != nil {
			_ = state.file.Close()
		}
		delete(fr.fileStates, filePath)
	}

	if watcher, exists := fr.watchers[filePath]; exists {
		_ = watcher.Close()
		delete(fr.watchers, filePath)
	}
}

// Stop requests cancellation. Wait returns once the reader has released its resources.
func (fr *FileReader) Stop() {
	fr.cancel()
}

// Wait waits for all reading goroutines to finish
func (fr *FileReader) Wait() {
	fr.wg.Wait()
}

// GetFilePaths returns the list of files being read
func (fr *FileReader) GetFilePaths() []string {
	return append([]string{}, fr.filePaths...)
}
