package staquia_test

import (
	"errors"
	"strconv"
	"strings"
	"testing"

	"github.com/Nona9614/staquia-go"
)

// parse is a position of a fixture, accepting the threshold warnings.
func parse(t *testing.T, system staquia.Staquia, text string) staquia.Position {
	t.Helper()
	position, err := system.Forge(text)
	if err != nil && !errors.Is(err, staquia.ErrThresholdReached) {
		t.Fatalf("forge(%q): %v", text, err)
	}
	return position
}

func replayPosition(t *testing.T, system staquia.Staquia, fields []string) string {
	operation, a, b := fields[1], fields[2], fields[3]
	switch operation {
	case "start":
		return encode(system.Start())
	case "forge":
		return encode(system.Forge(a))
	case "next":
		return encode(system.Next(parse(t, system, a)))
	case "previous":
		return encode(system.Previous(parse(t, system, a)))
	case "core":
		return encode(system.Core(parse(t, system, a), parse(t, system, b)))
	case "from":
		var values []uint16
		for _, text := range strings.Split(a, ",") {
			values = append(values, uint16(atoi(t, text)))
		}
		return encode(system.FromDigits(values))
	case "mismatch":
		foreign, _ := fixtureSystem(t, b).Start()
		return encode(system.Core(parse(t, system, a), foreign))
	}
	t.Fatalf("unknown operation %q", operation)
	return ""
}

// positions_match_javascript: Every position of positions.tsv is the same string as in JavaScript.
func TestPositionsMatchJavaScript(t *testing.T) {
	lines := fixture(t, "positions.tsv")
	systems := map[string]staquia.Staquia{}
	failures := 0
	for line, fields := range lines {
		system, ok := systems[fields[0]]
		if !ok {
			system = fixtureSystem(t, fields[0])
			systems[fields[0]] = system
		}
		if actual := replayPosition(t, system, fields); actual != fields[4] {
			if failures++; failures <= 20 {
				t.Errorf("line %d: system %s %s(%q, %q) = %q, JS %q", line+1, fields[0], fields[1], fields[2],
					fields[3], actual, fields[4])
			}
		}
	}
	if failures > 0 {
		t.Errorf("%d positions differ", failures)
	}
	if len(lines) != 33_229 {
		t.Errorf("%d rows, 33229 expected", len(lines))
	}
}

func replayList(t *testing.T, list *rows, operation, arguments string) string {
	switch operation {
	case "push":
		_, err := list.Append(row{ID: atoi(t, arguments)})
		return outcome(err)
	case "unshift":
		_, err := list.Prepend(row{ID: atoi(t, arguments)})
		return outcome(err)
	case "delete":
		_, err := list.Remove(atoi(t, arguments))
		return outcome(err)
	case "move":
		return move(list, arguments)
	case "rebalance":
		return affected(list.Rebalance())
	case "repair":
		parts := strings.Split(arguments, ",")
		reach := staquia.DefaultReach
		if len(parts) > 1 && parts[1] != "" {
			reach = atoi(t, parts[1])
		}
		return affected(list.RepairReach(atoi(t, parts[0]), reach))
	case "set", "set_untrusted":
		var values []row
		if arguments != "" {
			for _, pair := range strings.Split(arguments, ",") {
				parts := strings.SplitN(pair, "=", 2)
				values = append(values, row{ID: atoi(t, parts[0]), Position: parts[1]})
			}
		}
		if operation == "set" {
			return affected(list.Set(values))
		}
		return affected(list.SetUntrusted(values))
	}
	t.Fatalf("unknown operation %q", operation)
	return ""
}

