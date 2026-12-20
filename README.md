# Figolet

A Go implementation of [figlet](http://www.figlet.org/) - ASCII art text banner generator.

Render text as ASCII art using 149 different fonts with optional ANSI colors.

## Features

- **149 fonts** - from classic `standard` to fancy `starwars`, `doom`, `cosmic`, and more
- **8 colors** - red, green, yellow, blue, magenta, cyan, white, rainbow (lolcat-style)
- **Font demo mode** - showcase all fonts in random colors
- **Font listing** - see all available fonts
- **Stdin support** - pipe text from other commands or files

## Installation

```bash
go install github.com/bramr/figolet@latest
```

Or build from source:

```bash
go build -o figolet
```

## Verifying Checksums

Pre-built binaries are available on the [releases page](https://github.com/bramr/figolet/releases). Each binary comes with a `.sha256` checksum file.

Download the binary and its checksum, then verify:

```bash
# Download binary and checksum
curl -LO https://github.com/bramr/figolet/releases/download/v0.1.0/figolet-linux-amd64
curl -LO https://github.com/bramr/figolet/releases/download/v0.1.0/figolet-linux-amd64.sha256

# Verify
sha256sum -c figolet-linux-amd64.sha256
```

## Usage

```bash
# Basic usage
figolet hello

# With a specific font
figolet -font slant hello

# With color
figolet -color cyan hello

# With rainbow (sorta lolcat-style)
figolet -color rainbow hello

# Combine font and color
figolet -font big -color magenta "Hello World"

# List all available fonts
figolet -list-fonts

# Demo all fonts with random colors
figolet -demo-fonts

# Pipe input from stdin
echo hello | figolet
printf "line1\nline2\n" | figolet -font slant
cat input.txt | figolet -color rainbow
```

## Options

| Flag | Description |
|------|-------------|
| `-font` | Font to use (default: `standard`) |
| `-color` | Text color: red, green, yellow, blue, magenta, cyan, white, rainbow |
| `-list-fonts` | List all available fonts and exit |
| `-demo-fonts` | Demo all fonts with random colors and exit |
| `-h` | Show help |

## Examples

```bash
# Standard font
$ figolet hello
  _              _   _
 | |__     ___  | | | |   ___
 | '_ \   / _ \ | | | |  / _ \
 | | | | |  __/ | | | | | (_) |
 |_| |_|  \___| |_| |_|  \___/

# Slant font with cyan color
$ figolet -font slant -color cyan hello
    __            __    __
   / /_   ___    / /   / /  ____
  / __ \ / _ \  / /   / /  / __ \
 / / / //  __/ / /   / /  / /_/ /
/_/ /_/ \___/ /_/   /_/   \____/
```

## Available Fonts

Run `figolet -list-fonts` to see all 149 fonts, including:

- **Classic**: standard, big, small, mini, slant, script, shadow
- **Style**: banner, block, bubble, digital, chunky, colossal
- **Fun**: starwars, doom, cosmic, gothic, graffiti, hollywood
- **Decorative**: isometric, epic, fender, larry3d, puffy, rectangles

## Project Structure

```
figolet/
├── main.go                      # CLI entry point
├── internal/
│   ├── colors/
│   │   └── colors.go            # Color definitions & utilities
│   └── renderer/
│       └── renderer.go          # Rendering logic & font listing
├── go.mod
└── go.sum
```

## Dependencies

- [`github.com/common-nighthawk/go-figure`](https://github.com/common-nighthawk/go-figure) - Figlet font rendering library

## License

MIT License - see [LICENSE](LICENSE) file for details.
