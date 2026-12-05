package digits

// Pop removes the most significant digit.
func (d *Digits) Pop() {
	d.Remove(d.Upper)
	d.Upper--
}

// Compact removes the zeroes before the most significant digit, keeping one digit.
func (d *Digits) Compact() {
	top := d.Upper
	for n := d.Upper; n >= d.Lower; n-- {
		if d.At(n) != 0 {
			break
		}
		d.Remove(n)
		top--
	}
	if top < 0 {
		d.Lower = 0
		top = 0
		d.Set(0, 0)
	}
	d.Upper = top
}

// Expand adds size zeroes before the most significant digit.
func (d *Digits) Expand(size int) {
	top := d.Upper
	d.Upper = top + size
	for i := top + 1; i < size+top+1; i++ {
		d.Set(i, 0)
	}
}

// Extend adds size zeroes after the least significant digit: every digit moves size places up.
func (d *Digits) Extend(size int) {
	top := d.Upper
	d.Upper = size + top
	for n := top; n >= 0; n-- {
		d.Set(n+size, d.At(n))
	}
	for n := 0; n < size; n++ {
		d.Set(n, 0)
	}
}

// Stack puts the digits of other above the most significant digit.
func (d *Digits) Stack(other *Digits) {
	top := d.Upper
	for i := other.Lower; i <= other.Upper; i++ {
		top++
		d.Set(top, other.At(i))
	}
	d.Upper = top
}

// Shrink removes the size least significant digits, keeping one digit.
func (d *Digits) Shrink(size int) {
	if size <= 0 {
		return
	}
	top := d.Upper
	for n := d.Lower; n <= top-size; n++ {
		d.Set(n, d.At(n+size))
	}
	for n := max(top-size+1, d.Lower); n <= top; n++ {
		d.Remove(n)
	}
	d.Upper = max(top-size, d.Lower)
}

// Len is the number of digits.
func (d *Digits) Len() int {
	return max(d.Upper-d.Lower+1, 0)
}

// IsZero is true for the single digit zero.
func (d *Digits) IsZero() bool {
	return d.Upper == 0 && d.Lower == 0 && d.At(0) == 0
}
