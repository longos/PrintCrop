package app

import (
	"context"
	"errors"
	"fmt"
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
	Total, Done, Skipped         int
	Running, Cancelled, Stripped bool
	JPEG, WritingHTML            bool
	HTML                         *ChronologyResult
	Results                      []Result
}
type exportedCopy struct {
	path   string
	source [32]byte
	info   os.FileInfo
}
type Batch struct {
	mu       sync.Mutex
	cancel   context.CancelFunc
	state    Progress
	exported map[string]exportedCopy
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

// ResetSession forgets outputs from a previous import.
func (b *Batch) ResetSession() {
	b.mu.Lock()
	defer b.mu.Unlock()
	clear(b.exported)
}

func (b *Batch) Start(parent context.Context, photos []Photo, selected bool, bin, dir string, opts jpeg.Options, html bool) error {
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
	dir, err = filepath.EvalSymlinks(dir)
	if err != nil {
		return err
	}
	dir, err = filepath.Abs(dir)
	if err != nil {
		return err
	}
	var queue []Photo
	var sources []chronologySource
	skipped := 0
	for _, p := range photos {
		target := filepath.Join(dir, p.Name)
		if copy, ok := b.exported[target]; ok && copy.path == p.path && copy.source == p.hash {
			info, err := os.Lstat(target)
			if err == nil && os.SameFile(copy.info, info) && copy.info.Size() == info.Size() && copy.info.ModTime().Equal(info.ModTime()) {
				skipped++
				continue
			}
		}
		if p.Error != "" || p.Status != "approved" && (!selected || p.Deviation != 0) {
			return errors.New("Sprawdź zatwierdzenie zdjęć i odstępstwa proporcji")
		}
		if opts.StripMetadata && p.NeedsFit {
			return fmt.Errorf("%s — %w", p.Name, jpeg.ErrPartial)
		}
		src, err := os.Stat(filepath.Dir(p.path))
		if err == nil && os.SameFile(src, dst) {
			return errors.New("Wybierz katalog inny niż źródłowy")
		}
		queue = append(queue, p)
		if html {
			sources = append(sources, chronologySource{p.path, p.hash})
		}
	}
	state := Progress{JPEG: true, Total: len(queue), Skipped: skipped, Stripped: opts.StripMetadata, WritingHTML: html}
	b.start(parent, state, func(ctx context.Context) {
		if html {
			b.writeHTML(ctx, dir, sources)
		}
		for _, p := range queue {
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
			if err == nil {
				target := filepath.Join(dir, p.Name)
				if info, err := os.Lstat(target); err == nil && info.Mode().IsRegular() {
					if b.exported == nil {
						b.exported = make(map[string]exportedCopy)
					}
					b.exported[target] = exportedCopy{p.path, p.hash, info}
				}
			}
			b.state.Done++
			b.state.Results = append(b.state.Results, result)
			b.mu.Unlock()
		}
	})
	return nil
}

func (b *Batch) StartChronology(parent context.Context, paths []string, dir string) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.state.Running || len(paths) == 0 || len(paths) > Limit {
		return errors.New("Wczytaj oryginały JPEG przed zapisaniem zestawienia")
	}
	sources := make([]chronologySource, len(paths))
	for i, path := range paths {
		sources[i].path = path
	}
	b.start(parent, Progress{WritingHTML: true}, func(ctx context.Context) {
		b.writeHTML(ctx, dir, sources)
	})
	return nil
}

// start is called under the batch lock.
func (b *Batch) start(parent context.Context, state Progress, work func(context.Context)) {
	ctx, cancel := context.WithCancel(parent)
	b.cancel = cancel
	state.Running = true
	b.state = state
	go func() {
		defer cancel()
		work(ctx)
		b.mu.Lock()
		defer b.mu.Unlock()
		b.state.Running = false
		b.state.Cancelled = ctx.Err() != nil
		b.cancel = nil
	}()
}

func (b *Batch) writeHTML(ctx context.Context, dir string, sources []chronologySource) {
	result := writeChronology(ctx, dir, sources)
	b.mu.Lock()
	defer b.mu.Unlock()
	b.state.HTML = &result
	b.state.WritingHTML = false
}
