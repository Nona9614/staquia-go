package staquia_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/Nona9614/staquia-go"
)

// specSystem is the system of the JavaScript specs.
func specSystem() staquia.Staquia {
	return staquia.Must(staquia.Create('!', 'a', 'z', 4, 12, 0.15, staquia.NoiseOff))
}

// must is the value, panicking (failing the test) on any error.
func must[T any](value T, err error) T {
	if err != nil {
		panic(err)
	}
	return value
}

// forge is a position of the spec system.
func forge(t *testing.T, text string) staquia.Position {
	t.Helper()
	position, err := specSystem().Forge(text)
	if err != nil {
		t.Fatal(err)
	}
	return position
}

// positionError is the *PositionError of err, nil when there is none.
func positionError(err error) *staquia.PositionError {
	var failure *staquia.PositionError
	if errors.As(err, &failure) {
		return failure
	}
	return nil
}

// expectBefore checks that left sorts before right, as positions and as strings.
func expectBefore(t *testing.T, left, right staquia.Position) {
	t.Helper()
	if strings.Compare(left.String(), right.String()) >= 0 {
		t.Errorf("%q must sort before %q", left, right)
	}
	if !left.Less(right) || right.Compare(left) <= 0 {
		t.Errorf("%q must be before %q", left, right)
	}
}

func errorsIs(err, target error) bool {
	return errors.Is(err, target)
}
