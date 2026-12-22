// Copyright 2026 Carlos Munoz and the Folio Authors
// Copyright 2026 mohamedation
// SPDX-License-Identifier: Apache-2.0

// Package zugferd generates Factur-X/ZUGFeRD hybrid e-invoices: a
// typed [Invoice] renders to UN/CEFACT Cross-Industry Invoice (CII)
// XML and attaches to a [github.com/mohamedation/quarto/document.Document]
// as a PDF/A-3 embedded file, using the primitives in that package
// ([document.FileAttachment], [document.PdfAConfig]).
//
// The supported profiles are EN 16931 (for hybrid PDFs that must
// qualify as a German E-Rechnung) and XRechnung 3.0 (standalone CII
// XML). MINIMUM, BASIC-WL, BASIC, and EXTENDED are not implemented.
// Totals and the VAT breakdown are calculated from the invoice lines.
package zugferd

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

// Profile selects the XML flavour that is generated.
type Profile int

const (
	// ProfileEN16931 is the ZUGFeRD 2.x / Factur-X profile "EN 16931"
	// (CII syntax). This is the profile to embed in a hybrid PDF.
	ProfileEN16931 Profile = iota

	// ProfileXRechnung is the German CIUS XRechnung 3.0 in CII syntax,
	// intended as standalone XML.
	ProfileXRechnung
)

// String returns the profile's conformance-level name as used in the
// Factur-X XMP extension schema (e.g. "EN 16931", "XRECHNUNG").
func (p Profile) String() string {
	switch p {
	case ProfileEN16931:
		return "EN 16931"
	case ProfileXRechnung:
		return "XRECHNUNG"
	default:
		return "UNKNOWN"
	}
}

func (p Profile) guidelineURN() (string, error) {
	switch p {
	case ProfileEN16931:
		return guidelineEN16931, nil
	case ProfileXRechnung:
		return guidelineXRechnung, nil
	default:
		return "", fmt.Errorf("zugferd: unknown profile %d", int(p))
	}
}

// VATCategory is the UNTDID 5305 VAT category code (BT-151 / BT-118).
type VATCategory string

const (
	VATStandard       VATCategory = "S"  // standard rate (19 %, 7 %, ...)
	VATZeroRated      VATCategory = "Z"  // zero rated goods
	VATExempt         VATCategory = "E"  // exempt from tax
	VATReverseCharge  VATCategory = "AE" // reverse charge (§13b UStG)
	VATIntraCommunity VATCategory = "K"  // intra-community supply
	VATExport         VATCategory = "G"  // export outside the EU
	VATNotSubject     VATCategory = "O"  // outside the scope of VAT
)

func (c VATCategory) valid() bool {
	switch c {
	case VATStandard, VATZeroRated, VATExempt, VATReverseCharge, VATIntraCommunity, VATExport, VATNotSubject:
		return true
	}
	return false
}

func (c VATCategory) needsReason() bool {
	switch c {
	case VATExempt, VATReverseCharge, VATIntraCommunity, VATExport, VATNotSubject:
		return true
	}
	return false
}

// Invoice is the business data of a single invoice (core subset of EN 16931).
// Business term numbers (BT-x) are given in the field comments.
type Invoice struct {
	Number    string    // BT-1 invoice number
	IssueDate time.Time // BT-2 issue date
	// TypeCode is the UNTDID 1001 code (BT-3). Default "380" (invoice);
	// "381" credit note, "384" corrected invoice, "389" self-billed invoice.
	TypeCode string
	Currency string // BT-5, ISO 4217. Default "EUR"
	Notes    []string

	BuyerReference    string // BT-10, for XRechnung the Leitweg-ID (mandatory there)
	OrderReference    string // BT-13 purchase order reference
	ContractReference string // BT-12

	DeliveryDate       time.Time // BT-72 actual delivery date (optional)
	ServicePeriodStart time.Time // BT-73 (optional, set both or none)
	ServicePeriodEnd   time.Time // BT-74

	Seller Party
	Buyer  Party
	// DeliverTo is BG-15, the delivery address. CountryCode is BT-80 and
	// is required when any VAT breakdown uses intra-community supply (K).
	DeliverTo Party
	Lines     []LineItem

	Payment Payment

	// PrepaidAmount is BT-113, an amount already paid.
	PrepaidAmount Decimal

	// RoundingAmount is BT-114, the amount added to the invoice total to
	// reach the amount the customer actually paid (for example a Shopware
	// checkout total that differs from EN 16931 VAT rounding by a few cents).
	// Due payable (BT-115) is GrandTotal − PrepaidAmount + RoundingAmount.
	RoundingAmount Decimal
}

