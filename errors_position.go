package staquia

import (
	"errors"
	"fmt"
)

// PositionErrorKind tells why a position could not be created.
type PositionErrorKind int

const (
	// InvalidCharacter: Forge found a character that is not a digit of the system (Character, Index).
	InvalidCharacter PositionErrorKind = iota
	// Overflow: the position would be longer than ln + lz (Length, Limit).
	Overflow
	// EdgeReached: Next of the last value of N, or Previous of the first one (Direction).
	EdgeReached
	// ThresholdReached: a warning, the position is valid but the list should be repaired (Length, Threshold).
	ThresholdReached
	// SystemMismatch: the position was created by a system with another configuration.
	SystemMismatch
	// CollisionRisk: a warning, the random digits didn't fit whole (Random of them did).
	CollisionRisk
)

// The sentinels of the position errors, for errors.Is: errors.Is(err, staquia.ErrThresholdReached).
var (
	ErrInvalidCharacter = errors.New("staquia: invalid character")
	ErrOverflow         = errors.New("staquia: overflow")
	ErrEdgeReached      = errors.New("staquia: edge reached")
	ErrThresholdReached = errors.New("staquia: threshold reached")
	ErrSystemMismatch   = errors.New("staquia: system mismatch")
	ErrCollisionRisk    = errors.New("staquia: collision risk")
)

// PositionError is why a position could not be created. The two warnings, ThresholdReached and CollisionRisk, still
// carry a valid Position: use it, and repair the list soon.
type PositionError struct {
	Kind PositionErrorKind
	// Position is the position involved (cut after the limit for an Overflow); empty for an InvalidCharacter.
	Position Position
	// Character and Index are the character that is not a digit and its index (InvalidCharacter).
	Character rune
	Index     int
	// Length is the length of the position (Overflow, ThresholdReached), Limit the maximum one (Overflow) and
	// Threshold the threshold length (ThresholdReached).
	Length, Limit, Threshold int
	// Direction is the edge reached (EdgeReached).
	Direction Direction
	// Random is the number of random digits that fit (CollisionRisk).
	Random int
}

// IsOverflow is true for Overflow and EdgeReached.
func (e *PositionError) IsOverflow() bool {
	return e.Kind == Overflow || e.Kind == EdgeReached
}

// IsWarning is true for the errors that still carry a valid position: ThresholdReached and CollisionRisk.
func (e *PositionError) IsWarning() bool {
	return e.Kind == ThresholdReached || e.Kind == CollisionRisk
}

// Is matches the sentinel of the kind.
func (e *PositionError) Is(target error) bool {
	switch e.Kind {
	case InvalidCharacter:
		return target == ErrInvalidCharacter
	case Overflow:
		return target == ErrOverflow
	case EdgeReached:
		return target == ErrEdgeReached
	case ThresholdReached:
		return target == ErrThresholdReached
	case SystemMismatch:
		return target == ErrSystemMismatch
	default:
		return target == ErrCollisionRisk
	}
}

// Error is the message of the other libraries.
func (e *PositionError) Error() string {
	position := e.Position.String()
	switch e.Kind {
	case InvalidCharacter:
		return fmt.Sprintf("The character '%c' at index %d is not a digit of the system (the zero or a character "+
			"from first to last).", e.Character, e.Index)
	case Overflow:
		cut := ""
		if e.Length > e.Position.Len() {
			cut = "..."
		}
		return fmt.Sprintf("The position \"%s%s\" caused an overflow as its length '%d' is bigger than the allowed "+
			"system length '%d'.", position, cut, e.Length, e.Limit)
	case EdgeReached:
		name, edge := "next", "last"
		if e.Direction == Previous {
			name, edge = "previous", "first"
		}
		return fmt.Sprintf("The position \"%s\" has no %s value as its 'n' section is already the %s value of the "+
			"system.", position, name, edge)
	case ThresholdReached:
		return fmt.Sprintf("The position \"%s\" with '%d' reached the threshold '%d'.", position, e.Length, e.Threshold)
	case CollisionRisk:
		return fmt.Sprintf("The position \"%s\" only has room for %d of its random digits, so it is more likely to "+
			"collide with a position created at the same time.", position, e.Random)
	default:
		return fmt.Sprintf("The position \"%s\" was created by a system with a different configuration, positions "+
			"of different systems can't be mixed.", position)
	}
}

// result returns a nil error interface for a nil *PositionError.
func result(position Position, err *PositionError) (Position, error) {
	if err != nil {
		return position, err
	}
	return position, nil
}
