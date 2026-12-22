// Copyright 2026 Carlos Munoz and the Folio Authors
// Copyright 2026 mohamedation
// SPDX-License-Identifier: Apache-2.0

// Hello creates a one-page PDF with a heading and a paragraph.
//
// Usage:
//
//	go run ./examples/hello
package main

import (
	"fmt"
	"os"

	"github.com/mohamedation/quarto/document"
	"github.com/mohamedation/quarto/font"
	"github.com/mohamedation/quarto/layout"
)

func main() {
	if err := buildDocument().Save("hello.pdf"); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("Created hello.pdf")
}

// buildDocument assembles the one-page hello PDF and returns the
// ready-to-write Document. Extracted from main() so the example test
// (main_test.go) can exercise the same construction against an
// in-memory buffer instead of disk.
func buildDocument() *document.Document {
	doc := document.NewDocument(document.PageSizeLetter)
	doc.Info.Title = "Hello World"
	doc.Info.Author = "Quarto"

	doc.Add(layout.NewHeading("Hello, Quarto!", layout.H1))
	doc.Add(layout.NewParagraph(
		"This is a simple PDF created with the Quarto library. "+
			"Quarto is a pure-Go library for creating, reading, and signing PDF documents.",
		font.Helvetica, 12,
	))
	return doc
}
