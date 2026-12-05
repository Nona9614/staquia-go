package staquia_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/Nona9614/staquia-go"
)

// newList is an empty list of the spec system.
func newList() *rows {
	return newRows(specSystem())
}

// create is a list with these ids appended in order.
func create(t *testing.T, ids ...int) *rows {
	t.Helper()
	items := newList()
	for _, id := range ids {
		if _, err := items.Append(row{ID: id}); err != nil {
			t.Fatal(err)
		}
	}
	return items
}

// positionAt is the position string offset places after the start.
func positionAt(offset int) string {
	sut := specSystem()
	current := must(sut.Start())
	for i := 0; i < offset; i++ {
		current = must(sut.Next(current))
	}
	return current.String()
}

// lexicalKind is the kind of a list error, -1 when there is none.
func lexicalKind(err error) staquia.LexicalErrorKind {
	var failure *staquia.LexicalError[int]
	if errors.As(err, &failure) {
		return failure.Kind
	}
	return -1
}

func positions(items *rows) []string {
	var texts []string
	for item := range items.All() {
		texts = append(texts, item.Position.String())
	}
	return texts
}

func order(items *rows) []int {
	var ids []int
	for item := range items.All() {
		ids = append(ids, item.ID)
	}
	return ids
}

func ids(items []staquia.LexicalItem[int, row]) []int {
	result := []int{}
	for _, item := range items {
		result = append(result, item.ID)
	}
	return result
}

// expectLinks checks that the links, the iteration in both directions, the indexes and the order of the positions
// agree with expected.
func expectLinks(t *testing.T, items *rows, expected ...int) {
	t.Helper()
	if items.Len() != len(expected) {
		t.Fatalf("%d items, expected %v", items.Len(), expected)
	}
	first, hasFirst := items.First()
	last, hasLast := items.Last()
	if len(expected) == 0 {
		if hasFirst || hasLast || len(order(items)) != 0 {
			t.Error("an empty list has no ends")
		}
		return
	}
	if first.ID != expected[0] || last.ID != expected[len(expected)-1] {
		t.Errorf("ends %d and %d, expected %v", first.ID, last.ID, expected)
	}
	if _, ok := first.Previous(); ok {
		t.Error("the first item has a previous item")
	}
	if _, ok := last.Next(); ok {
		t.Error("the last item has a next item")
	}
	var forward []int
	for id, ok := first.ID, true; ok && len(forward) <= len(expected); {
		forward = append(forward, id)
		item, _ := items.Get(id)
		id, ok = item.Next()
	}
	var backward []int
	for id, ok := last.ID, true; ok && len(backward) <= len(expected); {
		backward = append(backward, id)
		item, _ := items.Get(id)
		id, ok = item.Previous()
	}
	slices.Reverse(backward)
	var reversed []int
	for item := range items.Backward() {
		reversed = append(reversed, item.ID)
	}
	slices.Reverse(reversed)
	if !slices.Equal(forward, expected) || !slices.Equal(backward, expected) || !slices.Equal(order(items), expected) ||
		!slices.Equal(reversed, expected) {
		t.Errorf("links %v / %v / %v / %v, expected %v", forward, backward, order(items), reversed, expected)
	}
	for index, id := range expected {
		if item, ok := items.At(index); !ok || item.ID != id || !items.Contains(id) {
			t.Errorf("index %d is not %d", index, id)
		}
	}
	var previous *staquia.Position
	for item := range items.All() {
		if item.Value.Position != item.Position.String() {
			t.Errorf("item %d stores %q but is at %q", item.ID, item.Value.Position, item.Position)
		}
		if previous != nil {
			expectBefore(t, *previous, item.Position)
		}
		position := item.Position
		previous = &position
	}
}

// exhaust moves new items into the gap after anchor until it is full: the last item placed and the one that failed.
func exhaust(t *testing.T, items *rows, anchor, following int) (int, int) {
	t.Helper()
	previous := anchor
	for id := 1000; id < 2000; id++ {
		if _, err := items.Append(row{ID: id}); err != nil {
			t.Fatal(err)
		}
		if _, err := items.Move(id, previous, following); err != nil {
			if lexicalKind(err) != staquia.LexicalPosition {
				t.Fatalf("unexpected %v", err)
			}
			return previous, id
		}
		previous = id
	}
	t.Fatal("The gap was never exhausted.")
	return 0, 0
}

// mulberry32 is the generator of the JavaScript tests.
type mulberry32 struct {
	state uint32
}

func (m *mulberry32) next() float64 {
	m.state += 0x6D2B79F5
	seed := m.state
	t := (seed ^ (seed >> 15)) * (1 | seed)
	t = (t + ((t ^ (t >> 7)) * (61 | t))) ^ t
	return float64(t^(t>>14)) / 4294967296.0
}

func (m *mulberry32) pick(values []int) int {
	return values[int(m.next()*float64(len(values)))]
}
