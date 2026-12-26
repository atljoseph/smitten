// Command smitten is the smitten binary; the commands live in cmd/smitten.
package main

import "smitten/cmd/smitten"

//go:generate go run ./cmd/gen

func main() { smitten.Main() }
