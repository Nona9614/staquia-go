# Staquia (Go) Changelog

Select a version below to view the changelog history:

- [Unreleased](#unreleased)
- [Staquia 0.1.0](#v010) **Current**

## Unreleased

- README: the retry when two users move into the same gap (roll back, read again, move again); the ASCII preset row no longer lists `"`, which is below `#` anyway.

## V0.1.0

The first version: the same positions as the JavaScript library 0.8.0, the Rust crate 0.4.0, the Python package 0.1.1, the C# library 0.2.0, the Java library 0.1.0 and the Swift package 0.1.0.

- **Module:** `github.com/Nona9614/staquia-go`, package `staquia`, Go 1.23 or later, zero dependencies.
- **Systems:** `New(Options)`, `Create`, `FromCharacters`, `Must` and the presets `Default()`, `Alphabet()`, `ASCII()`, `URLSafe()` and `Base36()` (`ln = 5`, `lz = 20`, threshold `0.15`, low noise), changed through `Preset.Options()` or `Preset.WithNoise(noise)`. An invalid configuration returns a `*CreateError`. A system is an immutable value, safe for concurrent use.
- **Positions:** `Start`, `Next`, `Previous`, `Core`, `Forge`, `FromDigits`, `Spread` and `StackRoom`. `Position` is an immutable value with `Compare`, `Equal` and `Less`, ordered like its string byte by byte.
- **Errors:** `*PositionError` (`InvalidCharacter`, `Overflow`, `EdgeReached`, `ThresholdReached`, `CollisionRisk`, `SystemMismatch`; the two warnings return their valid position with the error), `*LexicalError[ID]` (`LexicalPosition`, `NotFound`, `DuplicateID`, `MissingNeighbors`, `SelfNeighbor`, `NotAdjacent`, `InvalidPosition`, `NotOrdered`, wrapping its position error; a `NotOrdered` error carries both positions in `PreviousPosition` and `Position`, and its message points first at the collation of the database) and `*CreateError`, with sentinels for `errors.Is` and the messages of the other libraries.
- **Noise:** `NoiseOff`, `NoiseLow` and `NoiseHigh`, SplitMix64 seeded from `crypto/rand`; `NoiseSeed` seeds the shared generator and `WithRandomizer` gives a system its own `Randomizer`, for parallel tests.
- **LexicalList:** generic over the id and the value, read through two accessors: `Append`, `Prepend`, `Move`, `MoveAfter`, `MoveBefore`, `MoveTo` (optional neighbors, as a request sends them), `Remove`, `Clear`, `Set`, `SetUntrusted`, `Sort` (stable), `Rebalance`, `Repair`, `RepairReach`, `Head`, `Tail`, `Update`, `Select`, `Deselect`, `Get`, `At`, and the iterators `All` and `Backward`.
- **Interfaces:** `Staquia` implements `Forger`, `Spacer`, `OverflowVerifier` and `ConfigurableNoise[Staquia]`.
- **Tests:** the JavaScript specs ported with the same names, the cross-language fixtures (33,229 positions, 12,712 list operations, 7,334 seeded noisy operations) replayed identically, and every README example a runnable `Example`; the README's package table and database section come from the workspace templates. CI on Go 1.23 and the latest stable, with the race detector.
