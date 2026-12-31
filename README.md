# ocrpreflight

Catch blurry receipts, faint print, blank pages and dark specks **before OCR**. This Go library and command-line tool checks a scan locally and gives a retake suggestion while the person taking the photo still has the document.

[Go reference](https://pkg.go.dev/github.com/vjymisal0/ocrpreflight) · [Download a binary](https://github.com/vjymisal0/ocrpreflight/releases/latest) · [How to tune the checks](docs/calibration.md)

| Clear | Blurred | Faint | Speckled |
|:---:|:---:|:---:|:---:|
| ![Clear receipt](cmd/ocrpreflight/testdata/clear.png) | ![Out of focus receipt](cmd/ocrpreflight/testdata/blur.png) | ![Receipt with faint print](cmd/ocrpreflight/testdata/faint.png) | ![Receipt with dark specks](cmd/ocrpreflight/testdata/speckles.png) |
| Pass | `blur` | `low_contrast` | `speckles` |

## Try it

Run all four built-in samples with Go 1.22 or newer.

```sh
go run github.com/vjymisal0/ocrpreflight/cmd/ocrpreflight@latest -demo
```

Or extract the [Windows, macOS or Linux release](https://github.com/vjymisal0/ocrpreflight/releases/latest) and run `./ocrpreflight -demo` from that folder. In Windows PowerShell, use `.\ocrpreflight.exe -demo`.

```text
PASS    "clear.png"  416x248  contrast 221  sharpness 1.00  speckles 38/M
RETAKE  "blur.png"  416x248  contrast 97  sharpness 0.16  speckles 0/M
        blur: Hold the camera steady and tap the text to focus.
```

The program uses only the Go standard library. It works offline after installation. It never uploads a file or modifies the original.

## Check your own images

```sh
go install github.com/vjymisal0/ocrpreflight/cmd/ocrpreflight@latest
ocrpreflight receipt.jpg
ocrpreflight -min-short-side 900 front.jpg back.png
ocrpreflight -json page1.png page2.png > results.jsonl
ocrpreflight -json - < scan.jpg
```

Place flags before filenames. Use `-` once for standard input. For an exit code you can use in scripts, invoke the installed binary directly.

| Exit | Meaning |
| --- | --- |
| `0` | All inputs passed, or the demo completed |
| `1` | At least one image triggered a retake suggestion |
| `2` | A file could not be processed, a flag was invalid, or output failed |

The command continues after a bad file. An error takes precedence over a retake. With `-json`, each input produces one JSON line in input order. Failed inputs have `file` and `error` fields. The output includes filenames, so consider where you store it.

```json
{"file":"blur.png","ready":false,"width":416,"height":248,"contrast":97,"sharpness":0.16,"speckles_ppm":0,"detail_tiles":45,"tiles":54,"issues":[{"code":"blur","hint":"Hold the camera steady and tap the text to focus."}]}
```

## Use from Go

```sh
go get github.com/vjymisal0/ocrpreflight
```

```go
package intake

import (
    "io"

    "github.com/vjymisal0/ocrpreflight"
)

func CheckReceipt(file io.Reader) (ocrpreflight.Report, error) {
    img, err := ocrpreflight.Decode(file)
    if err != nil {
        return ocrpreflight.Report{}, err
    }
    return ocrpreflight.Analyze(img)
}
```

If you have an `image.Image` already, call `Analyze` directly. To set your own limits, start with `limits := ocrpreflight.DefaultThresholds()`, adjust a field such as `limits.MinShortSide = 900`, then call `limits.Analyze(img)`. Branch on `issue.Code` and display `issue.Hint` or your own translation.

| Issue | Default rule | CLI control |
| --- | --- | --- |
| `no_detail` | No region has enough variation to score | Always checked |
| `low_contrast` | Local contrast below 55 on a 0–255 scale | `-min-contrast` |
| `blur` | Edge sharpness below 0.28 on a 0–1 scale | `-min-sharpness` |
| `speckles` | More than 2,000 isolated dark pixels per million, with at least 8 observed | `-max-speckles-ppm` |
| `too_small` | Shorter side below a pixel limit you choose | `-min-short-side` |

A zero value disables the corresponding adjustable check. Measurements describe the supplied image at its original pixel size. Sharpness measures edge steepness. It cannot predict an OCR success probability.

## Scope

- The CLI and `Decode` accept JPEG and PNG up to 32 MiB. Both decoding and analysis limit images to 32 million pixels and 32,768 pixels per side. Transparent pixels are evaluated over white. Dimensions use the stored orientation.
- Render each PDF page to an image first. For other formats, Go callers can supply an image from another decoder.
- A pass means the enabled checks found no warning. This tool does not recognize text, detect missing corners, measure skew, or verify that a total was read correctly. A patterned surface can pass. Small or dotted fonts can trigger a warning.
- Treat warnings as suggestions until you [test thresholds against your OCR results](docs/calibration.md).

## Development

```sh
go test ./...
go vet ./...
go test -bench=Page -benchmem .
```

GitHub Actions runs the tests on Linux, Windows and macOS for every pull request and push to `main`.

To release, merge to `main`, wait for the tests, then push a `vX.Y.Z` tag. The tag is what `go install` and `go get` use. No workflow builds the binaries, so make them by hand for Linux, macOS and Windows on `amd64` and `arm64`:

```sh
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags "-X main.version=vX.Y.Z" ./cmd/ocrpreflight
```

Attach the archives and a `SHA256SUMS.txt` to the GitHub release, with the same file names as the [last one](https://github.com/vjymisal0/ocrpreflight/releases/latest).

## Support

[Sponsor this project on GitHub](https://github.com/sponsors/vjymisal0) or [buy me a coffee](https://buymeacoffee.com/vjymisal0).

[MIT license](LICENSE)
