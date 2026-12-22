# zugferd: Factur-X/ZUGFeRD e-invoice generation

Package `github.com/mohamedation/quarto/zugferd` turns a typed `Invoice`
into a UN/CEFACT Cross-Industry Invoice (CII) XML document and attaches
it to a `document.Document` as a PDF/A-3B associated file — the
Factur-X/ZUGFeRD hybrid e-invoice format. It builds on two primitives
quarto already ships: PDF/A-3 conformance with custom XMP extension
schemas (`document/pdfa.go`) and embedded files with `/AFRelationship`
(`document/attachment.go`).

## Standards background

Factur-X 1.0 (France) and ZUGFeRD 2.x (Germany) are the same
technical standard under two names. The embedded XML is UN/CEFACT
Cross-Industry Invoice (CII) D16B; EN 16931 defines the semantic
data model the XML carries. The standard defines five ascending
profiles: MINIMUM, BASIC WL, BASIC, EN 16931 (COMFORT), EXTENDED.

German E-Rechnung requires a structured invoice conforming to EN 16931.
MINIMUM and BASIC-WL do not qualify. This package implements the
EN 16931 profile for hybrid PDFs and XRechnung 3.0 for standalone XML.
BASIC and EXTENDED are out of scope.

Three consistency rules span the PDF, the XMP metadata, and the XML:
the attachment filename must be `factur-x.xml`, `AFRelationship` must
be `Alternative` for EN 16931, and the XMP `fx:ConformanceLevel` value
must match the profile encoded in the XML's guideline URN.
`Invoice.Attach` exists to keep those three in lockstep from one call
site.

## Package API

```go
package zugferd

type Profile int

const (
	ProfileEN16931 Profile = iota
	ProfileXRechnung
)

type Invoice struct {
	Number, TypeCode, Currency string
	IssueDate                  time.Time
	Seller, Buyer              Party
	Lines                      []LineItem
	Payment                    Payment
	// notes, references, delivery/service period, prepaid amount
}

func (inv *Invoice) Validate(p Profile) error
func (inv *Invoice) CalculateTotals() Totals
func (inv *Invoice) XML(p Profile) ([]byte, error)
func (inv *Invoice) Attach(doc *document.Document, p Profile) error
```

Callers fill the business fields (parties with postal addresses, lines
with quantity/unit price/VAT). `CalculateTotals` derives line nets, the
VAT breakdown, and document totals. `XML` and `Attach` validate first,
then write CII.

Guideline URNs:

| Profile | URN | `fx:ConformanceLevel` |
|---|---|---|
| EN 16931 | `urn:cen.eu:en16931:2017` | `EN 16931` |
| XRechnung 3.0 | `urn:cen.eu:en16931:2017#compliant#urn:xeinkauf.de:kosit:xrechnung_3.0` | `XRECHNUNG` |

`Attach` is the hybrid-PDF path and should be called with
`ProfileEN16931`. `ProfileXRechnung` is intended as standalone XML
(`Invoice.XML`); attaching it is possible but XRechnung is normally
delivered without a PDF.

## Amounts

`Decimal` is an exact `big.Rat` value. Quantities and unit prices may
have up to 4 decimals. Document amounts are rounded half away from
zero to 2 decimals, matching EN 16931 commercial rounding. Line net is
`quantity × unit price` rounded per line; VAT is calculated per
category/rate group from the summed net amounts.

The previous cents-only `Amount` type could not carry 4-decimal unit
prices and is gone.

## Validation strategy

`Invoice.Validate` is a pre-flight check, not a Schematron replacement.
It reports every problem at once (`errors.Join`) and covers:

- required header fields, ISO currency/country shape, type codes
- seller/buyer name, city, country; seller VAT ID or tax number
- at least one line; item name, unit, VAT category/rate rules
- 4-decimal limits on quantity and unit price
- due date or payment terms when an amount is due (BR-CO-25)
- IBAN check for credit-transfer payment means
- XRechnung extras: Leitweg-ID, seller contact, electronic addresses,
  post codes, payment instructions

Official validation (Mustang, KoSIT, veraPDF for PDF/A-3) is still
required before going live.

## Determinism

`Invoice.XML` output is byte-identical across repeated calls with the
same `Invoice` value: field order is fixed by the writer, `Decimal`
formatting is a pure function of the value, and no field is sourced
from wall-clock time.

## Known gaps

- No allowances/charges, preceding-invoice references, direct debit,
  delivery party, or UBL syntax. Prepaid amount is supported.
- EXTENDED profile is not implemented.
- Currency codes are shape-validated, not looked up against ISO 4217.
- `Attach` still owns `SetPdfA` and replaces any PDF/A config already
  on the document.
