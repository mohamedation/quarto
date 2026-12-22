// Copyright 2026 Carlos Munoz and the Folio Authors
// Copyright 2026 mohamedation
// SPDX-License-Identifier: Apache-2.0

package zugferd

import "time"

// sampleInvoice returns the EN 16931 invoice used across tests. Header
// values mirror examples/zugferd/main.go: number 2024-001, ACME Corp /
// Example GmbH, three lines at 19% VAT, totals 337.50 / 64.13 / 401.63.
func sampleInvoice() *Invoice {
	return &Invoice{
		Number:    "2024-001",
		IssueDate: time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC),
		Currency:  "EUR",
		Seller: Party{
			Name: "ACME Corp", Street: "123 Main Street", PostCode: "10115",
			City: "Berlin", CountryCode: "DE", VATID: "DE123456789",
		},
		Buyer: Party{
			Name: "Example GmbH", Street: "456 Business Ave", PostCode: "80331",
			City: "Munich", CountryCode: "DE", VATID: "DE987654321",
		},
		Lines: []LineItem{
			{Name: "Widget A - Standard", Quantity: MustDecimal("10"), UnitCode: "C62", UnitPrice: MustDecimal("5.00"), VATCategory: VATStandard, VATRate: MustDecimal("19")},
			{Name: "Widget B - Premium", Quantity: MustDecimal("3"), UnitCode: "C62", UnitPrice: MustDecimal("12.50"), VATCategory: VATStandard, VATRate: MustDecimal("19")},
			{Name: "Consulting Service", Quantity: MustDecimal("1"), UnitCode: "C62", UnitPrice: MustDecimal("250.00"), VATCategory: VATStandard, VATRate: MustDecimal("19")},
		},
		Payment: Payment{
			IBAN:        "DE89370400440532013000",
			AccountName: "ACME Corp",
			Terms:       "30 days net",
			DueDate:     time.Date(2024, 2, 15, 0, 0, 0, 0, time.UTC),
		},
	}
}

func xrechnungInvoice() *Invoice {
	inv := sampleInvoice()
	inv.BuyerReference = "04011000-12345-34"
	inv.Seller.ElectronicAddress = "rechnung@acme.example"
	inv.Buyer.ElectronicAddress = "einkauf@example.example"
	inv.Seller.Contact = Contact{Name: "Erika Mustermann", Phone: "+49 30 12345", Email: "erika@acme.example"}
	return inv
}