// Party describes the seller (BG-4) or the buyer (BG-7).
type Party struct {
	Name string // BT-27 / BT-44
	// ID is an optional party identifier (BT-29 for the seller).
	ID string
	// LegalID is the legal registration number (BT-30 / BT-47), e.g. HRB number.
	// LegalIDScheme is its ICD scheme (e.g. "0002"); may be empty.
	LegalID       string
	LegalIDScheme string

	Street      string // BT-35 / BT-50
	Street2     string // BT-36 / BT-51
	PostCode    string // BT-38 / BT-53
	City        string // BT-37 / BT-52
	CountryCode string // BT-40 / BT-55, ISO 3166-1 alpha-2

	VATID     string // BT-31 / BT-48, e.g. DE123456789
	TaxNumber string // BT-32 (seller only), national tax number (Steuernummer)

	Contact Contact

	// ElectronicAddress is BT-34 / BT-49 (mandatory in XRechnung),
	// ElectronicAddressScheme its EAS code, "EM" (e-mail) if left empty.
	ElectronicAddress       string
	ElectronicAddressScheme string
}

// Contact is the seller contact (BG-6) or buyer contact (BG-9).
type Contact struct {
	Name  string // BT-41 / BT-56
	Phone string // BT-42 / BT-57
	Email string // BT-43 / BT-58
}

// LineItem is an invoice line (BG-25).
type LineItem struct {
	ID           string // BT-126, defaults to the 1-based position
	Name         string // BT-153 item name
	Description  string // BT-154
	SellerItemID string // BT-155
	BuyerItemID  string // BT-156

	Quantity  Decimal // BT-129, max. 4 decimals
	UnitCode  string  // BT-130 UN/ECE Rec. 20 code: C62 (piece), HUR, DAY, KGM, LTR, MTR, ...
	UnitPrice Decimal // BT-146 net price per unit, max. 4 decimals

	VATCategory VATCategory // BT-151
	VATRate     Decimal     // BT-152 in percent, e.g. 19 (ignored for category "O")
	// VATExemptionReason (BT-120) / VATExemptionReasonCode (BT-121) are required
	// for categories E, AE, K, G and O.
	VATExemptionReason     string
	VATExemptionReasonCode string
}

// Payment holds payment instructions (BG-16) and terms.
type Payment struct {
	// MeansCode is the UNTDID 4461 code (BT-81): "58" SEPA credit transfer,
	// "30" credit transfer, "10" cash, "48" card, ... Defaults to "58" when
	// an IBAN is set. Direct debit (59) is not supported in this core model.
	MeansCode   string
	IBAN        string    // BT-84
	BIC         string    // BT-86
	AccountName string    // BT-85
	Reference   string    // BT-83 remittance information
	Terms       string    // BT-20 payment terms text
	DueDate     time.Time // BT-9
}

// VATBreakdown is one VAT breakdown group (BG-23).
type VATBreakdown struct {
	Category            VATCategory
	Rate                Decimal
	Basis               Decimal // BT-116
	Tax                 Decimal // BT-117
	ExemptionReason     string
	ExemptionReasonCode string
}

// Totals are the document totals (BG-22).
type Totals struct {
	LineTotal      Decimal // BT-106
	TaxBasis       Decimal // BT-109
	TaxTotal       Decimal // BT-110
	GrandTotal     Decimal // BT-112
	Prepaid        Decimal // BT-113
	RoundingAmount Decimal // BT-114
	DuePayable     Decimal // BT-115
	VATBreakdown   []VATBreakdown
}

func (inv Invoice) withDefaults() Invoice {
	if inv.TypeCode == "" {
		inv.TypeCode = "380"
	}
	if inv.Currency == "" {
		inv.Currency = "EUR"
	}
	if inv.Payment.MeansCode == "" && inv.Payment.IBAN != "" {
		inv.Payment.MeansCode = "58"
	}
	if len(inv.Lines) > 0 {
		lines := make([]LineItem, len(inv.Lines))
		copy(lines, inv.Lines)
		for i := range lines {
			if lines[i].UnitCode == "" {
				lines[i].UnitCode = "C62"
			}
		}
		inv.Lines = lines
	}
	return inv
}

// LineNet returns the net line amount (BT-131): quantity × unit price, rounded to 2 decimals.
func (l LineItem) LineNet() Decimal { return l.Quantity.Mul(l.UnitPrice).Round(2) }

