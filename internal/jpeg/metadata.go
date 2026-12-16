package jpeg

import (
	"bytes"
	"encoding/binary"
	"errors"
	"image"
	"regexp"
	"strconv"
)

// Keep TIFF offsets stable for unrelated fields, including maker notes.
func removeThumbnail(t []byte, order binary.ByteOrder, link int) error {
	pos := int(order.Uint32(t[link:]))
	if pos < link+4 || pos+2 > len(t) {
		return invalid
	}
	end := pos + 2 + 12*int(order.Uint16(t[pos:]))
	if end+4 > len(t) || order.Uint32(t[end:]) != 0 {
		return invalid
	}
	start, length := 0, 0
	for i := pos + 2; i < end; i += 12 {
		tag := order.Uint16(t[i:])
		if tag == 0x111 || tag == 0x117 {
			return errors.New("unsupported TIFF strip thumbnail")
		}
		if tag != 0x201 && tag != 0x202 {
			continue
		}
		if order.Uint16(t[i+2:]) != 4 || order.Uint32(t[i+4:]) != 1 {
			return invalid
		}
		n := int(order.Uint32(t[i+8:]))
		if tag == 0x201 {
			start = n
		} else {
			length = n
		}
	}
	if start != 0 || length != 0 {
		if start < end+4 || length < 4 || start+length > len(t) || be.Uint16(t[start:]) != 0xffd8 {
			return invalid
		}
		clear(t[start : start+length])
	}
	clear(t[pos : end+4])
	clear(t[link : link+4])
	return nil
}

var dimension = regexp.MustCompile(`(ImageWidth|ImageLength|PixelXDimension|PixelYDimension)(\s*=\s*["']|>\s*)([0-9]+)`)

func updateXMP(p []byte, size image.Point) ([]byte, error) {
	if bytes.Contains(p, []byte("Thumbnails")) {
		return nil, errors.New("unsupported XMP thumbnail")
	}
	matches := dimension.FindAllSubmatchIndex(p, -1)
	count := 0
	for _, key := range []string{"ImageWidth", "ImageLength", "PixelXDimension", "PixelYDimension"} {
		count += bytes.Count(p, []byte(key)) - bytes.Count(p, []byte("</exif:"+key)) - bytes.Count(p, []byte("</tiff:"+key))
	}
	if count != len(matches) {
		return nil, errors.New("unsupported XMP dimension syntax")
	}
	if count == 0 {
		return p, nil
	}
	var buf bytes.Buffer
	last := 0
	for _, m := range matches {
		n := size.X
		switch string(p[m[2]:m[3]]) {
		case "ImageLength", "PixelYDimension":
			n = size.Y
		}
		buf.Write(p[last:m[6]])
		buf.WriteString(strconv.Itoa(n))
		last = m[7]
	}
	buf.Write(p[last:])
	return buf.Bytes(), nil
}

var errPhotoshop = errors.New("invalid or unsupported Photoshop image resources")

// Photoshop APP13 resources have independent lengths and even-byte padding.
func removePhotoshopThumbnails(p []byte) ([]byte, error) {
	const signature = "Photoshop 3.0\x00"
	if !bytes.Contains(p, []byte("8BIM\x04\x09")) && !bytes.Contains(p, []byte("8BIM\x04\x0c")) {
		return p, nil
	}
	if !bytes.HasPrefix(p, []byte(signature)) {
		return nil, errPhotoshop
	}
	result := []byte(signature)
	for rest := p[len(signature):]; len(rest) != 0; {
		if len(rest) < 12 || !bytes.HasPrefix(rest, []byte("8BIM")) {
			return nil, errPhotoshop
		}
		nameLength := 1 + int(rest[6])
		sizeOffset := 6 + nameLength + nameLength%2
		if sizeOffset+4 > len(rest) {
			return nil, errPhotoshop
		}
		size := int(be.Uint32(rest[sizeOffset:]))
		end := sizeOffset + 4 + size + size%2
		if size < 0 || size > len(rest) || end > len(rest) {
			return nil, errPhotoshop
		}
		switch be.Uint16(rest[4:]) {
		case 1033, 1036:
		default:
			result = append(result, rest[:end]...)
		}
		rest = rest[end:]
	}
	if len(result) == len(signature) && len(result) != len(p) {
		return nil, nil
	}
	return result, nil
}

func segment(code byte, p []byte) ([]byte, error) {
	if len(p) > 65533 {
		return nil, invalid
	}
	b := make([]byte, len(p)+4)
	b[0], b[1] = 255, code
	be.PutUint16(b[2:], uint16(len(p)+2))
	copy(b[4:], p)
	return b, nil
}
