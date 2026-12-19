package filesystem

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

func Read(path string, limit int64) ([]byte, error) {
	ext := strings.ToLower(filepath.Ext(path))
	if ext != ".jpg" && ext != ".jpeg" {
		return nil, errors.New("expected .jpg or .jpeg")
	}
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() > limit {
		return nil, errors.New("invalid or oversized source")
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	opened, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if !os.SameFile(info, opened) {
		return nil, errors.New("source changed")
	}
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) != info.Size() {
		return nil, errors.New("source size changed")
	}
	return data, nil
}

// Publish uses a hard link as an atomic create-if-absent operation.
func Publish(ctx context.Context, source, dir string, data []byte) (err error) {
	real, err := filepath.EvalSymlinks(source)
	if err != nil {
		return err
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer root.Close()
	dst, err := root.Stat(".")
	if err != nil {
		return err
	}
	for _, path := range []string{source, real} {
		parent, err := os.Stat(filepath.Dir(path))
		if err != nil {
			return err
		}
		if os.SameFile(parent, dst) {
			return errors.New("choose a separate output directory")
		}
	}
	return publishFile(ctx, root, filepath.Base(source), func(f *os.File) error {
		if _, err := f.Write(data); err != nil {
			return err
		}
		// Verify the staged file against the already validated JPEG before publication.
		expected := sha256.Sum256(data)
		actual := sha256.New()
		if _, err := io.Copy(actual, io.NewSectionReader(f, 0, int64(len(data))+1)); err != nil {
			return err
		}
		if !bytes.Equal(expected[:], actual.Sum(nil)) {
			return errors.New("staged file verification failed")
		}
		return nil
	})
}

// PublishReport streams a report into a staged file before exposing its final name.
func PublishReport(ctx context.Context, dir, name string, write func(io.Writer) error) error {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer root.Close()
	if _, err := root.Lstat(name); err == nil {
		return os.ErrExist
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return publishFile(ctx, root, name, func(f *os.File) error { return write(f) })
}

func publishFile(ctx context.Context, root *os.Root, name string, write func(*os.File) error) (err error) {
	if err := ctx.Err(); err != nil {
		return err
	}
	staged := fmt.Sprintf(".printcrop-%s.tmp", rand.Text())
	f, err := root.OpenFile(staged, os.O_CREATE|os.O_EXCL|os.O_RDWR, 0600)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, root.Remove(staged)) }()
	err = write(f)
	if err == nil {
		err = f.Sync()
	}
	if err = errors.Join(err, f.Close()); err != nil {
		return err
	}
	if err = ctx.Err(); err != nil {
		return err
	}
	return root.Link(staged, name)
}
