package staquia_test

import (
	"testing"

	"github.com/Nona9614/staquia-go"
)

// Next, Previous and the edges of N: the port of the JavaScript stacking specs.

// staquia_next_is_increasing: Should generate strictly increasing positions with next.
func TestNextIsIncreasing(t *testing.T) {
	sut := specSystem()
	position := must(sut.Start())
	for i := 0; i < 100; i++ {
		following := must(sut.Next(position))
		expectBefore(t, position, following)
		position = following
	}
}

// staquia_previous_is_decreasing: Should generate strictly decreasing positions with previous.
func TestPreviousIsDecreasing(t *testing.T) {
	sut := specSystem()
	position := must(sut.Start())
	for i := 0; i < 100; i++ {
		preceding := must(sut.Previous(position))
		expectBefore(t, preceding, position)
		position = preceding
	}
}

// staquia_next_previous_round_trip: Should return to the same position when going next and then previous.
func TestNextPreviousRoundTrip(t *testing.T) {
	sut := specSystem()
	start := must(sut.Start())
	if !must(sut.Previous(must(sut.Next(start)))).Equal(start) ||
		!must(sut.Next(must(sut.Previous(start)))).Equal(start) {
		t.Error("next and previous must undo each other")
	}
}

// staquia_next_keeps_leading_zeroes and staquia_previous_keeps_leading_zeroes.
func TestStackingKeepsLeadingZeroes(t *testing.T) {
	next := map[string]string{"!!!a": "!!!b!", "!!ab": "!!ac!", "!!!z": "!!a!!", "!abc": "!abd!"}
	for text, expected := range next {
		if actual := must(specSystem().Next(forge(t, text))).String(); actual != expected {
			t.Errorf("next(%q) = %q, expected %q", text, actual, expected)
		}
	}
	previous := map[string]string{"!!ab": "!!aa!", "!!a!": "!!!z!", "!!!b": "!!!a!", "a!!!": "!zzz!"}
	for text, expected := range previous {
		if actual := must(specSystem().Previous(forge(t, text))).String(); actual != expected {
			t.Errorf("previous(%q) = %q, expected %q", text, actual, expected)
		}
	}
}

// staquia_n_edges_reachable: Should reach the last and first values of N without errors.
func TestNEdgesReachable(t *testing.T) {
	if actual := must(specSystem().Next(forge(t, "zzzy"))).String(); actual != "zzzz!" {
		t.Errorf("got %q", actual)
	}
	if actual := must(specSystem().Previous(forge(t, "!!!a"))).String(); actual != "!!!!!" {
		t.Errorf("got %q", actual)
	}
}

// staquia_next_overflow and staquia_previous_overflow: Should fail at the edges of N.
func TestStackingOverflow(t *testing.T) {
	for _, text := range []string{"zzzz", "zzzzm"} {
		_, err := specSystem().Next(forge(t, text))
		failure := positionError(err)
		if failure == nil || failure.Kind != staquia.EdgeReached || failure.Direction != staquia.Next ||
			!failure.IsOverflow() || failure.Position.String() != forge(t, text).String() {
			t.Errorf("next(%q): %v", text, err)
		}
	}
	for _, text := range []string{"!!!!", "!!!!a"} {
		_, err := specSystem().Previous(forge(t, text))
		if failure := positionError(err); failure == nil || failure.Kind != staquia.EdgeReached ||
			failure.Direction != staquia.Previous {
			t.Errorf("previous(%q): %v", text, err)
		}
	}
}

// staquia_walk_to_the_edge: Should never wrap around walking next or previous.
func TestWalkToTheEdge(t *testing.T) {
	cases := []struct {
		start   string
		forward bool
		edge    string
	}{{"zzyr", true, "zzzz!"}, {"!!ah", false, "!!!!!"}}
	for _, c := range cases {
		sut := specSystem()
		position := forge(t, c.start)
		reached := false
		for i := 0; i < 100; i++ {
			step, err := sut.Previous(position)
			if c.forward {
				step, err = sut.Next(position)
			}
			if err != nil {
				if position.String() != c.edge {
					t.Errorf("stopped at %q, expected %q", position, c.edge)
				}
				reached = true
				break
			}
			if c.forward {
				expectBefore(t, position, step)
			} else {
				expectBefore(t, step, position)
			}
			position = step
		}
		if !reached {
			t.Error("The edge of N was never reached.")
		}
	}
}
