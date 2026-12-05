package staquia

// Direction is the way a stacked position goes: the edge an EdgeReached error reached.
type Direction int

const (
	// Next is the direction of Staquia.Next.
	Next Direction = iota
	// Previous is the direction of Staquia.Previous.
	Previous
)

// String is "next" or "previous".
func (d Direction) String() string {
	if d == Previous {
		return "previous"
	}
	return "next"
}
