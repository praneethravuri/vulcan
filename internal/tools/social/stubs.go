package social

import (
	"context"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

func captionFormatter(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	lines := strings.Split(strings.TrimSpace(s), "\n")
	for i, line := range lines {
		lines[i] = strings.TrimSpace(line)
	}
	return registry.Output{Stdout: strings.Join(lines, "\n") + "\n", ContentType: "text/plain"}, nil
}

func hashtagFormatter(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	var tags []string
	for _, part := range strings.Fields(s) {
		part = strings.TrimPrefix(part, "#")
		if part == "" {
			continue
		}
		tags = append(tags, "#"+strings.ToLower(part))
	}
	return registry.Output{Stdout: strings.Join(tags, " ") + "\n", ContentType: "text/plain"}, nil
}

func lineBreakFormatter(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	width, _ := strconv.Atoi(toolutil.Flag(in, "width", "40"))
	words := strings.Fields(s)
	var lines []string
	var cur string
	for _, w := range words {
		if cur == "" {
			cur = w
			continue
		}
		if len(cur)+1+len(w) > width {
			lines = append(lines, cur)
			cur = w
		} else {
			cur += " " + w
		}
	}
	if cur != "" {
		lines = append(lines, cur)
	}
	return registry.Output{Stdout: strings.Join(lines, "\n") + "\n", ContentType: "text/plain"}, nil
}

func threadSplitter(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	limit, _ := strconv.Atoi(toolutil.Flag(in, "limit", "280"))
	words := strings.Fields(s)
	var posts []string
	var cur string
	for _, w := range words {
		next := w
		if cur != "" {
			next = cur + " " + w
		}
		if utf8.RuneCountInString(next) > limit {
			if cur != "" {
				posts = append(posts, cur)
			}
			cur = w
		} else {
			cur = next
		}
	}
	if cur != "" {
		posts = append(posts, cur)
	}
	var b strings.Builder
	for i, p := range posts {
		fmt.Fprintf(&b, "%d/%d\n%s\n\n", i+1, len(posts), p)
	}
	return registry.Output{Stdout: b.String(), ContentType: "text/plain", Meta: map[string]any{"posts": len(posts)}}, nil
}

func socialCharacterCounter(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{}, err
	}
	n := utf8.RuneCountInString(s)
	return registry.Output{Stdout: fmt.Sprintf("characters=%d\n", n), ContentType: "text/plain", Meta: map[string]any{"characters": n}}, nil
}

func socialImageMaker(ctx context.Context, in registry.Input) (registry.Output, error) {
	return solid(in, 1200, 630, color.RGBA{R: 25, G: 25, B: 35, A: 255})
}
func socialImageResizer(ctx context.Context, in registry.Input) (registry.Output, error) {
	return socialImageMaker(ctx, in)
}
func profilePictureMaker(ctx context.Context, in registry.Input) (registry.Output, error) {
	return solid(in, 512, 512, color.RGBA{R: 40, G: 40, B: 50, A: 255})
}
func instagramPostImage(ctx context.Context, in registry.Input) (registry.Output, error) {
	return solid(in, 1080, 1080, color.RGBA{R: 30, G: 30, B: 40, A: 255})
}
func instagramStoryImage(ctx context.Context, in registry.Input) (registry.Output, error) {
	return solid(in, 1080, 1920, color.RGBA{R: 30, G: 30, B: 40, A: 255})
}
func linkedinBannerImage(ctx context.Context, in registry.Input) (registry.Output, error) {
	return solid(in, 1584, 396, color.RGBA{R: 10, G: 102, B: 194, A: 255})
}
func linkedinPostImage(ctx context.Context, in registry.Input) (registry.Output, error) {
	return solid(in, 1200, 627, color.RGBA{R: 10, G: 102, B: 194, A: 255})
}
func xHeaderImage(ctx context.Context, in registry.Input) (registry.Output, error) {
	return solid(in, 1500, 500, color.RGBA{R: 0, G: 0, B: 0, A: 255})
}
func xPostImage(ctx context.Context, in registry.Input) (registry.Output, error) {
	return solid(in, 1200, 675, color.RGBA{R: 0, G: 0, B: 0, A: 255})
}
func youtubeBannerImage(ctx context.Context, in registry.Input) (registry.Output, error) {
	return solid(in, 2560, 1440, color.RGBA{R: 200, G: 0, B: 0, A: 255})
}
func youtubeThumbnailImage(ctx context.Context, in registry.Input) (registry.Output, error) {
	return solid(in, 1280, 720, color.RGBA{R: 200, G: 0, B: 0, A: 255})
}

func solid(in registry.Input, w, h int, c color.Color) (registry.Output, error) {
	if v := toolutil.Flag(in, "width", ""); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			w = n
		}
	}
	if v := toolutil.Flag(in, "height", ""); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			h = n
		}
	}
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, c)
		}
	}
	buf := &bbuf{}
	if err := png.Encode(buf, img); err != nil {
		return registry.Output{}, err
	}
	return toolutil.EmitBytes(in, buf.b, "image/png", map[string]any{"width": w, "height": h})
}

type bbuf struct{ b []byte }

func (b *bbuf) Write(p []byte) (int, error) {
	b.b = append(b.b, p...)
	return len(p), nil
}
