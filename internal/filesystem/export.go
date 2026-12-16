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
	if err := ctx.Err(); err != nil {
		return err
	}
	name := fmt.Sprintf(".printcrop-%s.tmp", rand.Text())
	f, err := root.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_RDWR, 0600)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, root.Remove(name)) }()
	_, err = f.Write(data)
	if err == nil {
		err = f.Sync()
	}
	if err == nil {
		// Verify the staged file against the already validated JPEG before publication.
		expected := sha256.Sum256(data)
		actual := sha256.New()
		_, err = io.Copy(actual, io.NewSectionReader(f, 0, int64(len(data))+1))
		if err == nil && !bytes.Equal(expected[:], actual.Sum(nil)) {
			err = errors.New("staged file verification failed")
		}
	}
	if err = errors.Join(err, f.Close()); err != nil {
		return err
	}
	if err = ctx.Err(); err != nil {
		return err
	}
	return root.Link(name, filepath.Base(source))
}
