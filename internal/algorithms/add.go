package algorithms

// Add is left + right.
func Add(base int, left, right Digits) Digits {
	var sum Digits
	upper := max(left.Upper, right.Upper)
	carry := 0
	for n := 0; n <= upper; n++ {
		digit := left.At(n) + right.At(n) + carry
		carry = 0
		if digit >= base {
			carry = 1
		}
		sum.Set(n, digit-carry*base)
	}
	sum.Upper = upper
	if carry != 0 {
		sum.Upper++
		sum.Set(sum.Upper, carry)
	}
	return sum
}
