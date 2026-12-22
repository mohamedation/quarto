// Copyright 2026 Carlos Munoz and the Folio Authors
// Copyright 2026 mohamedation
// SPDX-License-Identifier: Apache-2.0

package zugferd

import (
	"bytes"
	"encoding/xml"
	"io"
	"strings"
	"testing"
)

type xnode struct {
	XMLName  xml.Name
	Attrs    []xml.Attr `xml:",any,attr"`
	Chardata string     `xml:",chardata"`
	Children []xnode    `xml:",any"`
}

func parseXNode(t *testing.T, data []byte) *xnode {
	t.Helper()
	var n xnode
	if err := xml.Unmarshal(data, &n); err != nil {
		t.Fatalf("xml.Unmarshal: %v", err)
	}
	return &n
}

func (n *xnode) child(local string) *xnode {
	for i := range n.Children {
		if n.Children[i].XMLName.Local == local {
			return &n.Children[i]
		}
	}
	return nil
}

func (n *xnode) children(local string) []*xnode {
	var out []*xnode
	for i := range n.Children {
		if n.Children[i].XMLName.Local == local {
			out = append(out, &n.Children[i])
		}
	}
	return out
}

func (n *xnode) at(t *testing.T, path string) *xnode {
	t.Helper()
	cur := n
	for _, seg := range strings.Split(path, ".") {
		next := cur.child(seg)
		if next == nil {
			t.Fatalf("missing element %q under path %q", seg, path)
		}
		cur = next
	}
	return cur
}

func (n *xnode) text() string {
	return strings.TrimSpace(n.Chardata)
}

func (n *xnode) attr(local string) string {
	for _, a := range n.Attrs {
		if a.Name.Local == local {
			return a.Value
		}
	}
	return ""
}

func (n *xnode) childIndex(local string) int {
	for i := range n.Children {
		if n.Children[i].XMLName.Local == local {
			return i
		}
	}
	return -1
}

func assertOrder(t *testing.T, n *xnode, names ...string) {
	t.Helper()
	prevIdx := -1
	prevName := ""
	for _, name := range names {
		idx := n.childIndex(name)
		if idx < 0 {
			t.Fatalf("missing child %q (expected after %q)", name, prevName)
		}
		if idx <= prevIdx {
			t.Errorf("element order: %q (index %d) does not come after %q (index %d)", name, idx, prevName, prevIdx)
		}
		prevIdx, prevName = idx, name
	}
}

func TestXMLWellFormedAndValues(t *testing.T) {
	for _, p := range []Profile{ProfileEN16931, ProfileXRechnung} {
		inv := sampleInvoice()
		if p == ProfileXRechnung {
			inv = xrechnungInvoice()
		}
		b, err := inv.XML(p)
		if err != nil {
			t.Fatalf("%v: %v", p, err)
		}
		dec := xml.NewDecoder(bytes.NewReader(b))
		for {
			if _, err := dec.Token(); err == io.EOF {
				break
			} else if err != nil {
				t.Fatalf("%v: not well-formed: %v", p, err)
			}
		}
		s := string(b)
		for _, must := range []string{
			"<ram:GrandTotalAmount>401.63<",
			"<ram:DuePayableAmount>401.63<",
			"DE89370400440532013000",
			"123 Main Street",
			"<ram:ID>2024-001<",
			`format="102">20240115<`,
		} {
			if !strings.Contains(s, must) {
				t.Errorf("%v: XML lacks %q", p, must)
			}
		}
		if p == ProfileXRechnung && !strings.Contains(s, "xrechnung_3.0") {
			t.Error("XRechnung guideline id missing")
		}
		if p == ProfileEN16931 && strings.Contains(s, "xrechnung") {
			t.Error("EN16931 must not carry the XRechnung id")
		}
		if p == ProfileEN16931 && !strings.Contains(s, guidelineEN16931) {
			t.Error("EN 16931 guideline id missing")
		}
	}
}

func TestXMLDeterministic(t *testing.T) {
	inv := sampleInvoice()
	a, err := inv.XML(ProfileEN16931)
	if err != nil {
		t.Fatalf("XML: %v", err)
	}
	b, err := inv.XML(ProfileEN16931)
	if err != nil {
		t.Fatalf("XML: %v", err)
	}
	if !bytes.Equal(a, b) {
		t.Error("two XML generations from the same Invoice differ")
	}
}

