package staquia_test

import (
	"slices"
	"sort"
	"testing"

	"github.com/Nona9614/staquia-go"
)

// The ends, the ids, random operations and edge cases: the port of the JavaScript list specs.

func expectEnds(t *testing.T, items *rows) {
	t.Helper()
	system := specSystem()
	head := must(items.Head())
	first := must2(items.First()).Position
	if !head.Equal(must(system.Previous(first))) {
		t.Errorf("head %q", head)
	}
	expectBefore(t, head, first)
	tail := must(items.Tail())
	last := must2(items.Last()).Position
	if !tail.Equal(must(system.Next(last))) {
		t.Errorf("tail %q", tail)
	}
	expectBefore(t, last, tail)
}

// lexical_list_ends: The head and the tail follow the first and the last item and change nothing.
func TestListEnds(t *testing.T) {
	start := positionAt(0)
	if must(newList().Head()).String() != start || must(newList().Tail()).String() != start {
		t.Error("an empty list starts at the start")
	}
	items := create(t, 1, 2, 3)
	before := positions(items)
	expectEnds(t, items)
	if must(items.Tail()).String() != positionAt(3) || !slices.Equal(positions(items), before) {
		t.Error("the ends must change nothing")
	}
	must(items.Remove(1))
	must(items.MoveAfter(2, 3))
	expectEnds(t, items)
	loaded := newList()
	must(loaded.Set([]row{{1, "bbbb"}, {2, "cccc"}}))
	expectEnds(t, loaded)
}

// lexical_list_randomized: Should keep the list consistent against a reference array on random operations.
func TestListRandomized(t *testing.T) {
	random := mulberry32{0x5EED}
	items := newList()
	var reference []int
	nextID := 0
	for range 400 {
		roll := random.next()
		switch {
		case len(reference) < 2 || roll < 0.25:
			must(items.Append(row{ID: nextID}))
			reference = append(reference, nextID)
			nextID++
		case roll < 0.45:
			must(items.Prepend(row{ID: nextID}))
			reference = slices.Insert(reference, 0, nextID)
			nextID++
		case roll < 0.6:
			id := random.pick(reference)
			must(items.Remove(id))
			reference = slices.DeleteFunc(reference, func(other int) bool { return other == id })
		default:
			id := random.pick(reference)
			others := slices.DeleteFunc(slices.Clone(reference), func(other int) bool { return other == id })
			gap := int(random.next() * float64(len(others)+1))
			var err error
			switch {
			case gap == 0:
				_, err = items.MoveBefore(id, others[0])
			case gap == len(others):
				_, err = items.MoveAfter(id, others[gap-1])
			default:
				_, err = items.Move(id, others[gap-1], others[gap])
			}
			if err != nil {
				if lexicalKind(err) != staquia.LexicalPosition {
					t.Fatalf("unexpected %v", err)
				}
				expectLinks(t, items, reference...)
				must(items.Rebalance())
			} else {
				reference = slices.Insert(others, gap, id)
			}
		}
		expectLinks(t, items, reference...)
	}
}

type named struct {
	ID       string
	Position string
}

// lexical_list_zero_and_string_ids: Should work with id 0 and with string ids, the empty one included.
func TestListZeroAndStringIDs(t *testing.T) {
	items := create(t, 0, 1, 2)
	must(items.Move(2, 0, 1))
	must(items.Repair(2))
	expectLinks(t, items, 0, 2, 1)
	must(items.MoveAfter(0, 1))
	expectLinks(t, items, 2, 1, 0)
	names := staquia.NewList(specSystem(), func(v *named) string { return v.ID },
		func(v *named) *string { return &v.Position })
	for _, name := range []string{"", "a", "b", "c"} {
		must(names.Append(named{ID: name}))
	}
	must(names.Remove("a"))
	must(names.Move("", "b", "c"))
	must(names.Prepend(named{ID: "d"}))
	var got []string
	for item := range names.All() {
		got = append(got, item.ID)
	}
	if !slices.Equal(got, []string{"d", "b", "", "c"}) {
		t.Errorf("got %q", got)
	}
	empty := must2(names.Get(""))
	if previous, _ := empty.Previous(); previous != "b" {
		t.Errorf("previous %q", previous)
	}
	if next, _ := empty.Next(); next != "c" {
		t.Errorf("next %q", next)
	}
}

