package staquia_test

import (
	"slices"
	"testing"

	"github.com/Nona9614/staquia-go"
)

// Moving items: the port of the JavaScript list specs, with Move, MoveAfter (to the end) and MoveBefore (to the start).

// lexical_list_move_missing: Should fail to move an item that does not exist.
func TestListMoveMissing(t *testing.T) {
	items := create(t, 1, 2)
	if _, err := items.Move(3, 1, 2); lexicalKind(err) != staquia.NotFound {
		t.Errorf("got %v", err)
	}
	expectLinks(t, items, 1, 2)
}

// lexical_list_move_missing_neighbor: Should fail to move when a provided neighbor does not exist.
func TestListMoveMissingNeighbor(t *testing.T) {
	items := create(t, 1, 2, 3)
	for _, move := range [][3]int{{1, 5, 6}, {1, 3, 6}, {3, 5, 1}} {
		if _, err := items.Move(move[0], move[1], move[2]); lexicalKind(err) != staquia.NotFound {
			t.Errorf("%v: got %v", move, err)
		}
	}
	expectLinks(t, items, 1, 2, 3)
}

// lexical_list_move_without_neighbors: Should fail to move without any neighbor, like JavaScript.
func TestListMoveWithoutNeighbors(t *testing.T) {
	items := create(t, 1, 2)
	if err := staquia.MoveWithoutNeighbors(items, 1); lexicalKind(err) != staquia.MissingNeighbors {
		t.Errorf("got %v", err)
	}
	expectLinks(t, items, 1, 2)
}

// lexical_list_move_next_to_itself: Should fail to move an item next to itself.
func TestListMoveNextToItself(t *testing.T) {
	items := create(t, 1, 2, 3)
	for _, move := range [][3]int{{2, 2, 3}, {2, 1, 2}} {
		if _, err := items.Move(move[0], move[1], move[2]); lexicalKind(err) != staquia.SelfNeighbor {
			t.Errorf("%v: got %v", move, err)
		}
	}
	expectLinks(t, items, 1, 2, 3)
}

// lexical_list_move_not_adjacent: Should fail to move between two items that are not adjacent.
func TestListMoveNotAdjacent(t *testing.T) {
	items := create(t, 1, 2, 3, 4)
	before := positions(items)
	for _, move := range [][3]int{{4, 1, 3}, {1, 4, 2}, {2, 3, 1}} {
		if _, err := items.Move(move[0], move[1], move[2]); lexicalKind(err) != staquia.NotAdjacent {
			t.Errorf("%v: got %v", move, err)
		}
	}
	expectLinks(t, items, 1, 2, 3, 4)
	if !slices.Equal(positions(items), before) {
		t.Error("the positions changed")
	}
}

// lexical_list_move_single_neighbor_not_at_end: Should fail to move to an end when the single neighbor is not at that
// end.
func TestListMoveSingleNeighborNotAtEnd(t *testing.T) {
	items := create(t, 1, 2, 3)
	if _, err := items.MoveAfter(3, 1); lexicalKind(err) != staquia.NotAdjacent {
		t.Errorf("got %v", err)
	}
	if _, err := items.MoveBefore(1, 3); lexicalKind(err) != staquia.NotAdjacent {
		t.Errorf("got %v", err)
	}
	expectLinks(t, items, 1, 2, 3)
}

// lexical_list_move_adjacent_after_unlink: Should accept neighbors that are only adjacent once the item is unlinked.
func TestListMoveAdjacentAfterUnlink(t *testing.T) {
	items := create(t, 1, 2, 3, 4)
	must(items.Move(2, 3, 4))
	expectLinks(t, items, 1, 3, 2, 4)
	other := create(t, 1, 2, 3)
	must(other.MoveAfter(1, 3))
	expectLinks(t, other, 2, 3, 1)
}

// lexical_list_move_same_place: Should not change anything when moving an item to its current place.
func TestListMoveSamePlace(t *testing.T) {
	items := create(t, 1, 2, 3)
	before, _ := items.Get(2)
	must(items.Move(2, 1, 3))
	must(items.MoveBefore(1, 2))
	must(items.MoveAfter(3, 2))
	if after, _ := items.Get(2); !after.Position.Equal(before.Position) {
		t.Error("the position changed")
	}
	expectLinks(t, items, 1, 2, 3)
}

