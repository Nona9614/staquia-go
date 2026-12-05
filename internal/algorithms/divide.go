package algorithms

// Divide is number / divisor, rounded down.
func Divide(base int, number Digits, divisor uint64) Digits {
	var quotient Digits
	quotient.Upper = number.Upper
	var remainder uint64
	for n := number.Upper; n >= 0; n-- {
		// Wrapping like the Rust u64, only absurd counts could reach it
		value := remainder*uint64(base) + uint64(number.At(n))
		remainder = value % divisor
		quotient.Set(n, int(value/divisor))
	}
	quotient.Compact()
	return quotient
}
