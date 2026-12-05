package staquia

// The positions of a system (Forger). When the error is a warning (ThresholdReached, CollisionRisk) the position
// returned with it is valid: use it, and repair the list soon.

// Start is the first position of a list: the middle digit, as much room before as after.
func (s Staquia) Start() (Position, error) {
	return result(s.system.forger.start(&s.system))
}

// Next is the position right after reference.
func (s Staquia) Next(reference Position) (Position, error) {
	return result(s.system.forger.next(&s.system, reference))
}

// Previous is the position right before reference.
func (s Staquia) Previous(reference Position) (Position, error) {
	return result(s.system.forger.previous(&s.system, reference))
}

// Core is a position between two others, in either order.
func (s Staquia) Core(previous, next Position) (Position, error) {
	return result(s.system.forger.core(&s.system, previous, next))
}

// Forge is the position of a stored string; shorter strings are completed with zeroes to the right.
func (s Staquia) Forge(text string) (Position, error) {
	return result(forgeString(&s.system, text))
}

// FromDigits is the position with these digits (N followed by Z, the most significant first).
func (s Staquia) FromDigits(values []uint16) (Position, error) {
	return result(forgeFromDigits(&s.system, values))
}

// Middle is the middle digit of the system: the digit of the start position.
func (s Staquia) Middle() rune {
	return lexiconMiddle(&s.system)
}

// Spread is count positions spread evenly between left and right, as short as possible; false when they don't fit in
// ln + 2 digits.
func (s Staquia) Spread(left, right Position, count int) ([]Position, bool) {
	return spread(&s.system, left, right, count)
}

// StackRoom verifies that count positions fit stacked from the start, without creating them: nil, or the
// EdgeReached error the last Next would return.
func (s Staquia) StackRoom(count int) error {
	if err := stackRoom(&s.system, count); err != nil {
		return err
	}
	return nil
}

// HasOverflow is true when the position is longer than MaxLength.
func (s Staquia) HasOverflow(position Position) bool {
	return verifyOverflow(&s.system, position)
}

// IsThresholdReached is true when the position reached ThresholdLength.
func (s Staquia) IsThresholdReached(position Position) bool {
	return verifyThreshold(&s.system, position)
}

// Owns is true when the position was created by a system with the same configuration.
func (s Staquia) Owns(position Position) bool {
	return verifyOwner(&s.system, position)
}
