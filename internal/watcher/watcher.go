// Package watcher wraps fsnotify with recursive directory watching.
package watcher

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/fsnotify/fsnotify"

	"github.com/watchsync/watchsync/internal/handler"
)

// Watcher recursively watches a directory tree and forwards events to Handler.
type Watcher struct {
	fw      *fsnotify.Watcher
	handler *handler.Handler
	src     string
}

// New creates a new recursive Watcher for src and links it to h.
func New(src string, h *handler.Handler) (*Watcher, error) {
	fw, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, fmt.Errorf("watcher: create fsnotify watcher: %w", err)
	}
	w := &Watcher{fw: fw, handler: h, src: src}

	// Walk the tree and register every directory.
	if err := filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return fw.Add(path)
		}
		return nil
	}); err != nil {
		fw.Close()
		return nil, fmt.Errorf("watcher: walk %q: %w", src, err)
	}
	return w, nil
}

// AddDir attempts to add a path as a watched directory.
// Returns an error if path is not a directory (callers use this to distinguish
// files from dirs on Create events).
func (w *Watcher) AddDir(path string) error {
	info, err := os.Stat(path)
	if err != nil || !info.IsDir() {
		if err == nil {
			err = fmt.Errorf("%q is not a directory", path)
		}
		return err
	}
	if err := w.fw.Add(path); err != nil {
		return fmt.Errorf("watcher: add %q: %w", path, err)
	}
	log.Printf("[watcher] now watching %s", path)
	return nil
}

// Run starts the event loop. It blocks until the watcher is closed.
func (w *Watcher) Run() {
	log.Printf("[watcher] watching %s", w.src)
	for {
		select {
		case event, ok := <-w.fw.Events:
			if !ok {
				return
			}
			w.handler.Handle(event)
		case err, ok := <-w.fw.Errors:
			if !ok {
				return
			}
			log.Printf("[watcher] error: %v", err)
		}
	}
}

// Close stops the watcher.
func (w *Watcher) Close() error {
	return w.fw.Close()
}
