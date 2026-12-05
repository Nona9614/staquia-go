package digits

// Compare is -1, 0 or 1 when d is less than, equal to or greater than right, ignoring the zeroes before the most
// significant digit and after the least significant one (JavaScript number/compare).
func (d *Digits) Compare(right *Digits) int {
	left := d
	minUpper := min(left.Upper, right.Upper)
	maxLower := max(left.Lower, right.Lower)
	if left.Upper != right.Upper {
		for n := max(left.Upper, right.Upper); n > minUpper; n-- {
			l, r := 0, 0
			if n <= left.Upper {
				l = left.At(n)
			}
			if n <= right.Upper {
				r = right.At(n)
			}
			if l != r {
				return sign(l, r)
			}
		}
	}
	for n := minUpper; n >= maxLower; n-- {
		if l, r := left.At(n), right.At(n); l != r {
			return sign(l, r)
		}
	}
	if left.Lower != right.Lower {
		lowest := min(left.Lower, right.Lower)
		for n := maxLower - 1; n >= lowest; n-- {
			l, r := 0, 0
			if n >= left.Lower {
				l = left.At(n)
			}
			if n >= right.Lower {
				r = right.At(n)
			}
			if l != r {
				return sign(l, r)
			}
		}
	}
	return 0
}

func sign(l, r int) int {
	if l < r {
		return -1
	}
	return 1
}
