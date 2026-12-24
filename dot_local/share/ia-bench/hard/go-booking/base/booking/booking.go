// Package booking gives the places of the sessions. See docs/SPEC.md.
package booking

import (
	"errors"
	"fmt"
	"sync"

	"example.com/ropes/rules"
)

var (
	ErrNotFound  = errors.New("not found")
	ErrDuplicate = errors.New("already in the session")
	ErrNotActive = errors.New("the booking has no place")
)

type Status string

const (
	Active    Status = "active"
	Waiting   Status = "waiting"
	Cancelled Status = "cancelled"
)

type Booking struct {
	ID, Session, Person string
	Role                rules.Role
	Status              Status
	Paid                bool
}

// Payment is a notification of the payment provider.
type Payment struct {
	ID      string
	Booking string
	Seq     int
	Paid    bool // false: refunded
}

// Notifier tells somebody from the waiting list that they have a place.
type Notifier interface {
	Promoted(b Booking)
}

type session struct {
	limits  rules.Limits
	entries []string // ids of the bookings that are active or waiting, in order of arrival
}

type Service struct {
	notifier Notifier

	mu       sync.Mutex
	sessions map[string]*session
	bookings map[string]*Booking
	next     int
	seen     map[string]bool // ids of the payment notifications
}

func New(notifier Notifier) *Service {
	return &Service{notifier: notifier, sessions: map[string]*session{}, bookings: map[string]*Booking{}, seen: map[string]bool{}}
}

func (s *Service) AddSession(id string, limits rules.Limits) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sessions[id] = &session{limits: limits}
}

// Get returns a copy of a booking.
func (s *Service) Get(id string) (Booking, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if b := s.bookings[id]; b != nil {
		return *b, nil
	}
	return Booking{}, ErrNotFound
}

// List returns copies of the active and waiting bookings of a session, in order of arrival.
func (s *Service) List(sessionID string) []Booking {
	s.mu.Lock()
	defer s.mu.Unlock()
	var list []Booking
	if ses := s.sessions[sessionID]; ses != nil {
		for _, id := range ses.entries {
			list = append(list, *s.bookings[id])
		}
	}
	return list
}

func count(list []Booking) rules.Counts {
	var c rules.Counts
	for _, b := range list {
		if b.Status == Active {
			c = c.Add(b.Role)
		}
	}
	return c
}

// Book takes a place, or a turn in the waiting list.
func (s *Service) Book(sessionID, person string, role rules.Role) (Booking, error) {
	s.mu.Lock()
	ses := s.sessions[sessionID]
	s.mu.Unlock()
	if ses == nil {
		return Booking{}, ErrNotFound
	}
	list := s.List(sessionID)
	for _, b := range list {
		if b.Person == person && b.Status == Active {
			return Booking{}, ErrDuplicate
		}
	}
	status := Active
	if err := rules.Check(ses.limits, count(list), role); err != nil {
		if errors.Is(err, rules.ErrRole) {
			return Booking{}, err
		}
		status = Waiting
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.next++
	b := &Booking{ID: fmt.Sprintf("b%d", s.next), Session: sessionID, Person: person, Role: role, Status: status}
	s.bookings[b.ID] = b
	ses.entries = append(ses.entries, b.ID)
	return *b, nil
}

// Cancel gives back a place, or a turn in the waiting list.
func (s *Service) Cancel(id string) error {
	b, err := s.Get(id)
	if err != nil {
		return err
	}
	s.mu.Lock()
	s.bookings[id].Status = Cancelled
	s.remove(b.Session, id)
	s.mu.Unlock()
	s.promote(b.Session)
	return nil
}

func (s *Service) remove(sessionID, id string) {
	ses := s.sessions[sessionID]
	for i, other := range ses.entries {
		if other == id {
			ses.entries = append(ses.entries[:i], ses.entries[i+1:]...)
			return
		}
	}
}

// promote gives the free place to the first of the waiting list.
func (s *Service) promote(sessionID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, id := range s.sessions[sessionID].entries {
		if b := s.bookings[id]; b.Status == Waiting {
			b.Status = Active
			s.notifier.Promoted(*b)
			return
		}
	}
}

// Move takes an active place to another session.
func (s *Service) Move(id, to string) error {
	b, err := s.Get(id)
	if err != nil {
		return err
	}
	if b.Status != Active {
		return ErrNotActive
	}
	if err := s.Cancel(id); err != nil {
		return err
	}
	moved, err := s.Book(to, b.Person, b.Role)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.bookings, moved.ID)
	return nil
}

// HandlePayment applies a notification of the payment provider.
func (s *Service) HandlePayment(p Payment) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.seen[p.ID] {
		return nil
	}
	s.seen[p.ID] = true
	b := s.bookings[p.Booking]
	if b == nil {
		return ErrNotFound
	}
	b.Paid = p.Paid
	return nil
}
