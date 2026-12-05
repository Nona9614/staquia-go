package algorithms

// DivergeOf is the shortest number between two others aligned by their most significant digit.
func DivergeOf(base int, value1, value2 Digits) Digits {
	before, after := value1.Duplicate(), value2.Duplicate()
	var repeated Digits
	CompactNumbers(&before, &after, &repeated, Diverge)
	middle := Half(base, before, after, true)
	value := Clean(middle, before, after)
	value.Stack(&repeated)
	return value
}
