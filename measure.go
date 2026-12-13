package ocrpreflight

import "image"

const tileSide = 48

type detail struct {
	contrast  uint8
	sharpness uint8 // percent
}

func measure(img image.Image, b image.Rectangle) (Report, int) {
	w, h := b.Dx(), b.Dy()
	nx, ny := (w+tileSide-1)/tileSide, (h+tileSide-1)/tileSide
	report := Report{Width: w, Height: h, Tiles: nx * ny}
	var pixels [tileSide * tileSide]uint8
	var contrasts [256]int
	details := make([]detail, 0, report.Tiles)
	spots := 0
	// Evenly divide the page so there is no thin, noisy tile at the edge.
	for j := 0; j < ny; j++ {
		for i := 0; i < nx; i++ {
			r := image.Rect(i*w/nx, j*h/ny, (i+1)*w/nx, (j+1)*h/ny).Add(b.Min)
			if r.Dx() < 2 || r.Dy() < 2 {
				continue
			}
			readTile(img, r, pixels[:])
			spots += countSpeckles(pixels[:], r.Dx(), r.Dy())
			d := measureTile(pixels[:], r.Dx(), r.Dy())
			if d.contrast > 0 {
				details = append(details, d)
				contrasts[d.contrast]++
			}
		}
	}
	report.DetailTiles = len(details)
	report.SpecklesPPM = int(int64(spots) * 1_000_000 / int64(w*h))
	if len(details) == 0 {
		return report, spots
	}
	// Ignore empty margins. Estimate focus on tiles with contrast at least
	// half the upper quartile, so weak paper texture has less influence.
	report.Contrast = rank(contrasts[:], (3*len(details)-1)/4)
	var sharpness [101]int
	n := 0
	for _, d := range details {
		if 2*int(d.contrast) >= report.Contrast {
			sharpness[d.sharpness]++
			n++
		}
	}
	report.Sharpness = float64(rank(sharpness[:], (n-1)/2)) / 100
	return report, spots
}

// Count isolated dark pixels, not the endpoints of thin strokes. Omit the
// tile boundary where any of the four neighbors would be unavailable.
func countSpeckles(p []uint8, w, h int) int {
	n := 0
	for y := 1; y < h-1; y++ {
		for x := 1; x < w-1; x++ {
			i := y*w + x
			cutoff := int(p[i]) + 64
			if int(p[i-1]) > cutoff && int(p[i+1]) > cutoff && int(p[i-w]) > cutoff && int(p[i+w]) > cutoff {
				n++
			}
		}
	}
	return n
}

// rank returns the value of the zero-based kth sample in a histogram.
func rank(hist []int, k int) int {
	for i, n := range hist {
		if k < n {
			return i
		}
		k -= n
	}
	panic("rank outside histogram")
}

func measureTile(p []uint8, w, h int) detail {
	var levels, edges [256]int
	// A 2x2 window smooths isolated pixels. Compare the two columns and
	// the two rows to pick up edges in either direction.
	for y := 1; y < h; y++ {
		for x := 1; x < w; x++ {
			i := y*w + x
			a, b, c, d := int(p[i-w-1]), int(p[i-w]), int(p[i-1]), int(p[i])
			levels[(a+b+c+d+2)/4]++
			dx, dy := a+c-b-d, a+b-c-d
			edges[(max(dx, -dx, dy, -dy)+1)/2]++
		}
	}
	n := (w - 1) * (h - 1)
	trim := n / 100
	span := rank(levels[:], n-1-trim) - rank(levels[:], trim)
	edge := rank(edges[:], n-1-trim)
	// Flat areas and slow illumination gradients give little evidence of
	// ink. Dividing by their tiny range would also amplify sensor noise.
	if span < 12 || edge < 3 {
		return detail{}
	}
	return detail{uint8(span), uint8(min(100, (100*edge+span/2)/span))}
}

func readTile(img image.Image, r image.Rectangle, dst []uint8) {
	// Avoid boxing colors in the inner loop for common scanner formats.
	switch src := img.(type) {
	case *image.Gray:
		for y := r.Min.Y; y < r.Max.Y; y++ {
			i := src.PixOffset(r.Min.X, y)
			copy(dst, src.Pix[i:i+r.Dx()])
			dst = dst[r.Dx():]
		}
	case *image.YCbCr:
		for y := r.Min.Y; y < r.Max.Y; y++ {
			i := src.YOffset(r.Min.X, y)
			copy(dst, src.Y[i:i+r.Dx()])
			dst = dst[r.Dx():]
		}
	case *image.RGBA:
		for y := r.Min.Y; y < r.Max.Y; y++ {
			for x := r.Min.X; x < r.Max.X; x++ {
				dst[0] = overWhite(src.RGBAAt(x, y).RGBA())
				dst = dst[1:]
			}
		}
	case *image.NRGBA:
		for y := r.Min.Y; y < r.Max.Y; y++ {
			for x := r.Min.X; x < r.Max.X; x++ {
				dst[0] = overWhite(src.NRGBAAt(x, y).RGBA())
				dst = dst[1:]
			}
		}
	default:
		for y := r.Min.Y; y < r.Max.Y; y++ {
			for x := r.Min.X; x < r.Max.X; x++ {
				dst[0] = overWhite(img.At(x, y).RGBA())
				dst = dst[1:]
			}
		}
	}
}

// RGBA returns premultiplied 16-bit channels. Add the white contribution
// after computing luma, using the same channel weights as image/color.
func overWhite(r, g, b, a uint32) uint8 {
	y := (19595*r + 38470*g + 7471*b + 32768) >> 16
	return uint8((y + 65535 - a) >> 8)
}
