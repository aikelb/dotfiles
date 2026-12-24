package board

import "testing"

func TestHas(t *testing.T) {
	b := Board{Width: 3, Height: 2, Holes: map[Cell]bool{{1, 1}: true}}
	if !b.Has(Cell{2, 1}) || b.Has(Cell{3, 1}) || b.Has(Cell{1, 1}) || b.Has(Cell{0, -1}) {
		t.Error("wrong cells")
	}
}

func TestSmashed(t *testing.T) {
	things := []Thing{{"a", Enemy, Cell{1, 0}}, {"b", Bonus, Cell{0, 0}}, {"c", Enemy, Cell{1, 0}}}
	got := Smashed([]Cell{{0, 0}, {1, 0}, {0, 0}}, things)
	if len(got) != 3 || got[0].ID != "b" || got[1].ID != "a" || got[2].ID != "c" {
		t.Error(got)
	}
}
