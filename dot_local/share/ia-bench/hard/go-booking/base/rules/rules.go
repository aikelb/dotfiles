// Package rules says whether one more person fits in a session.
package rules

import "errors"

type Role string

const (
	Climber Role = "climber"
	Belayer Role = "belayer"
	Either  Role = "either" // does not count for the balance
)

var (
	ErrFull       = errors.New("full")
	ErrUnbalanced = errors.New("unbalanced")
	ErrRole       = errors.New("unknown role")
)

type Limits struct {
	Capacity int
	Balanced bool
	Margin   int // how many more climbers than belayers, or the other way round
}

type Counts struct {
	Total, Climbers, Belayers int
}

// Add returns the counts with one more person.
func (c Counts) Add(role Role) Counts {
	c.Total++
	switch role {
	case Climber:
		c.Climbers++
	case Belayer:
		c.Belayers++
	}
	return c
}

// Check reports whether one more person in a role fits. A role in deficit always fits if there is a place.
func Check(l Limits, c Counts, role Role) error {
	if role != Climber && role != Belayer && role != Either {
		return ErrRole
	}
	if c.Total >= l.Capacity {
		return ErrFull
	}
	if !l.Balanced || role == Either {
		return nil
	}
	mine, other := c.Climbers, c.Belayers
	if role == Belayer {
		mine, other = other, mine
	}
	if mine >= other && mine+1-other > l.Margin {
		return ErrUnbalanced
	}
	return nil
}
