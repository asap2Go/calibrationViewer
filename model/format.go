// Package model prepares what the viewer shows: the loaded data sets, the
// searchable list of their elements, the rows of the detail view and the
// cells of the value tables. It does not use the GUI toolkit, so everything
// in it is tested directly.
package model

import (
	"math"
	"strconv"
	"strings"
)

// Mode is the way values are written.
type Mode int

const (
	// Physical shows converted values, and texts for verbal conversions.
	Physical Mode = iota
	// Decimal shows the internal values of the ECU as decimal numbers.
	Decimal
	// Hex shows the internal values as they are stored, in hexadecimal.
	Hex
	// Binary shows the internal values as they are stored, bit by bit.
	Binary
)

// dataTypes holds size and kind of the data types of an A2L file.
var dataTypes = map[string]struct {
	bits   int
	float  bool
	signed bool
}{
	"UBYTE": {8, false, false}, "SBYTE": {8, false, true},
	"UWORD": {16, false, false}, "SWORD": {16, false, true},
	"ULONG": {32, false, false}, "SLONG": {32, false, true},
	"A_UINT64": {64, false, false}, "A_INT64": {64, false, true},
	"FLOAT16_IEEE": {16, true, false}, "FLOAT32_IEEE": {32, true, false}, "FLOAT64_IEEE": {64, true, false},
}

// FormatInternal writes an internal value of the given data type. In Hex
// and Binary it shows the bits the ECU stores: two's complement for signed
// integers, the IEEE 754 pattern for floating point numbers. Without a data
// type there are no bits to show and the number is written in decimal.
func FormatInternal(v float64, dataType string, mode Mode) string {
	dt, known := dataTypes[dataType]
	if mode == Decimal || mode == Physical || !known || math.IsNaN(v) && !dt.float {
		return formatNumber(v, -1)
	}
	var bits uint64
	switch {
	case dt.float && dt.bits == 64:
		bits = math.Float64bits(v)
	case dt.float && dt.bits == 32:
		bits = uint64(math.Float32bits(float32(v)))
	case dt.float:
		bits = uint64(float16bits(v))
	case v < 0:
		bits = uint64(int64(v))
	default:
		bits = uint64(v)
	}
	if dt.bits < 64 {
		bits &= 1<<uint(dt.bits) - 1
	}
	if mode == Hex {
		s := strings.ToUpper(strconv.FormatUint(bits, 16))
		return "0x" + strings.Repeat("0", dt.bits/4-len(s)) + s
	}
	s := strconv.FormatUint(bits, 2)
	s = strings.Repeat("0", dt.bits-len(s)) + s
	var b strings.Builder
	for i := 0; i < len(s); i += 8 {
		if i > 0 {
			b.WriteByte(' ')
		}
		b.WriteString(s[i : i+8])
	}
	return b.String()
}

// float16bits returns the IEEE 754 half precision pattern of v, rounded to
// the nearest representable value.
func float16bits(v float64) uint16 {
	var sign uint16
	if math.Signbit(v) {
		sign = 0x8000
		v = -v
	}
	switch {
	case math.IsNaN(v):
		return sign | 0x7E00
	case v >= 65520: // rounds to infinity
		return sign | 0x7C00
	case v == 0:
		return sign
	}
	frac, exp := math.Frexp(v) // v = frac * 2^exp, frac in [0.5, 1)
	exp--                      // v = (2*frac) * 2^exp, 2*frac in [1, 2)
	if exp < -14 {
		// subnormal: a multiple of 2^-24
		return sign | uint16(math.RoundToEven(v*(1<<24)))
	}
	mant := math.RoundToEven((2*frac - 1) * 1024)
	// a mantissa that rounds up to 1024 carries into the exponent
	return sign | uint16((exp+15)<<10+int(mant))
}

// Decimals returns the number of decimal places of an A2L display format
// ("%8.3"), or -1 when the format does not say.
func Decimals(format string) int {
	f := strings.Trim(format, "\" ")
	i := strings.IndexByte(f, '.')
	if i < 0 {
		return -1
	}
	d, err := strconv.Atoi(strings.TrimRight(f[i+1:], "fFeEgGdD"))
	if err != nil || d < 0 || d > 20 {
		return -1
	}
	return d
}

// formatNumber writes a number with the given decimal places, or in the
// shortest form that reads back as the same number when decimals is
// negative.
func formatNumber(v float64, decimals int) string {
	if decimals < 0 {
		if v == math.Trunc(v) && math.Abs(v) < 1e15 {
			return strconv.FormatFloat(v, 'f', 0, 64)
		}
		return strconv.FormatFloat(v, 'g', -1, 64)
	}
	return strconv.FormatFloat(v, 'f', decimals, 64)
}

// formatPhysical writes a physical value: with the decimal places of the
// display format, or with at most seven significant digits without one, so
// that the noise of a floating point conversion is not shown.
func formatPhysical(v float64, decimals int) string {
	if decimals >= 0 {
		return strconv.FormatFloat(v, 'f', decimals, 64)
	}
	if v == math.Trunc(v) && math.Abs(v) < 1e15 {
		return strconv.FormatFloat(v, 'f', 0, 64)
	}
	return strconv.FormatFloat(v, 'g', 7, 64)
}

// Thousands writes a count with separators: 62694 as 62,694.
func Thousands(n int) string {
	s := strconv.Itoa(n)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}
