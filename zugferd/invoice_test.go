// Copyright 2026 Carlos Munoz and the Folio Authors
// Copyright 2026 mohamedation
// SPDX-License-Identifier: Apache-2.0

package zugferd

import (
	"strings"
	"testing"
	"time"
)

func TestDecimal(t *testing.T) {
	cases := map[string]string{"2.345": "2.35", "2.344": "2.34", "-2.345": "-2.35", "0.005": "0.01", "1": "1.00"}
	for in, want := range cases {
		if got := MustDecimal(in).Fixed(2); got != want {
			t.Errorf("Fixed(%s)=%s want %s", in, got, want)
		}
	}
	if _, err := NewDecimal("1,5"); err == nil {
		t.Error("comma must be rejected")
	}
	if got := (Decimal{}).Fixed(2); got != "0.00" {
		t.Errorf("zero value: %s", got)
	}
	if MustDecimal("0.1").Add(MustDecimal("0.2")).Cmp(MustDecimal("0.3")) != 0 {
		t.Error("0.1+0.2 must equal 0.3 exactly")
	}
}

func TestValidateSampleInvoiceOK(t *testing.T) {
	if err := sampleInvoice().Validate(ProfileEN16931); err != nil {
		t.Fatalf("Validate(EN 16931) = %v, want nil", err)
	}
	if err := xrechnungInvoice().Validate(ProfileXRechnung); err != nil {
		t.Fatalf("Validate(XRECHNUNG) = %v, want nil", err)
	}
}

func TestTotals(t *testing.T) {
	tot := sampleInvoice().CalculateTotals()
	for name, c := range map[string][2]string{
		"line":  {tot.LineTotal.Fixed(2), "337.50"},
		"tax":   {tot.TaxTotal.Fixed(2), "64.13"},
		"grand": {tot.GrandTotal.Fixed(2), "401.63"},
		"due":   {tot.DuePayable.Fixed(2), "401.63"},
	} {
		if c[0] != c[1] {
			t.Errorf("%s = %s want %s", name, c[0], c[1])
		}
	}
	if len(tot.VATBreakdown) != 1 {
		t.Fatalf("breakdown groups = %d", len(tot.VATBreakdown))
	}
}

func TestRoundingAmountAdjustsDuePayable(t *testing.T) {
	inv := sampleInvoice()
	inv.RoundingAmount = MustDecimal("-0.01")
	tot := inv.CalculateTotals()
	if tot.GrandTotal.Fixed(2) != "401.63" {
		t.Errorf("grand = %s, want 401.63 (rounding must not change BT-112)", tot.GrandTotal.Fixed(2))
	}
	if tot.RoundingAmount.Fixed(2) != "-0.01" {
		t.Errorf("rounding = %s, want -0.01", tot.RoundingAmount.Fixed(2))
	}
	if tot.DuePayable.Fixed(2) != "401.62" {
		t.Errorf("due = %s, want 401.62", tot.DuePayable.Fixed(2))
	}
}

func TestTotalsMixedRates(t *testing.T) {
	inv := sampleInvoice()
	inv.Lines = []LineItem{
		{Name: "Beratung", Quantity: MustDecimal("7.5"), UnitCode: "HUR", UnitPrice: MustDecimal("120.00"), VATCategory: VATStandard, VATRate: MustDecimal("19")},
		{Name: "Fachbuch", Quantity: MustDecimal("3"), UnitCode: "C62", UnitPrice: MustDecimal("19.99"), VATCategory: VATStandard, VATRate: MustDecimal("7")},
	}
	tot := inv.CalculateTotals()
	// 7.5*120 = 900.00 @19% = 171.00 ; 3*19.99 = 59.97 @7% = 4.1979 -> 4.20
	if tot.LineTotal.Fixed(2) != "959.97" || tot.TaxTotal.Fixed(2) != "175.20" || tot.GrandTotal.Fixed(2) != "1135.17" {
		t.Errorf("mixed-rate totals = %s / %s / %s", tot.LineTotal.Fixed(2), tot.TaxTotal.Fixed(2), tot.GrandTotal.Fixed(2))
	}
	if len(tot.VATBreakdown) != 2 {
		t.Fatalf("breakdown groups = %d", len(tot.VATBreakdown))
	}
}

