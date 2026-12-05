package staquia

// Head is the position a new item would get at the start of the list (Prepend), without changing anything.
func (l *LexicalList[ID, T]) Head() (Position, error) {
	return result(l.head())
}

// Tail is the position a new item would get at the end of the list (Append), without changing anything.
func (l *LexicalList[ID, T]) Tail() (Position, error) {
	return result(l.tail())
}

func (l *LexicalList[ID, T]) head() (Position, *PositionError) {
	system := &l.system.system
	if l.hasFirst {
		return system.forger.previous(system, l.items[l.firstID].Position)
	}
	return system.forger.start(system)
}

func (l *LexicalList[ID, T]) tail() (Position, *PositionError) {
	system := &l.system.system
	if l.hasFirst {
		return system.forger.next(system, l.items[l.lastID].Position)
	}
	return system.forger.start(system)
}

// Append adds a value at the end of the list, ignoring its incoming position. It returns the item, with the value to
// save.
func (l *LexicalList[ID, T]) Append(value T) (LexicalItem[ID, T], error) {
	id := l.id(&value)
	if _, ok := l.items[id]; ok {
		return LexicalItem[ID, T]{}, &LexicalError[ID]{Kind: DuplicateID, ID: id}
	}
	position, err := l.tail()
	if err != nil {
		return LexicalItem[ID, T]{}, positionFailure[ID](err)
	}
	item := l.newItem(value, position)
	if l.hasFirst {
		last := l.items[l.lastID]
		last.next, last.hasNext = id, true
		item.previous, item.hasPrevious = l.lastID, true
	} else {
		l.firstID, l.hasFirst = id, true
	}
	l.lastID = id
	l.items[id] = item
	return *item, nil
}

// Prepend adds a value at the start of the list, ignoring its incoming position. It returns the item, with the value
// to save.
func (l *LexicalList[ID, T]) Prepend(value T) (LexicalItem[ID, T], error) {
	id := l.id(&value)
	if _, ok := l.items[id]; ok {
		return LexicalItem[ID, T]{}, &LexicalError[ID]{Kind: DuplicateID, ID: id}
	}
	position, err := l.head()
	if err != nil {
		return LexicalItem[ID, T]{}, positionFailure[ID](err)
	}
	item := l.newItem(value, position)
	if l.hasFirst {
		first := l.items[l.firstID]
		first.previous, first.hasPrevious = id, true
		item.next, item.hasNext = l.firstID, true
	} else {
		l.lastID, l.hasFirst = id, true
	}
	l.firstID = id
	l.items[id] = item
	return *item, nil
}
