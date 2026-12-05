package algorithms

// Half is the middle of two aligned numbers, with one decimal when it is not exact (rounded up with round when there
// is room for it).
func Half(base int, before, after Digits, round bool) Digits {
	var value Digits
	value.Lower = -1
	value.Upper = before.Upper
	// The JavaScript version works with halves (x.5), these are doubled to stay integers
	trailing2 := 0
	for i := value.Upper; i >= value.Lower; i-- {
		q2 := after.At(i) + before.At(i) + trailing2
		m2 := ((q2 % 2) + 2) % 2
		value.Set(i, (q2-m2)/2)
		trailing2 = m2 * base
	}
	hasDecimals := value.At(-1) != 0
	substraction, negative := Substract(base, after, before)
	roundable := !negative && !(substraction.Upper == 0 && substraction.At(0) < 3)
	if !hasDecimals {
		value.Remove(-1)
		value.Lower = 0
	}
	if hasDecimals && round && roundable {
		value.Remove(-1)
		value.Lower = 0
		value.Update(0, 1)
	}
	ResolveOverflow(base, &value)
	return value
}