func TestValidateMissingRequiredFields(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*Invoice)
		want   string
	}{
		{"number", func(inv *Invoice) { inv.Number = "" }, "BT-1"},
		{"issue date", func(inv *Invoice) { inv.IssueDate = time.Time{} }, "BT-2"},
		{"currency lowercase", func(inv *Invoice) { inv.Currency = "eur" }, "BT-5"},
		{"seller name", func(inv *Invoice) { inv.Seller.Name = "" }, "seller: name is required"},
		{"buyer city", func(inv *Invoice) { inv.Buyer.City = "" }, "buyer: city is required"},
		{"seller vat", func(inv *Invoice) { inv.Seller.VATID = "" }, "BT-31"},
		{"no lines", func(inv *Invoice) { inv.Lines = nil }, "BG-25"},
		{"line name", func(inv *Invoice) { inv.Lines[0].Name = "" }, "BT-153"},
		{"due date or terms", func(inv *Invoice) { inv.Payment.DueDate = time.Time{}; inv.Payment.Terms = "" }, "BR-CO-25"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			inv := sampleInvoice()
			tt.mutate(inv)
			err := inv.Validate(ProfileEN16931)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("Validate() = %v, want error containing %q", err, tt.want)
			}
		})
	}
}

func TestValidateXRechnungRules(t *testing.T) {
	inv := sampleInvoice()
	inv.Payment.IBAN = "DE00 0000 0000 0000 0000 00"
	err := inv.Validate(ProfileXRechnung)
	if err == nil {
		t.Fatal("expected errors")
	}
	for _, want := range []string{"BR-DE-15", "BR-DE-2", "BT-84"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("missing %s in %v", want, err)
		}
	}
	inv2 := sampleInvoice()
	if err := inv2.Validate(ProfileEN16931); err != nil {
		t.Errorf("EN16931 should accept the sample invoice: %v", err)
	}
}

func TestValidateIntraCommunityNeedsDeliverToCountry(t *testing.T) {
	inv := sampleInvoice()
	inv.Buyer.CountryCode = "AT"
	inv.Buyer.VATID = "ATU12345678"
	inv.Lines[0].VATCategory, inv.Lines[0].VATRate = VATIntraCommunity, Decimal{}
	inv.Lines[0].VATExemptionReason = "Intra-community supply"
	inv.Lines[1].VATCategory, inv.Lines[1].VATRate = VATIntraCommunity, Decimal{}
	inv.Lines[1].VATExemptionReason = "Intra-community supply"
	inv.Lines[2].VATCategory, inv.Lines[2].VATRate = VATIntraCommunity, Decimal{}
	inv.Lines[2].VATExemptionReason = "Intra-community supply"
	if err := inv.Validate(ProfileEN16931); err == nil || !strings.Contains(err.Error(), "BR-IC-12") {
		t.Fatalf("intra-community invoice without deliver-to country must fail: %v", err)
	}
	inv.DeliverTo = Party{Name: "Example GmbH", Street: "Zustellweg 1", PostCode: "1010", City: "Wien", CountryCode: "AT"}
	if err := inv.Validate(ProfileEN16931); err != nil {
		t.Fatalf("intra-community invoice with BT-80 must pass: %v", err)
	}
}

func TestValidateReverseChargeNeedsReason(t *testing.T) {
	inv := sampleInvoice()
	inv.Lines[0].VATCategory, inv.Lines[0].VATRate = VATReverseCharge, Decimal{}
	if err := inv.Validate(ProfileEN16931); err == nil || !strings.Contains(err.Error(), "exemption") {
		t.Errorf("reverse charge without reason must fail: %v", err)
	}
}

func TestProfileString(t *testing.T) {
	if got := ProfileEN16931.String(); got != "EN 16931" {
		t.Errorf("ProfileEN16931.String() = %q, want %q", got, "EN 16931")
	}
	if got := ProfileXRechnung.String(); got != "XRECHNUNG" {
		t.Errorf("ProfileXRechnung.String() = %q, want %q", got, "XRECHNUNG")
	}
}

func TestValidateUnknownProfile(t *testing.T) {
	if err := sampleInvoice().Validate(Profile(99)); err == nil {
		t.Fatal("unknown profile must fail")
	}
}
