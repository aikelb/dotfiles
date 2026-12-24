package board

// Smashed returns the things the path goes over, in order.
func Smashed(path []Cell, things []Thing) []Thing {
	var smashed []Thing
	seen := map[Cell]bool{}
	for _, c := range path {
		if seen[c] {
			continue
		}
		seen[c] = true
		for _, t := range things {
			if t.Cell == c {
				smashed = append(smashed, t)
			}
		}
	}
	return smashed
}
