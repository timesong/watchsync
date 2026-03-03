package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/watchsync/watchsync/internal/config"
	"github.com/watchsync/watchsync/internal/handler"
	"github.com/watchsync/watchsync/internal/syncer"
	"github.com/watchsync/watchsync/internal/watcher"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("configuration error: %v", err)
	}

	log.Printf("watchsync  src=%s  dst=%s  debounce=%dms  full-sync=%v",
		cfg.Src, cfg.Dst, cfg.DebounceMs, cfg.FullSync)

	// Ensure destination root exists.
	if err := os.MkdirAll(cfg.Dst, 0o755); err != nil {
		log.Fatalf("cannot create dst %q: %v", cfg.Dst, err)
	}

	sync := syncer.New(cfg.Src, cfg.Dst)

	// Perform initial full sync if requested.
	if cfg.FullSync {
		if err := sync.FullSync(); err != nil {
			log.Fatalf("full sync failed: %v", err)
		}
	}

	// Build handler first (watcher will be injected after construction).
	h := handler.New(cfg.Src, sync, nil, cfg.DebounceMs)

	// Build recursive watcher and back-fill the WatchAdder reference.
	w, err := watcher.New(cfg.Src, h)
	if err != nil {
		log.Fatalf("watcher init failed: %v", err)
	}
	defer w.Close()

	// Give the handler a reference to the watcher so it can add new dirs.
	h.SetWatcher(w)

	// Start event loop in a goroutine.
	go w.Run()

	// Block until SIGINT / SIGTERM.
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("watchsync shutting down …")
}
