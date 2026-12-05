package algorithms

// Substract is |left - right| and whether left - right is negative.
func Substract(base int, left, right Digits) (Digits, bool) {
	var result Digits
	negative := false
	work := left.Duplicate()
	x := right.Lower
	for ; x <= right.Upper; x++ {
		value := work.At(x) - right.At(x)
		if value < 0 {
			work.Update(x+1, -1)
			value += base
		}
		result.Set(x, value)
	}
	result.Upper = x - 1
	if work.At(x) == -1 {
		result.Upper = x
		negative = true
		// The complement: base^x - result
		var restore Digits
		restore.Set(x, 1)
		for i := 0; i <= x; i++ {
			value := restore.At(i) - result.At(i)
			if value < 0 {
				restore.Update(i+1, -1)
				value += base
			}
			result.Set(i, value)
		}
	}
	result.Compact()
	return result, negative
}