// lexical_list_move_changes_single_position: Should only change the position of the moved item.
func TestListMoveChangesSinglePosition(t *testing.T) {
	items := create(t, 1, 2, 3, 4, 5)
	stored := func() []string {
		var texts []string
		for id := 1; id <= 5; id++ {
			texts = append(texts, must2(items.Get(id)).Value.Position)
		}
		return texts
	}
	moves := []func() error{
		func() error { _, err := items.Move(5, 1, 2); return err },
		func() error { _, err := items.MoveAfter(1, 4); return err },
		func() error { _, err := items.Move(3, 4, 1); return err },
		func() error { _, err := items.MoveBefore(2, 5); return err },
	}
	movedIDs := []int{5, 1, 3, 2}
	for i, move := range moves {
		old := stored()
		if err := move(); err != nil {
			t.Fatal(err)
		}
		now := stored()
		for other := 1; other <= 5; other++ {
			if (other == movedIDs[i]) != (now[other-1] != old[other-1]) {
				t.Errorf("move %d changed %d", i, other)
			}
		}
	}
}

// lexical_list_rebuild_from_stored_positions: Should rebuild the same list from the stored positions sorted as strings.
func TestListRebuildFromStoredPositions(t *testing.T) {
	items := create(t, 1, 2, 3, 4, 5, 6)
	must(items.Move(6, 1, 2))
	must(items.MoveBefore(2, 1))
	must(items.Prepend(row{ID: 7}))
	must(items.Remove(4))
	must(items.Move(7, 3, 5))
	must(items.Move(1, 6, 3))
	expected := []int{2, 6, 1, 3, 7, 5}
	expectLinks(t, items, expected...)
	// The rows of a database, ORDER BY position (a binary collation: Go compares strings byte by byte)
	records := items.Values()
	sort.Slice(records, func(i, j int) bool { return records[i].Position < records[j].Position })
	reloaded := newList()
	must(reloaded.Set(records))
	expectLinks(t, reloaded, expected...)
}

// lexical_list_threshold_and_rebalance: Should fail without changes when a gap is exhausted and recover after
// rebalancing.
func TestListThresholdAndRebalance(t *testing.T) {
	items := create(t, 1, 2, 3)
	order := []int{1, 2, 3}
	exhausted := false
	for range 500 {
		first := must2(items.First())
		last := must2(items.Last())
		following, _ := first.Next()
		before := positions(items)
		if _, err := items.Move(last.ID, first.ID, following); err != nil {
			expectLinks(t, items, order...)
			if !slices.Equal(positions(items), before) {
				t.Error("a failed move must change nothing")
			}
			if cause := positionError(err); cause == nil || cause.Kind != staquia.ThresholdReached {
				t.Errorf("expected a threshold, got %v", err)
			}
			exhausted = true
			break
		}
		order = slices.DeleteFunc(order, func(id int) bool { return id == last.ID })
		order = slices.Insert(order, 1, last.ID)
		expectLinks(t, items, order...)
	}
	if !exhausted {
		t.Fatal("The gap was never exhausted.")
	}
	must(items.Rebalance())
	expectLinks(t, items, order...)
	first := must2(items.First())
	following, _ := first.Next()
	must(items.Move(must2(items.Last()).ID, first.ID, following))
}

// lexical_list_push_past_n_end: Should fail without changes at the ends of N and recover after rebalancing.
func TestListPushPastNEnd(t *testing.T) {
	items := newList()
	must(items.Set([]row{{1, "zzzy"}}))
	must(items.Append(row{ID: 2}))
	if must2(items.Last()).Position.String() != "zzzz!" {
		t.Error("the last value of N")
	}
	if _, err := items.Append(row{ID: 3}); lexicalKind(err) != staquia.LexicalPosition {
		t.Errorf("got %v", err)
	}
	expectLinks(t, items, 1, 2)
	must(items.Rebalance())
	must(items.Append(row{ID: 3}))
	expectLinks(t, items, 1, 2, 3)
	start := newList()
	must(start.Set([]row{{1, "!!!a"}}))
	must(start.Prepend(row{ID: 2}))
	if must2(start.First()).Position.String() != "!!!!!" {
		t.Error("the first value of N")
	}
	if _, err := start.Prepend(row{ID: 3}); lexicalKind(err) != staquia.LexicalPosition {
		t.Errorf("got %v", err)
	}
	must(start.Rebalance())
	must(start.Prepend(row{ID: 3}))
	expectLinks(t, start, 3, 2, 1)
}
