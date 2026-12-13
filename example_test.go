package ocrpreflight_test

import (
	"fmt"
	"os"

	"github.com/vjymisal0/ocrpreflight"
)

func ExampleAnalyze() {
	f, err := os.Open("cmd/ocrpreflight/testdata/blur.png")
	if err != nil {
		panic(err)
	}
	defer f.Close()
	img, err := ocrpreflight.Decode(f)
	if err != nil {
		panic(err)
	}
	report, err := ocrpreflight.Analyze(img)
	if err != nil {
		panic(err)
	}
	for _, issue := range report.Issues {
		fmt.Println(issue.Code, issue.Hint)
	}
	// Output:
	// blur Hold the camera steady and tap the text to focus.
}
