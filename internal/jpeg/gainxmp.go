package jpeg

import (
	"bytes"
	"encoding/xml"
	"io"
	"math"
	"regexp"
	"strconv"
	"strings"
)

const (
	gainNamespace = "http://ns.adobe.com/hdr-gain-map/1.0/"
	gainContainer = "http://ns.google.com/photos/1.0/container/"
	gainItemSpace = "http://ns.google.com/photos/1.0/container/item/"
	isoGainMap    = "urn:iso:std:iso:ts:21496:-1\x00"
)

type gainDirectory struct {
	Sequences []struct {
		Entries []struct {
			Items []struct {
				Attrs    []xml.Attr `xml:",any,attr"`
				Children []struct {
					XMLName xml.Name
					Text    string     `xml:",chardata"`
					More    []struct{} `xml:",any"`
				} `xml:",any"`
			} `xml:"http://ns.google.com/photos/1.0/container/ Item"`
			Other []struct{} `xml:",any"`
		} `xml:"http://www.w3.org/1999/02/22-rdf-syntax-ns# li"`
		Other []struct{} `xml:",any"`
	} `xml:"http://www.w3.org/1999/02/22-rdf-syntax-ns# Seq"`
	Other []struct{} `xml:",any"`
}

type gainDescriptor struct{ marker, start, end int }

var gainLength = regexp.MustCompile(`(?:[[:space:]](?:[[:alnum:]_.-]+:)?Length[[:space:]]*=[[:space:]]*["']|<(?:[[:alnum:]_.-]+:)?Length>[[:space:]]*)([0-9]+)(?:[[:space:]]*</|["'])`)

func inspectGainMetadata(primary, gain [][]byte, length int) (gainDescriptor, error) {
	var iso [2]bool
	var description gainDescriptor
	for i, markers := range [][][]byte{primary, gain} {
		properties := make(map[string]string)
		for j, m := range markers {
			p := m[4:]
			switch {
			case m[1] == 0xe2 && bytes.HasPrefix(p, []byte(isoGainMap)):
				meta := p[len(isoGainMap):]
				if iso[i] || len(meta) < 4 || be.Uint32(meta) != 0 ||
					(i == 0 && len(meta) != 4) || (i == 1 && len(meta) == 4) {
					return gainDescriptor{}, errHDRMetadata
				}
				iso[i] = true
			case m[1] == 0xe1 && bytes.HasPrefix(p, []byte(extendedXMPSignature)):
				return gainDescriptor{}, errHDRMetadata
			case m[1] == 0xe1 && bytes.HasPrefix(p, []byte(standardXMPSignature)):
				const packetAt = 4 + len(standardXMPSignature)
				packet := bytes.TrimRight(m[packetAt:], "\x00")
				if declaresMotionPhoto(packet) {
					return gainDescriptor{}, errMotion
				}
				start, end, err := readGainPacket(packet, length, properties)
				if err != nil {
					return gainDescriptor{}, errHDRMetadata
				}
				if end != 0 {
					if description.end != 0 || i != 0 {
						return gainDescriptor{}, errHDRMetadata
					}
					description = gainDescriptor{j, packetAt + start, packetAt + end}
				}
			}
		}
		if properties["Version"] != "1.0" || (i == 1 && !validGainProperties(properties)) {
			return gainDescriptor{}, errHDRMetadata
		}
	}
	if description.end == 0 || iso[0] != iso[1] {
		return gainDescriptor{}, errHDRMetadata
	}
	return description, nil
}

