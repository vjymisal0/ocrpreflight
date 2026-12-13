package ocrpreflight

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"io"
)

const (
	// MaxBytes limits the encoded file size accepted by Decode.
	MaxBytes = 32 << 20
	// MaxPixels and MaxSide bound the work for Decode and Analyze.
	MaxPixels = 32_000_000
	MaxSide   = 32768
)

// ErrTooLarge indicates that an encoded size or image dimension exceeds a limit.
var ErrTooLarge = errors.New("image exceeds size limit")

func validSize(w, h int) bool {
	return w > 0 && h > 0 && w <= MaxSide && h <= MaxSide && w <= MaxPixels/h
}

// Decode reads a JPEG or PNG from r through EOF, checking file and pixel
// limits before decoding the pixels. It does not close r or apply EXIF rotation.
func Decode(r io.Reader) (image.Image, error) {
	if r == nil {
		return nil, errors.New("expected an image reader")
	}
	data, err := io.ReadAll(io.LimitReader(r, MaxBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read image: %w", err)
	}
	if len(data) > MaxBytes {
		return nil, fmt.Errorf("%w: maximum %d bytes", ErrTooLarge, MaxBytes)
	}
	var config func(io.Reader) (image.Config, error)
	var decode func(io.Reader) (image.Image, error)
	switch {
	case bytes.HasPrefix(data, []byte("\x89PNG\r\n\x1a\n")):
		config, decode = png.DecodeConfig, png.Decode
	case bytes.HasPrefix(data, []byte{0xff, 0xd8}):
		config, decode = jpeg.DecodeConfig, jpeg.Decode
	default:
		return nil, errors.New("expected a JPEG or PNG image")
	}
	c, err := config(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("read image header: %w", err)
	}
	if !validSize(c.Width, c.Height) {
		return nil, fmt.Errorf("%w: %dx%d (maximum %d pixels, %d per side)", ErrTooLarge, c.Width, c.Height, MaxPixels, MaxSide)
	}
	img, err := decode(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("decode image: %w", err)
	}
	return img, nil
}
