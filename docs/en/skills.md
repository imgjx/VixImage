# Skills

An Agent turn's `{think, tools[]}` contains the following skills in `tools`. Each tool item must carry `t`; layers may only be written inside `add/set` as `layer`. `view`/`finish` are bottom tools — they must be last and at most one per turn.

| Tool `t` | Purpose | Key fields |
| --- | --- | --- |
| `canvas` | Create/reset canvas | `w`,`h`,`bg`(two colors),`angle`,`solid` |
| `gen` | Generate image → asset (costs steps) | `id`,`p`(English prompt),`size`,`engine`,`ref` |
| `stock` | **Royalty-free stock search** → asset (free) | `id`,`q`(query),`site`,`n` |
| `qrcode` | Generate QR code → asset (free) | `id`,`text`,`size`,`fg`,`bg` |
| `qrdecode` | Decode QR content (read-only) | `src` |
| `ocr` | **PaddleOCR text recognition** (read-only) | `src`,`lang` |
| `htmlrender` | **Render HTML to image** → asset (free) | `id`,`html`,`w`,`h` |
| `svgrender` | **Render SVG to image** → asset (free) | `id`,`svg`,`w`,`h` |
| `crop` | **Crop an image** → asset (free, 4 framing modes) | `id`,`src`,`ar`/`pos`/`px,py,pw,ph`/`x,y,w,h`,`gravity` |
| `add` / `set` | Append/replace layer (supports **precision positioning**) | `layer` or `layer:[...]`,`i` |
| `del` / `clear` | Delete layer i / clear all | `i` |
| `layers` | List current layers | — |
| `copy` | Copy an asset to a new id | `src`,`as` |
| `undo` | Roll back last n edits | `n`(default 1) |
| `view` | View work (bottom) | `srcs:[asset id/"canvas"/"ref:N"]` |
| `finish` | Finish and label the asset (bottom) | `src` |

## Royalty-Free Stock Library (stock)

The `stock` skill lets the Agent search real royalty-free images, download them as assets, and embed them into posters as `img` layer `src`:

```
{"t":"stock","id":"bg","q":"nebula space","site":"openverse","n":1}
```

- `site`: `openverse` (default, Creative Commons aggregation, **no API key needed**), `pexels`, `pixabay` (the latter two need their own API Key in Settings).
- `n`: 1–8 images; asset ids are `id`, `id_1`, `id_2`, …
- Zero step cost; results (with thumbnails) are fed back to the model for self-check.
- The asset table records source and author so licensing can be verified.
- Openverse requests commercially usable CC images by default; always follow each library's actual license terms.

## OCR Text Recognition (`ocr`)

The `ocr` skill uses **PaddleOCR** to recognize text in an image; the recognized text is fed back **in full** to the model for later layout/verification (e.g. reading text on a reference or generated image):

```
{"t":"ocr","src":"ref:0","lang":"ch"}
```

- `src`: an asset id, `canvas` (rendered current canvas), `ref:N` (Nth input image), or an image URL.
- `lang`: recognition language — defaults to `ch` (Chinese+English), use `en` for English only; a default can also be set in Settings → OCR & HTML Rendering.
- **Read-only**: produces no image asset; the recognized text enters the next-round context.
- Requires PaddleOCR in the Python environment: `pip install paddleocr paddlepaddle`. If not installed, it reports a clear error with the install command — never fabricates text. The Python interpreter path comes from Settings → Python Path.

## HTML Rendering (`htmlrender`)

`htmlrender` renders an HTML snippet into a PNG with headless Chrome and registers it as an asset — ideal for **precise layout of complex text, tables, code, or rich text** (more controllable than drawing each text layer):

```
{"t":"htmlrender","id":"card","html":"<h1 style='color:#fff'>Title</h1>","w":1080,"h":1920}
```

- `html` may be a full HTML document or a fragment; the skill injects a reset stylesheet (zero margins, locked viewport) to avoid white borders / scrollbars.
- `w`/`h`: output size, default 1080×1920; the asset can be used as an `img` layer `src`.
- Zero step cost; the rendered result is fed back as a thumbnail for self-check.
- Requires Chrome/Chromium: when the config path is blank, it auto-detects `google-chrome`/`chromium` etc., or you can set an explicit path in Settings → Chrome Path. Without a browser it reports a clear error — never returns a placeholder image.

## SVG Rendering (`svgrender`)

`svgrender` rasterizes an SVG into a PNG with headless Chrome and registers it as an asset — ideal for **precise geometric shapes, icons, logos, charts, and vector text paths** (vector scales without pixelation, sharper than bitmaps):

```
{"t":"svgrender","id":"badge","svg":"<svg xmlns='http://www.w3.org/2000/svg' width='400' height='400'><circle cx='200' cy='200' r='180' fill='#7ee2a8'/></svg>","w":400,"h":400}
```

- `svg` is a complete `<svg>...</svg>` document; the skill wraps it in a fixed-size document with a reset stylesheet to avoid white borders.
- `w`/`h`: output size, default 1080×1920; the asset can be used as an `img` layer `src`.
- Zero step cost; the rendered result is fed back as a thumbnail for self-check.
- Requires Chrome/Chromium (shares Settings → Chrome Path with `htmlrender`); reports a clear error if no browser is installed.

## Image Cropping (`crop`)

