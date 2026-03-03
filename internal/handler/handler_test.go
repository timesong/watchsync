package handler_test

import (
	"fmt"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/fsnotify/fsnotify"

	"github.com/watchsync/watchsync/internal/handler"
)

// mockSyncer records which operations were called.
type mockSyncer struct {
	mu      sync.Mutex
	copied  []string
	removed []string
	mkdirs  []string
}

func (m *mockSyncer) CopyFile(rel string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.copied = append(m.copied, rel)
	return nil
}
func (m *mockSyncer) Remove(rel string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.removed = append(m.removed, rel)
	return nil
}
func (m *mockSyncer) MkdirAll(rel string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.mkdirs = append(m.mkdirs, rel)
	return nil
}

// mockWatcher always returns an error (simulates a file path, not a directory).
type mockWatcher struct{}

func (w *mockWatcher) AddDir(_ string) error {
	return fmt.Errorf("not a directory")
}

// newTestHandler builds a Handler rooted at the given src temp dir.
func newTestHandler(t *testing.T) (src string, ms *mockSyncer, h *handler.Handler) {
	t.Helper()
	src = t.TempDir()
	ms = &mockSyncer{}
	h = handler.New(src, ms, nil, 50)
	h.SetWatcher(&mockWatcher{})
	return
}

func waitDebounce() { time.Sleep(150 * time.Millisecond) }

func TestHandler_WriteEvent(t *testing.T) {
	src, ms, h := newTestHandler(t)

	h.Handle(fsnotify.Event{Name: filepath.Join(src, "foo.txt"), Op: fsnotify.Write})
	waitDebounce()

	ms.mu.Lock()
	defer ms.mu.Unlock()
	if len(ms.copied) != 1 || ms.copied[0] != "foo.txt" {
		t.Errorf("expected copied=[foo.txt], got %v", ms.copied)
	}
}

func TestHandler_RemoveEvent(t *testing.T) {
	src, ms, h := newTestHandler(t)

	h.Handle(fsnotify.Event{Name: filepath.Join(src, "old.txt"), Op: fsnotify.Remove})
	waitDebounce()

	ms.mu.Lock()
	defer ms.mu.Unlock()
	if len(ms.removed) != 1 || ms.removed[0] != "old.txt" {
		t.Errorf("expected removed=[old.txt], got %v", ms.removed)
	}
}

func TestHandler_Debounce(t *testing.T) {
	src, ms, h := newTestHandler(t)

	// Fire 5 Write events in quick succession – only 1 copy should happen.
	for i := 0; i < 5; i++ {
		h.Handle(fsnotify.Event{Name: filepath.Join(src, "burst.txt"), Op: fsnotify.Write})
		time.Sleep(10 * time.Millisecond)
	}
	waitDebounce()

	ms.mu.Lock()
	defer ms.mu.Unlock()
	if len(ms.copied) != 1 {
		t.Errorf("debounce failed: expected 1 copy, got %d", len(ms.copied))
	}
}

func TestHandler_CreateFileEvent(t *testing.T) {
	src, ms, h := newTestHandler(t)

	// mockWatcher.AddDir returns error → treated as file → CopyFile
	h.Handle(fsnotify.Event{Name: filepath.Join(src, "new.txt"), Op: fsnotify.Create})
	waitDebounce()

	ms.mu.Lock()
	defer ms.mu.Unlock()
	if len(ms.copied) != 1 || ms.copied[0] != "new.txt" {
		t.Errorf("expected copied=[new.txt], got %v", ms.copied)
	}
}

func TestHandler_RenameEvent(t *testing.T) {
	src, ms, h := newTestHandler(t)

	h.Handle(fsnotify.Event{Name: filepath.Join(src, "moved.txt"), Op: fsnotify.Rename})
	waitDebounce()

	ms.mu.Lock()
	defer ms.mu.Unlock()
	if len(ms.removed) != 1 || ms.removed[0] != "moved.txt" {
		t.Errorf("expected removed=[moved.txt], got %v", ms.removed)
	}
}
