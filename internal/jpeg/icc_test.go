package jpeg

import (
	"bytes"
	"slices"
	"testing"
)

func TestPrivateMarkers(t *testing.T) {
	profile := make([]byte, 158)
	be.PutUint32(profile, 156)
	copy(profile[36:], "acsp")
	be.PutUint32(profile[128:], 1)
	copy(profile[132:], "cprt")
	be.PutUint32(profile[136:], 144)
	be.PutUint32(profile[140:], 12)
	copy(profile[144:], "text")
	part := func(seq, total byte, data []byte) []byte {
		m, err := segment(0xe2, append(append([]byte("ICC_PROFILE\x00"), seq, total), data...))
		if err != nil {
			t.Fatal(err)
		}
		return m
	}
	first, second := part(1, 2, profile[:70]), part(2, 2, profile[70:])
	mpf, _ := segment(0xe2, []byte("MPF\x00secret"))
	other, _ := segment(0xe1, first[4:])
	got, err := privateMarkers([][]byte{second, mpf, other, first})
	if err != nil || !slices.EqualFunc(got, [][]byte{second, first}, bytes.Equal) {
		t.Fatal(err)
	}
	if got, err := privateMarkers([][]byte{mpf, other}); err != nil || len(got) != 0 {
		t.Fatal(err)
	}
	for _, bad := range [][][]byte{{first}, {first, first}, {part(0, 1, profile)}, {first, part(2, 3, profile[70:])}, {part(1, 1, []byte("private"))}, {part(1, 1, append(profile, 1))}} {
		if _, err := privateMarkers(bad); err != errICC {
			t.Fatal("invalid ICC accepted")
		}
	}
}
