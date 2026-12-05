package staquia_test

import (
	"slices"
	"testing"

	"github.com/Nona9614/staquia-go"
)

// The library through its interfaces only: a system as Forger, Spacer, OverflowVerifier and ConfigurableNoise, so
// code can depend on them and swap the implementation.

// countingForger is a decorator: counts the positions created and delegates to any forger.
type countingForger struct {
	staquia.Forger
	created int
}

func (f *countingForger) Start() (staquia.Position, error) {
	f.created++
	return f.Forger.Start()
}

func (f *countingForger) Next(reference staquia.Position) (staquia.Position, error) {
	f.created++
	return f.Forger.Next(reference)
}

func (f *countingForger) Core(previous, next staquia.Position) (staquia.Position, error) {
	f.created++
	return f.Forger.Core(previous, next)
}

func exactAlphabet() staquia.Staquia {
	return staquia.Alphabet().Deterministic()
}

// Should create the same positions through Forger as through the system.
func TestInterfacesForger(t *testing.T) {
	var forger staquia.Forger = &countingForger{Forger: exactAlphabet()}
	start := must(forger.Start())
	next := must(forger.Next(start))
	if got := texts(start, next, must(forger.Core(start, next))); !slices.Equal(got,
		[]string{"mmmmm!", "mmmmn!", "mmmmmn"}) {
		t.Errorf("got %v", got)
	}
	if created := forger.(*countingForger).created; created != 3 {
		t.Errorf("%d created", created)
	}
	if !must(forger.Forge("mmmmm")).Equal(start) || !must(forger.FromDigits(next.Digits())).Equal(next) {
		t.Error("Forge and FromDigits")
	}
}

// Should spread and verify positions through Spacer and OverflowVerifier.
func TestInterfacesSpacerAndVerifier(t *testing.T) {
	system := exactAlphabet()
	var spacer staquia.Spacer = system
	var verifier staquia.OverflowVerifier = system
	start := must(system.Start())
	if spread, ok := spacer.Spread(start, must(system.Next(start)), 3); !ok || len(spread) != 3 {
		t.Errorf("got %v", spread)
	}
	if err := spacer.StackRoom(10); err != nil {
		t.Error(err)
	}
	if verifier.HasOverflow(start) || verifier.IsThresholdReached(start) {
		t.Error("the start is short")
	}
}

// quiet is generic code that turns the noise off.
func quiet[T staquia.ConfigurableNoise[T]](value T) T {
	return value.Deterministic()
}

// Should turn the noise off and on through ConfigurableNoise, keeping the same system.
func TestInterfacesConfigurableNoise(t *testing.T) {
	noisy := staquia.Alphabet()
	deterministic := quiet(noisy)
	if noisy.IsDeterministic() || !deterministic.IsDeterministic() || deterministic.Noisy().IsDeterministic() {
		t.Error("the switch")
	}
	if !noisy.Equal(deterministic) {
		t.Error("the same system")
	}
}

// Should read a list as an iterator.
func TestInterfacesList(t *testing.T) {
	list := newList()
	must(list.Append(row{ID: 1}))
	must(list.Append(row{ID: 2}))
	must(list.Prepend(row{ID: 0}))
	must(list.MoveAfter(0, 2))
	if !slices.Equal(order(list), []int{1, 2, 0}) || !list.Contains(2) || must2(list.Last()).ID != 0 {
		t.Errorf("got %v", list)
	}
	must(list.Rebalance())
	if !slices.Equal(order(list), []int{1, 2, 0}) {
		t.Errorf("got %v", list)
	}
	var positions []staquia.Position
	for item := range list.All() {
		positions = append(positions, item.Position)
	}
	if !slices.IsSortedFunc(positions, staquia.Position.Compare) {
		t.Error("the positions must be sorted")
	}
}
