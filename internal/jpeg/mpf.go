package jpeg

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"image"
)

const mpfSignature = "MPF\x00"

var (
	errMPFIndex    = errors.New("invalid MPF image index")
	errMPFLayout   = errors.New("unsupported multi-picture JPEG")
	errHDRMetadata = errors.New("unsupported or inconsistent HDR gain map metadata")
	errHDRGeometry = errors.New("crop cannot be mapped losslessly to the HDR gain map")
)

type mpIndex struct {
	order   binary.ByteOrder
	entries []byte
}

func (h header) mpfMarker() (marker []byte, base int) {
	pos := 2
	for _, m := range h.markers {
		if m[1] == 0xe2 && bytes.HasPrefix(m[4:], []byte(mpfSignature)) {
			return m, pos + 4 + len(mpfSignature)
		}
		pos += len(m)
	}
	return nil, 0
}

func readMPIndex(h header) (mpIndex, error) {
	marker, _ := h.mpfMarker()
	if h.mpfBase <= 0 || len(marker) < 16 {
		return mpIndex{}, errMPFIndex
	}
	tiff := marker[4+len(mpfSignature):]
	var order binary.ByteOrder
	switch string(tiff[:4]) {
	case "MM\x00*":
		order = binary.BigEndian
	case "II*\x00":
		order = binary.LittleEndian
	default:
		return mpIndex{}, errMPFIndex
	}
	dir := int(order.Uint32(tiff[4:]))
	if dir < 8 || dir > len(tiff)-2 {
		return mpIndex{}, errMPFIndex
	}
	count := int(order.Uint16(tiff[dir:]))
	if count != 3 {
		return mpIndex{}, errMPFLayout
	}
	end := dir + 2 + count*12
	if end+4 > len(tiff) {
		return mpIndex{}, errMPFIndex
	}
	if order.Uint32(tiff[end:]) != 0 {
		return mpIndex{}, errMPFLayout
	}

	var version, images bool
	var entries []byte
	for start := dir + 2; start < end; start += 12 {
		field := tiff[start : start+12]
		tag, kind, n := order.Uint16(field), order.Uint16(field[2:]), order.Uint32(field[4:])
		switch tag {
		case 0xb000:
			if version || kind != 7 || n != 4 || string(field[8:]) != "0100" {
				return mpIndex{}, errMPFIndex
			}
			version = true
		case 0xb001:
			if images || kind != 4 || n != 1 {
				return mpIndex{}, errMPFIndex
			}
			if order.Uint32(field[8:]) != 2 {
				return mpIndex{}, errMPFLayout
			}
			images = true
		case 0xb002:
			if entries != nil || kind != 7 || n != 32 {
				return mpIndex{}, errMPFIndex
			}
			at := int(order.Uint32(field[8:]))
			if at < end+4 || at > len(tiff)-32 {
				return mpIndex{}, errMPFIndex
			}
			if len(bytes.Trim(tiff[end+4:at], "\x00")) != 0 || len(bytes.Trim(tiff[at+32:], "\x00")) != 0 {
				return mpIndex{}, errMPFLayout
			}
			entries = tiff[at : at+32]
		default:
			return mpIndex{}, errMPFLayout
		}
	}
	if !version || !images || entries == nil {
		return mpIndex{}, errMPFIndex
	}
	return mpIndex{order, entries}, nil
}

func mpGainStream(data []byte, h header, mp mpIndex) ([]byte, int, error) {
	entry := mp.entries
	order := mp.order
	primarySize := int(order.Uint32(entry[4:]))
	gainSize := int(order.Uint32(entry[20:]))
	gainStart := h.mpfBase + int(order.Uint32(entry[24:]))
	if primarySize < h.mpfBase+4 || primarySize > h.end || order.Uint32(entry[8:]) != 0 ||
		gainStart < h.end || gainStart > len(data)-4 || gainSize != len(data)-gainStart {
		return nil, 0, errMPFIndex
	}
	if gainStart != h.end || order.Uint32(entry) != 0x030000 || order.Uint32(entry[16:]) != 0 ||
		order.Uint32(entry[12:]) != 0 || order.Uint32(entry[28:]) != 0 {
		return nil, 0, errMPFLayout
	}
	return data[gainStart:], primarySize, nil
}

