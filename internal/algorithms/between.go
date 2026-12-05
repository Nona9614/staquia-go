package algorithms

// BetweenOf is the middle of two numbers aligned by their units; round rounds a middle with decimals up when there is
// room for it.
func BetweenOf(base int, before, after Digits, round bool) Digits {
	low, high := before.Duplicate(), after.Duplicate()
	var repeated Digits
	CompactNumbers(&low, &high, &repeated, Between)
	value := Half(base, low, high, round)
	value.Stack(&repeated)
	return value
}
