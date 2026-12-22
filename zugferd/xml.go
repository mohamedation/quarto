// Copyright 2026 Carlos Munoz and the Folio Authors
// Copyright 2026 mohamedation
// SPDX-License-Identifier: Apache-2.0

package zugferd

import (
	"bytes"
	"encoding/xml"
	"strconv"
	"strings"
	"time"
)

const (
	nsRSM = "urn:un:unece:uncefact:data:standard:CrossIndustryInvoice:100"
	nsRAM = "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100"
	nsUDT = "urn:un:unece:uncefact:data:standard:UnqualifiedDataType:100"
	nsQDT = "urn:un:unece:uncefact:data:standard:QualifiedDataType:100"
	nsXSI = "http://www.w3.org/2001/XMLSchema-instance"

	guidelineEN16931   = "urn:cen.eu:en16931:2017"
	guidelineXRechnung = "urn:cen.eu:en16931:2017#compliant#urn:xeinkauf.de:kosit:xrechnung_3.0"
	processPeppol      = "urn:fdc:peppol.eu:2017:poacc:billing:01:1.0"
)

// XML validates the invoice and renders it as UN/CEFACT CII
// (CrossIndustryInvoice, D16B) in the requested profile.
func (inv *Invoice) XML(p Profile) ([]byte, error) {
	if err := inv.Validate(p); err != nil {
		return nil, err
	}
	in := inv.withDefaults()
	tot := in.CalculateTotals()

	w := &xw{}
	w.buf.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	w.open("rsm:CrossIndustryInvoice",
		"xmlns:rsm", nsRSM, "xmlns:ram", nsRAM, "xmlns:udt", nsUDT,
		"xmlns:qdt", nsQDT, "xmlns:xsi", nsXSI)

	// --- Document context (BT-23, BT-24)
	w.open("rsm:ExchangedDocumentContext")
	if p == ProfileXRechnung {
		w.open("ram:BusinessProcessSpecifiedDocumentContextParameter")
		w.text("ram:ID", processPeppol)
		w.close()
	}
	w.open("ram:GuidelineSpecifiedDocumentContextParameter")
	guideline, err := p.guidelineURN()
	if err != nil {
		return nil, err
	}
	w.text("ram:ID", guideline)
	w.close()
	w.close()

	// --- Document header (BT-1, BT-3, BT-2, BT-22)
	w.open("rsm:ExchangedDocument")
	w.text("ram:ID", in.Number)
	w.text("ram:TypeCode", in.TypeCode)
	w.dateTime("ram:IssueDateTime", in.IssueDate)
	for _, n := range in.Notes {
		if strings.TrimSpace(n) != "" {
			w.open("ram:IncludedNote")
			w.text("ram:Content", n)
			w.close()
		}
	}
	w.close()

	w.open("rsm:SupplyChainTradeTransaction")

	// --- Lines
	for i, l := range in.Lines {
		id := l.ID
		if id == "" {
			id = strconv.Itoa(i + 1)
		}
		w.open("ram:IncludedSupplyChainTradeLineItem")
		w.open("ram:AssociatedDocumentLineDocument")
		w.text("ram:LineID", id)
		w.close()

		w.open("ram:SpecifiedTradeProduct")
		w.textIf("ram:SellerAssignedID", l.SellerItemID)
		w.textIf("ram:BuyerAssignedID", l.BuyerItemID)
		w.text("ram:Name", l.Name)
		w.textIf("ram:Description", l.Description)
		w.close()

		w.open("ram:SpecifiedLineTradeAgreement")
		w.open("ram:NetPriceProductTradePrice")
		w.text("ram:ChargeAmount", l.UnitPrice.fixedTrim(2, 4))
		w.close()
		w.close()

		w.open("ram:SpecifiedLineTradeDelivery")
		w.text("ram:BilledQuantity", l.Quantity.fixedTrim(0, 4), "unitCode", l.UnitCode)
		w.close()

		w.open("ram:SpecifiedLineTradeSettlement")
		w.open("ram:ApplicableTradeTax")
		w.text("ram:TypeCode", "VAT")
		w.text("ram:CategoryCode", string(l.VATCategory))
		if l.VATCategory != VATNotSubject {
			w.text("ram:RateApplicablePercent", l.VATRate.Fixed(2))
		}
		w.close()
		w.open("ram:SpecifiedTradeSettlementLineMonetarySummation")
		w.text("ram:LineTotalAmount", l.LineNet().Fixed(2))
		w.close()
		w.close()

		w.close() // line item
	}

	// --- Header trade agreement (parties, references)
	w.open("ram:ApplicableHeaderTradeAgreement")
	w.textIf("ram:BuyerReference", in.BuyerReference)
	writeParty(w, "ram:SellerTradeParty", in.Seller, true)
	writeParty(w, "ram:BuyerTradeParty", in.Buyer, false)
	if in.OrderReference != "" {
		w.open("ram:BuyerOrderReferencedDocument")
		w.text("ram:IssuerAssignedID", in.OrderReference)
		w.close()
	}
	if in.ContractReference != "" {
		w.open("ram:ContractReferencedDocument")
		w.text("ram:IssuerAssignedID", in.ContractReference)
		w.close()
	}
	w.close()

	// --- Delivery
	deliverTo := in.DeliverTo
	deliverTo.CountryCode = strings.ToUpper(strings.TrimSpace(deliverTo.CountryCode))
	hasShipTo := deliverTo.CountryCode != ""
	if in.DeliveryDate.IsZero() && !hasShipTo {
		w.empty("ram:ApplicableHeaderTradeDelivery")
	} else {
		w.open("ram:ApplicableHeaderTradeDelivery")
		if hasShipTo {
			if strings.TrimSpace(deliverTo.Name) == "" {
				deliverTo.Name = in.Buyer.Name
			}
			if strings.TrimSpace(deliverTo.City) == "" {
				deliverTo.City = strings.TrimSpace(in.Buyer.City)
			}
			if deliverTo.City == "" {
				deliverTo.City = "-"
			}
			writeParty(w, "ram:ShipToTradeParty", deliverTo, false)
		}
		if !in.DeliveryDate.IsZero() {
			w.open("ram:ActualDeliverySupplyChainEvent")
			w.dateTime("ram:OccurrenceDateTime", in.DeliveryDate)
			w.close()
		}
		w.close()
	}

	// --- Settlement
	w.open("ram:ApplicableHeaderTradeSettlement")
	w.textIf("ram:PaymentReference", in.Payment.Reference)
	w.text("ram:InvoiceCurrencyCode", in.Currency)

	if pm := in.Payment; pm.MeansCode != "" {
		w.open("ram:SpecifiedTradeSettlementPaymentMeans")
		w.text("ram:TypeCode", pm.MeansCode)
		if pm.IBAN != "" {
			w.open("ram:PayeePartyCreditorFinancialAccount")
			w.text("ram:IBANID", normalizeIBAN(pm.IBAN))
			w.textIf("ram:AccountName", pm.AccountName)
			w.close()
		}
		if pm.BIC != "" {
			w.open("ram:PayeeSpecifiedCreditorFinancialInstitution")
			w.text("ram:BICID", strings.ToUpper(strings.ReplaceAll(pm.BIC, " ", "")))
			w.close()
		}
		w.close()
	}

	for _, b := range tot.VATBreakdown {
		w.open("ram:ApplicableTradeTax")
		w.text("ram:CalculatedAmount", b.Tax.Fixed(2))
		w.text("ram:TypeCode", "VAT")
		w.textIf("ram:ExemptionReason", b.ExemptionReason)
		w.text("ram:BasisAmount", b.Basis.Fixed(2))
		w.text("ram:CategoryCode", string(b.Category))
		w.textIf("ram:ExemptionReasonCode", b.ExemptionReasonCode)
		if b.Category != VATNotSubject {
			w.text("ram:RateApplicablePercent", b.Rate.Fixed(2))
		}
		w.close()
	}

	if !in.ServicePeriodStart.IsZero() {
		w.open("ram:BillingSpecifiedPeriod")
		w.dateTime("ram:StartDateTime", in.ServicePeriodStart)
		w.dateTime("ram:EndDateTime", in.ServicePeriodEnd)
		w.close()
	}

	if in.Payment.Terms != "" || !in.Payment.DueDate.IsZero() {
		w.open("ram:SpecifiedTradePaymentTerms")
		w.textIf("ram:Description", in.Payment.Terms)
		if !in.Payment.DueDate.IsZero() {
			w.dateTime("ram:DueDateDateTime", in.Payment.DueDate)
		}
		w.close()
	}

	w.open("ram:SpecifiedTradeSettlementHeaderMonetarySummation")
	w.text("ram:LineTotalAmount", tot.LineTotal.Fixed(2))
	w.text("ram:TaxBasisTotalAmount", tot.TaxBasis.Fixed(2))
	w.text("ram:TaxTotalAmount", tot.TaxTotal.Fixed(2), "currencyID", in.Currency)
	if !tot.RoundingAmount.IsZero() {
		w.text("ram:RoundingAmount", tot.RoundingAmount.Fixed(2))
	}
	w.text("ram:GrandTotalAmount", tot.GrandTotal.Fixed(2))
	if !tot.Prepaid.IsZero() {
		w.text("ram:TotalPrepaidAmount", tot.Prepaid.Fixed(2))
	}
	w.text("ram:DuePayableAmount", tot.DuePayable.Fixed(2))
	w.close()

	w.close() // ApplicableHeaderTradeSettlement
	w.close() // SupplyChainTradeTransaction
	w.close() // CrossIndustryInvoice
	return w.buf.Bytes(), nil
}

