// Package syncer provides file I/O operations for one-way sync.
package syncer

import (
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
)

// Syncer performs one-way sync file operations.
type Syncer struct {
	src string
	dst string
}

// New creates a Syncer for the given source/destination pair.
func New(src, dst string) *Syncer {
	return &Syncer{src: src, dst: dst}
}

// FullSync copies everything from src to dst that is missing or outdated.
func (s *Syncer) FullSync() error {
	log.Println("[syncer] starting full sync …")
	err := filepath.Walk(s.src, func(srcPath string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(s.src, srcPath)
		if err != nil {
			return err
		}
		dstPath := filepath.Join(s.dst, rel)
		if info.IsDir() {
			return os.MkdirAll(dstPath, info.Mode())
		}
		return s.copyIfNewer(srcPath, dstPath, info)
	})
	if err != nil {
		return fmt.Errorf("syncer: full sync: %w", err)
	}
	log.Println("[syncer] full sync complete")
	return nil
}

// CopyFile copies (or overwrites) a single file from src-relative path to dst.
func (s *Syncer) CopyFile(relPath string) error {
	srcPath := filepath.Join(s.src, relPath)
	dstPath := filepath.Join(s.dst, relPath)

	info, err := os.Stat(srcPath)
	if err != nil {
		return fmt.Errorf("syncer: stat %q: %w", srcPath, err)
	}
	if info.IsDir() {
		return os.MkdirAll(dstPath, info.Mode())
	}
	if err := os.MkdirAll(filepath.Dir(dstPath), 0o755); err != nil {
		return err
	}
	return copyFile(srcPath, dstPath, info.Mode())
}

// Remove deletes the corresponding path in dst.
func (s *Syncer) Remove(relPath string) error {
	dstPath := filepath.Join(s.dst, relPath)
	err := os.RemoveAll(dstPath)
	if err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("syncer: remove %q: %w", dstPath, err)
	}
	log.Printf("[syncer] removed %s", dstPath)
	return nil
}

// MkdirAll creates a directory (and parents) in dst.
func (s *Syncer) MkdirAll(relPath string) error {
	dstPath := filepath.Join(s.dst, relPath)
	srcPath := filepath.Join(s.src, relPath)
	info, err := os.Stat(srcPath)
	if err != nil {
		return os.MkdirAll(dstPath, 0o755)
	}
	return os.MkdirAll(dstPath, info.Mode())
}

// ------------------------------------------------------------------ helpers --

func (s *Syncer) copyIfNewer(srcPath, dstPath string, srcInfo os.FileInfo) error {
	dstInfo, err := os.Stat(dstPath)
	if err == nil {
		// Skip if dst is not older than src.
		if !dstInfo.ModTime().Before(srcInfo.ModTime()) && dstInfo.Size() == srcInfo.Size() {
			return nil
		}
	}
	if err := os.MkdirAll(filepath.Dir(dstPath), 0o755); err != nil {
		return err
	}
	return copyFile(srcPath, dstPath, srcInfo.Mode())
}

func copyFile(src, dst string, mode os.FileMode) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	tmp := dst + ".tmp"
	out, err := os.OpenFile(tmp, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, mode)
	if err != nil {
		return err
	}

	if _, err = io.Copy(out, in); err != nil {
		out.Close()
		os.Remove(tmp)
		return err
	}
	if err = out.Close(); err != nil {
		os.Remove(tmp)
		return err
	}
	if err = os.Rename(tmp, dst); err != nil {
		os.Remove(tmp)
		return err
	}
	log.Printf("[syncer] copied %s → %s", src, dst)
	return nil
}
