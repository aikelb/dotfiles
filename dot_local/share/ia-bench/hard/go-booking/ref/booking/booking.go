// Package booking gives the places of the sessions. See docs/SPEC.md.
package booking

import (
	"errors"
	"fmt"
	"slices"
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
	lastSeq  map[string]int  // by booking, the last one applied
}

func New(notifier Notifier) *Service {
	return &Service{notifier: notifier, sessions: map[string]*session{}, bookings: map[string]*Booking{}, seen: map[string]bool{},
		lastSeq: map[string]int{}}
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

// The methods and functions below in lower case need the lock.

func (s *Service) counts(ses *session) rules.Counts {
	var c rules.Counts
	for _, id := range ses.entries {
		if b := s.bookings[id]; b.Status == Active {
			c = c.Add(b.Role)
		}
	}
	return c
}

func (s *Service) has(ses *session, person string) bool {
	return slices.ContainsFunc(ses.entries, func(id string) bool { return s.bookings[id].Person == person })
}

func (s *Service) remove(sessionID, id string) {
	ses := s.sessions[sessionID]
	ses.entries = slices.DeleteFunc(ses.entries, func(other string) bool { return other == id })
}

// advance gives places to everybody in the waiting list who fits, and returns them.
func (s *Service) advance(sessionID string) []Booking {
	ses := s.sessions[sessionID]
	var promoted []Booking
	for again := true; again; {
		again = false
		for _, id := range ses.entries {
			b := s.bookings[id]
			if b.Status == Waiting && rules.Check(ses.limits, s.counts(ses), b.Role) == nil {
				b.Status = Active
				promoted = append(promoted, *b)
				again = true
				break
			}
		}
	}
	return promoted
}

// notify is always called without the lock: the notifier is slow and can call back.
func (s *Service) notify(promoted []Booking) {
	for _, b := range promoted {
		s.notifier.Promoted(b)
	}
}

// Book takes a place, or a turn in the waiting list.
func (s *Service) Book(sessionID, person string, role rules.Role) (Booking, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	ses := s.sessions[sessionID]
	if ses == nil {
		return Booking{}, ErrNotFound
	}
	status := Active
	err := rules.Check(ses.limits, s.counts(ses), role)
	if errors.Is(err, rules.ErrRole) {
		return Booking{}, err
	}
	if s.has(ses, person) {
		return Booking{}, ErrDuplicate
	}
	if err != nil {
		status = Waiting
	}
	s.next++
	b := &Booking{ID: fmt.Sprintf("b%d", s.next), Session: sessionID, Person: person, Role: role, Status: status}
	s.bookings[b.ID] = b
	ses.entries = append(ses.entries, b.ID)
	return *b, nil
}

// Cancel gives back a place, or a turn in the waiting list.
func (s *Service) Cancel(id string) error {
	promoted, err := s.cancel(id)
	s.notify(promoted)
	return err
}

func (s *Service) cancel(id string) ([]Booking, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	b := s.bookings[id]
	if b == nil || b.Status == Cancelled {
		return nil, ErrNotFound
	}
	freed := b.Status == Active
	b.Status = Cancelled
	s.remove(b.Session, id)
	if !freed {
		return nil, nil
	}
	return s.advance(b.Session), nil
}

// Move takes an active place to another session.
func (s *Service) Move(id, to string) error {
	promoted, err := s.move(id, to)
	s.notify(promoted)
	return err
}

func (s *Service) move(id, to string) ([]Booking, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	b, target := s.bookings[id], s.sessions[to]
	if b == nil || target == nil {
		return nil, ErrNotFound
	}
	if b.Status != Active {
		return nil, ErrNotActive
	}
	if s.has(target, b.Person) {
		return nil, ErrDuplicate
	}
	if err := rules.Check(target.limits, s.counts(target), b.Role); err != nil {
		return nil, err
	}
	from := b.Session
	s.remove(from, id)
	b.Session = to
	target.entries = append(target.entries, id)
	return s.advance(from), nil
}

// HandlePayment applies a notification of the payment provider.
func (s *Service) HandlePayment(p Payment) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.seen[p.ID] {
		return nil
	}
	b := s.bookings[p.Booking]
	if b == nil {
		return ErrNotFound
	}
	s.seen[p.ID] = true
	if last, ok := s.lastSeq[p.Booking]; ok && p.Seq < last {
		return nil
	}
	s.lastSeq[p.Booking] = p.Seq
	b.Paid = p.Paid
	return nil
}
