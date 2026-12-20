package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/bramr/figolet/internal/colors"
	"github.com/bramr/figolet/internal/renderer"
)

func usage() {
	fmt.Fprintf(os.Stderr, "Usage: %s [options] <text>\n\n", os.Args[0])
	fmt.Fprintf(os.Stderr, "Options:\n")
	flag.PrintDefaults()
	fmt.Fprintf(os.Stderr, "\nColors: %s\n", strings.Join(colors.Names(), ", "))
	fmt.Fprintf(os.Stderr, "\nExamples:\n")
	fmt.Fprintf(os.Stderr, "  %s hello\n", os.Args[0])
	fmt.Fprintf(os.Stderr, "  %s -font slant -color cyan hello\n", os.Args[0])
	fmt.Fprintf(os.Stderr, "  %s -list-fonts\n", os.Args[0])
	fmt.Fprintf(os.Stderr, "  %s -demo-fonts\n", os.Args[0])
}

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

	if flag.NArg() == 0 {
		usage()
		os.Exit(1)
	}

	text := strings.Join(flag.Args(), " ")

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
