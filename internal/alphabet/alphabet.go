// Package alphabet writes numbers with the alphabet for the tests of the number engine: "!" is 0, "a" is 1 and "z"
// is 26 (a base 27 system). The Go version of the JavaScript AlphabeticalDigits mock.
package alphabet

import (
	"fmt"
	"strings"

	"github.com/Nona9614/staquia-go/internal/digits"
)

// Base is the base of the alphabet.
const Base = 27

// Alpha is the number written with these letters, the most significant first.
func Alpha(letters string) digits.Digits {
	values := make([]uint16, 0, len(letters))
	for _, letter := range letters {
		if letter == '!' {
			values = append(values, 0)
		} else {
			values = append(values, uint16(letter-96))
		}
	}
	return digits.From(values)
}

// Text is the letters of a number from its upper to its lower bound.
func Text(number digits.Digits) string {
	var letters strings.Builder
	for i := number.Upper; i >= number.Lower; i-- {
		if digit := number.At(i); digit == 0 {
			letters.WriteByte('!')
		} else {
			letters.WriteByte(byte(digit + 96))
		}
	}
	return letters.String()
}

// FromMap is the number with these digits by index; its bounds are the lowest and the highest index.
func FromMap(values map[int]int) digits.Digits {
	var number digits.Digits
	first := true
	for index, value := range values {
		number.Set(index, value)
		if first || index < number.Lower {
			number.Lower = index
		}
		if first || index > number.Upper {
			number.Upper = index
		}
		first = false
	}
	return number
}

// ToMap is the digits of a number by index, from its lower to its upper bound.
func ToMap(number digits.Digits) map[int]int {
	values := map[int]int{}
	for i := number.Lower; i <= number.Upper; i++ {
		values[i] = number.At(i)
	}
	return values
}

// Shape is the bounds and the letters of a number: "lower,upper,letters".
func Shape(number digits.Digits) string {
	return fmt.Sprintf("%d,%d,%s", number.Lower, number.Upper, Text(number))
}
