// Copyright 2026 Carlos Munoz and the Folio Authors
// Copyright 2026 mohamedation
// SPDX-License-Identifier: Apache-2.0

// ZUGFeRD demonstrates creating a PDF/A-3B compliant EN 16931 invoice
// with an embedded Factur-X/ZUGFeRD XML file attachment via the zugferd
// package.
//
// PDF/A-3B is the only PDF/A level that permits file attachments
// (ISO 19005-3 §6.4). This makes it the standard for hybrid e-invoice
// formats where a machine-readable XML is carried inside a human-readable
// PDF.
//
// The example generates a minimal invoice PDF with:
//   - PDF/A-3B compliance with sRGB output intent
//   - An embedded Factur-X CII XML attachment, built and attached by
//     [github.com/mohamedation/quarto/zugferd.Invoice.Attach]
//   - Invoice content rendered via the HTML converter (auto-embeds fonts)
//
// Usage:
//
//	go run ./examples/zugferd
package main

import (
	"fmt"
	"os"
	"runtime"
	"time"

	"github.com/mohamedation/quarto/document"
	"github.com/mohamedation/quarto/html"
	"github.com/mohamedation/quarto/layout"
	"github.com/mohamedation/quarto/zugferd"
)

func main() {
	doc, err := buildDocument()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	if err := doc.Save("zugferd-invoice.pdf"); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println("Created zugferd-invoice.pdf")
}

