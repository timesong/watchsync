package syncer_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/watchsync/watchsync/internal/syncer"
)

func TestCopyFile(t *testing.T) {
	src := t.TempDir()
	dst := t.TempDir()

	content := []byte("hello watchsync")
	srcFile := filepath.Join(src, "hello.txt")
	if err := os.WriteFile(srcFile, content, 0o644); err != nil {
		t.Fatal(err)
	}

	s := syncer.New(src, dst)
	if err := s.CopyFile("hello.txt"); err != nil {
		t.Fatalf("CopyFile: %v", err)
	}

	got, err := os.ReadFile(filepath.Join(dst, "hello.txt"))
	if err != nil {
		t.Fatalf("read dst: %v", err)
	}
	if string(got) != string(content) {
		t.Errorf("content mismatch: got %q, want %q", got, content)
	}
}

func TestCopyFile_Subdir(t *testing.T) {
	src := t.TempDir()
	dst := t.TempDir()

	subDir := filepath.Join(src, "sub")
	if err := os.Mkdir(subDir, 0o755); err != nil {
		t.Fatal(err)
	}
	content := []byte("nested file")
	if err := os.WriteFile(filepath.Join(subDir, "nested.txt"), content, 0o644); err != nil {
		t.Fatal(err)
	}

	s := syncer.New(src, dst)
	if err := s.CopyFile(filepath.Join("sub", "nested.txt")); err != nil {
		t.Fatalf("CopyFile subdir: %v", err)
	}

	got, err := os.ReadFile(filepath.Join(dst, "sub", "nested.txt"))
	if err != nil {
		t.Fatalf("read nested dst: %v", err)
	}
	if string(got) != string(content) {
		t.Errorf("nested content mismatch: got %q, want %q", got, content)
	}
}

func TestRemove(t *testing.T) {
	src := t.TempDir()
	dst := t.TempDir()

	dstFile := filepath.Join(dst, "to_delete.txt")
	if err := os.WriteFile(dstFile, []byte("bye"), 0o644); err != nil {
		t.Fatal(err)
	}

	s := syncer.New(src, dst)
	if err := s.Remove("to_delete.txt"); err != nil {
		t.Fatalf("Remove: %v", err)
	}
	if _, err := os.Stat(dstFile); !os.IsNotExist(err) {
		t.Error("expected file to be removed")
	}
}

func TestRemove_NonExistent(t *testing.T) {
	src := t.TempDir()
	dst := t.TempDir()
	s := syncer.New(src, dst)
	// Removing a non-existent file should not return an error.
	if err := s.Remove("ghost.txt"); err != nil {
		t.Errorf("unexpected error for non-existent remove: %v", err)
	}
}

func TestFullSync(t *testing.T) {
	src := t.TempDir()
	dst := t.TempDir()

	files := map[string]string{
		"a.txt":          "aaa",
		"sub/b.txt":      "bbb",
		"sub/deep/c.txt": "ccc",
	}
	for rel, data := range files {
		full := filepath.Join(src, rel)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	s := syncer.New(src, dst)
	if err := s.FullSync(); err != nil {
		t.Fatalf("FullSync: %v", err)
	}

	for rel, want := range files {
		got, err := os.ReadFile(filepath.Join(dst, rel))
		if err != nil {
			t.Fatalf("read %s: %v", rel, err)
		}
		if string(got) != want {
			t.Errorf("%s: got %q, want %q", rel, got, want)
		}
	}
}

func TestMkdirAll(t *testing.T) {
	src := t.TempDir()
	dst := t.TempDir()

	subDir := filepath.Join(src, "newdir", "child")
	if err := os.MkdirAll(subDir, 0o755); err != nil {
		t.Fatal(err)
	}

	s := syncer.New(src, dst)
	if err := s.MkdirAll(filepath.Join("newdir", "child")); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}

	info, err := os.Stat(filepath.Join(dst, "newdir", "child"))
	if err != nil {
		t.Fatal(err)
	}
	if !info.IsDir() {
		t.Error("expected a directory")
	}
}
