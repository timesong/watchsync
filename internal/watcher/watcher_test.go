package watcher_test

import (
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/watchsync/watchsync/internal/handler"
	"github.com/watchsync/watchsync/internal/watcher"
)

// captureHandler records every dispatched event name (debounce = 0 ms for speed).
type captureDoer struct {
	mu     sync.Mutex
	events []string
}

func (c *captureDoer) CopyFile(rel string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.events = append(c.events, "copy:"+rel)
	return nil
}
func (c *captureDoer) Remove(rel string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.events = append(c.events, "remove:"+rel)
	return nil
}
func (c *captureDoer) MkdirAll(rel string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.events = append(c.events, "mkdir:"+rel)
	return nil
}

func waitEvents(d time.Duration) { time.Sleep(d) }

func TestWatcher_DetectsNewFile(t *testing.T) {
	src := t.TempDir()

	doer := &captureDoer{}
	h := handler.New(src, doer, nil, 50)

	w, err := watcher.New(src, h)
	if err != nil {
		t.Fatalf("watcher.New: %v", err)
	}
	h.SetWatcher(w)
	defer w.Close()

	go w.Run()

	// Create a new file in src.
	testFile := filepath.Join(src, "watched.txt")
	if err := os.WriteFile(testFile, []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}

	waitEvents(500 * time.Millisecond)

	doer.mu.Lock()
	defer doer.mu.Unlock()
	if len(doer.events) == 0 {
		t.Error("expected at least one event, got none")
	}
}

func TestWatcher_DetectsSubdirCreation(t *testing.T) {
	src := t.TempDir()

	doer := &captureDoer{}
	h := handler.New(src, doer, nil, 50)

	w, err := watcher.New(src, h)
	if err != nil {
		t.Fatalf("watcher.New: %v", err)
	}
	h.SetWatcher(w)
	defer w.Close()

	go w.Run()

	// Create a subdirectory.
	subDir := filepath.Join(src, "newsubdir")
	if err := os.Mkdir(subDir, 0o755); err != nil {
		t.Fatal(err)
	}

	waitEvents(500 * time.Millisecond)

	// Then create a file inside it – watcher should have registered the subdir.
	if err := os.WriteFile(filepath.Join(subDir, "inner.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}

	waitEvents(500 * time.Millisecond)

	doer.mu.Lock()
	defer doer.mu.Unlock()

	found := false
	for _, ev := range doer.events {
		if ev == "copy:"+filepath.Join("newsubdir", "inner.txt") {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("did not detect inner.txt in subdir; events: %v", doer.events)
	}
}

func TestWatcher_AddDir_NonDir(t *testing.T) {
	src := t.TempDir()
	h := handler.New(src, &captureDoer{}, nil, 50)

	w, err := watcher.New(src, h)
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()

	// Passing a non-existent path should return an error.
	if err := w.AddDir(filepath.Join(src, "ghost")); err == nil {
		t.Error("expected error for non-existent path, got nil")
	}
}

// Ensure watcher handles the fsnotify.Rename op (maps to Remove in syncer).
func TestWatcher_DetectsRename(t *testing.T) {
	src := t.TempDir()
	doer := &captureDoer{}
	h := handler.New(src, doer, nil, 50)

	w, err := watcher.New(src, h)
	if err != nil {
		t.Fatalf("watcher.New: %v", err)
	}
	h.SetWatcher(w)
	defer w.Close()
	go w.Run()

	original := filepath.Join(src, "orig.txt")
	if err := os.WriteFile(original, []byte("data"), 0o644); err != nil {
		t.Fatal(err)
	}
	waitEvents(400 * time.Millisecond)

	// Rename triggers a Remove event in fsnotify for the old name.
	if err := os.Rename(original, filepath.Join(src, "renamed.txt")); err != nil {
		t.Fatal(err)
	}
	waitEvents(400 * time.Millisecond)

	doer.mu.Lock()
	defer doer.mu.Unlock()
	found := false
	for _, ev := range doer.events {
		if ev == "remove:orig.txt" {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("rename did not trigger remove:orig.txt; events: %v", doer.events)
	}
}
