package model

import (
	"math"
	"testing"
)

func TestFormatInternal(t *testing.T) {
	cases := []struct {
		v        float64
		dataType string
		mode     Mode
		want     string
	}{
		{255, "UBYTE", Decimal, "255"},
		{255, "UBYTE", Hex, "0xFF"},
		{5, "UBYTE", Binary, "00000101"},
		{-1, "SBYTE", Hex, "0xFF"},
		{-2, "SWORD", Hex, "0xFFFE"},
		{-2, "SWORD", Binary, "11111111 11111110"},
		{-2, "SWORD", Decimal, "-2"},
		{0x1234, "UWORD", Hex, "0x1234"},
		{1, "ULONG", Hex, "0x00000001"},
		{-1, "SLONG", Hex, "0xFFFFFFFF"},
		{4294967295, "ULONG", Hex, "0xFFFFFFFF"},
		{-1, "A_INT64", Hex, "0xFFFFFFFFFFFFFFFF"},
		{1 << 40, "A_UINT64", Hex, "0x0000010000000000"},
		{1, "FLOAT32_IEEE", Hex, "0x3F800000"},
		{-2.5, "FLOAT32_IEEE", Hex, "0xC0200000"},
		{1, "FLOAT64_IEEE", Hex, "0x3FF0000000000000"},
		{1, "FLOAT16_IEEE", Hex, "0x3C00"},
		{-2, "FLOAT16_IEEE", Hex, "0xC000"},
		{0.5, "FLOAT16_IEEE", Binary, "00111000 00000000"},
		{1.5, "FLOAT32_IEEE", Decimal, "1.5"},
		// without a data type there are no bits to show
		{10, "", Hex, "10"},
		{2.5, "", Binary, "2.5"},
	}
	for _, c := range cases {
		if got := FormatInternal(c.v, c.dataType, c.mode); got != c.want {
			t.Errorf("FormatInternal(%v, %q, %d) = %q, want %q", c.v, c.dataType, c.mode, got, c.want)
		}
	}
}

func TestFloat16Bits(t *testing.T) {
	cases := map[float64]uint16{
		0: 0x0000, 1: 0x3C00, -1: 0xBC00, 2: 0x4000, 65504: 0x7BFF, 0.333251953125: 0x3555,
		math.Inf(1): 0x7C00, math.Inf(-1): 0xFC00, 1e6: 0x7C00,
		6.103515625e-05:        0x0400,     // smallest normal number
		5.9604644775390625e-08: 0x0001,     // smallest subnormal number
		1.99951171875 + 0.0003: 0x3FFF + 1, // rounds up into the next exponent
	}
	for v, want := range cases {
		if got := float16bits(v); got != want {
			t.Errorf("float16bits(%v) = 0x%04X, want 0x%04X", v, got, want)
		}
	}
	if got := float16bits(math.NaN()); got&0x7C00 != 0x7C00 || got&0x03FF == 0 {
		t.Errorf("NaN: 0x%04X", got)
	}
}

func TestDecimalsAndNumbers(t *testing.T) {
	for format, want := range map[string]int{"%8.3": 3, `"%5.0"`: 0, "%6.2f": 2, "%d": -1, "": -1, "%4.x": -1} {
		if got := Decimals(format); got != want {
			t.Errorf("Decimals(%q) = %d, want %d", format, got, want)
		}
	}
	for want, got := range map[string]string{
		"12":        formatPhysical(12, -1),
		"12.50":     formatPhysical(12.5, 2),
		"0.1":       formatPhysical(0.1, -1),
		"0.3333333": formatPhysical(1.0/3, -1),
		"-7":        formatNumber(-7, -1),
		"1.5":       formatNumber(1.5, -1),
		"62,694":    Thousands(62694),
		"999":       Thousands(999),
		"1,000,000": Thousands(1000000),
	} {
		if got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
}
