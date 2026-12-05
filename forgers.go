package staquia

// forger creates the stacked and core positions of a system: deterministic or noisy (JavaScript IForger, Rust Forger).
type forger interface {
	start(system *numberSystem) (Position, *PositionError)
	next(system *numberSystem, reference Position) (Position, *PositionError)
	previous(system *numberSystem, reference Position) (Position, *PositionError)
	core(system *numberSystem, previous, next Position) (Position, *PositionError)
}

// deterministicForger creates the positions without noise (JavaScript Forger).
type deterministicForger struct{}

func (deterministicForger) start(system *numberSystem) (Position, *PositionError) {
	return forgeStart(system)
}

func (deterministicForger) next(system *numberSystem, reference Position) (Position, *PositionError) {
	return forgeNext(system, reference)
}

func (deterministicForger) previous(system *numberSystem, reference Position) (Position, *PositionError) {
	return forgePrevious(system, reference)
}

func (deterministicForger) core(system *numberSystem, previous, next Position) (Position, *PositionError) {
	return forgeCore(system, previous, next)
}

// noisyForger ends the positions with random digits (JavaScript NoisyForger).
type noisyForger struct{}

func (noisyForger) start(system *numberSystem) (Position, *PositionError) {
	return jitter(system)(forgeStart(system))
}

func (noisyForger) next(system *numberSystem, reference Position) (Position, *PositionError) {
	return jitter(system)(forgeNext(system, reference))
}

func (noisyForger) previous(system *numberSystem, reference Position) (Position, *PositionError) {
	return jitter(system)(forgePrevious(system, reference))
}

func (noisyForger) core(system *numberSystem, previous, next Position) (Position, *PositionError) {
	if position, err, ok := jitterBetween(system, previous, next); ok {
		return position, err
	}
	// Not even one random digit fits: the deterministic position, as a collision risk
	position, err := forgeCore(system, previous, next)
	if err == nil || err.Kind == ThresholdReached {
		return position, &PositionError{Kind: CollisionRisk, Position: position, Random: 0}
	}
	return position, err
}