// lists_match_javascript: Every list operation of list.tsv gives the same result and state as in JavaScript.
func TestListsMatchJavaScript(t *testing.T) {
	lines := fixture(t, "list.tsv")
	current := ""
	var list *rows
	failures := 0
	for line, fields := range lines {
		index, scenario, operation, arguments := fields[0], fields[1], fields[2], fields[3]
		if current != index+"/"+scenario {
			current = index + "/" + scenario
			list = newRows(fixtureSystem(t, index))
		}
		result := replayList(t, list, operation, arguments)
		if actual := state(t, list); result != fields[4] || actual != fields[5] {
			if failures++; failures <= 10 {
				t.Errorf("line %d: system %s scenario %s %s(%s)\n  Go: %s [%s]\n  JS: %s [%s]", line+1, index,
					scenario, operation, arguments, result, actual, fields[4], fields[5])
			}
		}
	}
	if failures > 0 {
		t.Errorf("%d list operations differ", failures)
	}
	if len(lines) != 12_712 {
		t.Errorf("%d rows, 12712 expected", len(lines))
	}
}

func noisySystem(t *testing.T, name string, noise staquia.Noise) staquia.Staquia {
	var options staquia.Options
	switch name {
	case "alphabet":
		options = staquia.PresetAlphabet.Options()
	case "default":
		options = staquia.PresetDefault.Options()
	case "ascii":
		options = staquia.PresetASCII.Options()
	case "base36":
		options = staquia.PresetBase36.Options()
	case "tiny":
		options = staquia.Options{Zero: '!', First: 'a', Last: 'z', Ln: 2, Lz: 4, Threshold: 0}
	default:
		t.Fatalf("unknown system %q", name)
	}
	options.Noise = noise
	return staquia.Must(staquia.New(options))
}

// noise_matches_javascript: Seeded noisy lists of noise.tsv give the same positions as in JavaScript.
func TestNoiseMatchesJavaScript(t *testing.T) {
	lines := fixture(t, "noise.tsv")
	failures := 0
	scenario := ""
	var system staquia.Staquia
	var list *rows
	var high *staquia.Position
	for line, fields := range lines {
		// The rows of a scenario share a list and a seeded generator of their own
		if key := strings.Join(fields[:4], "\t"); key != scenario {
			scenario = key
			noise := staquia.NoiseLow
			if fields[1] == "high" {
				noise = staquia.NoiseHigh
			}
			seed, err := strconv.ParseUint(fields[3], 10, 64)
			if err != nil {
				t.Fatal(err)
			}
			system = noisySystem(t, fields[0], noise).WithRandomizer(staquia.NewSplitMix64(seed))
			list = newRows(system)
		}
		operation, arguments := fields[4], fields[5]
		var result string
		switch operation {
		case "repair":
			result = affected(list.Repair(atoi(t, strings.Split(arguments, ",")[0])))
		case "core":
			ids := strings.Split(arguments, ",")
			left, _ := list.Get(atoi(t, ids[0]))
			right, _ := list.Get(atoi(t, ids[1]))
			result = encode(system.Core(left.Position, right.Position))
		case "chain":
			first, _ := list.First()
			var other staquia.Position
			if high != nil {
				other = *high
			} else {
				next, _ := first.Next()
				item, _ := list.Get(next)
				other = item.Position
			}
			position, err := system.Core(first.Position, other)
			var failure *staquia.PositionError
			switch {
			case err == nil:
				high = &position
			case errors.As(err, &failure) && failure.IsWarning():
				high = &failure.Position
			default:
				high = nil
			}
			result = encode(position, err)
		default:
			result = replayList(t, list, operation, arguments)
		}
		if operation != "chain" {
			high = nil
		}
		if actual := state(t, list); result != fields[6] || actual != fields[7] {
			if failures++; failures <= 10 {
				t.Errorf("line %d: %s %s(%s)\n  Go: %s [%s]\n  JS: %s [%s]", line+1, strings.Join(fields[:4], " "),
					operation, arguments, result, actual, fields[6], fields[7])
			}
		}
	}
	if failures > 0 {
		t.Errorf("%d noisy operations differ", failures)
	}
	if len(lines) != 7_334 {
		t.Errorf("%d rows, 7334 expected", len(lines))
	}
}
