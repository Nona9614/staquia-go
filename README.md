<img src="https://nona9614.github.io/staquia/brand/staquia.svg" alt="" width="72" align="right" />

# Staquia for Go

[![CI](https://github.com/Nona9614/staquia-go/actions/workflows/ci.yml/badge.svg)](https://github.com/Nona9614/staquia-go/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/Nona9614/staquia-go.svg)](https://pkg.go.dev/github.com/Nona9614/staquia-go)
![Go](https://img.shields.io/badge/Go-1.23%2B-00ADD8.svg)
![dependencies](https://img.shields.io/badge/dependencies-0-brightgreen.svg)
[![license](https://img.shields.io/badge/license-MIT-blue.svg)](#license)

Short lexicographic positions for ordered lists: moving an item writes one row.

- Zero dependencies, only the standard library. Systems and positions are immutable values, safe to share between goroutines.
- Errors are values: `*PositionError`, `*LexicalError[ID]` and `*CreateError`, matched with `errors.Is` and `errors.As`.
- The same positions in all seven languages, checked with more than 50,000 recorded operations.

Staquia is a configurable, zero dependency, lexicographic **position** algorithm. It solves the reinsertion and sorting problem of long lists: every item stores a short string position, and sorting those strings gives the order of the list.

When an item is moved, only **its own** position changes, the surrounding items never need to be updated. This makes it ideal for lists and tables stored in a database, where reordering one row should mean writing one row.

The [documentation site](https://nona9614.github.io/staquia/#view=get-started&lang=go) explains how positions work, how to use them in a database and how to handle the errors.

<!-- stq:begin libraries -->
This module is the Go version of Staquia, which exists in seven languages. For the same system and operations all of them create **the same positions**, so a Go server can read and write the positions stored by a JavaScript client. The tests of the repository replay more than 50,000 operations recorded with the JavaScript library and assert the same strings.

| Language | Package | Version |
| -------- | ------- | ------- |
| JavaScript | [staquia on npm](https://www.npmjs.com/package/staquia) | 0.9.0 |
| Rust | [staquia on crates.io](https://crates.io/crates/staquia) | 0.5.0 |
| Python | [staquia on PyPI](https://pypi.org/project/staquia/) | 0.1.2 |
| C# | [Staquia on NuGet](https://www.nuget.org/packages/Staquia) | 0.3.0 |
| Java | [io.github.nona9614:staquia on Maven Central](https://central.sonatype.com/artifact/io.github.nona9614/staquia) | 0.2.0 |
| Swift | [staquia-swift (Swift Package Manager)](https://github.com/Nona9614/staquia-swift) | 0.2.0 |
| Go (this one) | [github.com/Nona9614/staquia-go](https://pkg.go.dev/github.com/Nona9614/staquia-go) | 0.1.0 |
<!-- stq:end libraries -->

- [Install](#install)
- [Quick start](#quick-start)
- [How positions work](#how-positions-work)
- [Creating a system](#creating-a-system) (and [presets](#presets))
- [Positions](#positions)
- [Errors](#errors)
- [Lexical list](#lexical-list)
- [Storing positions in a database](#storing-positions-in-a-database)
- [Concurrent edits (noise)](#concurrent-edits-noise)
- [Differences with JavaScript](#differences-with-javascript)

## Install

```bash
go get github.com/Nona9614/staquia-go
```

The package is `staquia` (`import "github.com/Nona9614/staquia-go"`). Go 1.23 or later (the lists are iterated with `range`).

## Quick start

Any struct with an id and a position string works: the list reads them through two functions, so your type needs no interface or tag.

```go
type Todo struct {
	ID       int
	Title    string
	Position string
}

todos := staquia.NewList(staquia.Alphabet(),
	func(t *Todo) int { return t.ID },
	func(t *Todo) *string { return &t.Position })

for _, todo := range []Todo{{ID: 1, Title: "Write"}, {ID: 2, Title: "Review"}, {ID: 3, Title: "Publish"}} {
	if _, err := todos.Append(todo); err != nil {
		log.Fatal(err) // a repeated id or a list with no room left
	}
}

// Moves "Publish" between "Write" and "Review": only its position changes, save this one row
moved, err := todos.Move(3, 1, 2)
if err != nil {
	log.Fatal(err) // a missing item, neighbors that are not adjacent, a gap with no room left
}
fmt.Println(moved.Value.Title, "is the only row to save")
```

Every new position ends with one random digit, the low noise of the presets (see [Concurrent edits](#concurrent-edits-noise)): `"mmmmm"`, `"mmmmn"` and `"mmmmo"` with a random letter each, and the moved todo a position between the first two.

## How positions work

A system has a zero character and a range of characters from `First` to `Last`: they are the digits of a number system of base `(Last - First) + 2`. A position is a number written with those digits, split in two sections:

- `N`, of a fixed length `ln`: stacking an item before or after the list adds or subtracts `1` here, so positions never get longer.
- `Z`, of up to `lz` digits: moving an item between two adjacent positions takes the middle value here, one digit longer.

Positions compare exactly as their strings compared byte by byte, so a database sorts them with a plain `ORDER BY position` (with a binary collation), and Go's own `<` on strings and `sort.Strings` give the same order. Moving items again and again into the same gap makes positions grow: the system warns at the **threshold** length and fails at the **overflow** length, and the list can then be repaired around that item (`Repair`, only the positions near it spaced again) or rebalanced (every position spaced again).

## Creating a system

```go
// The alphabet: "!" is 0, "a" is 1 and "z" is 26, a base 27 system
alphabet, err := staquia.Create('!', 'a', 'z', 5, 15, 0.15, staquia.NoiseOff)
if err != nil {
	log.Fatal(err)
}
fmt.Println(alphabet.Base(), alphabet.MaxLength(), alphabet.ThresholdLength()) // 27 20 17
```

`Create` checks the configuration once and returns a `*CreateError` when it breaks a rule, the same rules and messages as the other libraries:

- the characters are not `zero < first <= last`, or one is a surrogate or above `U+FFFF` (the range must be in the Basic Multilingual Plane), so Go, JavaScript, Rust, Python, C#, Java, Swift, UTF-8 and UTF-16 compare them in the same order,
- `ln` or `lz` is below `1`, or `ln + lz` is above `32` (`staquia.LengthLimit`),
- the threshold factor is not from `0` to `1`,
- the noise doesn't leave 2 digits of `lz` for the order.

A configuration written by hand can only fail by a bug, so `staquia.Must` (it panics) is fine there, the same as `regexp.MustCompile`. For one that comes from your settings or your users, check the error:

```go
system, err := staquia.Create('!', 'a', 'z', settings.Ln, settings.Lz, 0.15, staquia.NoiseOff)
if err != nil {
	fmt.Println(err) // The lengths must be ln >= 1, lz >= 1 and ln + lz <= 32 (got ln = 0, lz = 15).
}
```

### Presets

Ready to use systems, no parameters to choose. `staquia.ASCII()` and the other presets have the defaults; `staquia.PresetASCII.WithNoise(staquia.NoiseOff)` changes only the noise, and their `Options` the lengths too:

```go
options := staquia.PresetURLSafe.Options()
options.Ln = 6
options.Noise = staquia.NoiseHigh
wide, err := staquia.New(options)
```

| Preset | Characters | Base | Start | Pick it when |
| --- | --- | --- | --- | --- |
| `staquia.ASCII()` | `!` + printable ASCII from `#` to `~` without `'`, `\` and `` ` `` | 90 | `PPPPP!` | you want plain ASCII: the most compact per byte, nothing to escape in JSON, SQL or logs |
| `staquia.URLSafe()` | `-`, `0`-`9`, `A`-`Z`, `_`, `a`-`z` | 64 | `VVVVV-` | positions go in URLs, file names or HTML ids |
| `staquia.Base36()` | `0`-`9`, `a`-`z` | 36 | `iiiii0` | the column is case insensitive (SQL Server's and MySQL's defaults, spreadsheets) or keys must be alphanumeric |
| `staquia.Alphabet()` | `!` + `a`-`z` | 27 | `mmmmm!` | you want to read them in logs and docs (every example here uses it) |
| `staquia.Default()` | `!` + `°` to `ұ` | 1027 | `ʰʰʰʰʰ!` | the shortest in characters (PostgreSQL `varchar(n)` counts characters) |

Every preset has `ln = 5`, `lz = 20` (positions up to 25 characters, a `varchar(25)` column), a threshold of `0.15` and low noise. The start positions of the table are without the noise.

Any other set of characters works too, not only a range: `FromCharacters` takes the zero followed by every digit, sorted by their code.

```go
// The digits without the vowels: "0" is the zero, base 22
noVowels, err := staquia.FromCharacters("0bcdfghjklmnpqrstvwxyz", 5, 15, 0.15, staquia.NoiseOff)
```

A system is an immutable value: create one when your app starts and share it freely, goroutines included. Compare systems with `Equal`.

## Positions

```go
system := staquia.Must(staquia.Create('!', 'a', 'z', 5, 15, 0.15, staquia.NoiseOff))

start, _ := system.Start()          // the middle digit, as much room before as after
after, _ := system.Next(start)
core, _ := system.Core(start, after) // between both, in either order
fmt.Println(start, core, after)      // mmmmm! mmmmmn mmmmn!

// From a stored string; shorter strings are completed with zeroes to the right
forged, _ := system.Forge("xy")
fmt.Println(forged) // xy!!!!
```

A `Position` is an immutable value: its digits and the meaning of them (the characters of its system and `ln`). `String` is the text to store and `Len` its length; `Compare`, `Equal` and `Less` order positions like their strings (`slices.SortFunc(positions, staquia.Position.Compare)`). `N`, `Z` and `Digits` give its digits, and `system.FromDigits` creates a position back from them.

## Errors

Every operation that can fail returns an error with the usual `if err != nil`. `errors.Is` matches the kind with a sentinel, and `errors.As` gives the details:

```go
_, err := system.Forge("abC")
var failure *staquia.PositionError
if errors.As(err, &failure) && failure.Kind == staquia.InvalidCharacter {
	fmt.Println("not a digit at", failure.Index) // not a digit at 2
}

// A threshold warning still has a valid position: use it, and repair the list soon
position, err := system.Forge(strings.Repeat("m", 17))
if errors.Is(err, staquia.ErrThresholdReached) {
	fmt.Println(position.Len()) // 17
}
```

| Error | When |
| --- | --- |
| `ErrInvalidCharacter` | `Forge` found a character that is not a digit of the system (`Character`, `Index`) |
| `ErrOverflow` | the position would be longer than `ln + lz` (`Length`, `Limit`) |
| `ErrEdgeReached` | `Next` of the last value of `N` / `Previous` of the first one (`Direction`) |
| `ErrThresholdReached` | the position reached the threshold: it is still valid but the list should be repaired |
| `ErrCollisionRisk` | the random digits of the noise didn't fit whole: the position is valid but more likely to collide |
| `ErrSystemMismatch` | the position was created by a system with another configuration |
| `*LexicalError[ID]` | an operation of a list failed: `ErrNotFound`, `ErrDuplicateID`, `ErrNotAdjacent`... or the `*PositionError` it wraps |
| `*CreateError` (`ErrCreate`) | the configuration of a system breaks a rule |

The two warnings, `ErrThresholdReached` and `ErrCollisionRisk`, return the valid position **together with** the error (`failure.IsWarning()`): every other error returns the zero `Position`. A list error wraps its position error, so `errors.Is(err, staquia.ErrThresholdReached)` works on both. Every `Error()` is the same message as the other libraries.

## Lexical list

`LexicalList[ID, T]` keeps the order of your values and their positions in sync, a linked list of items found by their id. Every operation writes the new position into the changed values and returns them: in the usual case only one, the only row to save. When an operation fails, the list doesn't change. The list stores your values **by copy** (`T`, not `*T`): `Append(task)` writes the position into the list's copy, so read it from the returned item's `Value`, not from your `task`.

| Method | |
| --- | --- |
| `Append` / `Prepend` | adds at the end / start |
| `Move(id, previous, next)` | moves between two neighbors, only the moved item changes |
| `MoveAfter(id, previous)` / `MoveBefore(id, next)` | moves to the end / start, or after / before a neighbor |
| `MoveTo(id, previous, next *ID)` | the neighbors from a request, either one `nil`: picks `Move`, `MoveAfter` or `MoveBefore` |
| `Remove(id)` / `Clear()` | removes the item and gives its value back / removes every item |
| `Set(values)` | loads rows already sorted by position, verified and not changed |
| `SetUntrusted(values)` | loads untrusted rows and repairs them: sorted, duplicates and invalid positions given new ones |
| `Sort(cmp)` | sorts (stable) and spaces every position again from the start |
| `Rebalance()` | spaces every position again keeping the order |
| `Repair(id)` / `RepairReach(id, reach)` | spaces again only the positions around an item (8 on each side), to retry after its gap is full |
| `Head()` / `Tail()` | the position a new item would get at the start / end |
| `Update(id, change)` | changes a value in place, keeping its id and its position |
| `Len`, `All`, `Backward`, `Values`, `At`, `Get`, `Contains`, `First`, `Last` | reading (`for item := range list.All()`) |
| `Select` / `Deselect` / `Selected` | the selected item, cleared when it is removed |

Each `LexicalItem` has the `ID`, your `Value`, its `Position` and the ids of its neighbors (`Previous()` and `Next()`). A list is not safe for concurrent use: guard it with a mutex, like a map.

When a move fails because its gap is full, repair the positions around it and move again:

```go
var full *staquia.PositionError // the list error wraps the position error of the gap
if _, err := list.Move(id, previous, next); errors.As(err, &full) {
	repaired, err := list.Repair(previous)
	if err != nil {
		return err
	}
	save(repaired) // usually 17 rows or fewer, in one transaction
	if _, err := list.Move(id, previous, next); err != nil {
		return err
	}
} else if err != nil {
	return err // a missing item or neighbors that are not adjacent
}
```

`Repair` takes any item next to the full gap: the item before it, or the one after it when the move goes to the top and there is no item before it.

## Storing positions in a database

<!-- stq:begin database -->
Store the position in a text column and always read the rows `ORDER BY position`. The database **must compare the positions byte by byte** (a binary collation), otherwise its order won't match the library order: many collations ignore symbols like the `!` zero, or the letter case.

| Database   | Binary collation                                            |
| ---------- | ----------------------------------------------------------- |
| PostgreSQL | `COLLATE "C"` or `COLLATE "POSIX"`                          |
| MySQL      | `utf8mb4_bin`                                               |
| SQL Server | `Latin1_General_100_BIN2_UTF8` (or any `_BIN2` collation)   |
| SQLite     | `BINARY` (the default)                                      |
| MongoDB    | The default string comparison, without a `collation` option |

```sql
-- PostgreSQL
CREATE TABLE tasks (
  id       serial PRIMARY KEY,
  list_id  integer NOT NULL,
  title    text NOT NULL,
  position varchar(25) COLLATE "C" NOT NULL,
  -- One position per list, checked at the end of the transaction
  CONSTRAINT tasks_position UNIQUE (list_id, position) DEFERRABLE INITIALLY DEFERRED
);
```

`varchar(25)` holds every position of the presets. Check the collation once when you create the table: `SELECT collation_name FROM information_schema.columns WHERE table_name = 'tasks' AND column_name = 'position'` must name a binary collation (empty means the database default, which is rarely binary). A wrong collation fails late, at the first position with a `!`: loading the rows returns a `NotOrdered` error that shows both positions. `SetUntrusted` would hide it and rewrite positions on every load, so fix the collation instead.

Only PostgreSQL can defer the unique check to the end of the transaction. SQLite (drop `COLLATE` and `DEFERRABLE`, keep a plain `UNIQUE (list_id, position)`), MySQL and SQL Server check it row by row or statement by statement, so a `Repair` or `Rebalance` saved row by row can fail: a new position may still belong to a row saved a moment later. Save those rows in two steps in the same transaction: first `UPDATE tasks SET position = CONCAT(' ', id) WHERE id IN (...)` (on SQLite write `' ' || id`: `CONCAT` only exists since SQLite 3.44), then the new positions.

Two users who move items into the same gap at the same time can get the same position (noise makes it rare). The unique constraint rejects the second write: roll back, read the rows again and repeat the move with the new neighbors.

Read the rows `ORDER BY position` into a list with `Set` (your own structs from `database/sql`, sqlx, pgx or GORM), and save only the rows each operation returns. A new row has no id until the `INSERT`, so take its position first, `list.Tail()` for the end or `list.Head()` for the top, and let the database give the id: `INSERT INTO tasks (list_id, title, position) VALUES (...) RETURNING id`. The [Database chapter](https://nona9614.github.io/staquia/#view=database&lang=go) has the tables for SQLite, MySQL and SQL Server, the ORM recipes and how to migrate an integer order column.
<!-- stq:end database -->

## Concurrent edits (noise)

When two clients move an item into the same gap at the same time, both get the **same** position and the unique constraint of the database rejects one of the writes. With noise every new position ends with random digits, so both writes succeed. The default system and the presets have **low** noise; `Create` and `FromCharacters` take the noise you pass:

```go
noisy := staquia.PresetDefault.WithNoise(staquia.NoiseHigh)
start, _ := noisy.Start()
fmt.Println(start.Len()) // 7: N and two random digits
```

| Noise | Random digits | Collision odds of two clients (default system) | Moves into one gap (default system) |
| --- | --- | --- | --- |
| `NoiseOff` | 0 | always the same position | 160 to 176 |
| `NoiseLow` (presets) | 1 | 1 in 1,026 | about 100 to 158 |
| `NoiseHigh` | 2 | 1 in about a million | about 98 to 150 |

- The two items keep an arbitrary but **stable** order: the strings never change, so every client and every `ORDER BY` sees the same one.
- Positions still sort as **plain strings**: the random digits never make a position pass its neighbor, and a position never ends with the zero.
- When the random digits don't fit whole, `ErrCollisionRisk` is returned with the valid position: `Repair` the list.
- Only `Start`, `Next`, `Previous` and `Core` (and so `Append`, `Prepend` and `Move`) are noisy. `Rebalance`, `Sort`, `Set` and `Repair` stay deterministic.
- `system.Deterministic()` is the same system creating the positions without the random digits, `Noisy()` with them again. Both systems are still `Equal`.

The random digits come from **SplitMix64**, the same generator as the other libraries, seeded from `crypto/rand`, so you never need to seed it. For tests, `system.WithRandomizer(staquia.NewSplitMix64(42))` gives a system a generator of its own: the same digits on every run and the same positions as the other languages, without touching the shared one (tests that run in parallel stay independent). `staquia.NoiseSeed(42)` seeds the shared generator. Never give every client the same seed (a constant or the clock), or they all draw the same digits and collide again.

## Interfaces

Like the JavaScript library, the API is split in interfaces, so your code can depend on what it uses and swap the implementation (a fake or a decorator in your tests): `Staquia` implements `Forger` (`Start`, `Next`, `Previous`, `Core`, `Forge`, `FromDigits`), `Spacer` (`Spread`, `StackRoom`), `OverflowVerifier` (`HasOverflow`, `IsThresholdReached`) and `ConfigurableNoise[Staquia]` (`Deterministic`, `Noisy`), and `Randomizer` is the source of the noise.

```go
// Depends on Forger only: the system in production, anything that implements it in a test
type Ordering struct {
	Forger staquia.Forger
}

func (o Ordering) Between(before, after staquia.Position) (string, error) {
	position, err := o.Forger.Core(before, after)
	return position.String(), err
}
```

## Differences with JavaScript

The logic and the positions are the same; the API follows Go's conventions:

- Errors are returned, not result objects: `*PositionError`, `*LexicalError[ID]` and `*CreateError`, with a `Kind` and sentinels for `errors.Is`. `OverflowError` is two kinds, `Overflow` and `EdgeReached`. The warnings return the position together with the error.
- Systems are created with `New(Options)`, `Create` and `FromCharacters`, and the presets are functions (`Alphabet()`) and `Preset` values (`PresetAlphabet.Options()`, `PresetAlphabet.WithNoise(NoiseOff)`).
- The list is generic over the id and the value: `NewList(system, id, position)` takes the two accessors instead of requiring fields with fixed names.
- The names of the standard library: `Append` / `Prepend` instead of `push` / `unshift`, `Remove` instead of `delete`, `Get` instead of `find`, `All()` instead of `toArray()`. A missing neighbor of `move` is `MoveAfter` or `MoveBefore`, or a `nil` pointer of `MoveTo`.
- `Deterministic()` and `Noisy()` return a new system instead of changing it, and `WithRandomizer` gives one system its own generator, a Go addition for parallel tests.
- `position.Len()` is the length of the stored string (`"mmmmm!"` is 6); JavaScript's `position.length` is the length measured when the position was created, which doesn't count the zeroes that complete it (5). The checks use that measured length in every language.

## Running the tests

```bash
go test ./...
```

The tests of the JavaScript library are ported with the same names (in the doc comment of every test), and every example of this README is a runnable `Example` (`example_test.go`) checked by `go test`.

`TestPositionsMatchJavaScript`, `TestListsMatchJavaScript` and `TestNoiseMatchesJavaScript` replay the operations recorded in `testdata/*.tsv` with the JavaScript library: 33,229 positions, 12,712 list operations and 7,334 seeded noisy operations, all identical. To record them again, from the `javascript/` folder of the staquia repository:

```bash
node_modules/.bin/tsx ../rust/tests/fixtures/generate.ts
```

and copy `rust/tests/fixtures/*.tsv` to `go/testdata/` (or run `stq generate` from the workspace).

## License

[MIT](LICENCE)
