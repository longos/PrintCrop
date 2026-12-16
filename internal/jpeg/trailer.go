package jpeg

import (
	"bytes"
	"encoding/binary"
	"encoding/xml"
	"errors"
	"slices"
	"strings"
)

var (
	errTrailer   = errors.New("unsupported data after JPEG end marker")
	errMotion    = errors.New("unsupported Motion Photo trailer")
	errSEF       = errors.New("invalid or unsupported Samsung SEF trailer")
	errSEFRecord = errors.New("unsupported Samsung SEF record")
)

func validateTrailer(trailer []byte, markers [][]byte) error {
	if len(bytes.Trim(trailer, "\x00")) == 0 {
		return nil
	}
	for _, marker := range markers {
		if marker[1] != 0xe1 || !bytes.HasPrefix(marker[4:], []byte(standardXMPSignature)) {
			continue
		}
		packet := marker[4+len(standardXMPSignature):]
		if declaresMotionPhoto(packet) {
			return errMotion
		}
	}
	if bytes.HasSuffix(trailer, []byte("SEFT")) {
		return validateSEF(trailer)
	}
	return errTrailer
}

// Motion Photo is identified from the JPEG's XMP, independently of its payload.
func declaresMotionPhoto(packet []byte) bool {
	const camera = "http://ns.google.com/photos/1.0/camera/"
	if !bytes.Contains(packet, []byte(camera)) {
		return false
	}
	isFlag := func(n xml.Name) bool {
		return n.Space == camera && (n.Local == "MotionPhoto" || n.Local == "MicroVideo")
	}
	decoder := xml.NewDecoder(bytes.NewReader(packet))
	for {
		token, err := decoder.Token()
		if err != nil {
			return false
		}
		element, ok := token.(xml.StartElement)
		if !ok {
			continue
		}
		for _, attribute := range element.Attr {
			if isFlag(attribute.Name) && strings.TrimSpace(attribute.Value) == "1" {
				return true
			}
		}
		if isFlag(element.Name) {
			var value string
			if err := decoder.DecodeElement(&value, &element); err != nil {
				return false
			}
			if strings.TrimSpace(value) == "1" {
				return true
			}
		}
	}
}

// SEF 107 offsets count backward from the directory, within the trailer.
func validateSEF(trailer []byte) error {
	le := binary.LittleEndian
	footer := len(trailer) - 8
	if footer < 12 {
		return errSEF
	}
	size := le.Uint32(trailer[footer:])
	if size < 12 || uint64(size) > uint64(footer) {
		return errSEF
	}
	dirStart := footer - int(size)
	directory := trailer[dirStart:footer]
	if string(directory[:4]) != "SEFH" || le.Uint32(directory[4:]) != 107 {
		return errSEF
	}
	count := le.Uint32(directory[8:])
	if count == 0 || uint64(size) != 12+12*uint64(count) {
		return errSEF
	}

	type span struct{ start, end int }
	var offsets []span
	seen := make(map[uint16]bool)
	for entry := range slices.Chunk(directory[12:], 12) {
		code := le.Uint16(entry[2:])
		offset, length := le.Uint32(entry[4:]), le.Uint32(entry[8:])
		if le.Uint16(entry) != 0 || uint64(offset) > uint64(dirStart) ||
			length < 8 || length > offset || seen[code] {
			return errSEF
		}
		seen[code] = true
		start := dirStart - int(offset)
		record := trailer[start : start+int(length)]
		nameLength := le.Uint32(record[4:])
		if !bytes.Equal(record[:4], entry[:4]) || nameLength == 0 || nameLength >= length-8 {
			return errSEF
		}
		name, value := record[8:8+int(nameLength)], record[8+int(nameLength):]
		if !validSEFRecord(code, name, value) {
			return errSEFRecord
		}
		offsets = append(offsets, span{start, start + int(length)})
	}
	slices.SortFunc(offsets, func(a, b span) int { return a.start - b.start })
	next := 0
	for _, offset := range offsets {
		if offset.start != next {
			return errSEF
		}
		next = offset.end
	}
	if next != dirStart {
		return errSEF
	}
	return nil
}

func validSEFRecord(code uint16, name, value []byte) bool {
	switch code {
	case 0x0910:
		return string(name) == "Front_Cam_Selfie_Info" && bytes.Equal(name, value)
	case 0x0cc1:
		return string(name) == "Color_Display_P3" && len(value) == 3
	case 0x0a01:
		return string(name) == "Image_UTC_Data" && len(value) == 13 && decimal(value)
	case 0x0aa1:
		return string(name) == "MCC_Data" && len(value) == 3 && decimal(value)
	case 0x0c61:
		return string(name) == "Camera_Capture_Mode_Info" && len(value) <= 3 && decimal(value)
	case 0x0d21:
		return string(name) == "Camera_Scene_Info" && len(value) <= 3 && decimal(value)
	default:
		return false
	}
}

func decimal(value []byte) bool {
	for _, digit := range value {
		if digit < '0' || digit > '9' {
			return false
		}
	}
	return len(value) > 0
}
