package filesystem

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestPublish(t *testing.T) {
	src, dir := t.TempDir(), t.TempDir()
	name := "Łódź ąć.JpEg"
	path := filepath.Join(src, name)
	if err := os.WriteFile(path, []byte("original"), 0600); err != nil {
		t.Fatal(err)
	}
	alias := filepath.Join(dir, "alias")
	if err := os.Symlink(src, alias); err != nil {
		t.Fatal(err)
	}
	data := []byte("result")
	if err := Publish(t.Context(), path, alias, data); err == nil {
		t.Fatal("same directory")
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := Publish(ctx, path, dir, data); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if err := os.Symlink(path, filepath.Join(dir, name)); err != nil {
		t.Fatal(err)
	}
	if err := Publish(t.Context(), path, dir, data); !errors.Is(err, os.ErrExist) {
		t.Fatal(err)
	}
	if got, err := Read(path, 10); err != nil || string(got) != "original" {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 2 {
		t.Fatal(entries, err)
	}
	out := t.TempDir()
	if err := Publish(t.Context(), path, out, data); err != nil {
		t.Fatal(err)
	}
	if err := Publish(t.Context(), path, out, []byte("replace")); !errors.Is(err, os.ErrExist) {
		t.Fatal(err)
	}
	if got, err := Read(filepath.Join(out, name), 10); err != nil || string(got) != "result" {
		t.Fatal(err)
	}
}
