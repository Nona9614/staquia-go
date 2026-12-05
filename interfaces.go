package staquia

// Like the JavaScript library, the API is split in interfaces, so your code can depend on what it uses and swap the
// implementation (a fake or a decorator in a test). Staquia implements every one.

// Forger creates positions.
type Forger interface {
	Start() (Position, error)
	Next(reference Position) (Position, error)
	Previous(reference Position) (Position, error)
	Core(previous, next Position) (Position, error)
	Forge(text string) (Position, error)
	FromDigits(values []uint16) (Position, error)
}

// Spacer plans many positions at once.
type Spacer interface {
	Spread(left, right Position, count int) ([]Position, bool)
	StackRoom(count int) error
}

// OverflowVerifier checks the length of positions.
type OverflowVerifier interface {
	HasOverflow(position Position) bool
	IsThresholdReached(position Position) bool
}

// ConfigurableNoise turns the noise off and on.
type ConfigurableNoise[T any] interface {
	IsDeterministic() bool
	Deterministic() T
	Noisy() T
}

var (
	_ Forger                     = Staquia{}
	_ Spacer                     = Staquia{}
	_ OverflowVerifier           = Staquia{}
	_ ConfigurableNoise[Staquia] = Staquia{}
)
