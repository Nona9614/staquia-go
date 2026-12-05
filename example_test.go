package staquia_test

import (
	"errors"
	"fmt"
	"log"
	"slices"
	"strings"

	"github.com/Nona9614/staquia-go"
)

// Every Go example of the README, as written there: go test runs them and checks their output, so the documentation
// can't drift from the API.

type Todo struct {
	ID       int
	Title    string
	Position string
}

// The quick start of the README.
func Example() {
	todos := staquia.NewList(staquia.Alphabet(),
		func(t *Todo) int { return t.ID },
		func(t *Todo) *string { return &t.Position })

	for _, todo := range []Todo{{ID: 1, Title: "Write"}, {ID: 2, Title: "Review"}, {ID: 3, Title: "Publish"}} {
		if _, err := todos.Append(todo); err != nil {
			log.Fatal(err) // a repeated id or a list with no room left
		}
	}

	// Moves "Publish" between "Write" and "Review": only its position changes, save this one row
	moved, err := todos.Move(3, 1, 2)
	if err != nil {
		log.Fatal(err) // a missing item, neighbors that are not adjacent, a gap with no room left
	}
	fmt.Println(moved.Value.Title, "is the only row to save")
	// Output: Publish is the only row to save
}

func ExampleCreate() {
	// The alphabet: "!" is 0, "a" is 1 and "z" is 26, a base 27 system
	alphabet, err := staquia.Create('!', 'a', 'z', 5, 15, 0.15, staquia.NoiseOff)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(alphabet.Base(), alphabet.MaxLength(), alphabet.ThresholdLength())
	// Output: 27 20 17
}

func ExampleCreateError() {
	settings := struct{ Ln, Lz int }{0, 15}
	_, err := staquia.Create('!', 'a', 'z', settings.Ln, settings.Lz, 0.15, staquia.NoiseOff)
	if err != nil {
		fmt.Println(err)
	}
	// Output: The lengths must be ln >= 1, lz >= 1 and ln + lz <= 32 (got ln = 0, lz = 15).
}

func ExamplePreset_Options() {
	options := staquia.PresetURLSafe.Options()
	options.Ln = 6
	options.Noise = staquia.NoiseHigh
	wide, err := staquia.New(options)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(wide.Ln(), wide.Noise() == staquia.NoiseHigh)

	// The start positions of the table, without the noise
	for _, preset := range []staquia.Staquia{staquia.ASCII(), staquia.URLSafe(), staquia.Base36(), staquia.Alphabet(),
		staquia.Default()} {
		start, _ := preset.Deterministic().Start()
		fmt.Println(preset.Base(), start)
	}
	// Output:
	// 6 true
	// 90 PPPPP!
	// 64 VVVVV-
	// 36 iiiii0
	// 27 mmmmm!
	// 1027 ʰʰʰʰʰ!
}

func ExampleFromCharacters() {
	// The digits without the vowels: "0" is the zero, base 22
	noVowels, err := staquia.FromCharacters("0bcdfghjklmnpqrstvwxyz", 5, 15, 0.15, staquia.NoiseOff)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(noVowels.Base())
	// Output: 22
}

func ExampleStaquia_Core() {
	system := staquia.Must(staquia.Create('!', 'a', 'z', 5, 15, 0.15, staquia.NoiseOff))

	start, _ := system.Start() // the middle digit, as much room before as after
	after, _ := system.Next(start)
	core, _ := system.Core(start, after) // between both, in either order
	fmt.Println(start, core, after)

	// From a stored string; shorter strings are completed with zeroes to the right
	forged, _ := system.Forge("xy")
	fmt.Println(forged)

	stored := []staquia.Position{after, start, core}
	slices.SortFunc(stored, staquia.Position.Compare)
	fmt.Println(stored)
	// Output:
	// mmmmm! mmmmmn mmmmn!
	// xy!!!!
	// [mmmmm! mmmmmn mmmmn!]
}

func ExamplePositionError() {
	system := staquia.Must(staquia.Create('!', 'a', 'z', 5, 15, 0.15, staquia.NoiseOff))

	_, err := system.Forge("abC")
	var failure *staquia.PositionError
	if errors.As(err, &failure) && failure.Kind == staquia.InvalidCharacter {
		fmt.Println("not a digit at", failure.Index)
	}

	// A threshold warning still has a valid position: use it, and repair the list soon
	position, err := system.Forge(strings.Repeat("m", 17))
	if errors.Is(err, staquia.ErrThresholdReached) {
		fmt.Println(position.Len())
	}
	// Output:
	// not a digit at 2
	// 17
}

type Card struct {
	ID       int
	Position string
}

func ExampleLexicalList_Repair() {
	list := staquia.NewList(staquia.ASCII(), func(c *Card) int { return c.ID }, func(c *Card) *string { return &c.Position })
	var saved []staquia.LexicalItem[int, Card]
	save := func(items []staquia.LexicalItem[int, Card]) { saved = append(saved, items...) }
	// Fills one gap until it is full, then the README's repair and retry
	for id := 1; id <= 40; id++ {
		list.Append(Card{ID: id})
	}
	previous, next, id := 10, 11, 1000
	for {
		list.Append(Card{ID: id})
		if _, err := list.Move(id, previous, next); err != nil {
			break
		}
		previous, id = id, id+1
	}

	err := func() error {
		var full *staquia.PositionError // the list error wraps the position error of the gap
		if _, err := list.Move(id, previous, next); errors.As(err, &full) {
			repaired, err := list.Repair(previous)
			if err != nil {
				return err
			}
			save(repaired) // usually 17 rows or fewer, in one transaction
			if _, err := list.Move(id, previous, next); err != nil {
				return err
			}
		} else if err != nil {
			return err // a missing item or neighbors that are not adjacent
		}
		return nil
	}()
	item, _ := list.Get(id)
	following, _ := item.Next()
	fmt.Println(err, len(saved) >= 1 && len(saved) <= 17, following == next)
	// Output: <nil> true true
}

func ExampleStaquia_Noisy() {
	options := staquia.PresetDefault.Options()
	options.Noise = staquia.NoiseHigh
	noisy := staquia.Must(staquia.New(options))
	start, _ := noisy.Start()
	fmt.Println(start.Len()) // N and two random digits
	// Output: 7
}

// Ordering depends on Forger only: the system in production, anything that implements it in a test.
type Ordering struct {
	Forger staquia.Forger
}

func (o Ordering) Between(before, after staquia.Position) (string, error) {
	position, err := o.Forger.Core(before, after)
	return position.String(), err
}

func ExampleForger() {
	system := staquia.Alphabet().Deterministic()
	start, _ := system.Start()
	next, _ := system.Next(start)
	between, _ := Ordering{Forger: system}.Between(start, next)
	fmt.Println(between)
	// Output: mmmmmn
}
