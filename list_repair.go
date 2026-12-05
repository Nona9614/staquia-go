package staquia

import (
	"math"
	"slices"
)

// Repair spaces again the positions around an item (DefaultReach items on each side, growing until they fit), to move
// into its gap again after it is full; it rebalances the whole list when the window covers it. It returns the items
// whose position changed, the ones to save.
func (l *LexicalList[ID, T]) Repair(id ID) ([]LexicalItem[ID, T], error) {
	return l.RepairReach(id, DefaultReach)
}

// RepairReach is Repair with reach items on each side at first.
func (l *LexicalList[ID, T]) RepairReach(id ID, reach int) ([]LexicalItem[ID, T], error) {
	if _, ok := l.items[id]; !ok {
		return nil, &LexicalError[ID]{Kind: NotFound, ID: id}
	}
	ids, positions, ok := l.plan(id, reach)
	if !ok {
		return l.Rebalance()
	}
	var affected []ID
	for k, current := range ids {
		item := l.items[current]
		if !item.Position.Equal(positions[k]) {
			l.reposition(item, positions[k])
			affected = append(affected, current)
		}
	}
	return l.copies(affected), nil
}

// plan is the window of items around id and their new positions; false when the window covers the whole list or the
// positions never fit.
func (l *LexicalList[ID, T]) plan(id ID, reach int) ([]ID, []Position, bool) {
	reach = max(reach, 0)
	// The reach doubles, so the window covers the whole list after these many tries at most
	for try := 0; try <= 64; try++ {
		ids := l.window(id, reach)
		var left, right *Position
		if first := l.items[ids[0]]; first.hasPrevious {
			left = &l.items[first.previous].Position
		}
		if last := l.items[ids[len(ids)-1]]; last.hasNext {
			right = &l.items[last.next].Position
		}
		if left == nil && right == nil {
			return nil, nil, false
		}
		if spaced, ok := l.spacedPositions(left, right, len(ids)); ok {
			return ids, spaced, true
		}
		if reach > math.MaxInt/2 {
			reach = math.MaxInt
		} else {
			reach = max(reach*2, 1)
		}
	}
	return nil, nil, false
}

// window is id with up to reach items on each side, in order.
func (l *LexicalList[ID, T]) window(id ID, reach int) []ID {
	walk := func(forward bool) []ID {
		var ids []ID
		current := l.items[id]
		for len(ids) < reach {
			neighbor, has := current.previous, current.hasPrevious
			if forward {
				neighbor, has = current.next, current.hasNext
			}
			if !has {
				break
			}
			ids = append(ids, neighbor)
			current = l.items[neighbor]
		}
		return ids
	}
	before := walk(false)
	slices.Reverse(before)
	return append(append(before, id), walk(true)...)
}

// spacedPositions is count positions between left and right, or stacked from the one that exists.
func (l *LexicalList[ID, T]) spacedPositions(left, right *Position, count int) ([]Position, bool) {
	system := &l.system.system
	switch {
	case left != nil && right != nil:
		return spread(system, *left, *right, count)
	case right != nil:
		positions := make([]Position, 0, count)
		reference := *right
		for i := 0; i < count; i++ {
			previous, err := forgePrevious(system, reference)
			if err != nil {
				return nil, false
			}
			positions = append(positions, previous)
			reference = previous
		}
		slices.Reverse(positions)
		return positions, true
	case left != nil:
		positions := make([]Position, 0, count)
		reference := *left
		for i := 0; i < count; i++ {
			next, err := forgeNext(system, reference)
			if err != nil {
				return nil, false
			}
			positions = append(positions, next)
			reference = next
		}
		return positions, true
	default:
		return nil, false
	}
}
