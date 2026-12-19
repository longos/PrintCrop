package app

import (
	"bufio"
	"context"
	"crypto/sha256"
	_ "embed"
	"errors"
	"html/template"
	"io"
	"os"
	"path/filepath"

	"printcrop/internal/filesystem"
	"printcrop/internal/jpeg"
)

const chronologyName = "zestawienie-chronologiczne.html"

//go:embed chronology.html
var chronologyHTML string
var chronologyTemplate = template.Must(template.New("chronology").Parse(chronologyHTML))

type ChronologyResult struct {
	Name, Error                  string
	Included, NoEXIF, Unreadable int
}

type chronologySource struct {
	path string
	hash [32]byte
}

type chronologyRow struct {
	Name, Date, Time string
	Image            template.URL
}

func writeChronology(ctx context.Context, dir string, sources []chronologySource) ChronologyResult {
	result := ChronologyResult{Name: chronologyName}
	if len(sources) == 0 {
		result.Error = "Brak nowych zdjęć do zestawienia"
		return result
	}
	err := filesystem.PublishReport(ctx, dir, chronologyName, func(out io.Writer) error {
		writer := bufio.NewWriter(out)
		if err := chronologyTemplate.ExecuteTemplate(writer, "start", nil); err != nil {
			return err
		}
		for _, source := range sources {
			if err := ctx.Err(); err != nil {
				return err
			}
			row, hasEXIF, err := source.row(ctx)
			switch {
			case err != nil:
				if ctx.Err() != nil {
					return ctx.Err()
				}
				result.Unreadable++
			case !hasEXIF:
				result.NoEXIF++
			default:
				if err := chronologyTemplate.ExecuteTemplate(writer, "row", row); err != nil {
					return err
				}
				result.Included++
			}
		}
		if err := chronologyTemplate.ExecuteTemplate(writer, "end", result); err != nil {
			return err
		}
		return writer.Flush()
	})
	switch {
	case errors.Is(err, os.ErrExist):
		result.Error = "Zestawienie chronologiczne już istnieje w katalogu docelowym"
	case errors.Is(err, context.Canceled):
		result.Error = "Anulowano zapis zestawienia"
	case err != nil:
		result.Error = err.Error()
	}
	return result
}

func (source chronologySource) row(ctx context.Context) (chronologyRow, bool, error) {
	data, err := filesystem.Read(source.path, jpeg.MaxBytes)
	if err != nil {
		return chronologyRow{}, false, err
	}
	if source.hash != ([32]byte{}) && sha256.Sum256(data) != source.hash {
		return chronologyRow{}, false, errors.New("source changed after import")
	}
	info, capture, err := jpeg.InspectCapture(data)
	if err != nil || !capture.HasEXIF {
		return chronologyRow{}, false, err
	}
	if int64(info.Size.X)*int64(info.Size.Y) > 64_000_000 {
		return chronologyRow{}, true, errors.New("image exceeds pixel limit")
	}
	url, err := thumbnail(ctx, data, info.Frame, 240, 80)
	if err != nil {
		return chronologyRow{}, true, err
	}
	// The URL is produced locally by the JPEG encoder and base64 encoder.
	row := chronologyRow{Name: filepath.Base(source.path), Image: template.URL(url)}
	if capture.TakenAt != nil {
		row.Date = capture.TakenAt.Format("2006-01-02")
		row.Time = capture.TakenAt.Format("15:04:05")
	}
	return row, true, nil
}
