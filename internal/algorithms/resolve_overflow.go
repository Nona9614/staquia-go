package algorithms

// ResolveOverflow carries the digits that reached the base.
func ResolveOverflow(base int, number *Digits) {
	for n := number.Lower; n <= number.Upper; n++ {
		if number.At(n) >= base {
			number.Update(n, -base)
			number.Update(n+1, 1)
		}
	}
}