// lexical_list_move_last_to_front and lexical_list_move_first_to_end: Should move an item to an end.
func TestListMoveToTheEnds(t *testing.T) {
	items := create(t, 1, 2, 3)
	item := must(items.MoveBefore(3, 1))
	_, hasPrevious := item.Previous()
	if next, _ := item.Next(); hasPrevious || next != 1 {
		t.Errorf("unexpected links of %d", item.ID)
	}
	expectLinks(t, items, 3, 1, 2)
	items = create(t, 1, 2, 3)
	item = must(items.MoveAfter(1, 3))
	_, hasNext := item.Next()
	if previous, _ := item.Previous(); hasNext || previous != 3 {
		t.Errorf("unexpected links of %d", item.ID)
	}
	expectLinks(t, items, 2, 3, 1)
}

// lexical_list_move_to_middle: Should move the first or the last item between two others.
func TestListMoveToMiddle(t *testing.T) {
	for _, c := range []struct{ id, after, before, a, b, c int }{{1, 2, 3, 2, 1, 3}, {3, 1, 2, 1, 3, 2}} {
		items := create(t, 1, 2, 3)
		must(items.Move(c.id, c.after, c.before))
		expectLinks(t, items, c.a, c.b, c.c)
	}
}

// lexical_list_move_swap_pair: Should swap two items in a list of two.
func TestListMoveSwapPair(t *testing.T) {
	items := create(t, 1, 2)
	must(items.MoveBefore(2, 1))
	expectLinks(t, items, 2, 1)
	must(items.MoveAfter(2, 1))
	expectLinks(t, items, 1, 2)
}

// lexical_list_move_many: Should keep the list consistent after many consecutive moves (0 is no neighbor).
func TestListMoveMany(t *testing.T) {
	items := create(t, 1, 2, 3, 4, 5)
	expected := []int{1, 2, 3, 4, 5}
	for _, move := range [][3]int{{5, 0, 1}, {1, 4, 0}, {3, 5, 2}, {2, 0, 5}, {4, 5, 3}, {1, 2, 5}} {
		id, after, before := move[0], move[1], move[2]
		switch {
		case after == 0:
			must(items.MoveBefore(id, before))
		case before == 0:
			must(items.MoveAfter(id, after))
		default:
			must(items.Move(id, after, before))
		}
		expected = slices.DeleteFunc(expected, func(v int) bool { return v == id })
		at := 0
		if after != 0 {
			at = slices.Index(expected, after) + 1
		}
		expected = slices.Insert(expected, at, id)
		expectLinks(t, items, expected...)
	}
}

// lexical_list_move_same_gap: Should insert repeatedly at the same gap without breaking the order.
func TestListMoveSameGap(t *testing.T) {
	var expected []int
	for id := 1; id <= 12; id++ {
		expected = append(expected, id)
	}
	items := create(t, expected...)
	for i := 0; i < 10; i++ {
		last, _ := items.Last()
		must(items.Move(last.ID, expected[0], expected[1]))
		expected = slices.DeleteFunc(expected, func(v int) bool { return v == last.ID })
		expected = slices.Insert(expected, 1, last.ID)
		expectLinks(t, items, expected...)
	}
}

// lexical_list_move_keeps_selection: Should keep the selection pointing to the moved item.
func TestListMoveKeepsSelection(t *testing.T) {
	items := create(t, 1, 2, 3)
	items.Select(1)
	must(items.MoveAfter(1, 3))
	selected, _ := items.Selected()
	last, _ := items.Last()
	if selected.ID != 1 || !selected.Position.Equal(last.Position) {
		t.Error("the selection must follow the moved item")
	}
}

// MoveTo takes optional neighbors, as an HTTP handler gets them.
func TestListMoveToOptionalNeighbors(t *testing.T) {
	items := create(t, 1, 2, 3, 4)
	one, two, three, four := 1, 2, 3, 4
	if _, err := items.MoveTo(4, &one, &two); err != nil {
		t.Fatal(err)
	}
	expectLinks(t, items, 1, 4, 2, 3)
	if _, err := items.MoveTo(1, &three, nil); err != nil {
		t.Fatal(err)
	}
	expectLinks(t, items, 4, 2, 3, 1)
	if _, err := items.MoveTo(3, nil, &four); err != nil {
		t.Fatal(err)
	}
	expectLinks(t, items, 3, 4, 2, 1)
	if _, err := items.MoveTo(2, nil, nil); lexicalKind(err) != staquia.MissingNeighbors {
		t.Errorf("no neighbors: got %v", err)
	}
}
