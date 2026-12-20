package colors

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// ANSI escape codes for colors
const (
	Reset   = "\033[0m"
	Red     = "\033[31m"
	Green   = "\033[32m"
	Yellow  = "\033[33m"
	Blue    = "\033[34m"
	Magenta = "\033[35m"
	Cyan    = "\033[36m"
	White   = "\033[37m"
)

var colorMap = map[string]string{
	"red":     Red,
	"green":   Green,
	"yellow":  Yellow,
	"blue":    Blue,
	"magenta": Magenta,
	"cyan":    Cyan,
	"white":   White,
}

// Get returns the ANSI code for a color name, or empty string if not found.
func Get(name string) (string, bool) {
	code, ok := colorMap[strings.ToLower(name)]
	return code, ok
}

// Names returns a sorted list of available color names, including rainbow.
func Names() []string {
	names := make([]string, 0, len(colorMap)+1)
	for name := range colorMap {
		names = append(names, name)
	}
	names = append(names, "rainbow")
	sort.Strings(names)
	return names
}

// Apply wraps text with the given color and reset code.
func Apply(text, colorName string) (string, error) {
	if strings.ToLower(colorName) == "rainbow" {
		return ApplyRainbow(text), nil
	}
	code, ok := Get(colorName)
	if !ok {
		return "", &UnknownColorError{Name: colorName}
	}
	return code + text + Reset, nil
}

// ApplyRainbow applies a lolcat-style rainbow gradient to text.
// Each character gets a color based on its position, cycling through hues.
func ApplyRainbow(text string) string {
	var result strings.Builder
	runes := []rune(text)
	for i, ch := range runes {
		if ch == '\n' {
			result.WriteRune(ch)
			continue
		}
		// Calculate hue: cycle through 0-360 degrees
		// Shift slowly so colors change gradually across text
		hue := float64(i) * 3.0
		hue = math.Mod(hue, 360.0)
		r, g, b := hslToRgb(hue, 1.0, 0.5)
		fmt.Fprintf(&result, "\033[38;2;%d;%d;%dm%c", r, g, b, ch)
	}
	result.WriteString(Reset)
	return result.String()
}

// hslToRgb converts HSL color values to RGB.
// h: hue (0-360), s: saturation (0-1), l: lightness (0-1)
func hslToRgb(h, s, l float64) (int, int, int) {
	if s == 0 {
		v := int(l * 255)
		return v, v, v
	}

	var q float64
	if l < 0.5 {
		q = l * (1 + s)
	} else {
		q = l + s - l*s
	}
	p := 2*l - q

	r := hueToRgb(p, q, h/360.0+1.0/3.0)
	g := hueToRgb(p, q, h/360.0)
	b := hueToRgb(p, q, h/360.0-1.0/3.0)

	return int(r * 255), int(g * 255), int(b * 255)
}

// hueToRgb helper for HSL to RGB conversion.
func hueToRgb(p, q, t float64) float64 {
	if t < 0 {
		t += 1
	}
	if t > 1 {
		t -= 1
	}
	if t < 1.0/6.0 {
		return p + (q-p)*6*t
	}
	if t < 0.5 {
		return q
	}
	if t < 2.0/3.0 {
		return p + (q-p)*(2.0/3.0-t)*6
	}
	return p
}

// UnknownColorError is returned when an invalid color name is provided.
type UnknownColorError struct {
	Name string
}

func (e *UnknownColorError) Error() string {
	return "unknown color: " + e.Name
}
