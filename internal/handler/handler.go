// Package handler receives fsnotify events, debounces them, and dispatches
// sync operations to the Syncer.
package handler

import (
	"log"
	"path/filepath"
	"sync"
	"time"

	"github.com/fsnotify/fsnotify"
)

// Doer abstracts the sync operations so they can be mocked in tests.
type Doer interface {
	CopyFile(relPath string) error
	Remove(relPath string) error
	MkdirAll(relPath string) error
}

// WatchAdder allows the handler to register newly-created directories.
type WatchAdder interface {
	AddDir(path string) error
}

// Handler debounces fsnotify events and calls the appropriate Syncer method.
type Handler struct {
	src      string
	syncer   Doer
	watcher  WatchAdder
	debounce time.Duration

	mu     sync.Mutex
	timers map[string]*time.Timer
}

// New creates a Handler. watcher may be nil and set later via SetWatcher.
func New(src string, syncer Doer, watcher WatchAdder, debounceMs int) *Handler {
	return &Handler{
		src:      src,
		syncer:   syncer,
		watcher:  watcher,
		debounce: time.Duration(debounceMs) * time.Millisecond,
		timers:   make(map[string]*time.Timer),
	}
}

// SetWatcher injects the WatchAdder after construction (breaks the init cycle).
func (h *Handler) SetWatcher(w WatchAdder) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.watcher = w
}

// Handle processes a single fsnotify event.
func (h *Handler) Handle(event fsnotify.Event) {
	key := event.Name + "|" + event.Op.String()
	h.mu.Lock()
	if t, ok := h.timers[key]; ok {
		t.Reset(h.debounce)
		h.mu.Unlock()
		return
	}
	t := time.AfterFunc(h.debounce, func() {
		h.mu.Lock()
		delete(h.timers, key)
		h.mu.Unlock()
		h.dispatch(event)
	})
	h.timers[key] = t
	h.mu.Unlock()
}

func (h *Handler) dispatch(event fsnotify.Event) {
	rel, err := filepath.Rel(h.src, event.Name)
	if err != nil {
		log.Printf("[handler] cannot compute rel path for %q: %v", event.Name, err)
		return
	}

	switch {
	case event.Op&fsnotify.Remove != 0, event.Op&fsnotify.Rename != 0:
		log.Printf("[handler] remove event: %s", rel)
		if err := h.syncer.Remove(rel); err != nil {
			log.Printf("[handler] remove error: %v", err)
		}
	case event.Op&fsnotify.Create != 0:
		log.Printf("[handler] create event: %s", rel)
		// If the created path is a directory, register it for watching.
		h.mu.Lock()
		wa := h.watcher
		h.mu.Unlock()
		isDir := wa != nil && wa.AddDir(event.Name) == nil
		if isDir {
			if err2 := h.syncer.MkdirAll(rel); err2 != nil {
				log.Printf("[handler] mkdir error: %v", err2)
			}
		} else {
			if err2 := h.syncer.CopyFile(rel); err2 != nil {
				log.Printf("[handler] copy error: %v", err2)
			}
		}

	case event.Op&fsnotify.Write != 0, event.Op&fsnotify.Chmod != 0:
		log.Printf("[handler] write event: %s", rel)
		if err := h.syncer.CopyFile(rel); err != nil {
			log.Printf("[handler] copy error: %v", err)
		}
	}
}
