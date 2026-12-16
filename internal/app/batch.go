package app

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"printcrop/internal/jpeg"
	"sync"
)

type Result struct {
	ID          int
	Name, Error string
}
type Progress struct {
	Total, Done                  int
	Running, Cancelled, Stripped bool
	Results                      []Result
}
type Batch struct {
	mu     sync.Mutex
	cancel context.CancelFunc
	state  Progress
}

func (b *Batch) Progress() Progress {
	b.mu.Lock()
	defer b.mu.Unlock()
	state := b.state
	state.Results = append([]Result{}, state.Results...)
	return state
}

func (b *Batch) Cancel() {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.cancel != nil {
		b.cancel()
	}
}

func (b *Batch) Start(parent context.Context, photos []Photo, selected bool, bin, dir string, opts jpeg.Options) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.state.Running || len(photos) == 0 || len(photos) > Limit {
		return errors.New("Nie można rozpocząć eksportu")
	}
	dst, err := os.Stat(dir)
	if err != nil {
		return err
	}
	if !dst.IsDir() {
		return errors.New("Wybierz katalog docelowy")
	}
	for _, p := range photos {
		if p.Error != "" || p.Status != "approved" && (!selected || p.Deviation != 0) {
			return errors.New("Sprawdź zatwierdzenie zdjęć i odstępstwa proporcji")
		}
		src, err := os.Stat(filepath.Dir(p.path))
		if err == nil && os.SameFile(src, dst) {
			return errors.New("Wybierz katalog inny niż źródłowy")
		}
	}
	ctx, cancel := context.WithCancel(parent)
	b.cancel = cancel
	b.state = Progress{Total: len(photos), Running: true, Stripped: opts.StripMetadata}
	go func() {
		defer cancel()
		for _, p := range photos {
			if ctx.Err() != nil {
				break
			}
			plan, err := p.snapshot()
			if err == nil {
				err = plan.export(ctx, bin, dir, opts)
			}
			result := Result{ID: p.ID, Name: p.Name}
			if err != nil {
				if errors.Is(err, context.Canceled) {
					break
				}
				result.Error = err.Error()
				if errors.Is(err, os.ErrExist) {
					result.Error = "Plik już istnieje"
				}
			}
			b.mu.Lock()
			b.state.Done++
			b.state.Results = append(b.state.Results, result)
			b.mu.Unlock()
		}
		b.mu.Lock()
		b.state.Running = false
		b.state.Cancelled = ctx.Err() != nil
		b.cancel = nil
		b.mu.Unlock()
	}()
	return nil
}
