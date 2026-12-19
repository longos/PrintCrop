// Package jpeg inspects DCT JPEG files without decoding pixels.
package jpeg

import (
	"bytes"
	"encoding/binary"
	"errors"
	"image"
	"printcrop/internal/crop"
	"time"
)

var invalid = errors.New("invalid or unsupported JPEG")
var be = binary.BigEndian

type Info struct {
	crop.Frame
	Sampling    []image.Point
	Progressive bool
}

type header struct {
	Info
	markers [][]byte
	end     int // First byte after the primary EOI.
	mpfBase int // TIFF header position in the input, or -1 for duplicate MPF markers.
}

func Inspect(data []byte) (Info, error) {
	h, err := parse(data, image.Point{})
	if err != nil {
		return Info{}, err
	}
	return h.Info, nil
}

type Capture struct {
	HasEXIF bool
	TakenAt *time.Time
}

// InspectCapture reads the camera's local time without assigning a source time zone.
func InspectCapture(data []byte) (Info, Capture, error) {
	var capture Capture
	h, err := parseJPEG(data, image.Point{}, &capture)
	return h.Info, capture, err
}

func parse(data []byte, target image.Point) (header, error) {
	return parseJPEG(data, target, nil)
}

// When target is nonzero, patch only the private export buffer.
func parseJPEG(data []byte, target image.Point, capture *Capture) (header, error) {
	var h header
	h.Orientation = 1
	if len(data) < 2 || be.Uint16(data) != 0xffd8 {
		return h, invalid
	}
	seenEXIF, scan := false, false
	for pos := 2; pos < len(data); {
		if scan {
			n := bytes.IndexByte(data[pos:], 0xff)
			if n < 0 {
				return h, invalid
			}
			pos += n
		}
		if data[pos] != 0xff {
			return h, invalid
		}
		for pos < len(data) && data[pos] == 0xff {
			pos++
		}
		if pos >= len(data) {
			return h, invalid
		}
		code := data[pos]
		pos++
		if scan && (code == 0 || code >= 0xd0 && code <= 0xd7) {
			continue
		}
		if code == 0xd9 && scan {
			h.end = pos
			if target.X != 0 {
				markers, err := updateExtendedXMP(h.markers, target)
				if err != nil {
					return h, err
				}
				h.markers = markers
			}
			return h, nil
		}
		if pos+2 > len(data) {
			return h, invalid
		}
		end := pos + int(be.Uint16(data[pos:]))
		if end < pos+2 || end > len(data) {
			return h, invalid
		}
		p := data[pos+2 : end]
		switch {
		case code == 0xc0 || code == 0xc1 || code == 0xc2:
			if h.Size.X != 0 || len(p) < 6 || p[0] != 8 || (p[5] != 1 && p[5] != 3) || len(p) != 6+3*int(p[5]) {
				return h, invalid
			}
			h.Progressive = code == 0xc2
			h.Size = image.Pt(int(be.Uint16(p[3:])), int(be.Uint16(p[1:])))
			if h.Size.X == 0 || h.Size.Y == 0 {
				return h, invalid
			}
			for i := 7; i < len(p); i += 3 {
				x, y := int(p[i]>>4), int(p[i]&15)
				if x < 1 || x > 4 || y < 1 || y > 4 {
					return h, invalid
				}
				h.Sampling = append(h.Sampling, image.Pt(x, y))
				h.MCU = image.Pt(max(h.MCU.X, x*8), max(h.MCU.Y, y*8))
			}
			if p[5] == 1 {
				h.MCU = image.Pt(8, 8)
			}
		case code == 0xda:
			if h.Size.X == 0 || len(p) < 6 || len(p) != 4+2*int(p[0]) || p[0] == 0 {
				return h, invalid
			}
			scan = true
		case code >= 0xe0 && code <= 0xef || code == 0xfe:
			if len(h.markers) >= 1024 {
				return h, invalid
			}
			if code == 0xe2 && bytes.HasPrefix(p, []byte(mpfSignature)) {
				if h.mpfBase == 0 {
					h.mpfBase = pos + 2 + len(mpfSignature)
				} else {
					h.mpfBase = -1
				}
			}
			if code == 0xe1 && bytes.HasPrefix(p, []byte("Exif")) {
				if seenEXIF || !bytes.HasPrefix(p, []byte("Exif\x00\x00")) {
					return h, invalid
				}
				seenEXIF = true
				o, err := exif(p[6:], target, capture)
				if err != nil {
					return h, err
				}
				h.Orientation = o
				if capture != nil {
					capture.HasEXIF = true
				}
			}
			if target.X != 0 {
				if code == 0xed {
					updated, err := removePhotoshopThumbnails(p)
					if err != nil {
						return h, err
					}
					if len(updated) == 0 && len(p) != 0 {
						pos = end
						continue
					}
					p = updated
				}
				if code == 0xe0 && bytes.HasPrefix(p, []byte("JFXX")) {
					pos = end
					continue
				}
				if code == 0xe0 && bytes.HasPrefix(p, []byte("JFIF")) {
					if len(p) < 14 {
						return h, invalid
					}
					p = p[:14]
					clear(p[12:])
				}
				if code == 0xe1 && !bytes.HasPrefix(p, []byte("Exif")) && !bytes.HasPrefix(p, []byte(extendedXMPSignature)) {
					updated, err := updateXMP(p, target)
					if err != nil {
						return h, err
					}
					p = updated
				}
			}
			marker, err := segment(code, p)
			if err != nil {
				return h, err
			}
			h.markers = append(h.markers, marker)
		case code == 0xdb || code == 0xc4 || code == 0xdd:
		default:
			return h, invalid
		}
		pos = end
	}
	return h, invalid
}

