package staquia_test

import (
	"slices"
	"testing"

	"github.com/Nona9614/staquia-go"
)

// Adding items: the port of the JavaScript list specs, with push and unshift named Append and Prepend.

// lexical_list_new_is_empty: A new list should be empty.
func TestListNewIsEmpty(t *testing.T) {
	items := newList()
	expectLinks(t, items)
	if _, ok := items.Selected(); ok {
		t.Error("nothing is selected")
	}
	if _, ok := items.At(0); ok {
		t.Error("there is no item 0")
	}
}

// lexical_list_push_item_to_empty_list: Should push a single item to an empty list.
func TestListPushItemToEmptyList(t *testing.T) {
	items := newList()
	item := must(items.Append(row{ID: 1}))
	_, hasPrevious := item.Previous()
	_, hasNext := item.Next()
	if item.ID != 1 || item.Position.String() != positionAt(0) || item.Value.Position != positionAt(0) || hasPrevious ||
		hasNext {
		t.Errorf("unexpected %+v", item)
	}
	expectLinks(t, items, 1)
}

// lexical_list_push_multiple_items: Should push multiple items, linking them in both directions.
func TestListPushMultipleItems(t *testing.T) {
	items := create(t, 1, 2, 3)
	if !slices.Equal(positions(items), []string{positionAt(0), positionAt(1), positionAt(2)}) {
		t.Errorf("positions %v", positions(items))
	}
	expectLinks(t, items, 1, 2, 3)
}

// lexical_list_push_ignores_incoming_position: Should ignore the incoming position and always append at the tail.
func TestListPushIgnoresIncomingPosition(t *testing.T) {
	items := create(t, 1)
	if added := must(items.Append(row{ID: 2, Position: "aaaa"})); added.Position.String() != positionAt(1) {
		t.Errorf("got %q", added.Position)
	}
	expectLinks(t, items, 1, 2)
}

// lexical_list_push_many_items: Should push many items keeping the list consistent.
func TestListPushManyItems(t *testing.T) {
	var all []int
	for id := 1; id <= 50; id++ {
		all = append(all, id)
	}
	expectLinks(t, create(t, all...), all...)
}

// lexical_list_push_invalid_id: Should reject items with a repeated id, leaving the list unchanged.
func TestListPushInvalidID(t *testing.T) {
	items := create(t, 1)
	if _, err := items.Append(row{ID: 1}); lexicalKind(err) != staquia.DuplicateID {
		t.Errorf("got %v", err)
	}
	if _, err := items.Prepend(row{ID: 1}); lexicalKind(err) != staquia.DuplicateID {
		t.Errorf("got %v", err)
	}
	expectLinks(t, items, 1)
}

// lexical_list_unshift_multiple_items: Should unshift multiple items, linking them in both directions.
func TestListUnshiftMultipleItems(t *testing.T) {
	items := newList()
	for _, id := range []int{1, 2, 3} {
		must(items.Prepend(row{ID: id}))
	}
	if item, _ := items.Get(1); item.Position.String() != positionAt(0) {
		t.Errorf("got %q", item.Position)
	}
	expectLinks(t, items, 3, 2, 1)
}

// lexical_list_unshift_ignores_incoming_position: Should ignore the incoming position and always insert at the head.
func TestListUnshiftIgnoresIncomingPosition(t *testing.T) {
	items := create(t, 1)
	first, _ := items.Get(1)
	expected := must(specSystem().Previous(first.Position)).String()
	if added := must(items.Prepend(row{ID: 2, Position: "zzzz"})); added.Position.String() != expected {
		t.Errorf("got %q", added.Position)
	}
	expectLinks(t, items, 2, 1)
}

// lexical_list_unshift_many_items: Should unshift many items keeping the list consistent.
func TestListUnshiftManyItems(t *testing.T) {
	items := newList()
	var expected []int
	for id := 1; id <= 50; id++ {
		must(items.Prepend(row{ID: id}))
		expected = append([]int{id}, expected...)
	}
	expectLinks(t, items, expected...)
}

// lexical_list_unshift_and_push: Should mix push and unshift keeping the list consistent.
func TestListUnshiftAndPush(t *testing.T) {
	items := newList()
	must(items.Append(row{ID: 1}))
	must(items.Prepend(row{ID: 2}))
	must(items.Append(row{ID: 3}))
	must(items.Prepend(row{ID: 4}))
	expectLinks(t, items, 4, 2, 1, 3)
}

// lexical_list_unshift_after_mutations: Should keep unshifting after the first item is deleted or moved.
func TestListUnshiftAfterMutations(t *testing.T) {
	items := create(t, 1, 2, 3)
	must(items.Remove(1))
	must(items.Prepend(row{ID: 4}))
	expectLinks(t, items, 4, 2, 3)
	must(items.MoveBefore(3, 4))
	must(items.Prepend(row{ID: 5}))
	expectLinks(t, items, 5, 3, 4, 2)
}

// lexical_list_unshift_after_emptied: Should accept unshifted items after the list was emptied.
func TestListUnshiftAfterEmptied(t *testing.T) {
	items := create(t, 1)
	must(items.Remove(1))
	must(items.Prepend(row{ID: 2}))
	must(items.Prepend(row{ID: 3}))
	expectLinks(t, items, 3, 2)
}

// lexical_list_values_are_copies: Should keep its own copies of the values.
func TestListValuesAreCopies(t *testing.T) {
	items := newList()
	value := row{ID: 1}
	must(items.Append(value))
	if value.Position != "" {
		t.Error("the value given must not change")
	}
	item, _ := items.Get(1)
	item.Value.Position = "changed"
	if stored, _ := items.Get(1); stored.Value.Position != positionAt(0) {
		t.Error("a returned item must not change the list")
	}
}
