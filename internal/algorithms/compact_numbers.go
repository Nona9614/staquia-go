package algorithms

// CompactNumbers aligns two numbers (see HalfMode), sorts them and moves their common most significant digits to
// repeated.
func CompactNumbers(number1, number2, repeated *Digits, mode HalfMode) {
	diff := number1.Upper - number2.Upper
	switch mode {
	case Between:
		if diff < 0 {
			number1.Expand(-diff)
		} else if diff > 0 {
			number2.Expand(diff)
		}
	case Diverge:
		if diff < 0 {
			number1.Extend(-diff)
		} else if diff > 0 {
			number2.Extend(diff)
		}
	}
	if number1.Compare(number2) > 0 {
		temp := number1.Duplicate()
		*number1 = *number2
		*number2 = temp
	}
	// The common digits, from the most significant
	var codes []int
	for index := number1.Upper; index > -1; index-- {
		code1, code2 := number1.At(index), number2.At(index)
		if code1 != code2 {
			break
		}
		number1.Pop()
		number2.Pop()
		codes = append(codes, code1)
	}
	repeated.Upper = len(codes) - 1
	ix := repeated.Upper
	for _, code := range codes {
		repeated.Set(ix, code)
		ix--
	}
}
