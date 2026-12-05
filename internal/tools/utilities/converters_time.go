package utilities

import (
	"context"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/praneethravuri/vulcan/internal/registry"
	"github.com/praneethravuri/vulcan/internal/toolutil"
)

func lengthConverter(ctx context.Context, in registry.Input) (registry.Output, error) {
	return unitConvert(in, map[string]float64{"m": 1, "km": 1000, "cm": 0.01, "mm": 0.001, "mi": 1609.344, "yd": 0.9144, "ft": 0.3048, "in": 0.0254})
}
func areaConverter(ctx context.Context, in registry.Input) (registry.Output, error) {
	return unitConvert(in, map[string]float64{"m2": 1, "km2": 1e6, "cm2": 1e-4, "ft2": 0.092903, "acre": 4046.8564224})
}
func volumeConverter(ctx context.Context, in registry.Input) (registry.Output, error) {
	return unitConvert(in, map[string]float64{"l": 1, "ml": 0.001, "m3": 1000, "gal": 3.785411784, "cup": 0.236588})
}
func weightConverter(ctx context.Context, in registry.Input) (registry.Output, error) {
	return unitConvert(in, map[string]float64{"kg": 1, "g": 0.001, "mg": 1e-6, "lb": 0.45359237, "oz": 0.028349523125, "t": 1000})
}
func speedConverter(ctx context.Context, in registry.Input) (registry.Output, error) {
	return unitConvert(in, map[string]float64{"mps": 1, "kph": 1 / 3.6, "mph": 0.44704, "knot": 0.514444})
}
func unitConverter(ctx context.Context, in registry.Input) (registry.Output, error) {
	kind := strings.ToLower(toolutil.Flag(in, "kind", "length"))
	switch kind {
	case "length":
		return lengthConverter(ctx, in)
	case "area":
		return areaConverter(ctx, in)
	case "volume":
		return volumeConverter(ctx, in)
	case "weight", "mass":
		return weightConverter(ctx, in)
	case "speed":
		return speedConverter(ctx, in)
	default:
		return registry.Output{}, fmt.Errorf("unsupported --kind")
	}
}

func unitConvert(in registry.Input, table map[string]float64) (registry.Output, error) {
	from := strings.ToLower(toolutil.Flag(in, "from", ""))
	to := strings.ToLower(toolutil.Flag(in, "to", ""))
	if from == "" || to == "" {
		return registry.Output{}, fmt.Errorf("--from and --to required")
	}
	fv, ok1 := table[from]
	tv, ok2 := table[to]
	if !ok1 || !ok2 {
		return registry.Output{}, fmt.Errorf("unknown unit")
	}
	val, err := parseFloatFlag(in, "value", 0)
	if err != nil {
		s, err2 := toolutil.ReadText(in)
		if err2 != nil {
			return registry.Output{}, err
		}
		val, err = strconv.ParseFloat(strings.TrimSpace(s), 64)
		if err != nil {
			return registry.Output{}, err
		}
	}
	base := val * fv
	out := base / tv
	return numOut(fmt.Sprintf("%g %s = %g %s", val, from, out, to), out, map[string]any{"from": from, "to": to})
}

func addDays(ctx context.Context, in registry.Input) (registry.Output, error) {
	days, _ := strconv.Atoi(toolutil.Flag(in, "days", "1"))
	base := time.Now().UTC()
	if v := toolutil.Flag(in, "date", ""); v != "" {
		t, err := time.Parse("2006-01-02", v)
		if err != nil {
			return registry.Output{}, err
		}
		base = t
	}
	out := base.AddDate(0, 0, days).Format("2006-01-02")
	return registry.Output{Stdout: out + "\n", ContentType: "text/plain"}, nil
}

func dateDifference(ctx context.Context, in registry.Input) (registry.Output, error) {
	a := toolutil.Flag(in, "from", "")
	b := toolutil.Flag(in, "to", "")
	if a == "" || b == "" {
		return registry.Output{}, fmt.Errorf("--from and --to required (YYYY-MM-DD)")
	}
	ta, err := time.Parse("2006-01-02", a)
	if err != nil {
		return registry.Output{}, err
	}
	tb, err := time.Parse("2006-01-02", b)
	if err != nil {
		return registry.Output{}, err
	}
	days := int(math.Round(tb.Sub(ta).Hours() / 24))
	return registry.Output{Stdout: fmt.Sprintf("days=%d\n", days), ContentType: "text/plain", Meta: map[string]any{"days": days}}, nil
}

