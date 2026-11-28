package main

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"io"
	"os"
)

type colorSpaceHint int

const (
	spaceUnknown colorSpaceHint = iota
	spaceSRGB
	spaceLinear
)

func (c colorSpaceHint) String() string {
	switch c {
	case spaceSRGB:
		return "srgb"
	case spaceLinear:
		return "linear"
	}
	return "unknown"
}

// sniffColorSpace peeks at container metadata without decoding pixels.
func sniffColorSpace(path string) colorSpaceHint {
	f, err := os.Open(path)
	if err != nil {
		return spaceUnknown
	}
	defer f.Close()
	br := bufio.NewReader(f)
	magic := make([]byte, 8)
	if _, err := io.ReadFull(br, magic); err != nil {
		return spaceUnknown
	}
	switch {
	case bytes.Equal(magic, []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'}):
		return sniffPNG(br)
	case magic[0] == 0xff && magic[1] == 0xd8:
		return sniffJPEG(br)
	}
	return spaceUnknown
}

// sniffPNG walks chunks looking for sRGB / gAMA / cICP markers.
func sniffPNG(r io.Reader) colorSpaceHint {
	hint := spaceUnknown
	var hdr [8]byte
	for {
		if _, err := io.ReadFull(r, hdr[:]); err != nil {
			return hint
		}
		length := binary.BigEndian.Uint32(hdr[0:4])
		ctype := string(hdr[4:8])
		if ctype == "IDAT" || ctype == "IEND" || length > 1<<20 {
			return hint
		}
		data := make([]byte, length+4) // payload + CRC
		if _, err := io.ReadFull(r, data); err != nil {
			return hint
		}
		switch ctype {
		case "sRGB":
			return spaceSRGB
		case "cICP":
			if len(data) >= 4 && data[0] == 1 && data[1] == 13 {
				return spaceSRGB // BT.709 primaries + sRGB transfer
			}
		case "gAMA":
			if len(data) >= 4 {
				g := binary.BigEndian.Uint32(data[0:4])
				if g >= 44000 && g <= 47000 { // ~0.45455 => sRGB-ish display gamma
					hint = spaceSRGB
				} else if g >= 99000 && g <= 101000 { // gamma 1.0 => linear
					hint = spaceLinear
				}
			}
		}
	}
}

// sniffJPEG scans APP markers for Exif/ICC color information.
func sniffJPEG(r io.Reader) colorSpaceHint {
	for {
		marker := make([]byte, 2)
		if _, err := io.ReadFull(r, marker); err != nil {
			return spaceUnknown
		}
		if marker[0] != 0xff {
			continue
		}
		code := marker[1]
		if code == 0xda || code == 0xd9 { // SOS / EOI
			return spaceUnknown
		}
		var lenBuf [2]byte
		if _, err := io.ReadFull(r, lenBuf[:]); err != nil {
			return spaceUnknown
		}
		segLen := int(binary.BigEndian.Uint16(lenBuf[:])) - 2
		if segLen < 0 {
			return spaceUnknown
		}
		payload := make([]byte, segLen)
		if _, err := io.ReadFull(r, payload); err != nil {
			return spaceUnknown
		}
		switch code {
		case 0xe1: // APP1 Exif
			if bytes.Contains(payload, []byte("sRGB")) {
				return spaceSRGB
			}
		case 0xe2: // APP2 ICC_PROFILE
			if bytes.Contains(payload, []byte("sRGB")) {
				return spaceSRGB
			}
			if bytes.Contains(payload, []byte("Linear")) {
				return spaceLinear
			}
		case 0xee: // APP14 Adobe
			if len(payload) >= 12 && payload[11] == 1 {
				return spaceSRGB
			}
		}
	}
}
