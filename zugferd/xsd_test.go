// Copyright 2026 Carlos Munoz and the Folio Authors
// Copyright 2026 mohamedation
// SPDX-License-Identifier: Apache-2.0

//go:build xsdvalidate

package zugferd

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// TestXSDValidation validates generated CII output against an XSD schema
// using xmllint (libxml2). QUARTO_FACTURX_XSD_DIR must point at a local,
// pre-extracted schema directory; the test skips (not fails) when the env
// var is unset or xmllint is unavailable.
//
// Two schema layouts are supported, tried in order for each profile via
// the candidate lists below:
//
//  1. The official Factur-X/ZUGFeRD package. Not committed to this repo:
//     its redistribution terms could not be confirmed.
//
//  2. The plain UN/CEFACT Cross Industry Invoice (CII) D16B schema
//     (SCRDM, "coupled" codelists). Its root is
//     "CII/uncefact/data/standard/CrossIndustryInvoice_100pD16B.xsd"
//     under the schema dir. This is a weaker check than (1): it validates
//     that the XML is well-formed CII, but not profile-specific rules.
//
// Run with: QUARTO_FACTURX_XSD_DIR=/path/to/schemas go test -tags xsdvalidate ./zugferd/
func TestXSDValidation(t *testing.T) {
	xsdDir := os.Getenv("QUARTO_FACTURX_XSD_DIR")
	if xsdDir == "" {
		t.Skip("QUARTO_FACTURX_XSD_DIR not set; no XSD schema package is committed to this repo — see zugferd/xsd_test.go for supported layouts")
	}
	if _, err := exec.LookPath("xmllint"); err != nil {
		t.Skip("xmllint not installed")
	}

	const cii100pD16B = "CII/uncefact/data/standard/CrossIndustryInvoice_100pD16B.xsd"

	cases := []struct {
		profile    Profile
		invoice    *Invoice
		candidates []string
	}{
		{ProfileEN16931, sampleInvoice(), []string{
			"Factur-X_1.0.7_EN16931/Schema/Factur-X_1.07_EN16931.xsd",
			cii100pD16B,
		}},
		{ProfileXRechnung, xrechnungInvoice(), []string{
			cii100pD16B,
		}},
	}
	for _, tc := range cases {
		t.Run(tc.profile.String(), func(t *testing.T) {
			var schema string
			for _, c := range tc.candidates {
				p := filepath.Join(xsdDir, c)
				if _, err := os.Stat(p); err == nil {
					schema = p
					break
				}
			}
			if schema == "" {
				t.Skipf("no schema found under %s among candidates %v", xsdDir, tc.candidates)
			}

			xml, err := tc.invoice.XML(tc.profile)
			if err != nil {
				t.Fatalf("XML: %v", err)
			}
			f := filepath.Join(t.TempDir(), "invoice.xml")
			if err := os.WriteFile(f, xml, 0o644); err != nil {
				t.Fatal(err)
			}
			out, err := exec.Command("xmllint", "--noout", "--schema", schema, f).CombinedOutput()
			if err != nil {
				t.Errorf("XSD validation failed against %s:\n%s", schema, out)
			}
		})
	}
}
