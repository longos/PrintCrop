package jpeg

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"image/color"
	stdjpeg "image/jpeg"
	"os/exec"
	"slices"
	"testing"
)

func TestCropUltraHDR(t *testing.T) {
	engine, err := exec.LookPath("jpegtran")
	if err != nil {
		t.Fatal(err)
	}
	for name, order := range map[string]binary.ByteOrder{"MM": binary.BigEndian, "II": binary.LittleEndian} {
		t.Run(name, func(t *testing.T) {
			source, base := ultraHDRFixture(t, name, order)
			original := bytes.Clone(source)
			primary, err := parse(source, image.Point{})
			if err != nil {
				t.Fatal(err)
			}
			r := image.Rect(16, 16, 80, 64)
			out, err := Crop(t.Context(), engine, source, r)
			if err != nil || !bytes.Equal(source, original) {
				t.Fatalf("export error %v or source changed", err)
			}
			h, err := parse(out, image.Point{})
			if err != nil || h.Size != r.Size() || h.mpfBase == base {
				t.Fatal(h.Size, h.mpfBase, err)
			}
			// Read the synthetic index directly, independently of readMPIndex.
			entries := out[h.mpfBase+50:]
			gainStart := h.mpfBase + int(order.Uint32(entries[24:]))
			if int(order.Uint32(entries[4:])) != h.end || gainStart != h.end ||
				int(order.Uint32(entries[20:])) != len(out)-gainStart {
				t.Fatal("index and JPEG boundaries disagree")
			}
			aux, err := stdjpeg.Decode(bytes.NewReader(out[gainStart:]))
			if err != nil || aux.Bounds().Size() != image.Pt(32, 24) {
				t.Fatal("unexpected gain map", err)
			}

			badOffset := bytes.Clone(source)
			order.PutUint32(badOffset[base+74:], uint32(primary.end-base-1))
			badTag := bytes.Clone(source)
			order.PutUint32(badTag[base+66:], 0x10002)
			badXMP := bytes.Replace(source, []byte(`Semantic="GainMap"`), []byte(`Semantic="Private"`), 1)
			for _, bad := range []struct {
				input []byte
				rect  image.Rectangle
				err   error
			}{
				{badOffset, r, errMPFIndex},
				{badTag, r, errMPFLayout},
				{badXMP, r, errHDRMetadata},
				{source, image.Rect(8, 16, 80, 64), errHDRGeometry},  // Map starts at x=4, off iMCU.
				{source, image.Rect(16, 16, 81, 64), errHDRGeometry}, // Fractional far edge.
			} {
				if _, err := Crop(t.Context(), engine, bad.input, bad.rect); !errors.Is(err, bad.err) {
					t.Errorf("got %v, want %v", err, bad.err)
				}
			}
			private, err := CropWithOptions(t.Context(), engine, source, r, Options{StripMetadata: true})
			if err != nil || !bytes.Equal(source, original) {
				t.Fatal("private export failed or changed the source", err)
			}
			checkPrivateUltraHDR(t, source, private, r.Size(), r.Size().Div(2))
			for _, bad := range []struct {
				input []byte
				rect  image.Rectangle
				err   error
			}{
				{badOffset, r, errMPFIndex},
				{badTag, r, errMPFLayout},
				{badXMP, r, errHDRMetadata},
				{bytes.Replace(source, []byte(`hdrgm:GainMapMax`), []byte(`hdrgm:UnknownKey`), 1), r, errHDRMetadata},
				{bytes.Replace(source, []byte(isoGainMap+"\x00\x00\x00\x00\x48"), []byte(isoGainMap+"\x00\x00\x00\x00\x49"), 1), r, errHDRMetadata},
				{source, image.Rect(16, 16, 81, 64), errHDRGeometry},
			} {
				private, err := CropWithOptions(t.Context(), engine, bad.input, bad.rect, Options{StripMetadata: true})
				if !errors.Is(err, errPrivateLayers) || !errors.Is(err, bad.err) || private != nil {
					t.Fatalf("private export must reject the input: got %v, want %v", err, bad.err)
				}
			}
		})
	}
}

