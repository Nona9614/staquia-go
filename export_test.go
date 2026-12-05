package staquia

// MoveWithoutNeighbors is the move of the other languages with no neighbor, only reachable from the tests: the public
// moves always have one.
func MoveWithoutNeighbors[ID comparable, T any](l *LexicalList[ID, T], id ID) error {
	_, err := l.move(id, nil, nil)
	return err
}
