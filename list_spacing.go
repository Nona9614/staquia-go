package staquia

// The positions of many items of a list at once (JavaScript and Rust list spacing).

// spacingFill gives a position to every nil entry between its neighbors, false when there is no room.
func spacingFill(system *numberSystem, positions []*Position) bool {
	for i := 0; i < len(positions); {
		if positions[i] != nil {
			i++
			continue
		}
		// The run of entries without position is i..<j
		j := i
		for j < len(positions) && positions[j] == nil {
			j++
		}
		var left, right *Position
		if i > 0 {
			left = positions[i-1]
		}
		if j < len(positions) {
			right = positions[j]
		}
		switch {
		case left != nil && right != nil:
			if !spacingBisect(system, positions, i, j, *left, *right) {
				return false
			}
		case right != nil:
			reference := *right
			for k := j - 1; k >= i; k-- {
				previous, err := forgePrevious(system, reference)
				if err != nil {
					return false
				}
				positions[k] = &previous
				reference = previous
			}
		default:
			var reference Position
			var err *PositionError
			if left != nil {
				reference, err = forgeNext(system, *left)
			} else {
				reference, err = forgeStart(system)
			}
			for k := 0; k < j-i; k++ {
				if err != nil {
					return false
				}
				position := reference
				positions[i+k] = &position
				if k+1 < j-i {
					reference, err = forgeNext(system, position)
				}
			}
		}
		i = j
	}
	return true
}

func spacingBisect(system *numberSystem, positions []*Position, from, to int, left, right Position) bool {
	if from >= to {
		return true
	}
	middle := (from + to) >> 1
	core, err := forgeCore(system, left, right)
	if err != nil {
		return false
	}
	positions[middle] = &core
	return spacingBisect(system, positions, from, middle, left, core) &&
		spacingBisect(system, positions, middle+1, to, core, right)
}

// spacingRespace gives every entry a position stacked from the start.
func spacingRespace(system *numberSystem, positions []*Position) *PositionError {
	reference, err := forgeStart(system)
	for i := range positions {
		if err != nil {
			return err
		}
		position := reference
		positions[i] = &position
		if i+1 < len(positions) {
			reference, err = forgeNext(system, position)
		}
	}
	return nil
}
