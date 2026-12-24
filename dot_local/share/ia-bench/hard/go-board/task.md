Implement the capture of docs/RULES.md in package board, in a new file, with exactly this interface:

```go
// Result is what a path does on a board.
type Result struct {
	Enclosed  []Cell   // all the enclosed cells, also the ones of areas that shatter
	Perimeter []Cell
	Layers    [][]Cell // without the areas that shatter
	Shattered []Cell   // the cells of the areas that shatter
	Smashed   []Thing
	Captured  []Thing
	Combo     int
	Score     int
}

func Capture(b Board, path []Cell, things []Thing) (Result, error)
```

Lists without elements have length 0; nil is fine.
