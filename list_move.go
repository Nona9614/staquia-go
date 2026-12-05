package staquia

// Move moves an item between two neighbors that are next to each other, giving it a position between theirs: only this
// item changes (JavaScript move, Rust move_to). It returns the item, with the value to save.
func (l *LexicalList[ID, T]) Move(id, previous, next ID) (LexicalItem[ID, T], error) {
	return l.move(id, &previous, &next)
}

// MoveAfter moves an item to the end of the list, after previous, which must be the last item.
func (l *LexicalList[ID, T]) MoveAfter(id, previous ID) (LexicalItem[ID, T], error) {
	return l.move(id, &previous, nil)
}

// MoveBefore moves an item to the start of the list, before next, which must be the first item.
func (l *LexicalList[ID, T]) MoveBefore(id, next ID) (LexicalItem[ID, T], error) {
	return l.move(id, nil, &next)
}

// MoveTo moves an item between previous and next, either of which may be nil, as they come from a request (a drop at
// the top has no item before it): only previous moves it to the end, only next to the start. Both nil fails with
// MissingNeighbors. It picks Move, MoveAfter or MoveBefore for you.
func (l *LexicalList[ID, T]) MoveTo(id ID, previous, next *ID) (LexicalItem[ID, T], error) {
	return l.move(id, previous, next)
}

// move is the move of every language: nil is no neighbor. The neighbors are checked as if the item was already out
// of its place.
func (l *LexicalList[ID, T]) move(id ID, previous, next *ID) (LexicalItem[ID, T], error) {
	var none LexicalItem[ID, T]
	item, ok := l.items[id]
	if !ok {
		return none, &LexicalError[ID]{Kind: NotFound, ID: id}
	}
	before, err := l.neighbor(previous)
	if err != nil {
		return none, err
	}
	after, err := l.neighbor(next)
	if err != nil {
		return none, err
	}
	if previous == nil && next == nil {
		return none, &LexicalError[ID]{Kind: MissingNeighbors, ID: id}
	}
	if (previous != nil && *previous == id) || (next != nil && *next == id) {
		return none, &LexicalError[ID]{Kind: SelfNeighbor, ID: id}
	}
	notAdjacent := func() error {
		failure := &LexicalError[ID]{Kind: NotAdjacent, ID: id}
		if previous != nil {
			failure.Previous, failure.HasPrevious = *previous, true
		}
		if next != nil {
			failure.Next, failure.HasNext = *next, true
		}
		return failure
	}
	// With both neighbors previous must be followed by next; with only previous it must be the last item, with only
	// next the first one
	if before != nil {
		following, has := before.next, before.hasNext
		if has && following == id {
			following, has = item.next, item.hasNext
		}
		if !sameID(following, has, next) {
			return none, notAdjacent()
		}
	} else if after != nil {
		preceding, has := after.previous, after.hasPrevious
		if has && preceding == id {
			preceding, has = item.previous, item.hasPrevious
		}
		if has {
			return none, notAdjacent()
		}
	}
	// The item is already in the requested place, nothing to do
	if sameID(item.previous, item.hasPrevious, previous) && sameID(item.next, item.hasNext, next) {
		return *item, nil
	}
	system := &l.system.system
	var position Position
	var failure *PositionError
	switch {
	case before != nil && after != nil:
		position, failure = system.forger.core(system, before.Position, after.Position)
	case before != nil:
		position, failure = system.forger.next(system, before.Position)
	default:
		position, failure = system.forger.previous(system, after.Position)
	}
	if failure != nil {
		return none, positionFailure[ID](failure)
	}
	// Unlinks the item from its current place and wires it into the new one
	l.unlink(item)
	if previous != nil {
		l.items[*previous].next, l.items[*previous].hasNext = id, true
		item.previous, item.hasPrevious = *previous, true
	} else {
		l.firstID = id
		var zero ID
		item.previous, item.hasPrevious = zero, false
	}
	if next != nil {
		l.items[*next].previous, l.items[*next].hasPrevious = id, true
		item.next, item.hasNext = *next, true
	} else {
		l.lastID = id
		var zero ID
		item.next, item.hasNext = zero, false
	}
	l.hasFirst = true
	l.reposition(item, position)
	return *item, nil
}

// neighbor is the item of a neighbor id, nil for no neighbor.
func (l *LexicalList[ID, T]) neighbor(id *ID) (*LexicalItem[ID, T], error) {
	if id == nil {
		return nil, nil
	}
	item, ok := l.items[*id]
	if !ok {
		return nil, &LexicalError[ID]{Kind: NotFound, ID: *id}
	}
	return item, nil
}

// sameID compares an optional id with an optional pointer.
func sameID[ID comparable](id ID, has bool, other *ID) bool {
	if other == nil {
		return !has
	}
	return has && id == *other
}
