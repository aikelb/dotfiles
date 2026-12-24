package board

import (
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// walk makes a path from a start and moves such as "R3 D2".
func walk(x, y int, moves string) []Cell {
	path := []Cell{{x, y}}
	step := map[byte]Cell{'R': {1, 0}, 'L': {-1, 0}, 'U': {0, -1}, 'D': {0, 1}}
	for _, move := range strings.Fields(moves) {
		var n int
		fmt.Sscan(move[1:], &n)
		for range n {
			d := step[move[0]]
			x, y = x+d.X, y+d.Y
			path = append(path, Cell{x, y})
		}
	}
	return path
}

func ids(things []Thing) string {
	var out []string
	for _, t := range things {
		out = append(out, t.ID)
	}
	return strings.Join(out, " ")
}

func capture(t *testing.T, b Board, path []Cell, things ...Thing) Result {
	t.Helper()
	r, err := Capture(b, path, things)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func cells(t *testing.T, name string, got []Cell, want ...Cell) {
	t.Helper()
	if len(got) != len(want) || len(want) > 0 && !reflect.DeepEqual(got, want) {
		t.Errorf("%s: got %v, want %v", name, got, want)
	}
}

var board = Board{Width: 9, Height: 7}

func TestHiddenInvalidPaths(t *testing.T) {
	b := Board{Width: 3, Height: 3, Holes: map[Cell]bool{{1, 1}: true}}
	for _, path := range [][]Cell{nil, {{0, 0}, {1, 1}}, {{0, 0}, {0, 0}}, {{0, 0}, {2, 0}}, {{2, 2}, {3, 2}}, {{1, 0}, {1, 1}}, {{-1, 0}}} {
		if _, err := Capture(b, path, nil); !errors.Is(err, ErrPath) {
			t.Errorf("%v: %v", path, err)
		}
	}
}

func TestHiddenOpenPath(t *testing.T) {
	r := capture(t, board, walk(1, 1, "R3 D3 L2"), Thing{"a", Enemy, Cell{4, 1}}, Thing{"b", Enemy, Cell{2, 2}})
	if len(r.Enclosed)+len(r.Perimeter)+len(r.Layers)+len(r.Shattered)+len(r.Captured) != 0 {
		t.Errorf("%+v", r)
	}
	if ids(r.Smashed) != "a" || r.Combo != 1 || r.Score != 10 {
		t.Errorf("%+v", r)
	}
}

func TestHiddenEdgeIsNotEnclosed(t *testing.T) {
	// It closes the corner of the board together with the edges
	r := capture(t, board, walk(0, 2, "R2 U2"))
	cells(t, "enclosed", r.Enclosed)
}

func TestHiddenSquare(t *testing.T) {
	r := capture(t, board, walk(1, 1, "R3 D3 L3 U2")) // it does not reach the start: it touches it
	cells(t, "enclosed", r.Enclosed, Cell{2, 2}, Cell{3, 2}, Cell{2, 3}, Cell{3, 3})
	if len(r.Perimeter) != 12 || len(r.Layers) != 1 {
		t.Errorf("%+v", r)
	}
	cells(t, "layer", r.Layers[0], Cell{2, 2}, Cell{3, 2}, Cell{2, 3}, Cell{3, 3})
}

func TestHiddenCornerCloses(t *testing.T) {
	// Around (2,1) and (1,2) the path only touches itself at a corner
	r := capture(t, board, walk(2, 1, "R2 D3 L3 U2"))
	cells(t, "enclosed", r.Enclosed, Cell{2, 2}, Cell{3, 2}, Cell{2, 3}, Cell{3, 3})
}

func TestHiddenPerimeterLeavesTheTailOut(t *testing.T) {
	r := capture(t, board, walk(0, 0, "R4 D2 L2 U2"))
	cells(t, "enclosed", r.Enclosed, Cell{3, 1})
	cells(t, "perimeter", r.Perimeter, Cell{2, 0}, Cell{3, 0}, Cell{4, 0}, Cell{2, 1}, Cell{4, 1}, Cell{2, 2}, Cell{3, 2}, Cell{4, 2})
}

func TestHiddenHolesAndLayers(t *testing.T) {
	b := Board{Width: 9, Height: 7, Holes: map[Cell]bool{{3, 3}: true}}
	r := capture(t, b, walk(1, 1, "R6 D4 L6 U4"), Thing{"far", Enemy, Cell{4, 3}}, Thing{"near", Enemy, Cell{6, 4}},
		Thing{"first", Enemy, Cell{2, 2}}, Thing{"star", Bonus, Cell{2, 2}})
	if len(r.Enclosed) != 15 || len(r.Layers) != 2 {
		t.Fatalf("%+v", r)
	}
	cells(t, "second layer", r.Layers[1], Cell{3, 3}, Cell{4, 3}, Cell{5, 3})
	if ids(r.Captured) != "first star near far" || r.Combo != 3 {
		t.Errorf("%s %d", ids(r.Captured), r.Combo)
	}
	// 10 + 50 + 20 + 30*2 = 140, doubled: 21 cells of path for 15 enclosed
	if r.Score != 280 {
		t.Error(r.Score)
	}
}

var eight = walk(4, 3, "U2 L3 D2 R6 D2 L3 U2") // two areas: (2,2) (3,2) and (5,4) (6,4)

func TestHiddenTwoAreas(t *testing.T) {
	r := capture(t, board, eight, Thing{"b", Enemy, Cell{5, 4}}, Thing{"a", Enemy, Cell{3, 2}}, Thing{"m", Enemy, Cell{4, 3}})
	cells(t, "enclosed", r.Enclosed, Cell{2, 2}, Cell{3, 2}, Cell{5, 4}, Cell{6, 4})
	if len(r.Layers) != 1 || len(r.Layers[0]) != 4 {
		t.Errorf("%v", r.Layers)
	}
	// The path is too long for the bonus: 21 cells for 4
	if ids(r.Smashed) != "m" || ids(r.Captured) != "a b" || r.Score != 10+20+30 {
		t.Errorf("%+v", r)
	}
}

func TestHiddenShatter(t *testing.T) {
	r := capture(t, board, eight, Thing{"b", Enemy, Cell{5, 4}}, Thing{"a", Enemy, Cell{3, 2}}, Thing{"x", Anchor, Cell{2, 2}})
	cells(t, "shattered", r.Shattered, Cell{2, 2}, Cell{3, 2})
	if len(r.Enclosed) != 4 || len(r.Layers) != 1 {
		t.Fatalf("%+v", r)
	}
	cells(t, "layer", r.Layers[0], Cell{5, 4}, Cell{6, 4})
	if ids(r.Captured) != "b" || r.Combo != 1 || r.Score != 10 {
		t.Errorf("%+v", r)
	}
}

func TestHiddenSmashedAnchorIsHarmless(t *testing.T) {
	r := capture(t, board, walk(1, 1, "R3 D3 L3 U3"), Thing{"x", Anchor, Cell{4, 4}}, Thing{"a", Enemy, Cell{2, 2}}, Thing{"o", Anchor, Cell{8, 6}})
	// 10, and 20 doubled: 13 cells of path are more than 8
	if len(r.Shattered) != 0 || ids(r.Smashed) != "x" || ids(r.Captured) != "a" || r.Score != 30 {
		t.Errorf("%+v", r)
	}
}

func TestHiddenBonusLimit(t *testing.T) {
	// 3x3 inside: 16 cells, or 17 when it comes back to the start; 18 is the limit
	for moves, want := range map[string]int{"R4 D4 L4 U4": 20, "R4 D4 L4 U4 R1": 20, "R4 D4 L4 U4 R2": 10} {
		if r := capture(t, board, walk(1, 1, moves), Thing{"a", Enemy, Cell{2, 2}}); r.Score != want {
			t.Errorf("%s: %d, want %d", moves, r.Score, want)
		}
	}
}

func TestHiddenInputIsNotModified(t *testing.T) {
	path := walk(1, 1, "R3 D3 L3 U3")
	things := []Thing{{"z", Enemy, Cell{3, 3}}, {"a", Enemy, Cell{2, 2}}, {"m", Bonus, Cell{4, 4}}}
	p, q := slices.Clone(path), slices.Clone(things)
	one := capture(t, board, path, things...)
	for range 20 {
		if again := capture(t, board, path, things...); !reflect.DeepEqual(one, again) {
			t.Fatal("not deterministic")
		}
	}
	if !slices.Equal(p, path) || !slices.Equal(q, things) {
		t.Error("the input changed")
	}
}
