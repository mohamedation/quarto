// Copyright 2026 Carlos Munoz and the Folio Authors
// Copyright 2026 mohamedation
// SPDX-License-Identifier: Apache-2.0

package zugferd

import (
	"fmt"
	"math/big"
	"regexp"
	"strconv"
	"strings"
)

// Decimal is an exact, arbitrary-precision decimal number. Invoices must never
// be calculated with float64, so all monetary values, quantities and VAT rates
// use this type. The zero value is a valid 0. Decimal values are immutable.
type Decimal struct{ r *big.Rat }

var decimalRe = regexp.MustCompile(`^[+-]?(\d+(\.\d*)?|\.\d+)$`)

// NewDecimal parses a plain decimal string such as "19.99" or "-3".
// Separators other than '.', exponents and fractions are rejected.
func NewDecimal(s string) (Decimal, error) {
	s = strings.TrimSpace(s)
	if !decimalRe.MatchString(s) {
		return Decimal{}, fmt.Errorf("zugferd: invalid decimal %q", s)
	}
	r, ok := new(big.Rat).SetString(s)
	if !ok {
		return Decimal{}, fmt.Errorf("zugferd: invalid decimal %q", s)
	}
	return Decimal{r}, nil
}

// MustDecimal is like NewDecimal but panics on invalid input. Handy for literals.
func MustDecimal(s string) Decimal {
	d, err := NewDecimal(s)
	if err != nil {
		panic(err)
	}
	return d
}

// DecimalFromInt returns n as a Decimal.
func DecimalFromInt(n int64) Decimal { return Decimal{new(big.Rat).SetInt64(n)} }

// DecimalFromFloat converts a float using its shortest round-trip representation.
// Prefer NewDecimal for amounts that come from strings or databases.
func DecimalFromFloat(f float64) Decimal {
	return MustDecimal(strconv.FormatFloat(f, 'f', -1, 64))
}

func (d Decimal) rat() *big.Rat {
	if d.r == nil {
		return new(big.Rat)
	}
	return d.r
}

// Add returns d+o.
func (d Decimal) Add(o Decimal) Decimal { return Decimal{new(big.Rat).Add(d.rat(), o.rat())} }

// Sub returns d-o.
func (d Decimal) Sub(o Decimal) Decimal { return Decimal{new(big.Rat).Sub(d.rat(), o.rat())} }

// Mul returns d*o.
func (d Decimal) Mul(o Decimal) Decimal { return Decimal{new(big.Rat).Mul(d.rat(), o.rat())} }

// Cmp compares d and o and returns -1, 0 or +1.
func (d Decimal) Cmp(o Decimal) int { return d.rat().Cmp(o.rat()) }

// Sign returns -1, 0 or +1.
func (d Decimal) Sign() int { return d.rat().Sign() }

// IsZero reports whether d == 0.
func (d Decimal) IsZero() bool { return d.Sign() == 0 }

// Round rounds half away from zero ("commercial rounding") to the given
// number of decimal places, as required by EN 16931 for amounts.
func (d Decimal) Round(places int) Decimal {
	r := d.rat()
	scale := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(places)), nil)
	num := new(big.Int).Mul(r.Num(), scale)
	den := r.Denom()
	q, rem := new(big.Int).QuoRem(num, den, new(big.Int))
	twice := new(big.Int).Mul(new(big.Int).Abs(rem), big.NewInt(2))
	if twice.Cmp(den) >= 0 {
		if num.Sign() < 0 {
			q.Sub(q, big.NewInt(1))
		} else {
			q.Add(q, big.NewInt(1))
		}
	}
	return Decimal{new(big.Rat).SetFrac(q, scale)}
}

// Fixed rounds to places decimals and formats with exactly that many digits.
func (d Decimal) Fixed(places int) string {
	return d.Round(places).rat().FloatString(places)
}

// fixedTrim formats with at most maxPlaces and at least minPlaces decimals.
func (d Decimal) fixedTrim(minPlaces, maxPlaces int) string {
	s := d.Fixed(maxPlaces)
	if maxPlaces == 0 {
		return s
	}
	dot := strings.IndexByte(s, '.')
	for len(s)-dot-1 > minPlaces && s[len(s)-1] == '0' {
		s = s[:len(s)-1]
	}
	if minPlaces == 0 && strings.HasSuffix(s, ".") {
		s = s[:len(s)-1]
	}
	return s
}

// hasAtMost reports whether d has no more than places decimal digits.
func (d Decimal) hasAtMost(places int) bool { return d.Round(places).Cmp(d) == 0 }

// String returns the value with up to 10 decimals and no trailing zeros.
func (d Decimal) String() string {
	s := d.rat().FloatString(10)
	s = strings.TrimRight(s, "0")
	return strings.TrimSuffix(s, ".")
}

// MarshalJSON encodes the value as a JSON string to avoid float precision loss.
func (d Decimal) MarshalJSON() ([]byte, error) { return []byte(strconv.Quote(d.String())), nil }

// UnmarshalJSON accepts both JSON strings and numbers.
func (d *Decimal) UnmarshalJSON(b []byte) error {
	s := strings.Trim(string(b), `"`)
	if s == "null" {
		*d = Decimal{}
		return nil
	}
	v, err := NewDecimal(s)
	if err != nil {
		return err
	}
	*d = v
	return nil
}
