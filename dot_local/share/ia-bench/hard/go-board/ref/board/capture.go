package board

import "slices"

// Result is what a path does on a board.
type Result struct {
	Enclosed  []Cell // all the enclosed cells, also the ones of areas that shatter
	Perimeter []Cell
	Layers    [][]Cell // without the areas that shatter
	Shattered []Cell   // the cells of the areas that shatter
	Smashed   []Thing
	Captured  []Thing
	Combo     int
	Score     int
}

// Capture applies a path to the board: what it goes over and what it encloses.
func Capture(b Board, path []Cell, things []Thing) (Result, error) {
	if !b.valid(path) {
		return Result{}, ErrPath
	}
	onPath := map[Cell]bool{}
	for _, c := range path {
		onPath[c] = true
	}
	r := Result{Smashed: Smashed(path, things)}
	alive := map[Cell][]Thing{}
	for _, t := range things {
		if !onPath[t.Cell] {
			alive[t.Cell] = append(alive[t.Cell], t)
		}
	}
	enclosed, collapsing := map[Cell]bool{}, map[Cell]bool{}
	for _, area := range b.areas(onPath) {
		shatters := slices.ContainsFunc(area, func(c Cell) bool {
			return slices.ContainsFunc(alive[c], func(t Thing) bool { return t.Kind == Anchor })
		})
		for _, c := range area {
			enclosed[c] = true
			r.Enclosed = append(r.Enclosed, c)
			if shatters {
				r.Shattered = append(r.Shattered, c)
			} else {
				collapsing[c] = true
			}
		}
	}
	byRow(r.Enclosed)
	byRow(r.Shattered)
	r.Perimeter = perimeter(onPath, enclosed)
	r.Layers = layers(onPath, collapsing)

	for _, t := range r.Smashed {
		r.Score += r.points(t, 1)
	}
	captured := 0
	for i, layer := range r.Layers {
		for _, c := range layer {
			for _, t := range alive[c] {
				r.Captured = append(r.Captured, t)
				captured += r.points(t, i+1)
			}
		}
	}
	if len(r.Shattered) == 0 && len(r.Captured) > 0 && len(path) <= 2*len(r.Enclosed) {
		captured *= 2
	}
	r.Score += captured
	return r, nil
}

// points updates the combo and returns what a thing is worth.
func (r *Result) points(t Thing, layer int) int {
	if t.Kind == Bonus {
		return 50
	}
	r.Combo++
	return 10 * r.Combo * layer
}

func (b Board) valid(path []Cell) bool {
	for i, c := range path {
		if !b.Has(c) {
			return false
		}
		if i > 0 {
			near := c.neighbours()
			if !slices.Contains(near[:], path[i-1]) {
				return false
			}
		}
	}
	return len(path) > 0
}

// areas returns the groups of enclosed cells.
func (b Board) areas(onPath map[Cell]bool) [][]Cell {
	var areas [][]Cell
	seen := map[Cell]bool{}
	for y := range b.Height {
		for x := range b.Width {
			first := Cell{x, y}
			if onPath[first] || seen[first] {
				continue
			}
			seen[first] = true
			area, open := []Cell{first}, false
			for i := 0; i < len(area); i++ {
				for _, c := range area[i].neighbours() {
					if !b.inside(c) {
						open = true
					} else if !onPath[c] && !seen[c] {
						seen[c] = true
						area = append(area, c)
					}
				}
			}
			if !open {
				areas = append(areas, area)
			}
		}
	}
	return areas
}

func perimeter(onPath, enclosed map[Cell]bool) []Cell {
	var cells []Cell
	for c := range onPath {
		touches := false
		for dy := -1; dy <= 1; dy++ {
			for dx := -1; dx <= 1; dx++ {
				touches = touches || enclosed[Cell{c.X + dx, c.Y + dy}]
			}
		}
		if touches {
			cells = append(cells, c)
		}
	}
	return byRow(cells)
}

func layers(onPath, cells map[Cell]bool) [][]Cell {
	var result [][]Cell
	done := map[Cell]bool{}
	previous := onPath
	for len(done) < len(cells) {
		layer, set := []Cell{}, map[Cell]bool{}
		for c := range cells {
			near := c.neighbours()
			if !done[c] && slices.ContainsFunc(near[:], func(n Cell) bool { return previous[n] }) {
				layer = append(layer, c)
				set[c] = true
			}
		}
		for c := range set {
			done[c] = true
		}
		result = append(result, byRow(layer))
		previous = set
	}
	return result
}