// buildDocument assembles the PDF/A-3B Factur-X invoice and returns
// the ready-to-write Document. Extracted from main() so the example
// test (main_test.go) can exercise the same font-discovery, HTML, and
// attachment pipeline against an in-memory buffer instead of disk.
func buildDocument() (*document.Document, error) {
	doc := document.NewDocument(document.PageSizeA4)
	doc.SetMargins(layout.Margins{Top: 40, Right: 40, Bottom: 40, Left: 40})
	doc.Info.Title = "Invoice 2024-001"
	doc.Info.Author = "ACME Corp"

	// --- Discover a system font for embedding (PDF/A requires it) ---
	fontPath := findSystemFont()
	if fontPath == "" {
		return nil, fmt.Errorf("no suitable system font found for PDF/A embedding")
	}

	// --- Invoice content via HTML (auto-embeds fonts for PDF/A) ---
	invoiceHTML := `<html><head><style>
@font-face { font-family: 'Inv'; src: url('` + fontPath + `'); }
@font-face { font-family: 'InvBold'; font-weight: bold; src: url('` + fontPath + `'); }
body { font-family: 'Inv'; font-size: 10px; margin: 0; }
b, strong, th { font-family: 'InvBold'; }
h1 { font-size: 22px; color: #1a1a2e; text-align: center; margin-bottom: 4px; }
h2 { font-size: 13px; color: #2c3e50; margin-top: 12px; margin-bottom: 4px; }
p { margin-bottom: 3px; line-height: 1.3; }
table { width: 100%; border-collapse: collapse; margin-top: 10px; }
th { background-color: #f0f0f0; text-align: left; padding: 6px 8px;
     border-bottom: 2px solid #333; font-weight: bold; }
td { padding: 5px 8px; border-bottom: 1px solid #ddd; }
.right { text-align: right; }
.total td { border-top: 2px solid #333; font-weight: bold; }
.meta { color: #555; }
hr { margin: 8px 0; border: none; border-top: 1px solid #ccc; }
</style></head><body>

<h1>INVOICE</h1>
<hr/>

<p><b>Invoice Number:</b> 2024-001</p>
<p><b>Date:</b> 2024-01-15</p>
<p><b>Due Date:</b> 2024-02-15</p>

<h2>From</h2>
<p>ACME Corp<br/>123 Main Street<br/>Berlin, 10115, Germany<br/>VAT: DE123456789</p>

<h2>Bill To</h2>
<p>Example GmbH<br/>456 Business Ave<br/>Munich, 80331, Germany<br/>VAT: DE987654321</p>

<table>
<tr><th>Description</th><th class="right">Qty</th><th class="right">Unit Price</th><th class="right">Total</th></tr>
<tr><td>Widget A - Standard</td><td class="right">10</td><td class="right">5.00 EUR</td><td class="right">50.00 EUR</td></tr>
<tr><td>Widget B - Premium</td><td class="right">3</td><td class="right">12.50 EUR</td><td class="right">37.50 EUR</td></tr>
<tr><td>Consulting Service</td><td class="right">1</td><td class="right">250.00 EUR</td><td class="right">250.00 EUR</td></tr>
<tr class="total"><td></td><td></td><td class="right">Subtotal:</td><td class="right">337.50 EUR</td></tr>
<tr class="total"><td></td><td></td><td class="right">VAT (19%):</td><td class="right">64.13 EUR</td></tr>
<tr class="total"><td></td><td></td><td class="right"><b>Total:</b></td><td class="right"><b>401.63 EUR</b></td></tr>
</table>

<p class="meta" style="margin-top: 14px;">Payment terms: 30 days net. Bank: Deutsche Bank, IBAN: DE89 3704 0044 0532 0130 00</p>
<p class="meta">This invoice contains an embedded Factur-X XML for automated processing.</p>

</body></html>`

	elems, err := html.Convert(invoiceHTML, &html.Options{AllowAbsolutePaths: true})
	if err != nil {
		return nil, fmt.Errorf("html: %w", err)
	}
	for _, e := range elems {
		doc.Add(e)
	}

	// --- Factur-X: PDF/A-3B, XMP schema, and embedded CII XML ---
	// Attach derives all three from the invoice and wires them onto doc
	// in one call, matching the rendered content above.
	invoice := &zugferd.Invoice{
		Number:    "2024-001",
		IssueDate: time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC),
		Currency:  "EUR",
		Seller: zugferd.Party{
			Name: "ACME Corp", Street: "123 Main Street", PostCode: "10115",
			City: "Berlin", CountryCode: "DE", VATID: "DE123456789",
		},
		Buyer: zugferd.Party{
			Name: "Example GmbH", Street: "456 Business Ave", PostCode: "80331",
			City: "Munich", CountryCode: "DE", VATID: "DE987654321",
		},
		Lines: []zugferd.LineItem{
			{Name: "Widget A - Standard", Quantity: zugferd.MustDecimal("10"), UnitCode: "C62", UnitPrice: zugferd.MustDecimal("5.00"), VATCategory: zugferd.VATStandard, VATRate: zugferd.MustDecimal("19")},
			{Name: "Widget B - Premium", Quantity: zugferd.MustDecimal("3"), UnitCode: "C62", UnitPrice: zugferd.MustDecimal("12.50"), VATCategory: zugferd.VATStandard, VATRate: zugferd.MustDecimal("19")},
			{Name: "Consulting Service", Quantity: zugferd.MustDecimal("1"), UnitCode: "C62", UnitPrice: zugferd.MustDecimal("250.00"), VATCategory: zugferd.VATStandard, VATRate: zugferd.MustDecimal("19")},
		},
		Payment: zugferd.Payment{
			IBAN:        "DE89370400440532013000",
			AccountName: "ACME Corp",
			Terms:       "30 days net",
			DueDate:     time.Date(2024, 2, 15, 0, 0, 0, 0, time.UTC),
		},
	}
	if err := invoice.Attach(doc, zugferd.ProfileEN16931); err != nil {
		return nil, fmt.Errorf("zugferd: %w", err)
	}

	return doc, nil
}

// findSystemFont returns the path to a TrueType font available on the
// current system. PDF/A requires all fonts to be embedded.
func findSystemFont() string {
	var candidates []string
	switch runtime.GOOS {
	case "darwin":
		candidates = []string{
			"/System/Library/Fonts/Supplemental/Arial.ttf",
			"/System/Library/Fonts/Supplemental/Verdana.ttf",
			"/System/Library/Fonts/Supplemental/Georgia.ttf",
		}
	case "linux":
		candidates = []string{
			"/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf",
			"/usr/share/fonts/truetype/noto/NotoSans-Regular.ttf",
			"/usr/share/fonts/dejavu/DejaVuSans.ttf",
		}
	case "windows":
		candidates = []string{
			`C:\Windows\Fonts\arial.ttf`,
			`C:\Windows\Fonts\verdana.ttf`,
		}
	}
	for _, p := range candidates {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return ""
}
