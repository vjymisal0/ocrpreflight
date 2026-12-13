// Command ocrpreflight checks JPEG and PNG document images before OCR.
package main

import (
	"embed"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"runtime/debug"
	"strconv"
	"strings"

	"github.com/vjymisal0/ocrpreflight"
)

//go:embed testdata/*.png
var examples embed.FS

var version string

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func run(args []string, in io.Reader, out, stderr io.Writer) int {
	t := ocrpreflight.DefaultThresholds()
	f := flag.NewFlagSet("ocrpreflight", flag.ContinueOnError)
	f.SetOutput(stderr)
	asJSON := f.Bool("json", false, "emit one JSON object per input (JSON Lines)")
	demo := f.Bool("demo", false, "try four built-in receipt images")
	showVersion := f.Bool("version", false, "show version and exit")
	f.IntVar(&t.MinContrast, "min-contrast", t.MinContrast, "minimum local contrast (0..255)")
	f.Float64Var(&t.MinSharpness, "min-sharpness", t.MinSharpness, "minimum edge sharpness (0..1)")
	f.IntVar(&t.MinShortSide, "min-short-side", t.MinShortSide, "minimum short side in pixels (0 disables)")
	f.IntVar(&t.MaxSpecklesPPM, "max-speckles-ppm", t.MaxSpecklesPPM, "maximum isolated dark pixels per million (0 disables)")
	f.Usage = func() {
		fmt.Fprintln(stderr, "Usage: ocrpreflight [flags] FILE...\n       ocrpreflight -demo")
		fmt.Fprintln(stderr, "Read JPEG or PNG files. Use - for standard input. Put flags before files.")
		fmt.Fprintln(stderr, "Exit: 0 pass or demo, 1 retake suggested, 2 invalid input or command.")
		f.PrintDefaults()
	}
	if err := f.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if *showVersion {
		fmt.Fprintln(out, "ocrpreflight", buildVersion())
		return 0
	}
	if err := t.Validate(); err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	names := f.Args()
	if *demo {
		if len(names) > 0 {
			fmt.Fprintln(stderr, "-demo cannot be combined with files")
			return 2
		}
		names = []string{"clear.png", "blur.png", "faint.png", "speckles.png"}
	}
	if len(names) == 0 {
		f.Usage()
		return 2
	}
	stdinUsed := false
	for _, name := range names {
		if name == "-" {
			if stdinUsed {
				fmt.Fprintln(stderr, "standard input can only be used once")
				return 2
			}
			stdinUsed = true
		}
	}
	status := 0
	enc := json.NewEncoder(out)
	for _, name := range names {
		r, err := check(name, *demo, in, t)
		item := result{File: name}
		if err != nil {
			item.Error = err.Error()
			status = 2
		} else {
			item.Report = &r
			if !r.Ready && !*demo {
				status = max(status, 1)
			}
		}
		if *asJSON {
			err = enc.Encode(item)
		} else {
			err = item.print(out, stderr)
		}
		if err != nil {
			fmt.Fprintln(stderr, "write output:", err)
			return 2
		}
	}
	return status
}

type result struct {
	File string `json:"file"`
	*ocrpreflight.Report
	Error string `json:"error,omitempty"`
}

func (r result) print(out, stderr io.Writer) error {
	if r.Error != "" {
		_, err := fmt.Fprintf(stderr, "ERROR   %q  %s\n", r.File, r.Error)
		return err
	}
	var lines strings.Builder
	label := "PASS"
	if !r.Ready {
		label = "RETAKE"
	}
	fmt.Fprintf(&lines, "%-7s %s  %dx%d  contrast %d  sharpness %.2f  speckles %d/M\n",
		label, strconv.Quote(r.File), r.Width, r.Height, r.Contrast, r.Sharpness, r.SpecklesPPM)
	for _, issue := range r.Issues {
		fmt.Fprintf(&lines, "        %s: %s\n", issue.Code, issue.Hint)
	}
	_, err := io.WriteString(out, lines.String())
	return err
}

func check(name string, demo bool, in io.Reader, t ocrpreflight.Thresholds) (ocrpreflight.Report, error) {
	if name != "-" {
		var file io.ReadCloser
		var err error
		if demo {
			file, err = examples.Open("testdata/" + name)
		} else {
			file, err = os.Open(name)
		}
		if err != nil {
			return ocrpreflight.Report{}, err
		}
		defer file.Close()
		in = file
	}
	img, err := ocrpreflight.Decode(in)
	if err != nil {
		return ocrpreflight.Report{}, err
	}
	return t.Analyze(img)
}

func buildVersion() string {
	if version != "" {
		return version
	}
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" {
		return info.Main.Version
	}
	return "(devel)"
}