// CalculateTotals computes all totals and the VAT breakdown. The calculation
// follows EN 16931: line amounts are rounded per line, VAT is calculated per
// breakdown group from the summed net amounts and rounded to 2 decimals.
func (inv *Invoice) CalculateTotals() Totals {
	in := inv.withDefaults()
	var t Totals
	hundred := MustDecimal("0.01")
	idx := map[string]int{}
	for _, l := range in.Lines {
		net := l.LineNet()
		t.LineTotal = t.LineTotal.Add(net)
		rate := l.VATRate
		if l.VATCategory == VATNotSubject {
			rate = Decimal{}
		}
		key := string(l.VATCategory) + "|" + rate.Fixed(4)
		i, ok := idx[key]
		if !ok {
			i = len(t.VATBreakdown)
			idx[key] = i
			t.VATBreakdown = append(t.VATBreakdown, VATBreakdown{Category: l.VATCategory, Rate: rate})
		}
		b := &t.VATBreakdown[i]
		b.Basis = b.Basis.Add(net)
		if b.ExemptionReason == "" {
			b.ExemptionReason = l.VATExemptionReason
		}
		if b.ExemptionReasonCode == "" {
			b.ExemptionReasonCode = l.VATExemptionReasonCode
		}
	}
	for i := range t.VATBreakdown {
		b := &t.VATBreakdown[i]
		b.Basis = b.Basis.Round(2)
		b.Tax = b.Basis.Mul(b.Rate).Mul(hundred).Round(2)
		t.TaxBasis = t.TaxBasis.Add(b.Basis)
		t.TaxTotal = t.TaxTotal.Add(b.Tax)
	}
	t.LineTotal = t.LineTotal.Round(2)
	t.GrandTotal = t.TaxBasis.Add(t.TaxTotal)
	t.Prepaid = in.PrepaidAmount.Round(2)
	t.RoundingAmount = in.RoundingAmount.Round(2)
	t.DuePayable = t.GrandTotal.Sub(t.Prepaid).Add(t.RoundingAmount)
	return t
}

// Validate checks the invoice against the EN 16931 business rules that can be
// verified without code lists, plus the German XRechnung rules (BR-DE-*) when
// p == ProfileXRechnung. All problems are reported at once (see errors.Join).
//
// This is a pre-flight check, not a replacement for a full schematron
// validation (e.g. KoSIT validator or Mustang) before going live.
func (inv *Invoice) Validate(p Profile) error {
	if _, err := p.guidelineURN(); err != nil {
		return err
	}
	in := inv.withDefaults()
	var errs []error
	add := func(format string, a ...any) { errs = append(errs, fmt.Errorf(format, a...)) }

	if strings.TrimSpace(in.Number) == "" {
		add("BT-1: invoice number is required")
	}
	if in.IssueDate.IsZero() {
		add("BT-2: issue date is required")
	}
	switch in.TypeCode {
	case "380", "381", "384", "389":
	default:
		add("BT-3: unsupported type code %q (use 380, 381, 384 or 389)", in.TypeCode)
	}
	if !isUpperAlpha(in.Currency, 3) {
		add("BT-5: currency must be a 3-letter ISO 4217 code, got %q", in.Currency)
	}
	if (in.ServicePeriodStart.IsZero()) != (in.ServicePeriodEnd.IsZero()) {
		add("BG-14: set both ServicePeriodStart and ServicePeriodEnd or neither")
	} else if !in.ServicePeriodStart.IsZero() && in.ServicePeriodEnd.Before(in.ServicePeriodStart) {
		add("BR-29: service period end is before its start")
	}

	validateParty(&errs, "seller", in.Seller, true, p)
	validateParty(&errs, "buyer", in.Buyer, false, p)
	if in.Seller.VATID == "" && in.Seller.TaxNumber == "" {
		add("seller: VAT ID (BT-31) or tax number (BT-32) is required (§14 UStG)")
	}

	if len(in.Lines) == 0 {
		add("BG-25: at least one invoice line is required")
	}
	needBuyerID := false
	for i, l := range in.Lines {
		pre := fmt.Sprintf("line %d", i+1)
		if strings.TrimSpace(l.Name) == "" {
			add("%s: item name (BT-153) is required", pre)
		}
		if strings.TrimSpace(l.UnitCode) == "" {
			add("%s: unit code (BT-130) is required", pre)
		}
		if !l.Quantity.hasAtMost(4) {
			add("%s: quantity has more than 4 decimals", pre)
		}
		if !l.UnitPrice.hasAtMost(4) {
			add("%s: unit price has more than 4 decimals", pre)
		}
		if !l.VATCategory.valid() {
			add("%s: VAT category %q is invalid", pre, l.VATCategory)
			continue
		}
		switch l.VATCategory {
		case VATStandard:
			if l.VATRate.Sign() <= 0 {
				add("%s: category S requires a rate > 0 (BR-S-05)", pre)
			}
		case VATNotSubject:
			// rate must not be given at all
		default:
			if !l.VATRate.IsZero() {
				add("%s: category %s requires a rate of 0", pre, l.VATCategory)
			}
		}
		if l.VATCategory == VATReverseCharge || l.VATCategory == VATIntraCommunity {
			needBuyerID = true
		}
		if l.VATCategory.needsReason() && l.VATExemptionReason == "" && l.VATExemptionReasonCode == "" {
			add("%s: category %s requires an exemption reason text or code (BT-120/BT-121)", pre, l.VATCategory)
		}
	}
	if needBuyerID && in.Buyer.VATID == "" && in.Buyer.LegalID == "" {
		add("buyer: VAT ID or legal registration ID required for reverse charge / intra-community supply")
	}
	intraCommunity := false
	for _, l := range in.Lines {
		if l.VATCategory == VATIntraCommunity {
			intraCommunity = true
			break
		}
	}
	if intraCommunity && !isUpperAlpha(strings.ToUpper(strings.TrimSpace(in.DeliverTo.CountryCode)), 2) {
		add("BR-IC-12: deliver-to country code (BT-80) is required for intra-community supply")
	}

	if len(in.Lines) > 0 {
		tot := in.CalculateTotals()
		if tot.DuePayable.Sign() > 0 && in.Payment.DueDate.IsZero() && strings.TrimSpace(in.Payment.Terms) == "" {
			add("BR-CO-25: a due date (BT-9) or payment terms (BT-20) are required when an amount is due")
		}
		if in.PrepaidAmount.Sign() < 0 {
			add("BT-113: prepaid amount must not be negative")
		}
	}

	pm := in.Payment
	switch pm.MeansCode {
	case "":
		if p == ProfileXRechnung {
			add("BR-DE-1: payment instructions (BG-16) are required for XRechnung")
		}
	case "30", "58":
		if pm.IBAN == "" {
			add("BT-84: IBAN is required for payment means %s", pm.MeansCode)
		} else if !validIBAN(pm.IBAN) {
			add("BT-84: IBAN %q is invalid", pm.IBAN)
		}
	}
	if pm.MeansCode == "59" {
		add("payment means 59 (direct debit) is not supported by the core model")
	}

	if p == ProfileXRechnung {
		if strings.TrimSpace(in.BuyerReference) == "" {
			add("BR-DE-15: buyer reference / Leitweg-ID (BT-10) is required for XRechnung")
		}
		c := in.Seller.Contact
		if c.Name == "" {
			add("BR-DE-2: seller contact name (BT-41) is required for XRechnung")
		}
		if c.Phone == "" {
			add("BR-DE-5: seller contact phone (BT-42) is required for XRechnung")
		}
		if c.Email == "" {
			add("BR-DE-7: seller contact e-mail (BT-43) is required for XRechnung")
		}
		if in.Seller.ElectronicAddress == "" {
			add("BT-34: seller electronic address is required for XRechnung 3.0")
		}
		if in.Buyer.ElectronicAddress == "" {
			add("BT-49: buyer electronic address is required for XRechnung 3.0")
		}
	}
	return errors.Join(errs...)
}

