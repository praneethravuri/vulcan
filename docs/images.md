# Images

Resize, convert, and inspect images with Go's image packages.

99 tools in the catalog. 12 implemented.

Implemented tools are listed first.

## Contents

- [`gif-frames`](#gif-frames) (implemented)
- [`gif-maker`](#gif-maker) (implemented)
- [`grayscale-image`](#grayscale-image) (implemented)
- [`image-compress`](#image-compress) (implemented)
- [`image-convert`](#image-convert) (implemented)
- [`image-crop`](#image-crop) (implemented)
- [`image-dimensions`](#image-dimensions) (implemented)
- [`image-flip`](#image-flip) (implemented)
- [`image-resize`](#image-resize) (implemented)
- [`image-rotate`](#image-rotate) (implemented)
- [`images-to-pdf`](#images-to-pdf) (implemented)
- [`invert-image`](#invert-image) (implemented)
- [`add-caption`](#add-caption) (stub)
- [`add-text-to-image`](#add-text-to-image) (stub)
- [`app-icon-generator`](#app-icon-generator) (stub)
- [`avif-to-jpg`](#avif-to-jpg) (stub)
- [`avif-to-png`](#avif-to-png) (stub)
- [`background-generator`](#background-generator) (stub)
- [`batch-compress`](#batch-compress) (stub)
- [`batch-convert`](#batch-convert) (stub)
- [`batch-crop`](#batch-crop) (stub)
- [`batch-images`](#batch-images) (stub)
- [`batch-resize`](#batch-resize) (stub)
- [`batch-rotate`](#batch-rotate) (stub)
- [`blur-image`](#blur-image) (stub)
- [`bmp-to-png`](#bmp-to-png) (stub)
- [`browser-mockup`](#browser-mockup) (stub)
- [`circle-crop`](#circle-crop) (stub)
- [`color-blindness-simulator`](#color-blindness-simulator) (stub)
- [`color-extractor`](#color-extractor) (stub)
- [`colorize-image`](#colorize-image) (stub)
- [`contact-sheet`](#contact-sheet) (stub)
- [`css-pattern-generator`](#css-pattern-generator) (stub)
- [`duotone-generator`](#duotone-generator) (stub)
- [`edge-detection`](#edge-detection) (stub)
- [`emboss-image`](#emboss-image) (stub)
- [`favicon-generator`](#favicon-generator) (stub)
- [`film-grain`](#film-grain) (stub)
- [`gamma-correction`](#gamma-correction) (stub)
- [`gif-to-png`](#gif-to-png) (stub)
- [`green-screen-remover`](#green-screen-remover) (stub)
- [`halftone-generator`](#halftone-generator) (stub)
- [`hue-shift`](#hue-shift) (stub)
- [`image-border`](#image-border) (stub)
- [`image-color-blindness`](#image-color-blindness) (stub)
- [`image-combine`](#image-combine) (stub)
- [`image-compare`](#image-compare) (stub)
- [`image-effects`](#image-effects) (stub)
- [`image-filters`](#image-filters) (stub)
- [`image-metadata`](#image-metadata) (stub)
- [`image-optimizer`](#image-optimizer) (stub)
- [`image-palette`](#image-palette) (stub)
- [`image-pixelate`](#image-pixelate) (stub)
- [`image-redact`](#image-redact) (stub)
- [`image-split`](#image-split) (stub)
- [`image-to-ascii`](#image-to-ascii) (stub)
- [`image-to-base64`](#image-to-base64) (stub)
- [`image-to-ico`](#image-to-ico) (stub)
- [`image-transform`](#image-transform) (stub)
- [`image-viewer`](#image-viewer) (stub)
- [`image-watermark`](#image-watermark) (stub)
- [`jpg-to-png`](#jpg-to-png) (stub)
- [`jpg-to-webp`](#jpg-to-webp) (stub)
- [`laptop-mockup`](#laptop-mockup) (stub)
- [`macos-window-frame`](#macos-window-frame) (stub)
- [`meme-generator`](#meme-generator) (stub)
- [`mesh-gradient-generator`](#mesh-gradient-generator) (stub)
- [`noise-texture-generator`](#noise-texture-generator) (stub)
- [`pattern-generator`](#pattern-generator) (stub)
- [`pdf-images`](#pdf-images) (stub)
- [`pdf-to-images`](#pdf-to-images) (stub)
- [`phone-mockup`](#phone-mockup) (stub)
- [`photo-editor`](#photo-editor) (stub)
- [`photo-to-sketch`](#photo-to-sketch) (stub)
- [`pixel-art-maker`](#pixel-art-maker) (stub)
- [`placeholder-image`](#placeholder-image) (stub)
- [`png-to-jpg`](#png-to-jpg) (stub)
- [`png-to-webp`](#png-to-webp) (stub)
- [`posterize-image`](#posterize-image) (stub)
- [`remove-background`](#remove-background) (stub)
- [`remove-metadata`](#remove-metadata) (stub)
- [`remove-white-background`](#remove-white-background) (stub)
- [`rounded-corners`](#rounded-corners) (stub)
- [`screenshot-stitch-horizontal`](#screenshot-stitch-horizontal) (stub)
- [`screenshot-stitch-vertical`](#screenshot-stitch-vertical) (stub)
- [`screenshot-studio`](#screenshot-studio) (stub)
- [`sepia-filter`](#sepia-filter) (stub)
- [`sharpen-image`](#sharpen-image) (stub)
- [`signature-extractor`](#signature-extractor) (stub)
- [`solarize-image`](#solarize-image) (stub)
- [`sprite-sheet-generator`](#sprite-sheet-generator) (stub)
- [`svg-to-png`](#svg-to-png) (stub)
- [`text-favicon`](#text-favicon) (stub)
- [`threshold-image`](#threshold-image) (stub)
- [`vignette-effect`](#vignette-effect) (stub)
- [`webcam-photo`](#webcam-photo) (stub)
- [`webp-to-jpg`](#webp-to-jpg) (stub)
- [`webp-to-png`](#webp-to-png) (stub)
- [`windows-window-frame`](#windows-window-frame) (stub)

## `gif-frames`

**GIF Frame Extractor** (implemented)

Split an animated GIF into individual frames.

```bash
vu run gif-frames --in anim.gif --out ./frames
```

## `gif-maker`

**GIF Maker** (implemented)

Animated GIFs from a sequence of images.

```bash
vu run gif-maker --delay 100 --out out.gif frame1.png frame2.png
```

## `grayscale-image`

**Grayscale Image** (implemented)

Convert a photo to black and white.

```bash
vu run grayscale-image --in photo.png --out gray.png
```

## `image-compress`

**Image Compressor** (implemented)

Make images smaller with a live quality preview.

```bash
vu run image-compress --in photo.png --out small.jpg --quality 70
```

## `image-convert`

**Image Converter** (implemented)

Convert between PNG, JPEG, WebP and AVIF.

```bash
vu run image-convert --in photo.png --out photo.jpg --format jpeg --quality 85
```

## `image-crop`

**Image Cropper** (implemented)

Crop to any aspect ratio, then export.

```bash
vu run image-crop --in photo.png --out out.png --x 0 --y 0 --width 100 --height 100
```

## `image-dimensions`

**Image Dimensions** (implemented)

Width, height, aspect ratio and megapixels.

```bash
vu run image-dimensions --in photo.png
```

## `image-flip`

**Image Flipper** (implemented)

Mirror an image horizontally or vertically.

```bash
vu run image-flip --in photo.png --out out.png --direction h
```

## `image-resize`

**Image Resizer** (implemented)

Resize by pixels or percentage with aspect lock.

```bash
vu run image-resize --in photo.png --out out.png --width 200 --height 200
```

## `image-rotate`

**Image Rotator** (implemented)

Rotate, flip and straighten images.

```bash
vu run image-rotate --in photo.png --out out.png --angle 90
```

## `images-to-pdf`

**Images to PDF** (implemented)

Combine images into a single PDF.

```bash
vu run images-to-pdf --in photo.png --out pages.pdf
```

## `invert-image`

**Invert Colors** (implemented)

Negative of an image.

```bash
vu run invert-image --in photo.png --out inv.png
```

## `add-caption`

**Add Caption to Image** (stub)

A clean caption bar above or below an image.

```bash
vu --json run add-caption
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `add-text-to-image`

**Add Text to Image** (stub)

Place text with outline, font and position on a photo.

```bash
vu --json run add-text-to-image
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `app-icon-generator`

**App Icon Generator** (stub)

Every iOS and Android launcher icon size from one image.

```bash
vu --json run app-icon-generator
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `avif-to-jpg`

**AVIF to JPG** (stub)

Convert AVIF images to JPG, one or many.

```bash
vu --json run avif-to-jpg
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `avif-to-png`

**AVIF to PNG** (stub)

Convert AVIF images to PNG, one or many.

```bash
vu --json run avif-to-png
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `background-generator`

**Background Generator** (stub)

Wallpapers: mesh, gradients, noise and patterns at any size.

```bash
vu --json run background-generator
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `batch-compress`

**Batch Compressor** (stub)

Compress a whole folder of images.

```bash
vu --json run batch-compress
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `batch-convert`

**Batch Converter** (stub)

Convert many images to one format.

```bash
vu --json run batch-convert
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `batch-crop`

**Batch Crop to Ratio** (stub)

Crop many images to 1:1, 4:5, 16:9 and more.

```bash
vu --json run batch-crop
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `batch-images`

**Batch Image Processor** (stub)

Resize, convert and compress many images to a ZIP.

```bash
vu --json run batch-images
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `batch-resize`

**Batch Resize** (stub)

Resize dozens of images at once.

```bash
vu --json run batch-resize
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `batch-rotate`

**Batch Rotate** (stub)

Rotate or flip many images at once.

```bash
vu --json run batch-rotate
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `blur-image`

**Blur Image** (stub)

Blur a whole image (for backgrounds).

```bash
vu --json run blur-image
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `bmp-to-png`

**BMP to PNG** (stub)

Convert BMP images to PNG, one or many.

```bash
vu --json run bmp-to-png
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `browser-mockup`

**Browser Mockup** (stub)

Put a screenshot in a browser window.

```bash
vu --json run browser-mockup
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `circle-crop`

**Circle Crop** (stub)

Crop to a circle, for avatars and profile photos.

```bash
vu --json run circle-crop
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `color-blindness-simulator`

**Color Blindness Simulator** (stub)

See images and palettes as people with color vision deficiencies do.

```bash
vu --json run color-blindness-simulator
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `color-extractor`

**Color Extractor** (stub)

Pull the dominant colors out of an image.

```bash
vu --json run color-extractor
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `colorize-image`

**Colorize Image** (stub)

Tint a whole image with one color.

```bash
vu --json run colorize-image
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `contact-sheet`

**Contact Sheet** (stub)

Lay out many images in a captioned grid.

```bash
vu --json run contact-sheet
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `css-pattern-generator`

**CSS Pattern Generator** (stub)

Patterns you can copy as pure CSS backgrounds.

```bash
vu --json run css-pattern-generator
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `duotone-generator`

**Duotone Effect** (stub)

Map shadows and highlights to two colors.

```bash
vu --json run duotone-generator
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `edge-detection`

**Edge Detection** (stub)

Sobel edges: outlines of an image.

```bash
vu --json run edge-detection
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `emboss-image`

**Emboss Effect** (stub)

Raised relief look.

```bash
vu --json run emboss-image
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `favicon-generator`

**Favicon Generator** (stub)

favicon.ico, PNG favicons, Apple touch and PWA icons from a logo or letter.

```bash
vu --json run favicon-generator
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `film-grain`

**Film Grain** (stub)

Add analog grain and noise.

```bash
vu --json run film-grain
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `gamma-correction`

**Gamma Correction** (stub)

Brighten or darken midtones.

```bash
vu --json run gamma-correction
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `gif-to-png`

**GIF to PNG** (stub)

Convert GIF images to PNG, one or many.

```bash
vu --json run gif-to-png
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `green-screen-remover`

**Green Screen Remover** (stub)

Chroma-key green or blue backgrounds with spill suppression.

```bash
vu --json run green-screen-remover
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `halftone-generator`

**Halftone Generator** (stub)

Comic-style dot screens.

```bash
vu --json run halftone-generator
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `hue-shift`

**Hue Shift** (stub)

Rotate every color around the color wheel.

```bash
vu --json run hue-shift
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `image-border`

**Add Border & Frame** (stub)

Borders, padding, shadows and a background around photos.

```bash
vu --json run image-border
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `image-color-blindness`

**Color Blindness Check (Image)** (stub)

Preview a screenshot or chart under four types of color blindness.

```bash
vu --json run image-color-blindness
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `image-combine`

**Image Combiner** (stub)

Join images side by side or stacked.

```bash
vu --json run image-combine
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `image-compare`

**Image Compare** (stub)

Compare two images with a slider or difference view.

```bash
vu --json run image-compare
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `image-effects`

**Image Effects** (stub)

21 effects: duotone, halftone, sketch, emboss, edges, posterize and more.

```bash
vu --json run image-effects
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `image-filters`

**Image Filters** (stub)

Apply film looks like Noir, Warm and Matte.

```bash
vu --json run image-filters
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `image-metadata`

**Image Metadata** (stub)

Inspect EXIF, camera, GPS and dimensions.

```bash
vu --json run image-metadata
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `image-optimizer`

**Image Optimizer** (stub)

One-click WebP optimization for the web.

```bash
vu --json run image-optimizer
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `image-palette`

**Palette from Image** (stub)

Turn a photo into a CSS-ready palette.

```bash
vu --json run image-palette
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `image-pixelate`

**Pixelate** (stub)

Pixelate selected areas of an image.

```bash
vu --json run image-pixelate
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `image-redact`

**Blur & Redact** (stub)

Hide faces, names and numbers before sharing.

```bash
vu --json run image-redact
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `image-split`

**Image Splitter** (stub)

Cut an image into a grid of tiles.

```bash
vu --json run image-split
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `image-to-ascii`

**Image to ASCII Art** (stub)

Text art from an image, plain, Unicode blocks or coloured HTML.

```bash
vu --json run image-to-ascii
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `image-to-base64`

**Image to Base64** (stub)

Encode an image as a Base64 data URI for HTML or CSS.

```bash
vu --json run image-to-base64
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `image-to-ico`

**Image to ICO** (stub)

Convert PNG, JPG or SVG to a multi-size .ico file.

```bash
vu --json run image-to-ico
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `image-transform`

**Rotate, Flip & Crop (Batch)** (stub)

Rotate, flip, crop to a ratio and frame, one image or hundreds.

```bash
vu --json run image-transform
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `image-viewer`

**Image Viewer** (stub)

Zoom, pan and flip through images with the keyboard.

```bash
vu --json run image-viewer
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `image-watermark`

**Image Watermark** (stub)

Stamp text across one or many images.

```bash
vu --json run image-watermark
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `jpg-to-png`

**JPG to PNG** (stub)

Convert JPG images to PNG, one or many.

```bash
vu --json run jpg-to-png
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `jpg-to-webp`

**JPG to WebP** (stub)

Convert JPG images to WebP, one or many.

```bash
vu --json run jpg-to-webp
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `laptop-mockup`

**Laptop Mockup** (stub)

Screenshot on a laptop screen.

```bash
vu --json run laptop-mockup
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `macos-window-frame`

**macOS Window Frame** (stub)

Screenshot in a macOS window with traffic lights.

```bash
vu --json run macos-window-frame
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `meme-generator`

**Meme Generator** (stub)

Classic top and bottom text on any image.

```bash
vu --json run meme-generator
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `mesh-gradient-generator`

**Mesh Gradient Generator** (stub)

Soft, blended multi-color gradients.

```bash
vu --json run mesh-gradient-generator
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `noise-texture-generator`

**Noise Texture Generator** (stub)

Grainy textures as PNG.

```bash
vu --json run noise-texture-generator
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `pattern-generator`

**Pattern Generator** (stub)

Dots, grids, stripes, waves, checks and geometric patterns.

```bash
vu --json run pattern-generator
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `pdf-images`

**Extract PDF Images** (stub)

Save the images embedded inside a PDF.

```bash
vu --json run pdf-images
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `pdf-to-images`

**PDF to Images** (stub)

Render pages to PNG or JPEG at any DPI.

```bash
vu --json run pdf-to-images
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `phone-mockup`

**Phone Mockup** (stub)

Screenshot inside a modern phone frame.

```bash
vu --json run phone-mockup
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `photo-editor`

**Photo Editor** (stub)

Crop, adjust, filter, annotate and layer photos.

```bash
vu --json run photo-editor
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `photo-to-sketch`

**Photo to Pencil Sketch** (stub)

Turn a photo into a pencil drawing.

```bash
vu --json run photo-to-sketch
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `pixel-art-maker`

**Pixelate Image** (stub)

Blocky pixel-art look for the whole image.

```bash
vu --json run pixel-art-maker
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `placeholder-image`

**Placeholder Image Generator** (stub)

Dummy images of any size as PNG, JPG, WebP or SVG.

```bash
vu --json run placeholder-image
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `png-to-jpg`

**PNG to JPG** (stub)

Convert PNG images to JPG, one or many.

```bash
vu --json run png-to-jpg
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `png-to-webp`

**PNG to WebP** (stub)

Convert PNG images to WebP, one or many.

```bash
vu --json run png-to-webp
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `posterize-image`

**Posterize Image** (stub)

Reduce to a few color levels.

```bash
vu --json run posterize-image
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `remove-background`

**Remove Solid Background** (stub)

Make plain or white backgrounds transparent, logos, products, signatures.

```bash
vu --json run remove-background
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `remove-metadata`

**Remove Metadata** (stub)

Strip EXIF and GPS data without re-encoding.

```bash
vu --json run remove-metadata
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `remove-white-background`

**Remove White Background** (stub)

Turn white pixels transparent, including inside letters.

```bash
vu --json run remove-white-background
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `rounded-corners`

**Rounded Corners** (stub)

Round the corners of any image (transparent PNG).

```bash
vu --json run rounded-corners
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `screenshot-stitch-horizontal`

**Stitch Images (Side by Side)** (stub)

Join images left to right.

```bash
vu --json run screenshot-stitch-horizontal
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `screenshot-stitch-vertical`

**Stitch Screenshots (Vertical)** (stub)

Combine screenshots into one long image.

```bash
vu --json run screenshot-stitch-vertical
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `screenshot-studio`

**Screenshot Studio** (stub)

Frame screenshots with backgrounds, shadows and annotations.

```bash
vu --json run screenshot-studio
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `sepia-filter`

**Sepia Filter** (stub)

Warm vintage brown tones.

```bash
vu --json run sepia-filter
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `sharpen-image`

**Sharpen Image** (stub)

Crisper detail.

```bash
vu --json run sharpen-image
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `signature-extractor`

**Signature Extractor** (stub)

Lift a handwritten signature off paper as a transparent PNG.

```bash
vu --json run signature-extractor
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `solarize-image`

**Solarize** (stub)

Partially inverted, surreal tones.

```bash
vu --json run solarize-image
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `sprite-sheet-generator`

**Sprite Sheet Generator** (stub)

Pack icons or frames into one PNG with CSS and JSON.

```bash
vu --json run sprite-sheet-generator
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `svg-to-png`

**SVG to PNG** (stub)

Rasterize SVG at any size.

```bash
vu --json run svg-to-png
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `text-favicon`

**Letter / Emoji Favicon** (stub)

A favicon from a letter, initials or an emoji.

```bash
vu --json run text-favicon
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `threshold-image`

**Black & White Threshold** (stub)

Pure black and white, adjustable cutoff.

```bash
vu --json run threshold-image
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `vignette-effect`

**Vignette** (stub)

Darken the edges to focus attention.

```bash
vu --json run vignette-effect
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `webcam-photo`

**Webcam Photo** (stub)

Take photos with your camera, with a countdown.

```bash
vu --json run webcam-photo
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `webp-to-jpg`

**WebP to JPG** (stub)

Convert WebP images to JPG, one or many.

```bash
vu --json run webp-to-jpg
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `webp-to-png`

**WebP to PNG** (stub)

Convert WebP images to PNG, one or many.

```bash
vu --json run webp-to-png
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.

## `windows-window-frame`

**Windows Window Frame** (stub)

Screenshot in a Windows-style title bar.

```bash
vu --json run windows-window-frame
```

Not implemented yet. With `--json`, the command exits nonzero with `error.code=stub`.
