package staquia

import (
	"fmt"
	"iter"
	"strings"
)

// DefaultReach is the number of items Repair respaces on each side of the item at first.
const DefaultReach = 8

// LexicalItem is an item of a LexicalList: your value, its position and the ids of its neighbors.
type LexicalItem[ID comparable, T any] struct {
	// ID is the id of the value.
	ID ID
	// Value is your value, with its position field already set to Position.
	Value T
	// Position is the position of the item.
	Position Position

	previous, next       ID
	hasPrevious, hasNext bool
}

// Previous is the id of the item before it; false for the first item.
func (i LexicalItem[ID, T]) Previous() (ID, bool) {
	return i.previous, i.hasPrevious
}

// Next is the id of the item after it; false for the last item.
func (i LexicalItem[ID, T]) Next() (ID, bool) {
	return i.next, i.hasNext
}

// LexicalList keeps the order of your values and their positions in sync (JavaScript, Rust and Java LexicalList).
//
// The list reads the id of a value and writes its position through the two functions given to NewList, so any struct
// works as it is. Add, move and remove values: the list gives each one a position that keeps the order, changing only
// the moved item, so only one row is written to the database per change. The values are stored and returned as
// copies. When an operation fails it returns a *LexicalError and changes nothing.
type LexicalList[ID comparable, T any] struct {
	system   Staquia
	id       func(*T) ID
	position func(*T) *string

	items           map[ID]*LexicalItem[ID, T]
	firstID, lastID ID
	hasFirst        bool
	selectedID      ID
	hasSelected     bool
}

// NewList is an empty list whose positions are created by system: id reads the id of a value, and position points to
// its position field, where the list writes.
//
//	type Task struct {
//		ID       int
//		Title    string
//		Position string
//	}
//
//	tasks := staquia.NewList(staquia.Alphabet(),
//		func(t *Task) int { return t.ID },
//		func(t *Task) *string { return &t.Position })
func NewList[ID comparable, T any](system Staquia, id func(*T) ID, position func(*T) *string) *LexicalList[ID, T] {
	return &LexicalList[ID, T]{system: system, id: id, position: position, items: map[ID]*LexicalItem[ID, T]{}}
}

// System is the system that creates the positions.
func (l *LexicalList[ID, T]) System() Staquia {
	return l.system
}

// Len is the number of items.
func (l *LexicalList[ID, T]) Len() int {
	return len(l.items)
}

// First is the first item; false when the list is empty.
func (l *LexicalList[ID, T]) First() (LexicalItem[ID, T], bool) {
	if !l.hasFirst {
		return LexicalItem[ID, T]{}, false
	}
	return l.Get(l.firstID)
}

// Last is the last item; false when the list is empty.
func (l *LexicalList[ID, T]) Last() (LexicalItem[ID, T], bool) {
	if !l.hasFirst {
		return LexicalItem[ID, T]{}, false
	}
	return l.Get(l.lastID)
}

// Get is the item with this id; false when there is none.
func (l *LexicalList[ID, T]) Get(id ID) (LexicalItem[ID, T], bool) {
	if item, ok := l.items[id]; ok {
		return *item, true
	}
	return LexicalItem[ID, T]{}, false
}

// Contains is true when there is an item with this id.
func (l *LexicalList[ID, T]) Contains(id ID) bool {
	_, ok := l.items[id]
	return ok
}

// At is the item at an index, from the first; false outside the list.
func (l *LexicalList[ID, T]) At(index int) (LexicalItem[ID, T], bool) {
	if index < 0 {
		return LexicalItem[ID, T]{}, false
	}
	for item := range l.All() {
		if index == 0 {
			return item, true
		}
		index--
	}
	return LexicalItem[ID, T]{}, false
}

// All walks the items from the first to the last.
func (l *LexicalList[ID, T]) All() iter.Seq[LexicalItem[ID, T]] {
	return l.walk(true)
}

// Backward walks the items from the last to the first.
func (l *LexicalList[ID, T]) Backward() iter.Seq[LexicalItem[ID, T]] {
	return l.walk(false)
}

func (l *LexicalList[ID, T]) walk(forward bool) iter.Seq[LexicalItem[ID, T]] {
	return func(yield func(LexicalItem[ID, T]) bool) {
		if !l.hasFirst {
			return
		}
		current := l.firstID
		if !forward {
			current = l.lastID
		}
		for remaining := len(l.items); remaining > 0; remaining-- {
			item, ok := l.items[current]
			if !ok || !yield(*item) {
				return
			}
			next, has := item.next, item.hasNext
			if !forward {
				next, has = item.previous, item.hasPrevious
			}
			if !has {
				return
			}
			current = next
		}
	}
}

// Values is every value, in order.
func (l *LexicalList[ID, T]) Values() []T {
	values := make([]T, 0, len(l.items))
	for item := range l.All() {
		values = append(values, item.Value)
	}
	return values
}

// Update changes the value of an item, for example its title, keeping its id and its position. It returns false (and
// changes nothing) when there is no such item or change changed the id.
func (l *LexicalList[ID, T]) Update(id ID, change func(*T)) bool {
	item, ok := l.items[id]
	if !ok {
		return false
	}
	value := item.Value
	change(&value)
	if l.id(&value) != id {
		return false
	}
	*l.position(&value) = item.Position.String()
	item.Value = value
	return true
}

// String lists the ids and positions.
func (l *LexicalList[ID, T]) String() string {
	var parts []string
	for item := range l.All() {
		parts = append(parts, fmt.Sprintf("%v=%s", item.ID, item.Position))
	}
	return "[" + strings.Join(parts, ", ") + "]"
}

// newItem is an item with this position, written into the value.
func (l *LexicalList[ID, T]) newItem(value T, position Position) *LexicalItem[ID, T] {
	*l.position(&value) = position.String()
	return &LexicalItem[ID, T]{ID: l.id(&value), Value: value, Position: position}
}

// reposition gives an item a new position, also written into its value.
func (l *LexicalList[ID, T]) reposition(item *LexicalItem[ID, T], position Position) {
	*l.position(&item.Value) = position.String()
	item.Position = position
}

// copies is the items with these ids.
func (l *LexicalList[ID, T]) copies(ids []ID) []LexicalItem[ID, T] {
	items := make([]LexicalItem[ID, T], 0, len(ids))
	for _, id := range ids {
		if item, ok := l.items[id]; ok {
			items = append(items, *item)
		}
	}
	return items
}
