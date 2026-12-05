# Images

Resize, convert, and inspect images with Go's image packages.

45 tools.

## Contents

- [`blur-image`](#blur-image)
- [`bmp-to-png`](#bmp-to-png)
- [`circle-crop`](#circle-crop)
- [`color-extractor`](#color-extractor)
- [`emboss-image`](#emboss-image)
- [`film-grain`](#film-grain)
- [`gamma-correction`](#gamma-correction)
- [`gif-frames`](#gif-frames)
- [`gif-maker`](#gif-maker)
- [`gif-to-png`](#gif-to-png)
- [`grayscale-image`](#grayscale-image)
- [`green-screen-remover`](#green-screen-remover)
- [`image-border`](#image-border)
- [`image-color-blindness`](#image-color-blindness)
- [`image-combine`](#image-combine)
- [`image-compare`](#image-compare)
- [`image-compress`](#image-compress)
- [`image-convert`](#image-convert)
- [`image-crop`](#image-crop)
- [`image-dimensions`](#image-dimensions)
- [`image-flip`](#image-flip)
- [`image-metadata`](#image-metadata)
- [`image-orient`](#image-orient)
- [`image-pixelate`](#image-pixelate)
- [`image-resize`](#image-resize)
- [`image-rotate`](#image-rotate)
- [`image-split`](#image-split)
- [`image-to-ascii`](#image-to-ascii)
- [`image-to-base64`](#image-to-base64)
- [`images-to-pdf`](#images-to-pdf)
- [`invert-image`](#invert-image)
- [`jpg-to-png`](#jpg-to-png)
- [`png-to-jpg`](#png-to-jpg)
- [`posterize-image`](#posterize-image)
- [`remove-metadata`](#remove-metadata)
- [`remove-white-background`](#remove-white-background)
- [`rounded-corners`](#rounded-corners)
- [`screenshot-stitch-vertical`](#screenshot-stitch-vertical)
- [`sepia-filter`](#sepia-filter)
- [`sharpen-image`](#sharpen-image)
- [`solarize-image`](#solarize-image)
- [`threshold-image`](#threshold-image)
- [`vignette-effect`](#vignette-effect)
- [`webp-to-jpg`](#webp-to-jpg)
- [`webp-to-png`](#webp-to-png)

## `blur-image`

**Blur Image**

Blur a whole image (for backgrounds).

```bash
vu run blur-image
```

## `bmp-to-png`

**BMP to PNG**

Convert BMP images to PNG, one or many.

```bash
vu run bmp-to-png
```

## `circle-crop`

**Circle Crop**

Crop to a circle, for avatars and profile photos.

```bash
vu run circle-crop
```

## `color-extractor`

**Color Extractor**

Pull the dominant colors out of an image.

```bash
vu run color-extractor
```

## `emboss-image`

**Emboss Effect**

Raised relief look.

```bash
vu run emboss-image
```

## `film-grain`

**Film Grain**

Add analog grain and noise.

```bash
vu run film-grain
```

## `gamma-correction`

**Gamma Correction**

Brighten or darken midtones.

```bash
vu run gamma-correction
```

## `gif-frames`

**GIF Frame Extractor**

Split an animated GIF into individual frames.

```bash
vu run gif-frames --in anim.gif --out ./frames
```

## `gif-maker`

**GIF Maker**

Animated GIFs from a sequence of images.

```bash
vu run gif-maker --delay 100 --out out.gif frame1.png frame2.png
```

## `gif-to-png`

**GIF to PNG**

Convert GIF images to PNG, one or many.

```bash
vu run gif-to-png
```

## `grayscale-image`

**Grayscale Image**

Convert a photo to black and white.

```bash
vu run grayscale-image --in photo.png --out gray.png
```

## `green-screen-remover`

**Green Screen Remover**

Chroma-key green or blue backgrounds with spill suppression.

```bash
vu run green-screen-remover
```

## `image-border`

**Add Border & Frame**

Borders, padding, shadows and a background around photos.

```bash
vu run image-border
```

## `image-color-blindness`

**Color Blindness Check (Image)**

Preview a screenshot or chart under four types of color blindness.

```bash
vu run image-color-blindness
```

## `image-combine`

**Image Combiner**

Join images side by side or stacked.

```bash
vu run image-combine
```

## `image-compare`

**Image Compare**

Compare two images with a slider or difference view.

```bash
vu run image-compare
```

## `image-compress`

**Image Compressor**

Make images smaller with a live quality preview.

```bash
vu run image-compress --in photo.png --out small.jpg --quality 70
```

## `image-convert`

**Image Converter**

Convert between PNG, JPEG, WebP and AVIF.

```bash
vu run image-convert --in photo.png --out photo.jpg --format jpeg --quality 85
```

## `image-crop`

**Image Cropper**

Crop to any aspect ratio, then export.

```bash
vu run image-crop --in photo.png --out out.png --x 0 --y 0 --width 100 --height 100
```

## `image-dimensions`

**Image Dimensions**

Width, height, aspect ratio and megapixels.

```bash
vu run image-dimensions --in photo.png
```

## `image-flip`

**Image Flipper**

Mirror an image horizontally or vertically.

```bash
vu run image-flip --in photo.png --out out.png --direction h
```

## `image-metadata`

**Image Metadata**

Inspect EXIF, camera, GPS and dimensions.

```bash
vu run image-metadata
```

## `image-orient`

**Image Orient**

Apply EXIF orientation so pixels and metadata agree.

```bash
vu run image-orient
```

## `image-pixelate`

**Pixelate**

Pixelate selected areas of an image.

```bash
vu run image-pixelate
```

## `image-resize`

**Image Resizer**

Resize by pixels or percentage with aspect lock.

```bash
vu run image-resize --in photo.png --out out.png --width 200 --height 200
```

## `image-rotate`

**Image Rotator**

Rotate, flip and straighten images.

```bash
vu run image-rotate --in photo.png --out out.png --angle 90
```

## `image-split`

**Image Splitter**

Cut an image into a grid of tiles.

```bash
vu run image-split
```

## `image-to-ascii`

**Image to ASCII Art**

Text art from an image, plain, Unicode blocks or coloured HTML.

```bash
vu run image-to-ascii
```

## `image-to-base64`

**Image to Base64**

Encode an image as a Base64 data URI for HTML or CSS.

```bash
vu run image-to-base64
```

## `images-to-pdf`

**Images to PDF**

Combine images into a single PDF.

```bash
vu run images-to-pdf --in photo.png --out pages.pdf
```

## `invert-image`

**Invert Colors**

Negative of an image.

```bash
vu run invert-image --in photo.png --out inv.png
```

## `jpg-to-png`

**JPG to PNG**

Convert JPG images to PNG, one or many.

```bash
vu run jpg-to-png
```

## `png-to-jpg`

**PNG to JPG**

Convert PNG images to JPG, one or many.

```bash
vu run png-to-jpg
```

## `posterize-image`

**Posterize Image**

Reduce to a few color levels.

```bash
vu run posterize-image
```

## `remove-metadata`

**Remove Metadata**

Strip EXIF and GPS data without re-encoding.

```bash
vu run remove-metadata
```

## `remove-white-background`

**Remove White Background**

Turn white pixels transparent, including inside letters.

```bash
vu run remove-white-background
```

## `rounded-corners`

**Rounded Corners**

Round the corners of any image (transparent PNG).

```bash
vu run rounded-corners
```

## `screenshot-stitch-vertical`

**Stitch Screenshots (Vertical)**

Combine screenshots into one long image.

```bash
vu run screenshot-stitch-vertical
```

## `sepia-filter`

**Sepia Filter**

Warm vintage brown tones.

```bash
vu run sepia-filter
```

## `sharpen-image`

**Sharpen Image**

Crisper detail.

```bash
vu run sharpen-image
```

## `solarize-image`

**Solarize**

Partially inverted, surreal tones.

```bash
vu run solarize-image
```

## `threshold-image`

**Black & White Threshold**

Pure black and white, adjustable cutoff.

```bash
vu run threshold-image
```

## `vignette-effect`

**Vignette**

Darken the edges to focus attention.

```bash
vu run vignette-effect
```

## `webp-to-jpg`

**WebP to JPG**

Convert WebP images to JPG, one or many.

```bash
vu run webp-to-jpg
```

## `webp-to-png`

**WebP to PNG**

Convert WebP images to PNG, one or many.

```bash
vu run webp-to-png
```
