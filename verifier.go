package staquia

// The checks of the measured length of a position (JavaScript aggregates/verifier, Rust aggregates/verifier).

func verifyOverflow(system *numberSystem, position Position) bool {
	return position.measured > system.lmax
}

func verifyThreshold(system *numberSystem, position Position) bool {
	return position.measured >= system.lthreshold
}

func verifyOwner(system *numberSystem, position Position) bool {
	return position.signature.equal(system.signature)
}