func TestPrivateUltraHDROrientation(t *testing.T) {
	engine, err := exec.LookPath("jpegtran")
	if err != nil {
		t.Fatal(err)
	}
	source, base := ultraHDRFixture(t, "MM", binary.BigEndian)
	exif, err := segment(0xe1, []byte("Exif\x00\x00MM\x00*\x00\x00\x00\x08\x00\x01\x01\x12\x00\x03\x00\x00\x00\x01\x00\x06\x00\x00\x00\x00\x00\x00"))
	if err != nil {
		t.Fatal(err)
	}
	// Insert EXIF before the MPF TIFF base. Only the primary size changes.
	source = slices.Concat(source[:2], exif, source[2:])
	size := source[base+len(exif)+54:]
	be.PutUint32(size, be.Uint32(size)+uint32(len(exif)))
	for _, tt := range []struct {
		r     image.Rectangle
		fails bool
	}{
		{image.Rect(16, 16, 80, 64), false},
		{image.Rect(16, 16, 80, 56), true}, // Height is perfect in the primary but incomplete in the map.
	} {
		private, err := CropWithOptions(t.Context(), engine, source, tt.r, Options{StripMetadata: true})
		if tt.fails {
			if !errors.Is(err, errPrivateLayers) || !errors.Is(err, errHDRGeometry) || private != nil {
				t.Fatal("expected an explicit fallback", err)
			}
			if _, err := Crop(t.Context(), engine, source, tt.r); err != nil {
				t.Fatal("the metadata export should work with the same crop", err)
			}
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		checkPrivateUltraHDR(t, source, private, image.Pt(tt.r.Dy(), tt.r.Dx()), image.Pt(tt.r.Dy()/2, tt.r.Dx()/2))
		original, err := parse(source, image.Point{})
		if err != nil {
			t.Fatal(err)
		}
		cropped, err := parse(private, image.Point{})
		if err != nil {
			t.Fatal(err)
		}
		for _, stream := range []struct {
			in, out []byte
			rect    image.Rectangle
		}{
			{source[:original.end], private[:cropped.end], tt.r},
			{source[original.end:], private[cropped.end:], image.Rectangle{Min: tt.r.Min.Div(2), Max: tt.r.Max.Div(2)}},
		} {
			want, err := cropDCT(t.Context(), engine, stream.in, stream.rect)
			if err != nil {
				t.Fatal(err)
			}
			got, err := transform(t.Context(), engine, stream.out, "-perfect", "-rotate", "270")
			if err != nil || !bytes.Equal(got, want) {
				t.Fatal("inverse rotation differs from the original lossless crop", err)
			}
		}
	}
}

func checkPrivateUltraHDR(t *testing.T, source, out []byte, primarySize, gainSize image.Point) {
	t.Helper()
	h, err := parse(out, image.Point{})
	if err != nil || h.Size != primarySize || h.Orientation != 1 {
		t.Fatal("private primary dimensions or orientation", h.Size, h.Orientation, err)
	}
	entries := out[h.mpfBase+50:]
	gainStart := h.mpfBase + int(be.Uint32(entries[24:]))
	if int(be.Uint32(entries[4:])) != h.end || gainStart != h.end || int(be.Uint32(entries[20:])) != len(out)-gainStart {
		t.Fatal("private MPF index has incorrect lengths or offsets")
	}
	gain, err := stdjpeg.Decode(bytes.NewReader(out[gainStart:]))
	if err != nil || gain.Bounds().Size() != gainSize {
		t.Fatal("private gain dimensions", err)
	}
	wantLength := fmt.Sprintf(`Item:Length="%d"`, len(out)-gainStart)
	if !bytes.Contains(out[:gainStart], []byte(wantLength)) {
		t.Fatal("incorrect private GContainer length")
	}
	for _, secret := range []string{"private-test", "JFXX", "Exif\x00"} {
		if bytes.Contains(out, []byte(secret)) {
			t.Fatal("private metadata leaked", secret)
		}
	}
	for _, key := range []string{`hdrgm:GainMapMax="2"`, `hdrgm:Gamma="1.25"`, `hdrgm:HDRCapacityMax="2"`} {
		if !bytes.Contains(out[gainStart:], []byte(key)) {
			t.Fatal("lost gain parameter", key)
		}
	}
	in, err := parse(source, image.Point{})
	if err != nil {
		t.Fatal(err)
	}
	for _, pair := range [][2][]byte{{source[:in.end], out[:gainStart]}, {source[in.end:], out[gainStart:]}} {
		for _, prefix := range []string{"ICC_PROFILE\x00", isoGainMap} {
			packets := func(data []byte) [][]byte {
				m, err := parse(data, image.Point{})
				if err != nil {
					t.Fatal(err)
				}
				var found [][]byte
				for _, marker := range m.markers {
					if bytes.HasPrefix(marker[4:], []byte(prefix)) {
						found = append(found, marker)
					}
				}
				return found
			}
			before, after := packets(pair[0]), packets(pair[1])
			if len(before) != 1 || !slices.EqualFunc(before, after, bytes.Equal) {
				t.Fatal("ICC or ISO parameter changed", prefix)
			}
		}
	}
}

func ultraHDRFixture(t *testing.T, endian string, order binary.ByteOrder) ([]byte, int) {
	t.Helper()
	marker := func(code byte, payload string) []byte {
		m, err := segment(code, []byte(payload))
		if err != nil {
			t.Fatal(err)
		}
		return m
	}
	encode := func(w, h int) []byte {
		var buf bytes.Buffer
		pixels := image.NewGray(image.Rect(0, 0, w, h))
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				pixels.SetGray(x, y, color.Gray{Y: uint8(x*11 + y*13 + x*y)})
			}
		}
		if err := stdjpeg.Encode(&buf, pixels, nil); err != nil {
			t.Fatal(err)
		}
		return buf.Bytes()
	}
	profile := make([]byte, 156)
	be.PutUint32(profile, uint32(len(profile)))
	copy(profile[36:], "acsp")
	be.PutUint32(profile[128:], 1)
	copy(profile[132:], "cprt")
	be.PutUint32(profile[136:], 144)
	be.PutUint32(profile[140:], 12)
	copy(profile[144:], "text")
	icc := marker(0xe2, "ICC_PROFILE\x00\x01\x01"+string(profile))
	mainISO := marker(0xe2, isoGainMap+"\x00\x00\x00\x00")
	params := make([]byte, 37)
	params[4] = 0x48
	for i, value := range []uint32{4, 0, 8, 0, 8, 5, 0, 0} {
		be.PutUint32(params[5+4*i:], value)
	}
	gainISO := marker(0xe2, isoGainMap+string(params))
	comment := marker(0xfe, "private-test")
	g := encode(48, 36)
	gainMarker := marker(0xe1, standardXMPSignature+`<rdf:Description xmlns:rdf="http://www.w3.org/1999/02/22-rdf-syntax-ns#" xmlns:hdrgm="http://ns.adobe.com/hdr-gain-map/1.0/" xmlns:dc="http://purl.org/dc/elements/1.1/" hdrgm:Version="1.0" hdrgm:GainMapMax="2" hdrgm:HDRCapacityMax="2" hdrgm:Gamma="1.25" dc:creator="private-test"/>`)
	gain := slices.Concat(g[:2], gainMarker, gainISO, icc, comment, g[2:])
	const directory = `<rdf:Description xmlns:rdf="http://www.w3.org/1999/02/22-rdf-syntax-ns#" xmlns:h="http://ns.adobe.com/hdr-gain-map/1.0/" xmlns:c="http://ns.google.com/photos/1.0/container/" xmlns:i="http://ns.google.com/photos/1.0/container/item/" h:Version="1.0"><c:Directory><rdf:Seq><rdf:li><c:Item i:Mime="image/jpeg" i:Semantic="Primary"/></rdf:li><rdf:li><c:Item i:Mime="image/jpeg" i:Semantic="GainMap" i:Length="%d"/></rdf:li></rdf:Seq></c:Directory></rdf:Description>`
	xmp := marker(0xe1, standardXMPSignature+fmt.Sprintf(directory, len(gain)))
	// An unrelated removable marker shifts the MPF header during assembly.
	jfxx := marker(0xe0, "JFXX\x00")
	mpf := marker(0xe2, mpfSignature+string(make([]byte, 82)))
	table := mpf[8:]
	copy(table[:2], endian)
	order.PutUint16(table[2:], 42)
	order.PutUint32(table[4:], 8)
	order.PutUint16(table[8:], 3)
	for j, field := range []struct {
		kind  uint16
		count uint32
		value uint32
	}{
		{7, 4, 0}, {4, 1, 2}, {7, 32, 50},
	} {
		i := 10 + j*12
		order.PutUint16(table[i:], 0xb000+uint16(j))
		order.PutUint16(table[i+2:], field.kind)
		order.PutUint32(table[i+4:], field.count)
		order.PutUint32(table[i+8:], field.value)
	}
	copy(table[18:], "0100")
	p := encode(96, 72)
	base := 2 + len(xmp) + len(jfxx) + 8
	size := len(p) + len(xmp) + len(jfxx) + len(mpf) + len(icc) + len(mainISO) + len(comment)
	order.PutUint32(table[50:], 0x030000)
	order.PutUint32(table[54:], uint32(size-3)) // Independent XMP and EOI disambiguate stale size.
	order.PutUint32(table[70:], uint32(len(gain)))
	order.PutUint32(table[74:], uint32(size-base))
	return slices.Concat(p[:2], xmp, jfxx, mpf, icc, mainISO, comment, p[2:], gain), base
}
