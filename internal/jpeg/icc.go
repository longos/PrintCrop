package jpeg

import (
	"bytes"
	"errors"
)

var errICC = errors.New("Niekompletny lub nieprawidłowy profil ICC. Eksport przerwany.")

// APP2 is shared by ICC, MPF and other formats. Preserve only a complete
// ICC sequence, including its original segmentation and on-disk ordering.
func privateMarkers(markers [][]byte) ([][]byte, error) {
	var keep, parts [][]byte
	for _, m := range markers {
		if len(m) < 4 || m[1] != 0xe2 || !bytes.HasPrefix(m[4:], []byte("ICC_PROFILE\x00")) {
			continue
		}
		if len(m) <= 18 {
			return nil, errICC
		}
		seq, total := int(m[16]), int(m[17])
		if parts == nil {
			parts = make([][]byte, total)
		}
		if total != len(parts) || seq < 1 || seq > total || parts[seq-1] != nil {
			return nil, errICC
		}
		parts[seq-1] = m[18:]
		keep = append(keep, m)
	}
	if len(keep) == 0 {
		return nil, nil
	}
	if len(keep) != len(parts) {
		return nil, errICC
	}
	profile := bytes.Join(parts, nil)
	if len(profile) < 132 || string(profile[36:40]) != "acsp" {
		return nil, errICC
	}
	size := int(be.Uint32(profile))
	// Some phone encoders append two zero bytes after the declared ICC size.
	if size < 132 || size > len(profile) || len(profile)-size > 3 || len(bytes.Trim(profile[size:], "\x00")) != 0 {
		return nil, errICC
	}
	tags := int(be.Uint32(profile[128:]))
	if tags == 0 || tags > (size-132)/12 {
		return nil, errICC
	}
	for i := 132; i < 132+12*tags; i += 12 {
		off, length := int(be.Uint32(profile[i+4:])), int(be.Uint32(profile[i+8:]))
		if off < 132+12*tags || off > size || length > size-off {
			return nil, errICC
		}
	}
	return keep, nil
}

var errPrivateLayers = errors.New("Nie udało się bezstratnie zachować wszystkich warstw w trybie prywatnym. Sprawdź podgląd po wyłączeniu opcji „Usuń dane prywatne”. Zapis w tym trybie zachowa również dane prywatne.")

func appleGainMarker(m []byte) bool {
	payload := m[4:]
	return m[1] == 0xea && bytes.HasPrefix(payload, []byte("AROT")) ||
		m[1] == 0xe1 && bytes.Contains(payload, []byte("urn:com:apple:photo:2020:aux:hdrgainmap"))
}

func validatePrivateLayers(h header, trailer []byte) error {
	if len(bytes.Trim(trailer, "\x00")) != 0 {
		return errPrivateLayers
	}
	for _, m := range h.markers {
		payload := m[4:]
		if appleGainMarker(m) || (m[1] == 0xe2 && bytes.HasPrefix(payload, []byte(isoGainMap))) ||
			(m[1] == 0xe1 && (bytes.HasPrefix(payload, []byte(standardXMPSignature)) || bytes.HasPrefix(payload, []byte(extendedXMPSignature))) &&
				(bytes.Contains(payload, []byte(gainNamespace)) || bytes.Contains(payload, []byte("GainMap")) || declaresMotionPhoto(bytes.TrimPrefix(payload, []byte(standardXMPSignature))))) {
			return errPrivateLayers
		}
	}
	return nil
}
