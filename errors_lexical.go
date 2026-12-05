package staquia

import (
	"errors"
	"fmt"
)

// LexicalErrorKind tells why an operation of a LexicalList failed.
type LexicalErrorKind int

const (
	// LexicalPosition: a position could not be created (Cause).
	LexicalPosition LexicalErrorKind = iota
	// NotFound: there is no item with the ID.
	NotFound
	// DuplicateID: the item is already in the list.
	DuplicateID
	// MissingNeighbors: a move received no neighbor.
	MissingNeighbors
	// SelfNeighbor: a move received the item itself as a neighbor.
	SelfNeighbor
	// NotAdjacent: the neighbors of a move are not next to each other; with one neighbor, it is not the first or the
	// last item (Previous, Next).
	NotAdjacent
	// InvalidPosition: Set received an item without a valid position (Cause, nil when it is empty).
	InvalidPosition
	// NotOrdered: Set received positions that are not in ascending order (Index, Previous, ID and their positions).
	NotOrdered
)

// The sentinels of the list errors, for errors.Is. A LexicalPosition error also matches its cause:
// errors.Is(err, staquia.ErrThresholdReached).
var (
	ErrNotFound         = errors.New("staquia: item not found")
	ErrDuplicateID      = errors.New("staquia: duplicate id")
	ErrMissingNeighbors = errors.New("staquia: missing neighbors")
	ErrSelfNeighbor     = errors.New("staquia: self neighbor")
	ErrNotAdjacent      = errors.New("staquia: not adjacent")
	ErrInvalidPosition  = errors.New("staquia: invalid position")
	ErrNotOrdered       = errors.New("staquia: not ordered")
)

// LexicalError is why an operation of a LexicalList failed. When an operation fails, neither the list nor its values
// are changed, so it is safe to fix the cause and try again.
type LexicalError[ID comparable] struct {
	Kind LexicalErrorKind
	// ID is the item that caused it.
	ID ID
	// Previous and Next are the neighbors of a NotAdjacent move (HasPrevious and HasNext tell which were given), or
	// Previous the id before the item out of order (NotOrdered).
	Previous, Next       ID
	HasPrevious, HasNext bool
	// Index is the index of the first item out of order (NotOrdered).
	Index int
	// PreviousPosition and Position are the positions of Previous and ID as they were received (NotOrdered): a
	// database that does not compare bytes returns them out of order.
	PreviousPosition, Position string
	// Cause is the position error behind a LexicalPosition or InvalidPosition error.
	Cause *PositionError
}

func positionFailure[ID comparable](cause *PositionError) *LexicalError[ID] {
	return &LexicalError[ID]{Kind: LexicalPosition, Cause: cause}
}

// Unwrap is the position error behind it, if any.
func (e *LexicalError[ID]) Unwrap() error {
	if e.Cause == nil {
		return nil
	}
	return e.Cause
}

// Is matches the sentinel of the kind.
func (e *LexicalError[ID]) Is(target error) bool {
	switch e.Kind {
	case NotFound:
		return target == ErrNotFound
	case DuplicateID:
		return target == ErrDuplicateID
	case MissingNeighbors:
		return target == ErrMissingNeighbors
	case SelfNeighbor:
		return target == ErrSelfNeighbor
	case NotAdjacent:
		return target == ErrNotAdjacent
	case InvalidPosition:
		return target == ErrInvalidPosition
	case NotOrdered:
		return target == ErrNotOrdered
	default:
		return false
	}
}

// Error is the message of the other libraries.
func (e *LexicalError[ID]) Error() string {
	switch e.Kind {
	case LexicalPosition:
		return e.Cause.Error()
	case NotFound:
		return fmt.Sprintf("The item was not found using the id '%v'.", e.ID)
	case DuplicateID:
		return fmt.Sprintf("The item id '%v' already exists in the list.", e.ID)
	case MissingNeighbors:
		return fmt.Sprintf("At least the previous or next item must be provided to move the item (id: %v).", e.ID)
	case SelfNeighbor:
		return fmt.Sprintf("The item (id: %v) can't be moved next to itself.", e.ID)
	case NotAdjacent:
		switch {
		case e.HasPrevious && e.HasNext:
			return fmt.Sprintf("The previous item (id: %v) and next item (id: %v) are not adjacent.", e.Previous, e.Next)
		case e.HasPrevious:
			return fmt.Sprintf("The previous item (id: %v) is not the last item, a next item must be provided.", e.Previous)
		case e.HasNext:
			return fmt.Sprintf("The next item (id: %v) is not the first item, a previous item must be provided.", e.Next)
		default:
			return "The neighbors are not adjacent."
		}
	case InvalidPosition:
		why := "The position is empty."
		if e.Cause != nil {
			why = e.Cause.Error()
		}
		return fmt.Sprintf("The item (id: %v) has an invalid position. %s Use 'SetUntrusted' to repair it.", e.ID, why)
	default:
		return fmt.Sprintf("The positions are not in ascending order (index %d: id %v %q is not after id %v %q). "+
			"Check that the database compares positions byte by byte (Postgres: COLLATE \"C\"); if the rows really "+
			"are unsorted, use 'SetUntrusted' to sort and repair them.", e.Index, e.ID, e.Position, e.Previous,
			e.PreviousPosition)
	}
}
