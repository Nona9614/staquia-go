package algorithms

// Before is value - 1; trim removes the zeroes before the most significant digit first.
func Before(base int, value Digits, trim bool) Digits {
	number := value.Duplicate()
	number.Update(0, -1)
	if trim {
		number.Compact()
	}
	number.Expand(1)
	for n := number.Lower; n <= number.Upper; n++ {
		if number.At(n) >= 0 {
			break
		}
		number.Update(n, base)
		number.Update(n+1, -1)
	}
	if number.At(number.Upper) <= 0 {
		number.Pop()
	}
	return number
}
