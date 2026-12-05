package algorithms

// After is value + 1; trim removes the zeroes before the most significant digit first.
func After(base int, value Digits, trim bool) Digits {
	number := value.Duplicate()
	number.Update(0, 1)
	if trim {
		number.Compact()
	}
	number.Expand(1)
	ResolveOverflow(base, &number)
	if number.At(number.Upper) == 0 {
		number.Pop()
	}
	return number
}