func validateParty(errs *[]error, who string, pt Party, seller bool, p Profile) {
	add := func(format string, a ...any) { *errs = append(*errs, fmt.Errorf(who+": "+format, a...)) }
	if strings.TrimSpace(pt.Name) == "" {
		add("name is required")
	}
	if strings.TrimSpace(pt.City) == "" {
		add("city is required")
	}
	if !isUpperAlpha(pt.CountryCode, 2) {
		add("country code must be 2 uppercase letters, got %q", pt.CountryCode)
	}
	if p == ProfileXRechnung && strings.TrimSpace(pt.PostCode) == "" {
		add("post code is required for XRechnung (BR-DE-%d)", map[bool]int{true: 3, false: 8}[seller])
	}
	if pt.VATID != "" && len(pt.VATID) < 4 {
		add("VAT ID %q looks invalid", pt.VATID)
	}
}

func isUpperAlpha(s string, n int) bool {
	if len(s) != n {
		return false
	}
	for _, c := range s {
		if c < 'A' || c > 'Z' {
			return false
		}
	}
	return true
}

// validIBAN performs the ISO 13616 mod-97 check.
func validIBAN(s string) bool {
	s = normalizeIBAN(s)
	if len(s) < 15 || len(s) > 34 {
		return false
	}
	r := s[4:] + s[:4]
	rem := 0
	for _, c := range r {
		switch {
		case c >= '0' && c <= '9':
			rem = (rem*10 + int(c-'0')) % 97
		case c >= 'A' && c <= 'Z':
			rem = (rem*100 + int(c-'A') + 10) % 97
		default:
			return false
		}
	}
	return rem == 1
}

func normalizeIBAN(s string) string {
	return strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(s), " ", ""))
}
