package staquia

// unlink joins the neighbors of an item that leaves its place.
func (l *LexicalList[ID, T]) unlink(item *LexicalItem[ID, T]) {
	if previous, ok := l.items[item.previous]; item.hasPrevious && ok {
		previous.next, previous.hasNext = item.next, item.hasNext
	} else {
		l.firstID = item.next
	}
	if next, ok := l.items[item.next]; item.hasNext && ok {
		next.previous, next.hasPrevious = item.previous, item.hasPrevious
	} else {
		l.lastID = item.previous
	}
	l.hasFirst = item.hasPrevious || item.hasNext
}

// Remove removes an item and returns its value.
func (l *LexicalList[ID, T]) Remove(id ID) (T, error) {
	item, ok := l.items[id]
	if !ok {
		var zero T
		return zero, &LexicalError[ID]{Kind: NotFound, ID: id}
	}
	delete(l.items, id)
	l.unlink(item)
	if l.hasSelected && l.selectedID == id {
		l.Deselect()
	}
	return item.Value, nil
}

// Clear removes every item.
func (l *LexicalList[ID, T]) Clear() {
	l.items = map[ID]*LexicalItem[ID, T]{} // a new map: Go maps never shrink, clear() would keep the buckets
	var zero ID
	l.firstID, l.lastID, l.hasFirst = zero, zero, false
	l.Deselect()
}