func writeParty(w *xw, tag string, pt Party, seller bool) {
	w.open(tag)
	w.textIf("ram:ID", pt.ID)
	w.text("ram:Name", pt.Name)
	if pt.LegalID != "" {
		w.open("ram:SpecifiedLegalOrganization")
		if pt.LegalIDScheme != "" {
			w.text("ram:ID", pt.LegalID, "schemeID", pt.LegalIDScheme)
		} else {
			w.text("ram:ID", pt.LegalID)
		}
		w.close()
	}
	c := pt.Contact
	if c.Name != "" || c.Phone != "" || c.Email != "" {
		w.open("ram:DefinedTradeContact")
		w.textIf("ram:PersonName", c.Name)
		if c.Phone != "" {
			w.open("ram:TelephoneUniversalCommunication")
			w.text("ram:CompleteNumber", c.Phone)
			w.close()
		}
		if c.Email != "" {
			w.open("ram:EmailURIUniversalCommunication")
			w.text("ram:URIID", c.Email)
			w.close()
		}
		w.close()
	}
	w.open("ram:PostalTradeAddress")
	w.textIf("ram:PostcodeCode", pt.PostCode)
	w.textIf("ram:LineOne", pt.Street)
	w.textIf("ram:LineTwo", pt.Street2)
	w.text("ram:CityName", pt.City)
	w.text("ram:CountryID", pt.CountryCode)
	w.close()
	if pt.ElectronicAddress != "" {
		scheme := pt.ElectronicAddressScheme
		if scheme == "" {
			scheme = "EM"
		}
		w.open("ram:URIUniversalCommunication")
		w.text("ram:URIID", pt.ElectronicAddress, "schemeID", scheme)
		w.close()
	}
	if pt.VATID != "" {
		w.open("ram:SpecifiedTaxRegistration")
		w.text("ram:ID", strings.ReplaceAll(pt.VATID, " ", ""), "schemeID", "VA")
		w.close()
	}
	if seller && pt.TaxNumber != "" {
		w.open("ram:SpecifiedTaxRegistration")
		w.text("ram:ID", pt.TaxNumber, "schemeID", "FC")
		w.close()
	}
	w.close()
}

