package jpeg

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"math"
	"regexp"
	"slices"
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

type gainDescriptor struct {
	marker, start, end int
	properties         [2]map[string]string
}

var gainParameters = [...]string{"GainMapMin", "GainMapMax", "HDRCapacityMin", "HDRCapacityMax", "Gamma", "OffsetSDR", "OffsetHDR"}

var gainLength = regexp.MustCompile(`(?:[[:space:]](?:[[:alnum:]_.-]+:)?Length[[:space:]]*=[[:space:]]*["']|<(?:[[:alnum:]_.-]+:)?Length>[[:space:]]*)([0-9]+)(?:[[:space:]]*</|["'])`)

func inspectGainMetadata(primary, gain [][]byte, length int, private bool) (gainDescriptor, error) {
	var iso [2]bool
	var description gainDescriptor
	for i, markers := range [][][]byte{primary, gain} {
		properties := make(map[string]string)
		description.properties[i] = properties
		for j, m := range markers {
			p := m[4:]
			switch {
			case m[1] == 0xe2 && bytes.HasPrefix(p, []byte(isoGainMap)):
				meta := p[len(isoGainMap):]
				if iso[i] || len(meta) < 4 || be.Uint32(meta) != 0 ||
					(i == 0 && len(meta) != 4) || (i == 1 && (len(meta) == 4 || private && !validISOGainParameters(meta))) {
					return gainDescriptor{}, errHDRMetadata
				}
				iso[i] = true
			case private && appleGainMarker(m):
				return gainDescriptor{}, errHDRMetadata
			case m[1] == 0xe1 && bytes.HasPrefix(p, []byte(extendedXMPSignature)):
				return gainDescriptor{}, errHDRMetadata
			case m[1] == 0xe1 && bytes.HasPrefix(p, []byte(standardXMPSignature)):
				const packetAt = 4 + len(standardXMPSignature)
				packet := bytes.TrimRight(m[packetAt:], "\x00")
				if declaresMotionPhoto(packet) {
					return gainDescriptor{}, errMotion
				}
				start, end, err := readGainPacket(packet, length, properties, private)
				if err != nil {
					return gainDescriptor{}, errHDRMetadata
				}
				if end != 0 {
					if description.end != 0 || i != 0 {
						return gainDescriptor{}, errHDRMetadata
					}
					description.marker, description.start, description.end = j, packetAt+start, packetAt+end
				}
			}
		}
		if private {
			for name := range properties {
				if name != "Version" && (i == 0 || name != "BaseRenditionIsHDR" && !slices.Contains(gainParameters[:], name)) {
					return gainDescriptor{}, errHDRMetadata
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

func readGainPacket(packet []byte, length int, properties map[string]string, private bool) (int, int, error) {
	decoder := xml.NewDecoder(bytes.NewReader(packet))
	var start, end int
	var stack []xml.Name
	rdfDescription := xml.Name{Space: "http://www.w3.org/1999/02/22-rdf-syntax-ns#", Local: "Description"}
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
		if _, ok := token.(xml.EndElement); ok {
			stack = stack[:len(stack)-1]
			continue
		}
		e, ok := token.(xml.StartElement)
		if !ok {
			continue
		}
		inDescription := len(stack) != 0 && stack[len(stack)-1] == rdfDescription
		for _, attr := range e.Attr {
			if (private && attr.Name.Space == gainNamespace && e.Name != rdfDescription) || !declare(attr.Name, attr.Value) {
				return 0, 0, errHDRMetadata
			}
		}
		switch {
		case !private && e.Name.Space == "http://www.metadataworkinggroup.com/schemas/regions/":
			return 0, 0, errHDRMetadata
		case e.Name.Space == gainNamespace:
			var value struct {
				Text     string     `xml:",chardata"`
				Children []struct{} `xml:",any"`
			}
			if err := decoder.DecodeElement(&value, &e); err != nil || len(value.Children) != 0 ||
				(private && !inDescription) || !declare(e.Name, value.Text) {
				return 0, 0, errHDRMetadata
			}
		case e.Name == (xml.Name{Space: gainContainer, Local: "Directory"}):
			var directory gainDirectory
			if end != 0 || (private && !inDescription) || decoder.DecodeElement(&directory, &e) != nil || !directory.matches(length) {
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
		default:
			stack = append(stack, e.Name)
		}
	}
}

func validGainProperties(p map[string]string) bool {
	values := map[string]float64{"GainMapMin": 0, "HDRCapacityMin": 0, "Gamma": 1, "OffsetSDR": 1.0 / 64, "OffsetHDR": 1.0 / 64}
	for _, name := range gainParameters {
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

// Retain only the fixed-size ISO parameter fields for writer version 0.
func validISOGainParameters(meta []byte) bool {
	if len(meta) < 5 || meta[4]&^byte(0xcc) != 0 {
		return false
	}
	fields := 7 // Two headroom values and five parameters per channel.
	if meta[4]&0x80 != 0 {
		fields = 17
	}
	if meta[4]&8 != 0 {
		return len(meta) == 9+4*fields && be.Uint32(meta[5:]) != 0
	}
	if len(meta) != 5+8*fields {
		return false
	}
	for i := 9; i < len(meta); i += 8 {
		if be.Uint32(meta[i:]) == 0 {
			return false
		}
	}
	return true
}

func (d gainDescriptor) privateMarkers(markers [][]byte, primary bool, length int) ([][]byte, error) {
	out, err := privateMarkers(markers)
	if err != nil {
		return nil, err
	}
	var packet bytes.Buffer
	packet.WriteString(standardXMPSignature)
	fmt.Fprintf(&packet, `<x:xmpmeta xmlns:x="adobe:ns:meta/"><rdf:RDF xmlns:rdf="http://www.w3.org/1999/02/22-rdf-syntax-ns#"><rdf:Description rdf:about="" xmlns:hdrgm="%s" hdrgm:Version="1.0"`, gainNamespace)
	if primary {
		fmt.Fprintf(&packet, ` xmlns:Container="%s" xmlns:Item="%s"><Container:Directory><rdf:Seq><rdf:li rdf:parseType="Resource"><Container:Item Item:Mime="image/jpeg" Item:Semantic="Primary"/></rdf:li><rdf:li rdf:parseType="Resource"><Container:Item Item:Mime="image/jpeg" Item:Semantic="GainMap" Item:Length="%d"/></rdf:li></rdf:Seq></Container:Directory>`, gainContainer, gainItemSpace, length)
	} else {
		for _, name := range append(gainParameters[:], "BaseRenditionIsHDR") {
			if value, ok := d.properties[1][name]; ok {
				fmt.Fprintf(&packet, ` hdrgm:%s="`, name)
				_ = xml.EscapeText(&packet, []byte(value))
				packet.WriteByte('"')
			}
		}
		packet.WriteByte('>')
	}
	packet.WriteString(`</rdf:Description></rdf:RDF></x:xmpmeta>`)
	m, err := segment(0xe1, packet.Bytes())
	if err != nil {
		return nil, err
	}
	out = append(out, m)
	for _, m := range markers {
		if m[1] == 0xe2 && bytes.HasPrefix(m[4:], []byte(isoGainMap)) {
			out = append(out, m)
		}
	}
	return out, nil
}
