package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/bramr/figolet/internal/colors"
	"github.com/bramr/figolet/internal/renderer"
)

func usage() {
	fmt.Fprintf(os.Stderr, "Usage: %s [options] <text>\n", os.Args[0])
	fmt.Fprintf(os.Stderr, "       %s [options] < input.txt\n\n", os.Args[0])
	fmt.Fprintf(os.Stderr, "Options:\n")
	flag.PrintDefaults()
	fmt.Fprintf(os.Stderr, "\nColors: %s\n", strings.Join(colors.Names(), ", "))
	fmt.Fprintf(os.Stderr, "\nExamples:\n")
	fmt.Fprintf(os.Stderr, "  %s hello\n", os.Args[0])
	fmt.Fprintf(os.Stderr, "  %s -font slant -color cyan hello\n", os.Args[0])
	fmt.Fprintf(os.Stderr, "  echo hello | %s\n", os.Args[0])
	fmt.Fprintf(os.Stderr, "  %s -list-fonts\n", os.Args[0])
	fmt.Fprintf(os.Stderr, "  %s -demo-fonts\n", os.Args[0])
}

// MaxInputSize limits stdin reads to prevent memory exhaustion (1 MB).
const MaxInputSize = 1 << 20

func main() {
	fontName := flag.String("font", "standard", "Font to use (default: standard)")
	colorName := flag.String("color", "", "Text color")
	listFonts := flag.Bool("list-fonts", false, "List all available fonts and exit")
	demoFonts := flag.Bool("demo-fonts", false, "Demo all fonts with random colors and exit")
	flag.Usage = usage
	flag.Parse()

	if *listFonts {
		renderer.PrintFonts()
		return
	}

	if *demoFonts {
		renderer.DemoFonts()
		return
	}

	var text string

	if flag.NArg() > 0 {
		// Text from command-line arguments
		text = strings.Join(flag.Args(), " ")
	} else {
		// Check if stdin has data (not a terminal)
		stat, _ := os.Stdin.Stat()
		if (stat.Mode() & os.ModeCharDevice) == 0 {
			// Read from stdin (limited to prevent memory exhaustion)
			data, err := io.ReadAll(io.LimitReader(os.Stdin, MaxInputSize))
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error reading stdin: %v\n", err)
				os.Exit(1)
			}
			text = strings.TrimSpace(string(data))
		}

		if text == "" {
			usage()
			os.Exit(1)
		}
	}

	output, err := renderer.Render(text, renderer.Options{
		Font:  *fontName,
		Color: *colorName,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	fmt.Println(output)
}
