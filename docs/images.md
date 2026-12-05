# Images

Resize, convert, and inspect images with Go's image packages.

12 tools.

## Contents

- [`gif-frames`](#gif-frames)
- [`gif-maker`](#gif-maker)
- [`grayscale-image`](#grayscale-image)
- [`image-compress`](#image-compress)
- [`image-convert`](#image-convert)
- [`image-crop`](#image-crop)
- [`image-dimensions`](#image-dimensions)
- [`image-flip`](#image-flip)
- [`image-resize`](#image-resize)
- [`image-rotate`](#image-rotate)
- [`images-to-pdf`](#images-to-pdf)
- [`invert-image`](#invert-image)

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

## `grayscale-image`

**Grayscale Image**

Convert a photo to black and white.

```bash
vu run grayscale-image --in photo.png --out gray.png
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
