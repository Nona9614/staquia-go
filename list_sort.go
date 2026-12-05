package staquia

import "slices"

// Sort sorts the items with cmp (like slices.SortStableFunc: items that compare equal keep their order) and gives them
// new positions stacked from the start, deterministic and as short as they can be. It returns the items whose position
// changed, the ones to save. It is all or nothing: the room for every position is verified before anything changes.
func (l *LexicalList[ID, T]) Sort(cmp func(a, b T) int) ([]LexicalItem[ID, T], error) {
	entries := make([]*LexicalItem[ID, T], 0, len(l.items))
	for item := range l.All() {
		entries = append(entries, l.items[item.ID])
	}
	if len(entries) == 0 {
		return nil, nil
	}
	slices.SortStableFunc(entries, func(a, b *LexicalItem[ID, T]) int { return cmp(a.Value, b.Value) })
	system := &l.system.system
	// All or nothing: the room is verified without creating every position at once
	position, failure := forgeStart(system)
	if failure != nil {
		return nil, positionFailure[ID](failure)
	}
	if failure := stackRoom(system, len(entries)); failure != nil {
		return nil, positionFailure[ID](failure)
	}
	var affected []ID
	var zero ID
	for k, item := range entries {
		if k > 0 {
			// Can't fail: stackRoom verified that every next fits
			position, failure = forgeNext(system, position)
			if failure != nil {
				return nil, positionFailure[ID](failure)
			}
		}
		if !item.Position.Equal(position) {
			l.reposition(item, position)
			affected = append(affected, item.ID)
		}
		item.previous, item.hasPrevious = zero, k > 0
		if k > 0 {
			item.previous = entries[k-1].ID
		}
		item.next, item.hasNext = zero, k+1 < len(entries)
		if k+1 < len(entries) {
			item.next = entries[k+1].ID
		}
	}
	l.firstID, l.lastID = entries[0].ID, entries[len(entries)-1].ID
	return l.copies(affected), nil
}

// Rebalance gives every item a new position stacked from the start, keeping the order: the shortest positions, with
// the most room between them. It returns the items whose position changed.
func (l *LexicalList[ID, T]) Rebalance() ([]LexicalItem[ID, T], error) {
	return l.Sort(func(T, T) int { return 0 })
}
