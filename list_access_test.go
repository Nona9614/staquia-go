package staquia_test

import (
	"slices"
	"testing"

	"github.com/Nona9614/staquia-go"
)

// Finding, selecting, indexing and deleting: the port of the JavaScript list specs.

// lexical_list_find: Should find existing items and report the missing ones.
func TestListFind(t *testing.T) {
	items := create(t, 1, 2, 3)
	if item, ok := items.Get(2); !ok || item.ID != 2 {
		t.Error("2 must be found")
	}
	if _, ok := items.Get(4); ok {
		t.Error("4 must be missing")
	}
	if !items.Contains(2) || items.Contains(4) {
		t.Error("Contains disagrees with Get")
	}
}

// lexical_list_select: Should select an item and clear the selection with a missing id.
func TestListSelect(t *testing.T) {
	items := create(t, 1, 2, 3)
	if item, ok := items.Select(2); !ok || item.ID != 2 {
		t.Error("2 must be selected")
	}
	if item, ok := items.Selected(); !ok || item.ID != 2 {
		t.Error("2 must stay selected")
	}
	if _, ok := items.Select(4); ok {
		t.Error("4 is missing")
	}
	if _, ok := items.Selected(); ok {
		t.Error("a missing id clears the selection")
	}
	items.Select(1)
	items.Deselect()
	if _, ok := items.Selected(); ok {
		t.Error("Deselect clears the selection")
	}
}

// lexical_list_at: Should return the item at the given index.
func TestListAt(t *testing.T) {
	items := create(t, 10, 20, 30)
	for index, id := range []int{10, 20, 30} {
		if item, ok := items.At(index); !ok || item.ID != id {
			t.Errorf("index %d", index)
		}
	}
	for _, index := range []int{3, -1} {
		if _, ok := items.At(index); ok {
			t.Errorf("index %d must be missing", index)
		}
	}
}

// lexical_list_delete_missing and lexical_list_delete_twice: Should fail to delete an item that does not exist.
func TestListDeleteMissing(t *testing.T) {
	items := create(t, 1, 2)
	if _, err := items.Remove(3); lexicalKind(err) != staquia.NotFound {
		t.Errorf("got %v", err)
	}
	expectLinks(t, items, 1, 2)
	must(items.Remove(1))
	if _, err := items.Remove(1); lexicalKind(err) != staquia.NotFound {
		t.Errorf("got %v", err)
	}
	expectLinks(t, items, 2)
}

// lexical_list_delete: Should delete the only, the first, the last and a middle item.
func TestListDelete(t *testing.T) {
	cases := []struct {
		ids       []int
		removed   int
		remaining []int
	}{{[]int{1}, 1, nil}, {[]int{1, 2, 3}, 1, []int{2, 3}}, {[]int{1, 2, 3}, 3, []int{1, 2}},
		{[]int{1, 2, 3}, 2, []int{1, 3}}}
	for _, c := range cases {
		items := create(t, c.ids...)
		if value := must(items.Remove(c.removed)); value.ID != c.removed {
			t.Errorf("removed %d", value.ID)
		}
		expectLinks(t, items, c.remaining...)
	}
}

// lexical_list_delete_all: Should delete every item one by one.
func TestListDeleteAll(t *testing.T) {
	items := create(t, 1, 2, 3, 4, 5)
	remaining := []int{1, 2, 3, 4, 5}
	for _, id := range []int{3, 1, 5, 2, 4} {
		must(items.Remove(id))
		remaining = slices.DeleteFunc(remaining, func(other int) bool { return other == id })
		expectLinks(t, items, remaining...)
	}
}

// lexical_list_delete_clears_the_selection: Should clear the selection when the selected item is deleted.
func TestListDeleteClearsTheSelection(t *testing.T) {
	items := create(t, 1, 2)
	items.Select(1)
	must(items.Remove(1))
	if _, ok := items.Selected(); ok {
		t.Error("the selection must be cleared")
	}
}

// lexical_list_push_after_delete: Should keep appending after the new last item once the tail is deleted.
func TestListPushAfterDelete(t *testing.T) {
	items := create(t, 1, 2, 3)
	must(items.Remove(3))
	if added := must(items.Append(row{ID: 4})); added.Position.String() != positionAt(2) {
		t.Errorf("got %q", added.Position)
	}
	expectLinks(t, items, 1, 2, 4)
}

// lexical_list_push_after_emptied: Should accept new items after the list was emptied.
func TestListPushAfterEmptied(t *testing.T) {
	items := create(t, 1, 2)
	must(items.Remove(1))
	must(items.Remove(2))
	must(items.Append(row{ID: 3}))
	must(items.Append(row{ID: 4}))
	expectLinks(t, items, 3, 4)
}

type todo struct {
	ID       int
	Title    string
	Position string
}

// lexical_list_update: Should change a value but never its position.
func TestListUpdate(t *testing.T) {
	items := staquia.NewList(specSystem(), func(v *todo) int { return v.ID }, func(v *todo) *string { return &v.Position })
	must(items.Append(todo{ID: 1, Title: "Write"}))
	position := must2(items.Get(1)).Position
	if !items.Update(1, func(v *todo) { v.Title = "Review"; v.Position = "zzzz" }) {
		t.Error("1 must be updated")
	}
	if items.Update(2, func(v *todo) { v.Title = "Missing" }) {
		t.Error("2 is missing")
	}
	if items.Update(1, func(v *todo) { v.ID = 5 }) {
		t.Error("the id can't change")
	}
	item := must2(items.Get(1))
	if item.Value.Title != "Review" || item.Value.Position != position.String() || !item.Position.Equal(position) {
		t.Errorf("got %+v", item)
	}
}

// must2 is the value of a lookup that must succeed.
func must2[T any](value T, ok bool) T {
	if !ok {
		panic("missing")
	}
	return value
}