func ageCalculator(ctx context.Context, in registry.Input) (registry.Output, error) {
	dob := toolutil.Flag(in, "dob", "")
	if dob == "" {
		s, err := toolutil.ReadText(in)
		if err != nil {
			return registry.Output{}, fmt.Errorf("--dob required")
		}
		dob = strings.TrimSpace(s)
	}
	t, err := time.Parse("2006-01-02", dob)
	if err != nil {
		return registry.Output{}, err
	}
	now := time.Now().UTC()
	years := now.Year() - t.Year()
	if now.YearDay() < t.YearDay() {
		years--
	}
	return registry.Output{Stdout: fmt.Sprintf("age=%d\n", years), ContentType: "text/plain", Meta: map[string]any{"age": years}}, nil
}

func durationCalculator(ctx context.Context, in registry.Input) (registry.Output, error) {
	a := toolutil.Flag(in, "from", "")
	b := toolutil.Flag(in, "to", "")
	ta, err := time.Parse(time.RFC3339, a)
	if err != nil {
		return registry.Output{}, err
	}
	tb, err := time.Parse(time.RFC3339, b)
	if err != nil {
		return registry.Output{}, err
	}
	d := tb.Sub(ta)
	return registry.Output{Stdout: d.String() + "\n", ContentType: "text/plain", Meta: map[string]any{"seconds": d.Seconds()}}, nil
}

func relativeTime(ctx context.Context, in registry.Input) (registry.Output, error) {
	s := toolutil.Flag(in, "time", "")
	if s == "" {
		txt, err := toolutil.ReadText(in)
		if err != nil {
			return registry.Output{}, err
		}
		s = strings.TrimSpace(txt)
	}
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		t, err = time.Parse("2006-01-02", s)
		if err != nil {
			return registry.Output{}, err
		}
	}
	d := time.Since(t)
	abs := d
	if abs < 0 {
		abs = -abs
	}
	var label string
	switch {
	case abs < time.Minute:
		label = fmt.Sprintf("%d seconds", int(abs.Seconds()))
	case abs < time.Hour:
		label = fmt.Sprintf("%d minutes", int(abs.Minutes()))
	case abs < 24*time.Hour:
		label = fmt.Sprintf("%d hours", int(abs.Hours()))
	default:
		label = fmt.Sprintf("%d days", int(abs.Hours()/24))
	}
	if d >= 0 {
		label += " ago"
	} else {
		label = "in " + label
	}
	return registry.Output{Stdout: label + "\n", ContentType: "text/plain"}, nil
}

func timezoneConverter(ctx context.Context, in registry.Input) (registry.Output, error) {
	from := toolutil.Flag(in, "from", "UTC")
	to := toolutil.Flag(in, "to", "America/Chicago")
	s := toolutil.Flag(in, "time", "")
	if s == "" {
		txt, err := toolutil.ReadText(in)
		if err != nil {
			s = time.Now().UTC().Format(time.RFC3339)
		} else {
			s = strings.TrimSpace(txt)
		}
	}
	locFrom, err := time.LoadLocation(from)
	if err != nil {
		return registry.Output{}, err
	}
	locTo, err := time.LoadLocation(to)
	if err != nil {
		return registry.Output{}, err
	}
	t, err := time.ParseInLocation(time.RFC3339, s, locFrom)
	if err != nil {
		t, err = time.ParseInLocation("2006-01-02 15:04:05", s, locFrom)
		if err != nil {
			return registry.Output{}, err
		}
	}
	out := t.In(locTo).Format(time.RFC3339)
	return registry.Output{Stdout: out + "\n", ContentType: "text/plain"}, nil
}

func iso8601Formatter(ctx context.Context, in registry.Input) (registry.Output, error) {
	s, err := toolutil.ReadText(in)
	if err != nil {
		return registry.Output{Stdout: time.Now().UTC().Format(time.RFC3339) + "\n", ContentType: "text/plain"}, nil
	}
	t, err := time.Parse(time.RFC3339, strings.TrimSpace(s))
	if err != nil {
		t, err = time.Parse("2006-01-02", strings.TrimSpace(s))
		if err != nil {
			return registry.Output{}, err
		}
	}
	return registry.Output{Stdout: t.UTC().Format(time.RFC3339) + "\n", ContentType: "text/plain"}, nil
}

func weekNumber(ctx context.Context, in registry.Input) (registry.Output, error) {
	t := time.Now().UTC()
	if v := toolutil.Flag(in, "date", ""); v != "" {
		parsed, err := time.Parse("2006-01-02", v)
		if err != nil {
			return registry.Output{}, err
		}
		t = parsed
	}
	y, w := t.ISOWeek()
	return registry.Output{Stdout: fmt.Sprintf("year=%d\nweek=%d\n", y, w), ContentType: "text/plain", Meta: map[string]any{"year": y, "week": w}}, nil
}

