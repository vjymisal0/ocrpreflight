package main

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"strings"
	"testing"
)

func invoke(args ...string) (int, string, string) {
	var out, stderr bytes.Buffer
	code := run(args, strings.NewReader(""), &out, &stderr)
	return code, out.String(), stderr.String()
}

func TestCommand(t *testing.T) {
	for _, tt := range []struct {
		args        []string
		status      int
		out, stderr string
	}{
		{nil, 2, "", "Usage:"},
		{[]string{"-h"}, 0, "", "Usage:"},
		{[]string{"-bogus"}, 2, "", "flag provided"},
		{[]string{"-version"}, 0, "ocrpreflight ", ""},
		{[]string{"-demo"}, 0, "PASS", ""},
		{[]string{"-demo", "x"}, 2, "", "cannot be combined"},
		{[]string{"-min-sharpness", "NaN", "-"}, 2, "", "between"},
		{[]string{"-", "-"}, 2, "", "only be used once"},
		{[]string{"-"}, 2, "", "expected a JPEG or PNG"},
		{[]string{"testdata/clear.png"}, 0, "PASS", ""},
		{[]string{"-min-short-side", "500", "testdata/clear.png"}, 1, "too_small:", ""},
		{[]string{"testdata/blur.png", "testdata/clear.png"}, 1, "blur:", ""},
		{[]string{"testdata/faint.png", "missing.png"}, 2, "low_contrast:", "ERROR"},
		{[]string{"missing.png", "testdata/speckles.png"}, 2, "speckles:", "ERROR"},
	} {
		status, out, stderr := invoke(tt.args...)
		matches := func(got, want string) bool {
			if want == "" {
				return got == ""
			}
			return strings.Contains(got, want)
		}
		if status != tt.status || !matches(out, tt.out) || !matches(stderr, tt.stderr) {
			t.Errorf("%v: exit %d, stdout %q, stderr %q", tt.args, status, out, stderr)
		}
	}
}

func TestDemoJSON(t *testing.T) {
	code, out, errOut := invoke("-json", "-demo")
	if code != 0 || errOut != "" {
		t.Fatal(code, out, errOut)
	}
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) != 4 {
		t.Fatal(out)
	}
	for i, want := range []string{"", "blur", "low_contrast", "speckles"} {
		var r result
		if err := json.Unmarshal([]byte(lines[i]), &r); err != nil {
			t.Fatal(err)
		}
		if r.Error != "" || r.Report == nil || r.Width != 416 || r.Height != 248 || r.Ready != (i == 0) || r.Issues == nil {
			t.Fatal(lines[i])
		}
		if i == 0 && len(r.Issues) != 0 {
			t.Fatal(lines[i])
		}
		if i > 0 && (len(r.Issues) != 1 || r.Issues[0].Code != want) {
			t.Fatal(lines[i])
		}
	}
}

func TestBatchWithStdin(t *testing.T) {
	in, err := os.Open("testdata/clear.png")
	if err != nil {
		t.Fatal(err)
	}
	defer in.Close()
	var buf bytes.Buffer
	code := run([]string{"-json", "missing.png", "-", "testdata/blur.png"}, in, &buf, io.Discard)
	if code != 2 {
		t.Fatal(code)
	}
	d := json.NewDecoder(&buf)
	var bad, clear, blurry result
	for _, v := range []*result{&bad, &clear, &blurry} {
		if err := d.Decode(v); err != nil {
			t.Fatal(err)
		}
	}
	if bad.File != "missing.png" || bad.Error == "" || bad.Report != nil {
		t.Fatal(bad)
	}
	if clear.File != "-" || clear.Report == nil || !clear.Ready {
		t.Fatal(clear)
	}
	if blurry.Report == nil || blurry.Ready {
		t.Fatal(blurry)
	}
	if err := d.Decode(new(result)); err != io.EOF {
		t.Fatal(err)
	}
}

type brokenWriter struct{}

func (brokenWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }

func TestOutputFailure(t *testing.T) {
	code := run([]string{"-json", "-demo"}, nil, brokenWriter{}, io.Discard)
	if code != 2 {
		t.Fatal(code)
	}
}
