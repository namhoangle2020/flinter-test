package domain

import "fmt"

// MicrosPerUnit is the number of micro-units in one currency unit.
const MicrosPerUnit = 1_000_000

// Money is an amount of USD stored as integer micro-dollars so that summing
// millions of values stays exact.
type Money int64

// String formats the amount with two decimals, rounding half up.
func (m Money) String() string {
	return formatFixed(int64(m), MicrosPerUnit, 2)
}

// formatFixed renders numerator/denominator with the given number of decimals,
// rounding half up. Both operands must be non-negative and denominator > 0.
func formatFixed(numerator, denominator int64, decimals int) string {
	scale := int64(1)
	for i := 0; i < decimals; i++ {
		scale *= 10
	}
	scaled := roundDiv(numerator*scale, denominator)
	return fmt.Sprintf("%d.%0*d", scaled/scale, decimals, scaled%scale)
}

func roundDiv(numerator, denominator int64) int64 {
	return (numerator + denominator/2) / denominator
}
