package staquia

// The characters of a system and their digits (JavaScript aggregates/lexicon, Rust aggregates/lexicon).

// lexiconMiddle is the middle digit of the system as a character: the digit of the start position.
func lexiconMiddle(system *numberSystem) rune {
	sig := system.signature
	if sig.set != nil {
		// The middle digit of 1...base - 1, the same digit the range formula gives
		return sig.character(uint16(divCeil(system.base-1, 2)))
	}
	return rune(divCeil(int(sig.last)+int(sig.first)-1, 2))
}

// lexiconCode is the digit of a character, false when it is not a digit of the system.
func lexiconCode(system *numberSystem, character rune) (uint16, bool) {
	sig := system.signature
	if sig.set != nil {
		return digitIn(sig.set, character)
	}
	if character == sig.zero {
		return 0, true
	}
	if character >= sig.first && character <= sig.last {
		return uint16(character - sig.first + 1), true
	}
	return 0, false
}

// lexiconCharacter is the character of a digit.
func lexiconCharacter(sig signature, digit uint16) rune {
	if sig.set != nil {
		if int(digit) < len(sig.set) {
			return sig.set[digit]
		}
		return '�'
	}
	if digit == 0 {
		return sig.zero
	}
	return sig.first + rune(digit) - 1
}

// digitIn finds a character in a sorted set by bisection.
func digitIn(set []rune, character rune) (uint16, bool) {
	low, high := 0, len(set)-1
	for low <= high {
		middle := (low + high) / 2
		switch {
		case set[middle] == character:
			return uint16(middle), true
		case set[middle] < character:
			low = middle + 1
		default:
			high = middle - 1
		}
	}
	return 0, false
}

func divCeil(value, divisor int) int {
	return (value + divisor - 1) / divisor
}
