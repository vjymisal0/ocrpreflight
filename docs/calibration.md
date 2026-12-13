# Choosing thresholds for a document workflow

A tiny printed receipt and a full-page scan can have very different edge widths. Start with a sample from your own capture flow and keep the resolution and preprocessing consistent.

1. Collect examples with permission. Include pages your OCR engine gets right and pages with errors that matter, such as an incorrect total.
2. Run `ocrpreflight -json` on the same inputs the engine sees. Keep the file order or use the `file` field to pair a report with its OCR result.
3. Compare warnings with the actual mistakes. For example, if many readable receipts trigger `blur`, try lowering `-min-sharpness`. If your workflow requires a minimum size, set `-min-short-side` in pixels.
4. Check the revised settings on a separate set of pages. Count both overlooked errors and unnecessary retakes. Keep human review available where exact digits matter.

## What the measurements mean

The image is divided into roughly equal tiles up to 48 × 48 pixels. The library uses grayscale intensity and composites transparency over white.

- To find **detail**, each 2 × 2 window contributes its mean intensity and the larger of the differences between its row means and column means. Each tile discards the extreme 1% at either end of the intensity distribution. A tile needs a remaining intensity span of at least 12 and a 99th-percentile edge difference of at least 3. This helps ignore blank margins and gentle lighting gradients.
- **Contrast** is the upper quartile of those spans across tiles with detail. This lets the library measure a faint line on a white page without counting most of the surrounding paper.
- To estimate **sharpness**, the library divides each tile's 99th-percentile edge difference by its intensity span and caps the result at 1. It takes the lower median across tiles with at least half the reported contrast. A gradual transition usually scores lower than a crisp edge. A few sharp features elsewhere can mask local blur.
- **Speckles** are pixels more than 64 levels darker than all four direct neighbors. The library skips tile borders and divides by the entire image area to report an approximate count per million pixels. It can miss colored or diffuse noise.

## Small checks used during development

The [four synthetic receipts](../cmd/ocrpreflight/testdata) are fixtures for automated tests. Run `ocrpreflight -demo -json` to see their reports. In a separate local check, the Windows English (UK) OCR engine returned no text for the blurred receipt. It read the shop name on the clear one but still misread digits. Keep validation of the recognized values in your application.

We also tried six [Tesseract documentation samples](https://github.com/tesseract-ocr/tessdoc/tree/197a6866292d2aedddf0976bbe1bc3d6d961b90b/images) at their original resolution. These examples helped choose the speckle threshold. They are a small development sample and cannot establish accuracy on new data.

| File | Contrast | Sharpness | Speckles per million | Warning |
| --- | ---: | ---: | ---: | --- |
| `2col.png` | 172 | 1.00 | 77 | None |
| `bilingual.png` | 233 | 0.70 | 0 | None |
| `Erosion_original.png` | 229 | 0.81 | 174 | None |
| `eurotext.png` | 255 | 0.94 | 18 | None |
| `noise.png` | 180 | 1.00 | 5,031 | `speckles` |
| `toc.png` | 214 | 0.83 | 108 | None |

The noisy page had a sharpness of 1.00. Many small, crisp artifacts can drive this number up, which is why the library checks isolated dots separately.
