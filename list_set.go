package staquia

import "slices"

// Set replaces the content with values that already have valid positions, in ascending order: how a list is loaded
// from the database. Nothing is respaced; it returns the items whose position changed (none for valid input).
//
// It fails with InvalidPosition for a value without a valid position and NotOrdered when they are out of order: use
// SetUntrusted for data that may need repairs.
func (l *LexicalList[ID, T]) Set(values []T) ([]LexicalItem[ID, T], error) {
	return l.replace(values, false)
}

// SetUntrusted replaces the content with values whose positions may be missing, invalid, repeated or out of order:
// they are sorted by position (stable), the ones without a valid position go at the end, and the missing positions are
// filled between their neighbors (or every position is spaced again when there is no room). It returns the items
// whose position changed, the ones to save.
func (l *LexicalList[ID, T]) SetUntrusted(values []T) ([]LexicalItem[ID, T], error) {
	return l.replace(values, true)
}

func (l *LexicalList[ID, T]) replace(values []T, untrusted bool) ([]LexicalItem[ID, T], error) {
	values = slices.Clone(values)
	system := &l.system.system
	// Validates the ids before touching the current content
	ids := make([]ID, len(values))
	seen := make(map[ID]bool, len(values))
	for i := range values {
		ids[i] = l.id(&values[i])
		if seen[ids[i]] {
			return nil, &LexicalError[ID]{Kind: DuplicateID, ID: ids[i]}
		}
		seen[ids[i]] = true
	}
	// Forges the positions without writing them into the values, nothing must change on failure
	originals := make([]*Position, len(values))
	for i := range values {
		stored := *l.position(&values[i])
		if stored == "" {
			if !untrusted {
				return nil, &LexicalError[ID]{Kind: InvalidPosition, ID: ids[i]}
			}
			continue
		}
		position, err := forgeString(system, stored)
		if err != nil {
			if !untrusted {
				return nil, &LexicalError[ID]{Kind: InvalidPosition, ID: ids[i], Cause: err}
			}
			continue
		}
		originals[i] = &position
	}
	// The order of the values (indexes) and their final positions
	order := make([]int, len(values))
	for i := range order {
		order[i] = i
	}
	positions := slices.Clone(originals)
	if !untrusted {
		// Trusted: only verifies that the incoming order is valid
		for i := 1; i < len(values); i++ {
			if comparePositions(originals[i-1], originals[i]) >= 0 {
				return nil, &LexicalError[ID]{Kind: NotOrdered, Index: i, Previous: ids[i-1], HasPrevious: true,
					ID: ids[i], PreviousPosition: *l.position(&values[i-1]), Position: *l.position(&values[i])}
			}
		}
	} else {
		// Untrusted: sorts by position (stable), the values without position go at the end
		var positioned, missing []int
		for _, index := range order {
			if originals[index] != nil {
				positioned = append(positioned, index)
			} else {
				missing = append(missing, index)
			}
		}
		slices.SortStableFunc(positioned, func(a, b int) int { return comparePositions(originals[a], originals[b]) })
		order = append(positioned, missing...)
		positions = make([]*Position, len(order))
		for k, index := range order {
			positions[k] = originals[index]
		}
		// Equal positions keep the first one, the others will be given a new position after it
		var kept *Position
		for i, current := range positions {
			if current == nil {
				continue
			}
			if kept != nil && current.Equal(*kept) {
				positions[i] = nil
			} else {
				kept = current
			}
		}
		// Fills the missing positions, if there is no room spaces every position again
		if !spacingFill(system, positions) {
			if err := spacingRespace(system, positions); err != nil {
				return nil, positionFailure[ID](err)
			}
		}
	}
	// Everything is valid, replaces the content
	l.Clear()
	var affected []ID
	var previous *LexicalItem[ID, T]
	for k, index := range order {
		if positions[k] == nil {
			continue
		}
		item := l.newItem(values[index], *positions[k])
		if originals[index] == nil || !originals[index].Equal(*positions[k]) {
			affected = append(affected, item.ID)
		}
		if previous != nil {
			previous.next, previous.hasNext = item.ID, true
			item.previous, item.hasPrevious = previous.ID, true
		} else {
			l.firstID, l.hasFirst = item.ID, true
		}
		l.items[item.ID] = item
		previous = item
	}
	if previous != nil {
		l.lastID = previous.ID
	}
	return l.copies(affected), nil
}

// comparePositions orders optional positions, nil first.
func comparePositions(left, right *Position) int {
	switch {
	case left != nil && right != nil:
		return left.Compare(*right)
	case left == nil && right == nil:
		return 0
	case left == nil:
		return -1
	default:
		return 1
	}
}
