package jpeg

import (
	"bytes"
	"crypto/md5"
	"encoding/xml"
	"errors"
	"fmt"
	"image"
	"io"
	"slices"
	"strings"
)

const (
	standardXMPSignature = "http://ns.adobe.com/xap/1.0/\x00"
	extendedXMPSignature = "http://ns.adobe.com/xmp/extension/\x00"
	extendedXMPHeader    = len(extendedXMPSignature) + 32 + 8
	maxXMPChunk          = 65533 - extendedXMPHeader
)

var errExtendedXMP = errors.New("invalid or unsupported extended XMP")
var extendedXMPName = xml.Name{Space: "http://ns.adobe.com/xmp/note/", Local: "HasExtendedXMP"}

type xmpChunk struct {
	offset int
	data   []byte
}

// Adobe links the packets by the MD5 digest of the complete extension.
func updateExtendedXMP(markers [][]byte, size image.Point) ([][]byte, error) {
	var chunks []xmpChunk
	first, standard := -1, -1
	total := 0
	var chunkID, link string
	for i, m := range markers {
		if m[1] != 0xe1 {
			continue
		}
		payload := m[4:]
		switch {
		case bytes.HasPrefix(payload, []byte(extendedXMPSignature)):
			if len(payload) <= extendedXMPHeader {
				return nil, errExtendedXMP
			}
			fields := payload[len(extendedXMPSignature):]
			id := string(fields[:32])
			length := int(be.Uint32(fields[32:]))
			if first < 0 {
				first, total, chunkID = i, length, id
			}
			if total != length || total > MaxBytes || id != chunkID {
				return nil, errExtendedXMP
			}
			chunks = append(chunks, xmpChunk{int(be.Uint32(fields[36:])), payload[extendedXMPHeader:]})
		case bytes.HasPrefix(payload, []byte(standardXMPSignature)) && bytes.Contains(payload, []byte(extendedXMPName.Local)):
			id, err := readExtendedXMPLink(payload[len(standardXMPSignature):])
			if err != nil {
				return nil, err
			}
			if id != "" {
				if standard >= 0 {
					return nil, errExtendedXMP
				}
				standard, link = i, id
			}
		}
	}
	if first < 0 && standard < 0 {
		return markers, nil
	}
	if first < 0 || standard < 0 || !strings.EqualFold(link, chunkID) {
		return nil, errExtendedXMP
	}
	slices.SortFunc(chunks, func(a, b xmpChunk) int { return a.offset - b.offset })
	next := 0
	for _, chunk := range chunks {
		if chunk.offset != next || len(chunk.data) > total-next {
			return nil, errExtendedXMP
		}
		next += len(chunk.data)
	}
	if next != total {
		return nil, errExtendedXMP
	}
	packet := make([]byte, 0, total)
	for _, chunk := range chunks {
		packet = append(packet, chunk.data...)
	}
	if !strings.EqualFold(chunkID, xmpDigest(packet)) {
		return nil, errExtendedXMP
	}
	updated, err := updateXMP(packet, size)
	if err != nil {
		return nil, err
	}
	if bytes.Equal(updated, packet) {
		return markers, nil
	}

	standardPacket := markers[standard][4:]
	if bytes.Count(standardPacket, []byte(link)) != 1 {
		return nil, errExtendedXMP
	}
	id := xmpDigest(updated)
	markers[standard], err = segment(0xe1, bytes.Replace(standardPacket, []byte(link), []byte(id), 1))
	if err != nil {
		return nil, err
	}

	result := make([][]byte, 0, len(markers))
	for i, m := range markers {
		if m[1] != 0xe1 || !bytes.HasPrefix(m[4:], []byte(extendedXMPSignature)) {
			result = append(result, m)
			continue
		}
		if i != first {
			continue
		}
		for offset := 0; offset < len(updated); offset += maxXMPChunk {
			data := updated[offset:min(offset+maxXMPChunk, len(updated))]
			payload := make([]byte, extendedXMPHeader, extendedXMPHeader+len(data))
			copy(payload, extendedXMPSignature+id)
			be.PutUint32(payload[extendedXMPHeader-8:], uint32(len(updated)))
			be.PutUint32(payload[extendedXMPHeader-4:], uint32(offset))
			chunk, err := segment(0xe1, append(payload, data...))
			if err != nil {
				return nil, err
			}
			result = append(result, chunk)
		}
	}
	return result, nil
}

func xmpDigest(packet []byte) string {
	return fmt.Sprintf("%X", md5.Sum(packet))
}

func readExtendedXMPLink(packet []byte) (string, error) {
	var link string
	record := func(value string) bool {
		if link != "" || len(strings.TrimSpace(value)) != 32 {
			return false
		}
		link = strings.TrimSpace(value)
		return true
	}

	decoder := xml.NewDecoder(bytes.NewReader(packet))
	for {
		token, err := decoder.Token()
		if err == io.EOF {
			return link, nil
		}
		if err != nil {
			return "", errExtendedXMP
		}
		element, ok := token.(xml.StartElement)
		if !ok {
			continue
		}
		if element.Name == extendedXMPName {
			var value string
			if err := decoder.DecodeElement(&value, &element); err != nil || !record(value) {
				return "", errExtendedXMP
			}
		}
		for _, attribute := range element.Attr {
			if attribute.Name == extendedXMPName && !record(attribute.Value) {
				return "", errExtendedXMP
			}
		}
	}
}
