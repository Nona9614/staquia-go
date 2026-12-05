package staquia_test

import (
	"cmp"
	"slices"
	"testing"

	"github.com/Nona9614/staquia-go"
)

// Sorting, rebalancing and repairing: the port of the JavaScript list specs.

func byID(a, b row) int         { return cmp.Compare(a.ID, b.ID) }
func byIDReversed(a, b row) int { return cmp.Compare(b.ID, a.ID) }

func stacked(count int) []string {
	var texts []string
	for i := 0; i < count; i++ {
		texts = append(texts, positionAt(i))
	}
	return texts
}

func span(from, to int) []int {
	var values []int
	for v := from; v <= to; v++ {
		values = append(values, v)
	}
	return values
}

// noRoom is a list whose N has one digit from "a" to "c": sorting has room for "b!" and "c!" only.
func noRoom(t *testing.T) *rows {
	items := newRows(staquia.Must(staquia.Create('!', 'a', 'c', 1, 3, 0, staquia.NoiseOff)))
	must(items.Set([]row{{1, "a!"}, {2, "b!"}, {3, "c!"}}))
	return items
}

// lexical_list_sort_empty and lexical_list_sort_already_sorted: Should not affect any item.
func TestListSortNothingToDo(t *testing.T) {
	if changed := must(newList().Sort(byID)); len(changed) != 0 {
		t.Errorf("got %v", ids(changed))
	}
	items := create(t, 1, 2, 3)
	if changed := must(items.Sort(byID)); len(changed) != 0 {
		t.Errorf("got %v", ids(changed))
	}
	expectLinks(t, items, 1, 2, 3)
}

// lexical_list_sort_reverse: Should reverse the list, relinking items and reporting changed positions.
func TestListSortReverse(t *testing.T) {
	items := create(t, 1, 2, 3)
	if changed := ids(must(items.Sort(byIDReversed))); !slices.Equal(changed, []int{3, 1}) {
		t.Errorf("got %v", changed)
	}
	expectLinks(t, items, 3, 2, 1)
	if !slices.Equal(positions(items), stacked(3)) {
		t.Errorf("got %v", positions(items))
	}
}

// lexical_list_sort_is_stable: Should keep the order of equal values.
func TestListSortIsStable(t *testing.T) {
	items := create(t, 1, 2, 3, 4)
	must(items.Sort(func(a, b row) int { return cmp.Compare(a.ID%2, b.ID%2) }))
	expectLinks(t, items, 2, 4, 1, 3)
}

// lexical_list_sort_after_moves: Should normalize positions after moves when rebalancing.
func TestListSortAfterMoves(t *testing.T) {
	items := create(t, 1, 2, 3, 4)
	must(items.Move(4, 1, 2))
	must(items.MoveAfter(1, 3))
	expectLinks(t, items, 4, 2, 3, 1)
	must(items.Rebalance())
	expectLinks(t, items, 4, 2, 3, 1)
	if !slices.Equal(positions(items), stacked(4)) {
		t.Errorf("got %v", positions(items))
	}
}

// lexical_list_sort_without_room: Should not change the list nor the values when the system has no room.
func TestListSortWithoutRoom(t *testing.T) {
	operations := []func(*rows) error{
		func(items *rows) error { _, err := items.Sort(byIDReversed); return err },
		func(items *rows) error { _, err := items.Rebalance(); return err },
		func(items *rows) error { _, err := items.Repair(2); return err },
	}
	for i, operation := range operations {
		items := noRoom(t)
		if err := operation(items); lexicalKind(err) != staquia.LexicalPosition {
			t.Errorf("operation %d: got %v", i, err)
		}
		expectLinks(t, items, 1, 2, 3)
		if !slices.Equal(positions(items), []string{"a!", "b!", "c!"}) {
			t.Errorf("operation %d: %v", i, positions(items))
		}
	}
}

// lexical_list_rebalance: Should rebalance keeping the order and report only the changed positions.
func TestListRebalance(t *testing.T) {
	items := create(t, 1, 2, 3)
	must(items.Move(3, 1, 2))
	// The first item keeps the start position so it must not be reported
	if changed := ids(must(items.Rebalance())); !slices.Equal(changed, []int{3, 2}) {
		t.Errorf("got %v", changed)
	}
	expectLinks(t, items, 1, 3, 2)
	if !slices.Equal(positions(items), stacked(3)) {
		t.Errorf("got %v", positions(items))
	}
}

// lexical_list_repair: Should repair an exhausted gap changing only the items near it.
func TestListRepair(t *testing.T) {
	items := create(t, span(1, 40)...)
	placed, failed := exhaust(t, items, 10, 11)
	before := order(items)
	changed := must(items.Repair(placed))
	if len(changed) < 1 || len(changed) > 17 {
		t.Errorf("%d items changed", len(changed))
	}
	for _, item := range changed {
		if item.Position.Len() > 6 {
			t.Errorf("%q is too long", item.Position)
		}
	}
	expectLinks(t, items, before...)
	must(items.Move(failed, placed, 11))
}

// lexical_list_repair_spaced: Should not change the positions that are already spaced.
func TestListRepairSpaced(t *testing.T) {
	items := create(t, span(1, 40)...)
	if changed := must(items.Repair(20)); len(changed) != 0 {
		t.Errorf("got %v", ids(changed))
	}
	expectLinks(t, items, span(1, 40)...)
}

// lexical_list_repair_at_an_end: Should stack the positions from the other side when the window reaches an end.
func TestListRepairAtAnEnd(t *testing.T) {
	items := create(t, span(1, 20)...)
	placed, failed := exhaust(t, items, 1, 2)
	before := order(items)
	changed := must(items.Repair(placed))
	if len(changed) == 0 {
		t.Error("nothing changed")
	}
	for _, item := range changed {
		if item.Position.Len() != 5 {
			t.Errorf("%q must have 5 characters", item.Position)
		}
	}
	expectLinks(t, items, before...)
	must(items.Move(failed, placed, 2))
}

// lexical_list_repair_whole_list: Should rebalance when the window covers the whole list.
func TestListRepairWholeList(t *testing.T) {
	items := create(t, 1, 2, 3)
	must(items.Move(3, 1, 2))
	if changed := ids(must(items.Repair(3))); !slices.Equal(changed, []int{3, 2}) {
		t.Errorf("got %v", changed)
	}
	expectLinks(t, items, 1, 3, 2)
}

// lexical_list_repair_reach: Should grow the window until the items fit.
func TestListRepairReach(t *testing.T) {
	items := create(t, span(1, 40)...)
	placed, failed := exhaust(t, items, 10, 11)
	before := order(items)
	must(items.RepairReach(placed, 0))
	expectLinks(t, items, before...)
	must(items.Move(failed, placed, 11))
}

// lexical_list_repair_not_found: Should fail with NotFound when there is no item with the id.
func TestListRepairNotFound(t *testing.T) {
	items := create(t, 1, 2)
	if _, err := items.Repair(3); lexicalKind(err) != staquia.NotFound {
		t.Errorf("got %v", err)
	}
	expectLinks(t, items, 1, 2)
}