func exif(t []byte, target image.Point, capture *Capture) (int, error) {
	if len(t) < 8 {
		return 0, invalid
	}
	var order binary.ByteOrder
	switch string(t[:4]) {
	case "II*\x00":
		order = binary.LittleEndian
	case "MM\x00*":
		order = binary.BigEndian
	default:
		return 0, invalid
	}
	orientation := 1
	seen, seenDate := false, false
	offset := int(order.Uint32(t[4:]))
	for level := 0; level < 2; level++ {
		if offset < 8 || offset+2 > len(t) {
			return 0, invalid
		}
		count := int(order.Uint16(t[offset:]))
		end := offset + 2 + 12*count
		if end+4 > len(t) {
			return 0, invalid
		}
		if target.X != 0 && order.Uint32(t[end:]) != 0 {
			if level != 0 {
				return 0, invalid
			}
			if err := removeThumbnail(t, order, end); err != nil {
				return 0, err
			}
		}
		next := 0
		for i := offset + 2; i < end; i += 12 {
			entry := t[i : i+12]
			tag, kind := order.Uint16(entry), order.Uint16(entry[2:])
			value := entry[8:]
			switch tag {
			case 0x9003: // DateTimeOriginal belongs to the Exif IFD.
				if capture != nil && level == 1 {
					capture.TakenAt = nil
					if !seenDate && kind == 2 && order.Uint32(entry[4:]) == 20 {
						at := int(order.Uint32(value))
						if at >= 8 && at <= len(t)-20 && (at+20 <= offset || at >= end+4) {
							capture.TakenAt = captureTime(t[at : at+20])
						}
					}
					seenDate = true
				}
				continue
			case 0x112, 0x8769, 0x100, 0x101, 0xa002, 0xa003:
				if order.Uint32(entry[4:]) != 1 || (kind != 3 && kind != 4) {
					return 0, invalid
				}
			default:
				continue
			}
			switch tag {
			case 0x112:
				// Some phone editors store LONG 0 for unspecified orientation.
				// Treat it like an absent tag and normalize only the export copy.
				n := int(order.Uint16(value))
				if kind == 4 {
					if order.Uint32(value) != 0 {
						return 0, invalid
					}
					n = 1
					if target.X != 0 {
						order.PutUint16(entry[2:], 3)
						order.PutUint16(value, 1)
					}
				}
				if level != 0 || n < 1 || n > 8 || (seen && orientation != n) {
					return 0, invalid
				}
				orientation = n
				seen = true
			case 0x8769:
				if level != 0 || kind != 4 || next != 0 {
					return 0, invalid
				}
				next = int(order.Uint32(value))
				if next < end+4 {
					return 0, invalid
				}
			default:
				if target.X == 0 {
					continue
				}
				n := target.X
				if tag == 0x101 || tag == 0xa003 {
					n = target.Y
				}
				if kind == 3 {
					order.PutUint16(value, uint16(n))
				} else {
					order.PutUint32(value, uint32(n))
				}
			}
		}
		if next == 0 {
			break
		}
		offset = next
	}
	return orientation, nil
}

func captureTime(value []byte) *time.Time {
	const layout = "2006:01:02 15:04:05"
	if value[19] == 0 {
		raw := string(value[:19])
		if t, err := time.Parse(layout, raw); err == nil && t.Year() > 0 && t.Format(layout) == raw {
			return &t
		}
	}
	return nil
}