func readGainPacket(packet []byte, length int, properties map[string]string) (int, int, error) {
	decoder := xml.NewDecoder(bytes.NewReader(packet))
	var start, end int
	declare := func(name xml.Name, value string) bool {
		if name.Space != gainNamespace {
			return true
		}
		if _, exists := properties[name.Local]; exists {
			return false
		}
		properties[name.Local] = strings.TrimSpace(value)
		return true
	}
	for {
		before := int(decoder.InputOffset())
		token, err := decoder.Token()
		if err == io.EOF {
			return start, end, nil
		}
		if err != nil {
			return 0, 0, errHDRMetadata
		}
		e, ok := token.(xml.StartElement)
		if !ok {
			continue
		}
		for _, attr := range e.Attr {
			if !declare(attr.Name, attr.Value) {
				return 0, 0, errHDRMetadata
			}
		}
		switch {
		case e.Name.Space == "http://www.metadataworkinggroup.com/schemas/regions/":
			return 0, 0, errHDRMetadata
		case e.Name.Space == gainNamespace:
			var value string
			if err := decoder.DecodeElement(&value, &e); err != nil || !declare(e.Name, value) {
				return 0, 0, errHDRMetadata
			}
		case e.Name == (xml.Name{Space: gainContainer, Local: "Directory"}):
			var directory gainDirectory
			if end != 0 || decoder.DecodeElement(&directory, &e) != nil || !directory.matches(length) {
				return 0, 0, errHDRMetadata
			}
			raw := packet[before:int(decoder.InputOffset())]
			old := strconv.Itoa(length)
			for _, m := range gainLength.FindAllSubmatchIndex(raw, -1) {
				if string(raw[m[2]:m[3]]) != old {
					continue
				}
				if end != 0 {
					return 0, 0, errHDRMetadata
				}
				start, end = before+m[2], before+m[3]
			}
			if end == 0 {
				return 0, 0, errHDRMetadata
			}
		}
	}
}

func validGainProperties(p map[string]string) bool {
	values := map[string]float64{"GainMapMin": 0, "HDRCapacityMin": 0, "Gamma": 1, "OffsetSDR": 1.0 / 64, "OffsetHDR": 1.0 / 64}
	for _, name := range []string{"GainMapMin", "GainMapMax", "HDRCapacityMin", "HDRCapacityMax", "Gamma", "OffsetSDR", "OffsetHDR"} {
		raw, present := p[name]
		if !present {
			if _, optional := values[name]; !optional {
				return false
			}
			continue
		}
		n, err := strconv.ParseFloat(raw, 64)
		if err != nil || math.IsNaN(n) || math.IsInf(n, 0) {
			return false
		}
		values[name] = n
	}
	base, present := p["BaseRenditionIsHDR"]
	return (!present || strings.EqualFold(base, "false")) &&
		values["GainMapMin"] <= values["GainMapMax"] &&
		values["HDRCapacityMin"] >= 0 && values["HDRCapacityMax"] > values["HDRCapacityMin"] &&
		values["Gamma"] > 0 && values["OffsetSDR"] >= 0 && values["OffsetHDR"] >= 0
}

func (d gainDirectory) matches(length int) bool {
	if len(d.Other) != 0 || len(d.Sequences) != 1 {
		return false
	}
	seq := d.Sequences[0]
	if len(seq.Other) != 0 || len(seq.Entries) != 2 {
		return false
	}
	for i, entry := range seq.Entries {
		if len(entry.Other) != 0 || len(entry.Items) != 1 {
			return false
		}
		item := entry.Items[0]
		values := make(map[string]string)
		add := func(name xml.Name, value string) bool {
			if name.Space != gainItemSpace {
				return false
			}
			if _, found := values[name.Local]; found {
				return false
			}
			switch name.Local {
			case "Mime", "Semantic", "Length", "Padding":
				values[name.Local] = strings.TrimSpace(value)
				return true
			}
			return false
		}
		for _, attr := range item.Attrs {
			if attr.Name.Space == gainItemSpace && !add(attr.Name, attr.Value) {
				return false
			}
		}
		for _, child := range item.Children {
			if len(child.More) != 0 || !add(child.XMLName, child.Text) {
				return false
			}
		}
		if values["Mime"] != "image/jpeg" || (values["Padding"] != "" && values["Padding"] != "0") {
			return false
		}
		if i == 0 && (values["Semantic"] != "Primary" || (values["Length"] != "" && values["Length"] != "0")) {
			return false
		}
		if i == 1 && (values["Semantic"] != "GainMap" || values["Length"] != strconv.Itoa(length)) {
			return false
		}
	}
	return true
}

func (d gainDescriptor) setLength(markers [][]byte, n int) error {
	old := markers[d.marker]
	var out bytes.Buffer
	out.Write(old[4:d.start])
	out.WriteString(strconv.Itoa(n))
	out.Write(old[d.end:])
	m, err := segment(0xe1, out.Bytes())
	if err == nil {
		markers[d.marker] = m
	}
	return err
}
