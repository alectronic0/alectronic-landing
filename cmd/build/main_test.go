package main

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func writeSyntheticPNG(t *testing.T, path string, width, height int) {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, width, height))
	for y := range height {
		for x := range width {
			img.SetNRGBA(x, y, color.NRGBA{
				R: uint8(x % 256),
				G: uint8(y % 256),
				B: 160,
				A: 255,
			})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("encode png: %v", err)
	}
	if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
		t.Fatalf("write png: %v", err)
	}
}

func readWebPDimensions(t *testing.T, data []byte) (int, int) {
	t.Helper()
	if len(data) < 30 {
		t.Fatalf("webp too short: %d bytes", len(data))
	}
	if string(data[0:4]) != "RIFF" {
		t.Fatalf("expected RIFF header, got %q", data[0:4])
	}
	if string(data[8:12]) != "WEBP" {
		t.Fatalf("expected WEBP header, got %q", data[8:12])
	}

	chunk := string(data[12:16])
	switch chunk {
	case "VP8 ":
		w := int(binary.LittleEndian.Uint16(data[26:28]) & 0x3fff)
		h := int(binary.LittleEndian.Uint16(data[28:30]) & 0x3fff)
		return w, h
	case "VP8L":
		bits := binary.LittleEndian.Uint32(data[21:25])
		w := int(bits&0x3fff) + 1
		h := int((bits>>14)&0x3fff) + 1
		return w, h
	case "VP8X":
		w := (int(data[24]) | int(data[25])<<8 | int(data[26])<<16) + 1
		h := (int(data[27]) | int(data[28])<<8 | int(data[29])<<16) + 1
		return w, h
	default:
		t.Fatalf("unsupported webp chunk type: %q", chunk)
		return 0, 0
	}
}

func TestConvertPNGToWebP(t *testing.T) {
	cases := map[string]struct {
		srcW  int
		srcH  int
		wantW int
		wantH int
	}{
		"downscales 1280x720 to 800x450": {
			srcW: 1280, srcH: 720, wantW: 800, wantH: 450,
		},
		"preserves smaller 400x200": {
			srcW: 400, srcH: 200, wantW: 400, wantH: 200,
		},
		"clamps portrait by height": {
			srcW: 600, srcH: 900, wantW: 300, wantH: 450,
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			pngPath := filepath.Join(dir, "in.png")
			webpPath := filepath.Join(dir, "out.webp")
			writeSyntheticPNG(t, pngPath, tc.srcW, tc.srcH)

			if err := convertPNGToWebP(defaultFFmpegPath, pngPath, webpPath); err != nil {
				t.Fatalf("convertPNGToWebP failed: %v", err)
			}

			data, err := os.ReadFile(webpPath)
			if err != nil {
				t.Fatalf("read webp: %v", err)
			}
			gotW, gotH := readWebPDimensions(t, data)
			if gotW > maxPreviewWidth {
				t.Fatalf("width %d exceeds %d", gotW, maxPreviewWidth)
			}
			if gotH > maxPreviewHeight {
				t.Fatalf("height %d exceeds %d", gotH, maxPreviewHeight)
			}
			if gotW != tc.wantW {
				t.Fatalf("got width %d, want %d", gotW, tc.wantW)
			}
			if gotH != tc.wantH {
				t.Fatalf("got height %d, want %d", gotH, tc.wantH)
			}
		})
	}
}
