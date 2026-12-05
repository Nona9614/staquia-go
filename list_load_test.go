package staquia_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/Nona9614/staquia-go"
)

// Loading rows: the port of the JavaScript set specs, with SetUntrusted for the untrusted ones.

// lexical_list_set: Should build the list from an array of items.
func TestListSet(t *testing.T) {
	items := newList()
	if changed := must(items.Set([]row{{1, "aaaa"}, {2, "bbbb"}, {3, "cccc"}})); len(changed) != 0 {
		t.Errorf("got %v", ids(changed))
	}
	expectLinks(t, items, 1, 2, 3)
	if item, _ := items.Get(2); item.Position.String() != "bbbb!" {
		t.Errorf("got %q", item.Position)
	}
}

// lexical_list_set_trusted_not_ordered and lexical_list_set_trusted_equal: Should reject positions out of order.
func TestListSetTrustedNotOrdered(t *testing.T) {
	items := create(t, 1, 2)
	values := []row{{7, "aaaa"}, {8, "cccc"}, {9, "bbbb"}}
	_, err := items.Set(values)
	var failure *staquia.LexicalError[int]
	if !errors.As(err, &failure) || failure.Kind != staquia.NotOrdered || failure.Index != 2 || failure.ID != 9 ||
		failure.Previous != 8 || failure.PreviousPosition != "cccc" || failure.Position != "bbbb" {
		t.Errorf("got %v", err)
	}
	if message := err.Error(); !strings.Contains(message, `(index 2: id 9 "bbbb" is not after id 8 "cccc")`) ||
		!strings.Contains(message, `COLLATE "C"`) {
		t.Errorf("message: %s", message)
	}
	if _, err := items.Set([]row{{7, "bbbb"}, {8, "bbbb!!"}}); lexicalKind(err) != staquia.NotOrdered {
		t.Errorf("equal positions: got %v", err)
	}
	expectLinks(t, items, 1, 2)
	if values[1].Position != "cccc" {
		t.Error("the values must not change")
	}
}

// lexical_list_set_trusted_invalid_position: Should reject empty or invalid positions when trusted.
func TestListSetTrustedInvalidPosition(t *testing.T) {
	for _, stored := range []string{"", "bbbbzzzzzzzzzz", "¼¼¼¼¿!"} {
		items := create(t, 1)
		_, err := items.Set([]row{{7, "aaaa"}, {8, stored}})
		var failure *staquia.LexicalError[int]
		if !errors.As(err, &failure) || failure.Kind != staquia.InvalidPosition || failure.ID != 8 {
			t.Errorf("%q: got %v", stored, err)
		}
		expectLinks(t, items, 1)
	}
}

// lexical_list_set_untrusted_*: Should repair untrusted positions.
func TestListSetUntrusted(t *testing.T) {
	cases := []struct {
		name    string
		values  []row
		changed []int
		order   []int
	}{
		{"foreign_characters", []row{{1, "¼¼¼¼¼!"}, {2, "bbbb"}, {3, "aaAa"}}, []int{1, 3}, []int{2, 1, 3}},
		{"sorted", []row{{1, "aaaa"}, {2, "bbbb"}}, []int{}, []int{1, 2}},
		{"out_of_order", []row{{1, "cccc"}, {2, "aaaa"}, {3, "dddd"}, {4, "bbbb"}}, []int{}, []int{2, 4, 1, 3}},
		{"equal", []row{{1, "aaaa"}, {2, "bbbb"}, {3, "bbbb"}, {4, "bbbb!!"}, {5, "cccc"}}, []int{3, 4},
			[]int{1, 2, 3, 4, 5}},
		{"missing_positions", []row{{1, ""}, {2, "bbbb"}, {3, "bbbbzzzzzzzzzz"}, {4, "aaaa"}}, []int{1, 3},
			[]int{4, 2, 1, 3}},
		{"no_positions", []row{{1, ""}, {2, ""}, {3, ""}}, []int{1, 2, 3}, []int{1, 2, 3}},
		{"respace", []row{{1, "zzzz"}, {2, "zzzz"}}, []int{1, 2}, []int{1, 2}},
	}
	for _, c := range cases {
		items := newList()
		changed := must(items.SetUntrusted(c.values))
		if !slices.Equal(ids(changed), c.changed) {
			t.Errorf("%s: changed %v, expected %v", c.name, ids(changed), c.changed)
		}
		for _, item := range changed {
			if item.Value.Position != item.Position.String() {
				t.Errorf("%s: %d stores %q", c.name, item.ID, item.Value.Position)
			}
		}
		expectLinks(t, items, c.order...)
	}
	items := newList()
	must(items.SetUntrusted([]row{{1, "zzzz"}, {2, "zzzz"}}))
	if first, _ := items.First(); first.Position.String() != positionAt(0) {
		t.Error("respaced positions start from the start")
	}
}

// lexical_list_set_untrusted_many_equal: Should repair many equal positions keeping them short.
func TestListSetUntrustedManyEqual(t *testing.T) {
	var values []row
	var expected []int
	for i := 0; i < 31; i++ {
		values = append(values, row{i, "bbbb"})
		expected = append(expected, i)
	}
	values = append(values, row{31, "bbbc"})
	items := newList()
	if changed := must(items.SetUntrusted(values)); len(changed) != 30 {
		t.Errorf("%d changed", len(changed))
	}
	expectLinks(t, items, append(expected, 31)...)
}

// lexical_list_set_invalid_ids: Should reject duplicated ids, trusted or not.
func TestListSetInvalidIDs(t *testing.T) {
	items := create(t, 1, 2)
	values := []row{{7, "aaaa"}, {7, "bbbb"}}
	if _, err := items.Set(values); lexicalKind(err) != staquia.DuplicateID {
		t.Errorf("got %v", err)
	}
	if _, err := items.SetUntrusted(values); lexicalKind(err) != staquia.DuplicateID {
		t.Errorf("got %v", err)
	}
	expectLinks(t, items, 1, 2)
}

// lexical_list_set_replaces: Should replace the previous content, also with an empty array.
func TestListSetReplaces(t *testing.T) {
	items := create(t, 1, 2, 3)
	items.Select(1)
	must(items.Set([]row{{7, "aaaa"}, {8, "bbbb"}}))
	expectLinks(t, items, 7, 8)
	if _, ok := items.Selected(); ok || items.Contains(1) {
		t.Error("the previous content must be gone")
	}
	must(items.Set(nil))
	expectLinks(t, items)
}

// lexical_list_set_then_mutate: Should allow push, delete and move after setting an array.
func TestListSetThenMutate(t *testing.T) {
	items := newList()
	must(items.Set([]row{{1, "aaaa"}, {2, "bbbb"}}))
	must(items.Append(row{ID: 3}))
	expectLinks(t, items, 1, 2, 3)
	must(items.MoveBefore(3, 1))
	expectLinks(t, items, 3, 1, 2)
	must(items.Remove(1))
	expectLinks(t, items, 3, 2)
	items.Clear()
	expectLinks(t, items)
}
