package staquia_test

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/Nona9614/staquia-go"
)

// Other systems and the overflow and threshold checks: the port of the JavaScript system specs.

const (
	alphabetCharacters = "!abcdefghijklmnopqrstuvwxyz"
	digitCharacters    = "#0123456789"
)

// expectSystem checks that the start, next and core positions use only the characters of a system and forge back.
func expectSystem(t *testing.T, sut staquia.Staquia, characters string) {
	t.Helper()
	start := must(sut.Start())
	following := must(sut.Next(start))
	for _, position := range []staquia.Position{start, following, must(sut.Core(start, following))} {
		for _, character := range position.String() {
			if !strings.ContainsRune(characters, character) {
				t.Errorf("%q is not a character of the system", character)
			}
		}
		if forged := must(sut.Forge(position.String())); forged.String() != position.String() {
			t.Errorf("%q forged back as %q", position, forged)
		}
	}
}

// staquia_systems_independent: Should print each system positions with its own characters.
func TestSystemsIndependent(t *testing.T) {
	alphabet := staquia.Must(staquia.Create('!', 'a', 'z', 4, 12, 0.15, staquia.NoiseOff))
	digits := staquia.Must(staquia.Create('#', '0', '9', 4, 12, 0.15, staquia.NoiseOff))
	before := must(alphabet.Start()).String()
	expectSystem(t, alphabet, alphabetCharacters)
	expectSystem(t, digits, digitCharacters)
	// Creating more systems after must not change the previous ones
	if _, err := staquia.Create('~', 'A', 'Z', 3, 8, 0.15, staquia.NoiseOff); !errors.Is(err, staquia.ErrCreate) {
		t.Errorf("expected a CreateError, got %v", err)
	}
	_ = staquia.Default()
	expectSystem(t, alphabet, alphabetCharacters)
	expectSystem(t, digits, digitCharacters)
	if after := must(alphabet.Start()).String(); after != before {
		t.Errorf("%q became %q", before, after)
	}
}

// staquia_systems_base_untouched: Positions of different systems never affect each other.
func TestSystemsBaseUntouched(t *testing.T) {
	alphabet := staquia.Must(staquia.Create('!', 'a', 'z', 4, 12, 0.15, staquia.NoiseOff))
	digits := staquia.Must(staquia.Create('#', '0', '9', 4, 12, 0.15, staquia.NoiseOff))
	if a, d := must(alphabet.Start()).String(), must(digits.Start()).String(); a != "mmmm!" || d != "4444#" {
		t.Errorf("got %q and %q", a, d)
	}
}

// staquia_systems_instance_of: Should create Position values.
func TestSystemsInstanceOf(t *testing.T) {
	position := must(specSystem().Start())
	if position.String() != "mmmm!" || position.Len() != 5 || !slices.Equal(position.N(), []uint16{13, 13, 13, 13}) ||
		!slices.Equal(position.Z(), []uint16{0}) || !slices.Equal(position.Digits(), []uint16{13, 13, 13, 13, 0}) {
		t.Errorf("unexpected %q", position)
	}
	if printed := fmt.Sprintf("%#v", position); printed != `Position("mmmm!")` {
		t.Errorf("%%#v printed %s", printed)
	}
}

// staquia_systems_same_configuration: Should accept positions from another system with the same configuration.
func TestSystemsSameConfiguration(t *testing.T) {
	first := staquia.Must(staquia.Create('!', 'a', 'z', 4, 12, 0.15, staquia.NoiseOff))
	second := staquia.Must(staquia.Create('!', 'a', 'z', 4, 12, 0.15, staquia.NoiseOff))
	start := must(first.Start())
	if must(second.Next(start)).String() != "mmmn!" || must(second.Previous(start)).String() != "mmml!" {
		t.Error("the second system must take the positions of the first")
	}
	must(second.Core(start, must(second.Next(start))))
	if !first.Equal(second) {
		t.Error("the systems must be equal")
	}
}

// staquia_systems_mismatch: Should reject positions from a system with a different configuration.
func TestSystemsMismatch(t *testing.T) {
	alphabet := staquia.Must(staquia.Create('!', 'a', 'z', 4, 12, 0.15, staquia.NoiseOff))
	digits := staquia.Must(staquia.Create('#', '0', '9', 4, 12, 0.15, staquia.NoiseOff))
	longer := staquia.Must(staquia.Create('!', 'a', 'z', 5, 12, 0.15, staquia.NoiseOff))
	own, foreign := must(alphabet.Start()), must(digits.Start())
	results := []error{}
	for _, f := range []func() (staquia.Position, error){
		func() (staquia.Position, error) { return alphabet.Next(foreign) },
		func() (staquia.Position, error) { return alphabet.Previous(foreign) },
		func() (staquia.Position, error) { return alphabet.Core(own, foreign) },
		func() (staquia.Position, error) { return alphabet.Core(foreign, own) },
		// The same characters with a different n length give the digits another meaning
		func() (staquia.Position, error) { return longer.Next(own) },
	} {
		_, err := f()
		results = append(results, err)
	}
	for i, err := range results {
		if !errors.Is(err, staquia.ErrSystemMismatch) {
			t.Errorf("call %d: expected a mismatch, got %v", i, err)
		}
	}
	if alphabet.Owns(foreign) {
		t.Error("the alphabet must not own a digits position")
	}
}

