// Package board has the rules of the game. See docs/RULES.md.
package board

import (
	"cmp"
	"errors"
	"slices"
)

var ErrPath = errors.New("board: the path is not valid")

type Cell struct{ X, Y int }

type Board struct {
	Width, Height int
	Holes         map[Cell]bool
}

type Kind int

const (
	Enemy Kind = iota
	Anchor
	Bonus
)

type Thing struct {
	ID   string
	Kind Kind
	Cell Cell
}

// Has reports whether the cell is on the board and is not a hole.
func (b Board) Has(c Cell) bool {
	return b.inside(c) && !b.Holes[c]
}

func (b Board) inside(c Cell) bool {
	return c.X >= 0 && c.Y >= 0 && c.X < b.Width && c.Y < b.Height
}

func (c Cell) neighbours() [4]Cell {
	return [4]Cell{{c.X, c.Y - 1}, {c.X - 1, c.Y}, {c.X + 1, c.Y}, {c.X, c.Y + 1}}
}

// byRow sorts cells by row and then by column.
func byRow(cells []Cell) []Cell {
	slices.SortFunc(cells, func(a, b Cell) int { return cmp.Or(cmp.Compare(a.Y, b.Y), cmp.Compare(a.X, b.X)) })
	return cells
}