func workingDays(ctx context.Context, in registry.Input) (registry.Output, error) {
	a := toolutil.Flag(in, "from", "")
	b := toolutil.Flag(in, "to", "")
	ta, err := time.Parse("2006-01-02", a)
	if err != nil {
		return registry.Output{}, err
	}
	tb, err := time.Parse("2006-01-02", b)
	if err != nil {
		return registry.Output{}, err
	}
	if tb.Before(ta) {
		ta, tb = tb, ta
	}
	n := 0
	for d := ta; !d.After(tb); d = d.AddDate(0, 0, 1) {
		if wd := d.Weekday(); wd != time.Saturday && wd != time.Sunday {
			n++
		}
	}
	return registry.Output{Stdout: fmt.Sprintf("working_days=%d\n", n), ContentType: "text/plain", Meta: map[string]any{"working_days": n}}, nil
}

func worldClock(ctx context.Context, in registry.Input) (registry.Output, error) {
	zones := toolutil.Flag(in, "zones", "UTC,America/Chicago,Europe/London,Asia/Tokyo")
	var lines []string
	now := time.Now().UTC()
	for _, z := range strings.Split(zones, ",") {
		z = strings.TrimSpace(z)
		loc, err := time.LoadLocation(z)
		if err != nil {
			lines = append(lines, z+"\terror")
			continue
		}
		lines = append(lines, z+"\t"+now.In(loc).Format(time.RFC3339))
	}
	return registry.Output{Stdout: strings.Join(lines, "\n") + "\n", ContentType: "text/plain"}, nil
}

func timeCalculator(ctx context.Context, in registry.Input) (registry.Output, error) {
	a := toolutil.Flag(in, "a", "01:00:00")
	b := toolutil.Flag(in, "b", "00:30:00")
	op := toolutil.Flag(in, "op", "add")
	da, err := parseHMS(a)
	if err != nil {
		return registry.Output{}, err
	}
	db, err := parseHMS(b)
	if err != nil {
		return registry.Output{}, err
	}
	var res time.Duration
	if op == "sub" {
		res = da - db
	} else {
		res = da + db
	}
	if res < 0 {
		res = -res
	}
	h := int(res.Hours())
	m := int(res.Minutes()) % 60
	s := int(res.Seconds()) % 60
	return registry.Output{Stdout: fmt.Sprintf("%02d:%02d:%02d\n", h, m, s), ContentType: "text/plain"}, nil
}

func parseHMS(s string) (time.Duration, error) {
	parts := strings.Split(s, ":")
	if len(parts) != 3 {
		return 0, fmt.Errorf("need HH:MM:SS")
	}
	h, _ := strconv.Atoi(parts[0])
	m, _ := strconv.Atoi(parts[1])
	sec, _ := strconv.Atoi(parts[2])
	return time.Duration(h)*time.Hour + time.Duration(m)*time.Minute + time.Duration(sec)*time.Second, nil
}

func countdownTimer(ctx context.Context, in registry.Input) (registry.Output, error) {
	secs, _ := strconv.Atoi(toolutil.Flag(in, "seconds", "60"))
	return registry.Output{Stdout: fmt.Sprintf("countdown_seconds=%d\n", secs), ContentType: "text/plain", Meta: map[string]any{"seconds": secs}}, nil
}
func timer(ctx context.Context, in registry.Input) (registry.Output, error) {
	return countdownTimer(ctx, in)
}
func stopwatch(ctx context.Context, in registry.Input) (registry.Output, error) {
	return registry.Output{Stdout: "stopwatch_ready\n", ContentType: "text/plain"}, nil
}
func pomodoroTimer(ctx context.Context, in registry.Input) (registry.Output, error) {
	work, _ := strconv.Atoi(toolutil.Flag(in, "work", "25"))
	brk, _ := strconv.Atoi(toolutil.Flag(in, "break", "5"))
	return registry.Output{Stdout: fmt.Sprintf("work_minutes=%d\nbreak_minutes=%d\n", work, brk), ContentType: "text/plain"}, nil
}
func metronome(ctx context.Context, in registry.Input) (registry.Output, error) {
	bpm, _ := strconv.Atoi(toolutil.Flag(in, "bpm", "120"))
	interval := 60.0 / float64(bpm)
	return registry.Output{Stdout: fmt.Sprintf("bpm=%d\ninterval_seconds=%g\n", bpm, interval), ContentType: "text/plain"}, nil
}

func resolutionCalculator(ctx context.Context, in registry.Input) (registry.Output, error) {
	w, _ := strconv.Atoi(toolutil.Flag(in, "width", "1920"))
	h, _ := strconv.Atoi(toolutil.Flag(in, "height", "1080"))
	g := int(gcd(int64(w), int64(h)))
	return registry.Output{Stdout: fmt.Sprintf("pixels=%d\naspect=%d:%d\n", w*h, w/g, h/g), ContentType: "text/plain"}, nil
}
