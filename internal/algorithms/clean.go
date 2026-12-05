package algorithms

// Clean removes the least significant digits of value that are not needed to stay between before and after.
func Clean(value, before, after Digits) Digits {
	n := value.Upper
	br := value.Lower - 1
	beforeIndex, afterIndex := br, br
	for beforeIndex == br && afterIndex == br && n >= value.Lower {
		b, v, a := before.At(n), value.At(n), after.At(n)
		if b < v {
			beforeIndex = n
		}
		if v < a {
			afterIndex = n
		}
		if beforeIndex != br || afterIndex != br {
			break
		}
		n--
	}
	if beforeIndex == br && afterIndex == br {
		return value
	}
	if afterIndex == br {
		for afterIndex == br && n >= value.Lower {
			if value.At(n) < after.At(n) {
				afterIndex = n
				break
			}
			n--
		}
		if afterIndex == br {
			return value
		}
	} else {
		for beforeIndex == br && n >= value.Lower {
			if before.At(n) < value.At(n) {
				beforeIndex = n
				break
			}
			n--
		}
		if beforeIndex == br {
			return value
		}
	}
	var number Digits
	number.Upper = value.Upper - n + value.Lower
	number.Lower = value.Lower
	for i := value.Upper; i >= n; i-- {
		number.Set(i-n+value.Lower, value.At(i))
	}
	return number
}
