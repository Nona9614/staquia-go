package staquia

// The noise of a system (ConfigurableNoise).

// Noise is the noise of the configuration.
func (s Staquia) Noise() Noise {
	return s.system.noise
}

// IsDeterministic is true when the system creates positions without random digits.
func (s Staquia) IsDeterministic() bool {
	_, ok := s.system.forger.(deterministicForger)
	return ok
}

// Deterministic is the same system creating its positions without the random digits.
func (s Staquia) Deterministic() Staquia {
	s.system.deterministic()
	return s
}

// Noisy is the same system creating its positions with the random digits of its noise again (no change without
// noise).
func (s Staquia) Noisy() Staquia {
	s.system.noisy()
	return s
}

// WithRandomizer is the same system drawing its random digits from r instead of the shared generator: a seeded
// SplitMix64 gives the same positions on every run, without touching the generator of the other systems.
func (s Staquia) WithRandomizer(r Randomizer) Staquia {
	s.system.random = r
	return s
}

// IsCollisionRisk is true when the random digits can't fit whole after this position: repair the list. Always false
// without noise.
func (s Staquia) IsCollisionRisk(position Position) bool {
	return isCollisionRisk(&s.system, position)
}
