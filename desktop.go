//go:build desktop

package main

import (
	"context"
	"embed"
	"errors"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"sync"

	"github.com/wailsapp/wails/v3/pkg/application"
	"printcrop/internal/app"
	"printcrop/internal/jpeg"
)

//go:embed all:frontend/dist
var assets embed.FS

type Desktop struct {
	mu          sync.Mutex
	engine, dir string
	paths       []string
	photos      map[int]app.Photo
	next        int
	preview     *app.Preview
	batch       app.Batch
	smokeReady  chan struct{}
	smokeOnce   sync.Once
}

func (d *Desktop) Open(folder bool) (int, error) {
	dialog := application.Get().Dialog.OpenFile()
	var paths []string
	var err error
	if folder {
		path, e := dialog.SetTitle("Wybierz folder ze zdjęciami").CanChooseFiles(false).CanChooseDirectories(true).PromptForSingleSelection()
		if e != nil || path == "" {
			return 0, e
		}
		paths = []string{path}
	} else {
		paths, err = dialog.SetTitle("Dodaj zdjęcia").CanChooseFiles(true).AddFilter("JPEG", "*.jpg;*.jpeg;*.JPG;*.JPEG").PromptForMultipleSelection()
		if err != nil || len(paths) == 0 {
			return 0, err
		}
	}
	files, err := app.List(paths)
	if err != nil {
		return 0, err
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.batch.Progress().Running {
		return 0, errors.New("Trwa eksport")
	}
	d.batch.ResetSession()
	d.paths = files
	d.photos = make(map[int]app.Photo)
	return len(files), nil
}

func (d *Desktop) Load(index int) (app.Photo, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if index < 0 || index >= len(d.paths) {
		return app.Photo{}, errors.New("Nieznany plik")
	}
	d.next++
	p := app.Load(d.next, d.paths[index])
	d.photos[p.ID] = p
	return p, nil
}

func (d *Desktop) Destination() (string, error) {
	dir, err := application.Get().Dialog.OpenFile().SetTitle("Wybierz osobny folder na odbitki").CanChooseDirectories(true).CanCreateDirectories(true).CanChooseFiles(false).PromptForSingleSelection()
	d.mu.Lock()
	defer d.mu.Unlock()
	if dir != "" && err == nil {
		d.dir = dir
	}
	return d.dir, err
}

var missing = errors.New("Zdjęcie jest niedostępne")

func (d *Desktop) Edit(id int, format, orientation string, x, y, scale float64) (app.Photo, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	p, ok := d.photos[id]
	if !ok || p.Error != "" {
		return p, missing
	}
	if err := p.Edit(format, orientation, x, y, scale); err != nil {
		return p, err
	}
	d.photos[id] = p
	return p, nil
}

func (d *Desktop) Mark(ids []int, status string, consent bool) ([]app.Photo, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	updated := make([]app.Photo, 0, len(ids))
	for _, id := range ids {
		p, ok := d.photos[id]
		if !ok {
			return nil, missing
		}
		if err := p.Mark(status, consent); err != nil {
			return nil, err
		}
		updated = append(updated, p)
	}
	for _, p := range updated {
		d.photos[p.ID] = p
	}
	return updated, nil
}

func (d *Desktop) Preview(ctx context.Context, id int, mode string, strip bool) (string, error) {
	d.mu.Lock()
	p, ok := d.photos[id]
	d.mu.Unlock()
	if !ok || p.Error != "" {
		return "", missing
	}
	return d.preview.Render(ctx, p, mode, d.engine, jpeg.Options{StripMetadata: strip})
}

func (d *Desktop) Export(ids []int, selected, strip, html bool) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	queue := make([]app.Photo, 0, len(ids))
	for _, id := range ids {
		p, ok := d.photos[id]
		if !ok {
			return missing
		}
		queue = append(queue, p)
	}
	return d.batch.Start(context.Background(), queue, selected, d.engine, d.dir, jpeg.Options{StripMetadata: strip}, html)
}
func (d *Desktop) Chronology() error {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.batch.StartChronology(context.Background(), d.paths, d.dir)
}

func (d *Desktop) Progress() app.Progress { return d.batch.Progress() }
func (d *Desktop) Cancel()                { d.batch.Cancel() }

// SmokeReady confirms the packaged frontend mounted in the native WebView.
func (d *Desktop) SmokeReady() {
	if d.smokeReady != nil {
		d.smokeOnce.Do(func() { close(d.smokeReady) })
	}
}

func main() {
	exe, err := os.Executable()
	if err != nil {
		log.Fatal(err)
	}
	engine := "jpegtran"
	if runtime.GOOS == "windows" {
		engine += ".exe"
	}
	desktop := &Desktop{engine: filepath.Join(filepath.Dir(exe), engine), preview: app.NewPreview()}
	url := "/"
	if len(os.Args) == 2 && os.Args[1] == "--smoke-test" {
		if err := smokeJPEG(desktop.engine); err != nil {
			log.Fatal(err)
		}
		desktop.smokeReady = make(chan struct{})
		url += "?printcrop-smoke=1"
	}
	a := application.New(application.Options{
		Name: "PrintCrop", Services: []application.Service{application.NewService(desktop)},
		Assets: application.AssetOptions{Handler: application.BundledAssetFileServer(assets), DisableLogging: true},
		Mac:    application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	menu := a.Menu.New()
	if runtime.GOOS == "darwin" {
		menu.AddRole(application.AppMenu)
		menu.AddRole(application.EditMenu)
	}
	menu.AddSubmenu("Narzędzia").Add("Zestawienie chronologiczne").OnClick(func(*application.Context) {
		a.Event.Emit("printcrop:chronology")
	})
	a.Menu.Set(menu)
	a.Window.NewWithOptions(application.WebviewWindowOptions{UseApplicationMenu: true, Title: "PrintCrop", Width: 1240, Height: 820, MinWidth: 960, MinHeight: 650, URL: url})
	if desktop.smokeReady != nil {
		go func() {
			<-desktop.smokeReady
			a.Quit()
		}()
	}
	if err := a.Run(); err != nil {
		log.Fatal(err)
	}
	desktop.batch.Cancel()
	if desktop.smokeReady != nil {
		select {
		case <-desktop.smokeReady:
		default:
			log.Fatal("WebView exited before mounting PrintCrop")
		}
	}
}