// staquia_sync_checks_agree_with_errors: Should agree with the errors returned by forge at every length boundary.
func TestSyncChecksAgreeWithErrors(t *testing.T) {
	sut := specSystem()
	for length := 13; length <= 17; length++ {
		text := "mmmm" + strings.Repeat("a", length-4)
		position, err := sut.Forge(text)
		failure := positionError(err)
		switch {
		case err == nil:
			if sut.HasOverflow(position) || sut.IsThresholdReached(position) {
				t.Errorf("%d: the checks must agree with no error", length)
			}
		case failure.Kind == staquia.ThresholdReached:
			if sut.HasOverflow(failure.Position) || !sut.IsThresholdReached(failure.Position) {
				t.Errorf("%d: the checks must agree with the threshold", length)
			}
		case failure.Kind == staquia.Overflow:
			if failure.Length != length || failure.Limit != 16 || failure.Position.String() != text ||
				!sut.HasOverflow(failure.Position) {
				t.Errorf("%d: unexpected overflow %+v", length, failure)
			}
		default:
			t.Errorf("%d: unexpected %v", length, err)
		}
	}
}

// staquia_sync_checks_measure_like_creation: Should measure the length like the functions that create the positions.
func TestSyncChecksMeasureLikeCreation(t *testing.T) {
	// lmax = 6 and lthreshold = 6: "mmmmm!" is created as 5 digits, the zero that completes it doesn't count
	tight := staquia.Must(staquia.Create('!', 'a', 'z', 5, 1, 0, staquia.NoiseOff))
	start := must(tight.Start())
	if start.String() != "mmmmm!" || tight.IsThresholdReached(start) || tight.HasOverflow(start) {
		t.Errorf("unexpected %q", start)
	}
	// lthreshold = 3: "ab" has 2 characters, below the threshold
	half := staquia.Must(staquia.Create('!', 'a', 'z', 5, 1, 0.5, staquia.NoiseOff))
	short := must(half.Forge("ab"))
	if short.String() != "ab!!!!" || half.IsThresholdReached(short) {
		t.Errorf("unexpected %q", short)
	}
	// The start position (5 digits) reaches it, and the check agrees with the error
	position, err := half.Start()
	if !errors.Is(err, staquia.ErrThresholdReached) || !half.IsThresholdReached(position) {
		t.Errorf("the start of the half system must reach the threshold, got %v", err)
	}
}

// staquia_create_rejects: Should reject invalid configurations with the reason.
func TestCreateRejects(t *testing.T) {
	cases := []struct {
		options staquia.Options
		kind    staquia.CreateErrorKind
	}{
		{staquia.Options{Zero: 'a', First: '!', Last: 'z', Ln: 5, Lz: 15, Threshold: 0.15}, staquia.CreateOrder},
		{staquia.Options{Zero: '!', First: 'a', Last: '😀', Ln: 5, Lz: 15, Threshold: 0.15}, staquia.CreateCharacter},
		{staquia.Options{Zero: '!', First: 'a', Last: '', Ln: 5, Lz: 15, Threshold: 0.15}, staquia.CreateCharacter},
		{staquia.Options{Zero: '!', First: 'a', Last: 'z', Ln: 0, Lz: 15, Threshold: 0.15}, staquia.CreateLength},
		{staquia.Options{Zero: '!', First: 'a', Last: 'z', Ln: 20, Lz: 13, Threshold: 0.15}, staquia.CreateLength},
		{staquia.Options{Zero: '!', First: 'a', Last: 'z', Ln: 5, Lz: 15, Threshold: 1.5}, staquia.CreateThreshold},
		{staquia.Options{Zero: '!', First: 'a', Last: 'z', Ln: 5, Lz: 3, Threshold: 0.15, Noise: staquia.NoiseHigh},
			staquia.CreateNoise},
		{staquia.Options{Characters: "0", Ln: 3, Lz: 8, Threshold: 0.1}, staquia.CreateFewCharacters},
		{staquia.Options{Characters: "0ba", Ln: 3, Lz: 8, Threshold: 0.1}, staquia.CreateUnsorted},
		{staquia.Options{Characters: "b0a", Ln: 3, Lz: 8, Threshold: 0.1}, staquia.CreateUnsorted},
	}
	for i, c := range cases {
		_, err := staquia.New(c.options)
		var failure *staquia.CreateError
		if !errors.As(err, &failure) || failure.Kind != c.kind {
			t.Errorf("case %d: expected kind %d, got %v", i, c.kind, err)
		}
	}
	_, err := staquia.Create('!', 'a', 'z', 0, 15, 0.15, staquia.NoiseOff)
	if err == nil || err.Error() != "The lengths must be ln >= 1, lz >= 1 and ln + lz <= 32 (got ln = 0, lz = 15)." {
		t.Errorf("unexpected message %v", err)
	}
}
