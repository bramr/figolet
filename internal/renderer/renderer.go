package renderer

import (
	"fmt"
	"math/rand"
	"sort"
	"strings"
	"time"

	figure "github.com/common-nighthawk/go-figure"

	"github.com/bramr/figolet/internal/colors"
)

// Options holds configuration for rendering text.
type Options struct {
	Font  string
	Color string
}

// Render converts text to ASCII art using the specified font and color.
// Handles multi-line input by rendering each line separately.
func Render(text string, opts Options) (string, error) {
	lines := strings.Split(text, "\n")
	var results []string

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		myFigure := figure.NewFigure(line, opts.Font, true)
		output := myFigure.String()

		if opts.Color != "" {
			colored, err := colors.Apply(output, opts.Color)
			if err != nil {
				return "", err
			}
			output = colored
		}

		results = append(results, output)
	}

	return strings.Join(results, "\n"), nil
}

// AvailableFonts returns a sorted list of all available font names.
func AvailableFonts() []string {
	assets := figure.AssetNames()
	fonts := make([]string, 0, len(assets))
	for _, asset := range assets {
		// Strip "fonts/" prefix and ".flf" extension
		name := strings.TrimPrefix(asset, "fonts/")
		name = strings.TrimSuffix(name, ".flf")
		fonts = append(fonts, name)
	}
	sort.Strings(fonts)
	return fonts
}

// PrintFonts prints all available fonts to stdout.
func PrintFonts() {
	fonts := AvailableFonts()
	fmt.Println("Available fonts:")
	fmt.Println()
	for i, font := range fonts {
		fmt.Printf("  %2d. %s\n", i+1, font)
	}
	fmt.Printf("\nTotal: %d fonts\n", len(fonts))
}

// DemoFonts renders sample text in every available font with random colors.
func DemoFonts() {
	rand.Seed(time.Now().UnixNano())
	fonts := AvailableFonts()
	colorNames := colors.Names()
	demoText := "Hello World"

	fmt.Println("Font demo - all fonts in random colors")
	fmt.Println("======================================")
	fmt.Println()

	for _, font := range fonts {
		colorName := colorNames[rand.Intn(len(colorNames))]
		output, err := Render(demoText, Options{Font: font, Color: colorName})
		if err != nil {
			fmt.Printf("Error rendering font '%s': %v\n", font, err)
			continue
		}
		fmt.Printf("--- %s (%s) ---\n", font, colorName)
		fmt.Println(output)
		fmt.Println()
	}
}
