package ocrpreflight

import (
	"bytes"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"image"
	"image/jpeg"
	"image/png"
	"io"
	"strings"
	"testing"
	"testing/iotest"
)

func TestDecode(t *testing.T) {
	g := stripes(image.Rect(0, 0, 160, 120), 20)
	for _, format := range []string{"jpeg", "png"} {
		var buf bytes.Buffer
		var err error
		if format == "png" {
			err = png.Encode(&buf, g)
		} else {
			err = jpeg.Encode(&buf, g, nil)
		}
		if err != nil {
			t.Fatal(err)
		}
		img, err := Decode(iotest.OneByteReader(bytes.NewReader(buf.Bytes())))
		if err != nil {
			t.Fatal(err)
		}
		if img.Bounds() != g.Bounds() {
			t.Fatal(img.Bounds())
		}
		requireIssues(t, img, DefaultThresholds())
		if _, err = Decode(bytes.NewReader(buf.Bytes()[:buf.Len()/2])); err == nil {
			t.Fatalf("accepted truncated %s", format)
		}
	}
}

func TestDecodeErrors(t *testing.T) {
	for _, r := range []io.Reader{nil, strings.NewReader(""), strings.NewReader("%PDF-"), strings.NewReader("\xff\xd8")} {
		if _, err := Decode(r); err == nil {
			t.Fatal("expected a format error")
		}
	}
	_, err := Decode(iotest.ErrReader(io.ErrUnexpectedEOF))
	if !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatal(err)
	}
}

func TestSizeLimits(t *testing.T) {
	if !validSize(8000, 4000) || !validSize(MaxSide, 1) || validSize(0, 1) || validSize(1, 0) {
		t.Fatal("unexpected size limits")
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewGray(image.Rect(0, 0, 1, 1))); err != nil {
		t.Fatal(err)
	}
	data := buf.Bytes()
	for _, size := range []image.Point{{MaxSide + 1, 1}, {1, MaxSide + 1}, {8000, 4001}} {
		// Valid IHDR with an oversized canvas, without allocating that canvas.
		binary.BigEndian.PutUint32(data[16:20], uint32(size.X))
		binary.BigEndian.PutUint32(data[20:24], uint32(size.Y))
		binary.BigEndian.PutUint32(data[29:33], crc32.ChecksumIEEE(data[12:29]))
		if _, err := Decode(bytes.NewReader(data)); !errors.Is(err, ErrTooLarge) {
			t.Fatal(size, err)
		}
		img := &image.Gray{Rect: image.Rectangle{Max: size}}
		if _, err := Analyze(img); !errors.Is(err, ErrTooLarge) {
			t.Fatal(size, err)
		}
	}
}

type zeros struct{}

func (zeros) Read(b []byte) (int, error) { clear(b); return len(b), nil }

func TestByteLimit(t *testing.T) {
	if _, err := Decode(zeros{}); !errors.Is(err, ErrTooLarge) {
		t.Fatal(err)
	}
}