`crop` cuts a region out of an image into a new asset (free), useful for extracting a sub-region of a reference, converting to portrait/square, or trimming unwanted edges. Four framing modes are available:

```
{"t":"crop","id":"square","src":"ref:0","ar":"1:1","gravity":"mc"}
```

| Mode | Fields | Description |
| --- | --- | --- |
| Aspect ratio | `ar` + `gravity` | `ar` like `1:1`/`16:9`/`9:16` takes the largest inscribed rect; `gravity` picks the anchor (center/tl/tc/tr/ml/mc/mr/bl/bc/br, default center) |
| Nine-grid anchor | `pos` + `w`,`h` + `ox`,`oy`,`inset` | Pins the crop box to the source anchor, with pixel nudges via `ox/oy` |
| Percentage | `px`,`py`,`pw`,`ph` | Relative to source width/height 0~100 (or 0~1), e.g. `px:10,py:20,pw:80,ph:60` |
| Absolute pixels | `x`,`y`,`w`,`h` | Pixel rect from top-left; omitting `w`/`h` extends to the edge |

- `src` may be an asset id, `canvas`, `ref:N` (Nth input image), or an image URL.
- Crop boxes exceeding the source are clamped to bounds; output is a lossless PNG asset, usable as an `img` layer `src`.
- Zero step cost; the crop result is fed back as a thumbnail for framing self-check.

## Precision Positioning

Layer placement is upgraded from "mental pixel math" to **semantic anchors + percentages + safe insets**, greatly improving landing accuracy and preventing offsets/overflow. Use either method (they can be combined); if neither is set, the original absolute `x/y/w/h` applies (fully backward compatible).

**① Nine-grid anchor `pos` + offsets**
```
{"t":"add","layer":{"k":"text","s":"Title","pos":"tc","oy":120,"size":88,"anchor":"ma"}}
```
- `pos`: `tl/tc/tr` (top-left/center/right), `ml/mc/mr` (middle-left/center/right), `bl/bc/br` (bottom-left/center/right); also accepts aliases like `center`, `左上`, `居中上`.
- The element box is pinned to the anchor with a safe inset (default 4% of the shorter canvas side); `inset` customizes the margin in pixels.
- `ox`/`oy`: pixel offsets relative to the anchor (may be negative). Use `pos:"tc"` for auto top-center titles, `"bc"` for bottom-center footers, `"tr"` for corner badges — no coordinate math needed.

**② Percentage coordinates `px/py/pw/ph`**
```
{"t":"add","layer":{"k":"img","src":"hero","px":10,"py":20,"pw":80,"ph":30}}
```
- Values 0~100 (or 0~1), relative to canvas width/height: `px/py` position, `pw/ph` size.
- In-box text alignment is still controlled by `anchor`.
- Both methods can be combined: `pos` for anchor, `pw/ph` for size, `ox/oy` for fine-tuning. When moving things, prefer `pos`/`px`/`py` over hand-editing large pixel values.
- The `layers{}` table annotates each layer's anchor/percentage for easy `set` fine-tuning.

## Layer Capabilities (`add` / `set` `layer`)

| Layer `k` | Capabilities |
| --- | --- |
| `img` | `fit` cover/contain, `radius`, `circle`, `shadow`, `border`, overlay `ov`, cutout `cut`, blur, rotate, perspective `persp`(0~0.9)/`shear`(-0.5~0.5), `opacity` |
| `text` | multiline, `anchor`, `spacing`, `italic`, `glow`, `stroke`, **font `font`**; `s` uses `\n`, auto-wraps |
| `rect` / `circle` | translucent / circular color blocks with radius and fill |
| `line` / `scrim` | decorative line / gradient scrim (`dir` marks the darkest side) |
| `canvas` | arbitrary W×H (portrait/landscape/square), gradient or solid background |

`src` may reference: a `gen`/`stock`/`htmlrender`/`svgrender`/`crop` asset id, `ref:N` (Nth input image), a `copy` `as`, or an image URL / data URI. Combine `cut`/`blur`/`rot`/`persp`/`shear`/`circle` with `ref:N` to edit a reference image and fit it into any region.

### Multiple Fonts (text `font` field)

A text layer can pick a font family via `font` (case- and alias-insensitive):

| `font` | Font | Best for |
| --- | --- | --- |
| `sans` (default) | Noto Sans CJK (sans-serif) | Body text, bold modern headings |
| `serif` / `song` | Noto Serif CJK (serif) | Elegant headings, literary posters |
| `mono` | Noto Sans Mono CJK (monospace, includes CJK) | Labels, code, aligned numbers |
| `sansen` | DejaVu Sans (Latin sans) | Pure-English subtitles |
| `serifen` | DejaVu Serif (Latin serif) | Pure-English elegant titles |

Latin-only fonts (`sansen`/`serifen`) automatically fall back to the matching CJK font when the text contains Chinese (serif→serif CJK, sans→sans CJK), preventing tofu boxes. Unknown font names fall back to `sans`. Font files are auto-detected, with a "matching family → any available CJK font" fallback chain.

## Limits

`MaxTextRunes=240` (per text), `MaxLayerCount=80`, `MaxQRText=800`, `MaxHTMLRunes=40000` (per HTML snippet), `MaxSVGRunes=40000` (per SVG snippet), `MaxUndoSteps=24`, `MaxOutputPerView=6`, `MaxForceReviews=3`; `stock` `n≤8` per call.