// ---- tiny indenting XML writer (keeps namespace prefixes and element order under control)

type xw struct {
	buf   bytes.Buffer
	stack []string
}

func (w *xw) indent() {
	for range w.stack {
		w.buf.WriteString("  ")
	}
}

func (w *xw) attrs(kv []string) {
	for i := 0; i+1 < len(kv); i += 2 {
		w.buf.WriteString(" " + kv[i] + `="` + esc(kv[i+1]) + `"`)
	}
}

func (w *xw) open(name string, attrs ...string) {
	w.indent()
	w.buf.WriteString("<" + name)
	w.attrs(attrs)
	w.buf.WriteString(">\n")
	w.stack = append(w.stack, name)
}

func (w *xw) close() {
	name := w.stack[len(w.stack)-1]
	w.stack = w.stack[:len(w.stack)-1]
	w.indent()
	w.buf.WriteString("</" + name + ">\n")
}

func (w *xw) empty(name string) {
	w.indent()
	w.buf.WriteString("<" + name + "/>\n")
}

func (w *xw) text(name, val string, attrs ...string) {
	w.indent()
	w.buf.WriteString("<" + name)
	w.attrs(attrs)
	w.buf.WriteString(">" + esc(val) + "</" + name + ">\n")
}

func (w *xw) textIf(name, val string, attrs ...string) {
	if strings.TrimSpace(val) != "" {
		w.text(name, val, attrs...)
	}
}

// dateTime writes <tag><udt:DateTimeString format="102">YYYYMMDD</...></tag>.
func (w *xw) dateTime(tag string, t time.Time) {
	w.open(tag)
	w.text("udt:DateTimeString", t.Format("20060102"), "format", "102")
	w.close()
}

func esc(s string) string {
	var b bytes.Buffer
	_ = xml.EscapeText(&b, []byte(s))
	return b.String()
}