func cropMPF(ctx context.Context, binaryPath string, input []byte, primary header, r image.Rectangle, private bool) ([]byte, error) {
	mp, err := readMPIndex(primary)
	if err != nil {
		return nil, err
	}
	gainData, _, err := mpGainStream(input, primary, mp)
	if err != nil {
		return nil, err
	}
	gain, err := parse(gainData, image.Point{})
	if err != nil || gain.end != len(gainData) {
		return nil, errMPFIndex
	}
	if gain.Size.X*gain.Size.Y > 64_000_000 || !supportedGainMPF(gain) {
		return nil, errHDRMetadata
	}
	xmp, err := inspectGainMetadata(primary.markers, gain.markers, len(gainData), private)
	if err != nil {
		return nil, err
	}
	gr, ok := mapGainCrop(r, primary.Size, gain)
	if !ok {
		return nil, errHDRGeometry
	}
	if private {
		// The primary orientation is applied to both stored images by HDR readers.
		if gain.Orientation != 1 && gain.Orientation != primary.Orientation {
			return nil, errHDRMetadata
		}
		gain.Orientation = primary.Orientation
		if !CanNormalize(gain.Frame, gr.Size()) {
			return nil, errHDRGeometry
		}
		gain.markers, err = xmp.privateMarkers(gain.markers, false, 0)
	} else {
		gain, err = parse(gainData, gr.Size())
	}
	if err != nil {
		return nil, err
	}
	gainBody, gainSize, err := cropStream(ctx, binaryPath, gainData, &gain, gr, private)
	if err != nil {
		return nil, err
	}
	gainOut, err := assembleJPEG(gainBody, gain, gainSize, nil)
	if err != nil {
		return nil, err
	}
	if private {
		primary.markers, err = xmp.privateMarkers(primary.markers, true, len(gainOut))
		if err != nil {
			return nil, err
		}
		marker, index := privateMPIndex()
		primary.markers = append(primary.markers, marker)
		mp = index
	} else if err := xmp.setLength(primary.markers, len(gainOut)); err != nil {
		return nil, err
	}

	body, expected, err := cropStream(ctx, binaryPath, input[:primary.end], &primary, r, private)
	if err != nil {
		return nil, err
	}
	primarySize := jpegLength(body, primary.markers)
	_, base := primary.mpfMarker()
	mp.order.PutUint32(mp.entries[4:], uint32(primarySize))
	mp.order.PutUint32(mp.entries[20:], uint32(len(gainOut)))
	mp.order.PutUint32(mp.entries[24:], uint32(primarySize-base))
	result, err := assembleJPEG(body, primary, expected, gainOut)
	if err != nil {
		return nil, err
	}

	got, err := parse(result, image.Point{})
	if err != nil {
		return nil, err
	}
	index, err := readMPIndex(got)
	if err != nil {
		return nil, err
	}
	stream, size, err := mpGainStream(result, got, index)
	if err != nil || size != got.end || !bytes.Equal(stream, gainOut) {
		return nil, errMPFIndex
	}
	_, err = inspectGainMetadata(got.markers, gain.markers, len(stream), private)
	if err != nil {
		return nil, err
	}
	return result, nil
}

// Build a two-image MP index without copying any private padding or attributes.
func privateMPIndex() ([]byte, mpIndex) {
	const entriesAt = 50
	marker := make([]byte, 8+entriesAt+32)
	marker[0], marker[1] = 0xff, 0xe2
	be.PutUint16(marker[2:], uint16(len(marker)-2))
	copy(marker[4:], mpfSignature)
	copy(marker[8:], "MM\x00*")
	tiff := marker[8:]
	be.PutUint32(tiff[4:], 8)
	be.PutUint16(tiff[8:], 3)
	for i, field := range [...]struct {
		kind         uint16
		count, value uint32
	}{{7, 4, 0x30313030}, {4, 1, 2}, {7, 32, entriesAt}} {
		at := 10 + 12*i
		be.PutUint16(tiff[at:], 0xb000+uint16(i))
		be.PutUint16(tiff[at+2:], field.kind)
		be.PutUint32(tiff[at+4:], field.count)
		be.PutUint32(tiff[at+8:], field.value)
	}
	entries := tiff[entriesAt:]
	be.PutUint32(entries, 0x030000)
	return marker, mpIndex{be, entries}
}

// Some Ultra HDR writers put a version-only MP Attributes IFD in the map.
func supportedGainMPF(gain header) bool {
	if gain.mpfBase == 0 {
		return true
	}
	mpf, _ := gain.mpfMarker()
	return gain.mpfBase > 0 && (string(mpf[8:]) == "MM\x00*\x00\x00\x00\x08\x00\x01\xb0\x00\x00\x07\x00\x00\x00\x040100\x00\x00\x00\x00" ||
		string(mpf[8:]) == "II*\x00\x08\x00\x00\x00\x01\x00\x00\xb0\x07\x00\x04\x00\x00\x000100\x00\x00\x00\x00")
}

// Both JPEGs are cropped in their stored coordinates. Ultra HDR readers apply
// the primary orientation to both, ignoring any EXIF orientation of the map.
func mapGainCrop(r image.Rectangle, size image.Point, gain header) (image.Rectangle, bool) {
	g := gain.Size
	if int64(size.X)*int64(g.Y) != int64(size.Y)*int64(g.X) {
		return image.Rectangle{}, false
	}
	x0, y0 := int64(r.Min.X)*int64(g.X), int64(r.Min.Y)*int64(g.Y)
	x1, y1 := int64(r.Max.X)*int64(g.X), int64(r.Max.Y)*int64(g.Y)
	w, h := int64(size.X), int64(size.Y)
	if x0%w != 0 || x1%w != 0 || y0%h != 0 || y1%h != 0 {
		return image.Rectangle{}, false
	}
	mapped := image.Rect(int(x0/w), int(y0/h), int(x1/w), int(y1/h))
	return mapped, gain.Accepts(mapped)
}
