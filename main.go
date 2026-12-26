// Command smitten is the smitten binary; the commands live in cmd/smitten.
package main

import "smitten/cmd/smitten"

// The share picture, the README and the guides, docs/, then the examples page.
//go:generate sh -c "echo '#set page(width: 1280pt, height: 640pt, margin: 0pt); #image(\"art/smitten.svg\", width: 100%)' | typst compile --ppi 72 - art/smitten.png"
//go:generate python3 scripts/guide.py
//go:generate go run -tags dev . gendocs --out docs
//go:generate pandoc examples/README.md -s --metadata "pagetitle=smitten examples" -H examples/head.html -o examples/index.html

func main() { smitten.Main() }
