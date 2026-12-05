package staquia

// Selected is the selected item; false when none is (it is cleared when the item is removed).
func (l *LexicalList[ID, T]) Selected() (LexicalItem[ID, T], bool) {
	if !l.hasSelected {
		return LexicalItem[ID, T]{}, false
	}
	return l.Get(l.selectedID)
}

// Select selects the item with this id and returns it; with a missing id it clears the selection and returns false.
func (l *LexicalList[ID, T]) Select(id ID) (LexicalItem[ID, T], bool) {
	_, ok := l.items[id]
	l.selectedID, l.hasSelected = id, ok
	return l.Selected()
}

// Deselect clears the selection.
func (l *LexicalList[ID, T]) Deselect() {
	var zero ID
	l.selectedID, l.hasSelected = zero, false
}
