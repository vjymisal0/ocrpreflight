package ocrpreflight

import (
	"image"
	"image/color"
	"image/draw"
	"math"
	"reflect"
	"testing"
)

func stripes(b image.Rectangle, ink uint8) *image.Gray {
	g := image.NewGray(b)
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			v := uint8(255)
			if (x-b.Min.X)%12 < 4 {
				v = ink
			}
			g.SetGray(x, y, color.Gray{Y: v})
		}
	}
	return g
}

func requireIssues(t *testing.T, img image.Image, opts Thresholds, codes ...string) Report {
	t.Helper()
	r, err := opts.Analyze(img)
	if err != nil {
		t.Fatal(err)
	}
	if r.Ready != (len(codes) == 0) || r.Issues == nil || len(r.Issues) != len(codes) {
		t.Fatalf("want %v, got %+v", codes, r)
	}
	for i, c := range codes {
		if r.Issues[i].Code != c || r.Issues[i].Hint == "" {
			t.Fatalf("want %v, got %+v", codes, r)
		}
	}
	return r
}

func TestContrastAndSize(t *testing.T) {
	b := image.Rect(10, 30, 115, 100)
	limits := DefaultThresholds()
	r := requireIssues(t, stripes(b, 0), limits)
	if r.Width != 105 || r.Height != 70 || r.Contrast != 255 || r.Sharpness != 1 || r.DetailTiles != 6 || r.Tiles != 6 {
		t.Fatalf("unexpected measurements: %+v", r)
	}
	requireIssues(t, stripes(b, 201), limits, LowContrast)
	limits.MinShortSide = 70
	limits.MinSharpness = 1
	requireIssues(t, stripes(b, 200), limits)
	limits.MinShortSide++
	requireIssues(t, stripes(b, 201), limits, TooSmall, LowContrast)
	requireIssues(t, stripes(b, 255), limits, TooSmall, NoDetail)
}

func TestFlatAndSparse(t *testing.T) {
	for _, size := range []image.Point{{1, 1}, {1, 99}, {2, 2}, {49, 48}, {101, 107}} {
		b := image.Rectangle{Max: size}
		requireIssues(t, image.NewGray(b), Thresholds{}, NoDetail)
		requireIssues(t, image.NewNRGBA(b), DefaultThresholds(), NoDetail)
	}
	paper := image.NewGray(image.Rect(0, 0, 480, 480))
	draw.Draw(paper, paper.Bounds(), image.White, image.Point{}, draw.Src)
	paper.SetGray(8, 8, color.Gray{Y: 0})
	requireIssues(t, paper, DefaultThresholds(), NoDetail)
	// One line of strong print on an otherwise empty page.
	line := stripes(image.Rect(0, 0, 180, 12), 25)
	draw.Draw(paper, image.Rect(68, 83, 248, 95), line, image.Point{}, draw.Src)
	r := requireIssues(t, paper, DefaultThresholds())
	if r.DetailTiles >= r.Tiles/10 {
		t.Fatalf("unexpected background detail: %+v", r)
	}
}

func TestSmoothEdges(t *testing.T) {
	g := image.NewGray(image.Rect(0, 0, 96, 96))
	for i := range g.Pix {
		g.Pix[i] = uint8(122 + 110*math.Sin(float64(i%96)*math.Pi/12))
	}
	r := requireIssues(t, g, DefaultThresholds(), Blur)
	if r.Sharpness <= 0 || r.Sharpness >= 0.2 {
		t.Fatalf("unexpected sharpness: %+v", r)
	}
	limits := DefaultThresholds()
	limits.MinSharpness = r.Sharpness
	requireIssues(t, g, limits)
}

func TestSpeckles(t *testing.T) {
	g := stripes(image.Rect(0, 0, 96, 96), 0)
	// Fine continuous rules should not count as isolated dots.
	for x := 0; x < 96; x++ {
		g.SetGray(x, 42, color.Gray{Y: 0})
	}
	r := requireIssues(t, g, DefaultThresholds())
	if r.SpecklesPPM != 0 {
		t.Fatal(r)
	}
	for y := 3; y < 96; y += 6 {
		for x := 7; x < 96; x += 12 {
			g.SetGray(x, y, color.Gray{Y: 1})
		}
	}
	r = requireIssues(t, g, DefaultThresholds(), Speckles)
	opts := DefaultThresholds()
	opts.MaxSpecklesPPM = r.SpecklesPPM
	requireIssues(t, g, opts)
	opts.MaxSpecklesPPM = 0
	requireIssues(t, g, opts)
}

func TestColorModelsAndOffsets(t *testing.T) {
	// A subimage exercises both a nonzero origin and the parent's stride.
	b := image.Rect(-17, 11, 98, 90)
	area := b.Inset(9)
	gray := stripes(b, 0)
	ref := requireIssues(t, gray.SubImage(area), DefaultThresholds())
	for _, dst := range []draw.Image{
		image.NewRGBA(b), image.NewNRGBA(b), image.NewGray16(b),
		image.NewPaletted(b, color.Palette{color.White, color.Black}),
	} {
		draw.Draw(dst, b, gray, b.Min, draw.Src)
		img := dst.(interface {
			SubImage(image.Rectangle) image.Image
		}).SubImage(area)
		r, err := Analyze(img)
		if err != nil || !reflect.DeepEqual(r, ref) {
			t.Errorf("%T: %+v %v, want %+v", dst, r, err, ref)
		}
	}
	ycc := image.NewYCbCr(b, image.YCbCrSubsampleRatio420)
	copy(ycc.Y, gray.Pix)
	got := requireIssues(t, ycc.SubImage(area), DefaultThresholds())
	if !reflect.DeepEqual(got, ref) {
		t.Errorf("YCbCr: %+v, want %+v", got, ref)
	}
}

func TestAlphaOverWhite(t *testing.T) {
	b := image.Rect(0, 0, 96, 96)
	g := image.NewNRGBA(b)
	for i := 0; i < len(g.Pix); i += 4 {
		if (i/4)%12 < 4 {
			g.Pix[i+3] = 38
		} else {
			g.Pix[i] = 255 // fully transparent red
		}
	}
	r := requireIssues(t, g, DefaultThresholds(), LowContrast)
	if r.Contrast != 38 {
		t.Fatal(r)
	}
}

func TestInvalidImagesAndSettings(t *testing.T) {
	for _, img := range []image.Image{nil, &image.Gray{}, image.White} {
		if _, err := Analyze(img); err == nil {
			t.Errorf("accepted %T", img)
		}
	}
	for _, opts := range []Thresholds{
		{MinContrast: -1}, {MinContrast: 256}, {MinSharpness: math.NaN()},
		{MinSharpness: math.Inf(1)}, {MinSharpness: -0.1}, {MinShortSide: -1},
		{MaxSpecklesPPM: -1}, {MaxSpecklesPPM: 1_000_001},
	} {
		if _, err := opts.Analyze(image.NewGray(image.Rect(0, 0, 8, 8))); err == nil {
			t.Fatal(opts)
		}
	}
}

func BenchmarkPage(b *testing.B) {
	g := stripes(image.Rect(0, 0, 1654, 2339), 16)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		r, err := Analyze(g)
		if err != nil || !r.Ready {
			b.Fatal(r, err)
		}
	}
}