func TestXMLElementOrderMatchesSchema(t *testing.T) {
	out, err := sampleInvoice().XML(ProfileEN16931)
	if err != nil {
		t.Fatalf("XML: %v", err)
	}
	root := parseXNode(t, out)
	assertOrder(t, root,
		"ExchangedDocumentContext",
		"ExchangedDocument",
		"SupplyChainTradeTransaction")

	transaction := root.at(t, "SupplyChainTradeTransaction")
	if transaction.childIndex("IncludedSupplyChainTradeLineItem") < 0 {
		t.Fatal("EN 16931 output has no IncludedSupplyChainTradeLineItem to order-check")
	}
	assertOrder(t, transaction,
		"IncludedSupplyChainTradeLineItem",
		"ApplicableHeaderTradeAgreement",
		"ApplicableHeaderTradeDelivery",
		"ApplicableHeaderTradeSettlement")

	summation := transaction.at(t, "ApplicableHeaderTradeSettlement.SpecifiedTradeSettlementHeaderMonetarySummation")
	assertOrder(t, summation,
		"LineTotalAmount",
		"TaxBasisTotalAmount",
		"TaxTotalAmount",
		"GrandTotalAmount",
		"DuePayableAmount")

	if got := len(transaction.children("IncludedSupplyChainTradeLineItem")); got != 3 {
		t.Errorf("IncludedSupplyChainTradeLineItem count = %d, want 3", got)
	}
}

func TestXMLShipToCountry(t *testing.T) {
	inv := sampleInvoice()
	inv.DeliveryDate = inv.IssueDate
	inv.DeliverTo = Party{Name: "Example GmbH", Street: "Zustellweg 1", PostCode: "1010", City: "Wien", CountryCode: "AT"}
	out, err := inv.XML(ProfileEN16931)
	if err != nil {
		t.Fatalf("XML: %v", err)
	}
	s := string(out)
	if !strings.Contains(s, "<ram:ShipToTradeParty>") {
		t.Fatalf("missing ShipToTradeParty:\n%s", s)
	}
	if !strings.Contains(s, "<ram:CountryID>AT</ram:CountryID>") {
		t.Fatalf("missing deliver-to country AT:\n%s", s)
	}
	delivery := parseXNode(t, out).at(t, "SupplyChainTradeTransaction.ApplicableHeaderTradeDelivery")
	assertOrder(t, delivery, "ShipToTradeParty", "ActualDeliverySupplyChainEvent")
}

func TestXMLRoundingAmount(t *testing.T) {
	inv := sampleInvoice()
	inv.RoundingAmount = MustDecimal("0.02")
	out, err := inv.XML(ProfileEN16931)
	if err != nil {
		t.Fatalf("XML: %v", err)
	}
	s := string(out)
	if !strings.Contains(s, "<ram:RoundingAmount>0.02<") {
		t.Errorf("expected RoundingAmount in XML, got:\n%s", s)
	}
	if !strings.Contains(s, "<ram:DuePayableAmount>401.65<") {
		t.Errorf("expected due payable 401.65, got:\n%s", s)
	}
	summation := parseXNode(t, out).at(t, "SupplyChainTradeTransaction.ApplicableHeaderTradeSettlement.SpecifiedTradeSettlementHeaderMonetarySummation")
	assertOrder(t, summation,
		"LineTotalAmount",
		"TaxBasisTotalAmount",
		"TaxTotalAmount",
		"RoundingAmount",
		"GrandTotalAmount",
		"DuePayableAmount")
}

func TestXMLFourDecimalUnitPrice(t *testing.T) {
	inv := sampleInvoice()
	inv.Lines = []LineItem{{
		Name: "Discounted item", Quantity: MustDecimal("2"), UnitCode: "C62",
		UnitPrice: MustDecimal("1.2345"), VATCategory: VATStandard, VATRate: MustDecimal("19"),
	}}
	out, err := inv.XML(ProfileEN16931)
	if err != nil {
		t.Fatalf("XML: %v", err)
	}
	if !strings.Contains(string(out), "<ram:ChargeAmount>1.2345<") {
		t.Errorf("expected 4-decimal unit price in XML, got:\n%s", out)
	}
	if got := inv.CalculateTotals().LineTotal.Fixed(2); got != "2.47" {
		t.Errorf("line total = %s, want 2.47 (2 * 1.2345 rounded)", got)
	}
}
