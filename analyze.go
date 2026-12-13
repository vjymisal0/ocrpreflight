// Package ocrpreflight checks document images for common capture problems
// before OCR. It estimates local contrast and edge sharpness without reading
// the text. A passing report cannot guarantee recognition accuracy.
package ocrpreflight

import (
	"errors"
	"image"
	"math"
)

// Thresholds controls how measurements become retake suggestions.
// Use DefaultThresholds as a starting point and tune on labeled examples.
type Thresholds struct {
	MinContrast    int     // 0 to 255
	MinSharpness   float64 // 0 to 1
	MinShortSide   int     // minimum width and height in pixels, 0 disables
	MaxSpecklesPPM int     // isolated dark pixels per million, 0 disables
}

// DefaultThresholds returns the same starting settings as the CLI.
func DefaultThresholds() Thresholds {
	return Thresholds{MinContrast: 55, MinSharpness: 0.28, MaxSpecklesPPM: 2000}
}

// Validate returns an error for negative or out-of-range settings.
func (t Thresholds) Validate() error {
	switch {
	case t.MinContrast < 0 || t.MinContrast > 255:
		return errors.New("min-contrast must be between 0 and 255")
	case math.IsNaN(t.MinSharpness) || t.MinSharpness < 0 || t.MinSharpness > 1:
		return errors.New("min-sharpness must be between 0 and 1")
	case t.MinShortSide < 0:
		return errors.New("min-short-side must be nonnegative")
	case t.MaxSpecklesPPM < 0 || t.MaxSpecklesPPM > 1_000_000:
		return errors.New("max-speckles-ppm must be between 0 and 1000000")
	}
	return nil
}

// Issue describes a possible capture problem. Branch on Code, display Hint.
type Issue struct {
	Code string `json:"code"`
	Hint string `json:"hint"`
}

// Machine-readable values for Issue.Code.
const (
	NoDetail    = "no_detail"
	LowContrast = "low_contrast"
	Blur        = "blur"
	TooSmall    = "too_small"
	Speckles    = "speckles"
)

// Report contains image dimensions, measurements, and retake suggestions.
// Ready means no check raised an issue. Larger Contrast and Sharpness indicate
// stronger local separation (0 to 255) and steeper edges (0 to 1).
type Report struct {
	Ready       bool    `json:"ready"`
	Width       int     `json:"width"`
	Height      int     `json:"height"`
	Contrast    int     `json:"contrast"`
	Sharpness   float64 `json:"sharpness"`
	SpecklesPPM int     `json:"speckles_ppm"`
	DetailTiles int     `json:"detail_tiles"`
	Tiles       int     `json:"tiles"`
	Issues      []Issue `json:"issues"`
}

// Analyze evaluates an image using DefaultThresholds.
func Analyze(img image.Image) (Report, error) {
	return DefaultThresholds().Analyze(img)
}

// Analyze evaluates a nonempty image without modifying it. Transparent
// pixels are composited over white. NoDetail applies even at zero thresholds.
func (t Thresholds) Analyze(img image.Image) (Report, error) {
	if err := t.Validate(); err != nil {
		return Report{}, err
	}
	if img == nil {
		return Report{}, errors.New("expected a nonempty image")
	}
	b := img.Bounds()
	if b.Empty() {
		return Report{}, errors.New("expected a nonempty image")
	}
	if !validSize(b.Dx(), b.Dy()) {
		return Report{}, ErrTooLarge
	}
	r, spots := measure(img, b)
	r.Issues = []Issue{}
	if min(r.Width, r.Height) < t.MinShortSide {
		r.Issues = append(r.Issues, Issue{TooSmall, "Move closer while keeping the entire page in frame."})
	}
	if r.DetailTiles == 0 {
		r.Issues = append(r.Issues, Issue{NoDetail, "Check that the page contains visible text and is facing the camera."})
	} else {
		if r.Contrast < t.MinContrast {
			r.Issues = append(r.Issues, Issue{LowContrast, "Use even light so the print stands out from the paper."})
		}
		if r.Sharpness < t.MinSharpness {
			r.Issues = append(r.Issues, Issue{Blur, "Hold the camera steady and tap the text to focus."})
		}
	}
	if t.MaxSpecklesPPM > 0 && spots >= 8 && r.SpecklesPPM > t.MaxSpecklesPPM {
		r.Issues = append(r.Issues, Issue{Speckles, "Check the scan for dark specks or try a higher resolution."})
	}
	r.Ready = len(r.Issues) == 0
	return r, nil
}
