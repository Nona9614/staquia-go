// Package digits is the number of the algorithms (JavaScript IDigits, Rust Digits): the digits of a number by their
// index, from Lower to Upper, the index 0 being the units. Negative indexes are the digits after the point.
package digits

// Capacity is the number of slots: enough for any position of any system (32 digits) and the work of the algorithms.
const Capacity = 128

// offset is the slot of the index 0, so the negative indexes have slots too.
const offset = 48

// Digits is a number with a fixed capacity. It is a value: assigning it copies every digit.
type Digits struct {
	slots [Capacity]int
	// Lower is the index of the least significant digit.
	Lower int
	// Upper is the index of the most significant digit.
	Upper int
}

// From is the number with these digits, the most significant first.
func From(values []uint16) Digits {
	var number Digits
	length := len(values)
	number.Upper = length - 1
	for i, digit := range values {
		number.Set(length-1-i, int(digit))
	}
	return number
}

// At is the digit at an index; the indexes outside the capacity are zeroes.
func (d *Digits) At(index int) int {
	slot := index + offset
	if slot >= 0 && slot < Capacity {
		return d.slots[slot]
	}
	return 0
}

// Set writes the digit at an index; the indexes outside the capacity are ignored.
func (d *Digits) Set(index, value int) {
	slot := index + offset
	if slot >= 0 && slot < Capacity {
		d.slots[slot] = value
	}
}

// Update adds an offset to the digit at an index.
func (d *Digits) Update(index, by int) {
	d.Set(index, d.At(index)+by)
}

// Remove sets the digit at an index to zero.
func (d *Digits) Remove(index int) {
	d.Set(index, 0)
}

// Duplicate is a copy of the digits from Lower to Upper only: every other slot is a zero.
func (d *Digits) Duplicate() Digits {
	var number Digits
	for i := d.Lower; i <= d.Upper; i++ {
		number.Set(i, d.At(i))
	}
	number.Lower = d.Lower
	number.Upper = d.Upper
	return number
}
