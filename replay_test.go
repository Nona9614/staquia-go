package staquia_test

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/Nona9614/staquia-go"
)

// row is a value of the list fixtures.
type row struct {
	ID       int
	Position string
}

type rows = staquia.LexicalList[int, row]

func newRows(system staquia.Staquia) *rows {
	return staquia.NewList(system, func(r *row) int { return r.ID }, func(r *row) *string { return &r.Position })
}

// fixture is the rows of a TSV file of testdata.
func fixture(t *testing.T, name string) [][]string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	var lines [][]string
	for _, line := range strings.Split(string(data), "\n") {
		if line != "" {
			lines = append(lines, strings.Split(line, "\t"))
		}
	}
	return lines
}

// fixtureSystem is a system of the fixtures by its index.
func fixtureSystem(t *testing.T, index string) staquia.Staquia {
	t.Helper()
	preset := func(p staquia.Preset) (staquia.Staquia, error) {
		options := p.Options()
		options.Noise = staquia.NoiseOff
		return staquia.New(options)
	}
	var system staquia.Staquia
	var err error
	switch index {
	case "0":
		system, err = staquia.Create('!', 'a', 'z', 5, 15, 0.15, staquia.NoiseOff)
	case "1":
		system, err = staquia.Create('!', 'a', 'z', 4, 12, 0.15, staquia.NoiseOff)
	case "2":
		system, err = staquia.Create('!', '°', 'ұ', 5, 15, 0.15, staquia.NoiseOff)
	case "3":
		system, err = staquia.Create('!', 'a', 'z', 2, 3, 0.15, staquia.NoiseOff)
	case "4":
		system, err = staquia.Create('0', '1', '9', 3, 6, 0.3, staquia.NoiseOff)
	case "5":
		system, err = staquia.Create('!', 'a', 'c', 3, 8, 0.1, staquia.NoiseOff)
	case "6":
		system, err = staquia.Create('!', 'a', 'z', 1, 31, 0, staquia.NoiseOff)
	case "7":
		system, err = preset(staquia.PresetASCII)
	case "8":
		system, err = preset(staquia.PresetURLSafe)
	case "9":
		system, err = preset(staquia.PresetBase36)
	case "10":
		system, err = staquia.FromCharacters("0bcdfghjklmnpqrstvwxyz", 3, 8, 0.1, staquia.NoiseOff)
	default:
		t.Fatalf("unknown system %q", index)
	}
	if err != nil {
		t.Fatal(err)
	}
	return system
}

// encode is a position or its error as the fixtures write it.
func encode(position staquia.Position, err error) string {
	var failure *staquia.PositionError
	if !errors.As(err, &failure) {
		return position.String()
	}
	switch failure.Kind {
	case staquia.ThresholdReached:
		return "!threshold:" + failure.Position.String()
	case staquia.CollisionRisk:
		return fmt.Sprintf("!collision:%s:%d", failure.Position, failure.Random)
	case staquia.Overflow, staquia.EdgeReached:
		return "!overflow"
	case staquia.InvalidCharacter:
		return fmt.Sprintf("!invalid:%d", failure.Index)
	default:
		return "!mismatch"
	}
}

// kind is the name of a list error in the fixtures.
func kind(err error) string {
	var failure *staquia.LexicalError[int]
	if !errors.As(err, &failure) {
		return "unknown"
	}
	switch failure.Kind {
	case staquia.NotFound:
		return "not-found"
	case staquia.NotAdjacent, staquia.SelfNeighbor:
		return "not-adjacent"
	case staquia.DuplicateID:
		return "duplicate-id"
	case staquia.NotOrdered:
		return "not-ordered"
	default:
		return "position"
	}
}

func outcome(err error) string {
	if err != nil {
		return "err:" + kind(err)
	}
	return "ok"
}

func affected(items []staquia.LexicalItem[int, row], err error) string {
	if err != nil {
		return "err:" + kind(err)
	}
	ids := make([]int, 0, len(items))
	for _, item := range items {
		ids = append(ids, item.ID)
	}
	slices.Sort(ids)
	texts := make([]string, len(ids))
	for i, id := range ids {
		texts[i] = strconv.Itoa(id)
	}
	return "ok:" + strings.Join(texts, ",")
}

func state(t *testing.T, list *rows) string {
	var parts []string
	for item := range list.All() {
		if item.Value.Position != item.Position.String() {
			t.Errorf("item %d stores %q but is at %q", item.ID, item.Value.Position, item.Position)
		}
		parts = append(parts, fmt.Sprintf("%d=%s", item.ID, item.Position))
	}
	return strings.Join(parts, ",")
}

// move replays "id,previous,next" (an empty neighbor is no neighbor).
func move(list *rows, arguments string) string {
	parts := strings.Split(arguments, ",")
	id, _ := strconv.Atoi(parts[0])
	previous, errPrevious := strconv.Atoi(parts[1])
	next, errNext := strconv.Atoi(parts[2])
	var err error
	switch {
	case errPrevious == nil && errNext == nil:
		_, err = list.Move(id, previous, next)
	case errPrevious == nil:
		_, err = list.MoveAfter(id, previous)
	case errNext == nil:
		_, err = list.MoveBefore(id, next)
	default:
		err = staquia.MoveWithoutNeighbors(list, id)
	}
	return outcome(err)
}

func atoi(t *testing.T, text string) int {
	t.Helper()
	value, err := strconv.Atoi(text)
	if err != nil {
		t.Fatal(err)
	}
	return value
}
