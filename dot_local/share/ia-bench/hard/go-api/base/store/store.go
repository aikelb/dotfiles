// Package store keeps everything in memory. Its methods are safe for concurrent use and return copies.
package store

import (
	"errors"
	"fmt"
	"sync"
	"time"

	"example.com/basecamp/access"
)

var (
	ErrNotFound      = errors.New("not_found")
	ErrUnknownMember = errors.New("unknown_member")
	ErrStarted       = errors.New("started")
	ErrFull          = errors.New("full")
	ErrAlreadyBooked = errors.New("already_booked")
)

const (
	Active    = "active"
	Cancelled = "cancelled"
)

type Member struct {
	ID, OrgID, Name string
	Active          bool
}

type Session struct {
	ID, OrgID string
	StartsAt  time.Time
	Capacity  int
}

type Booking struct {
	ID        string    `json:"id"`
	OrgID     string    `json:"-"`
	SessionID string    `json:"session_id"`
	MemberID  string    `json:"member_id"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

// Entry is a line of the audit log.
type Entry struct {
	At                                time.Time
	OrgID, Action, ActorID, BookingID string
	From, To                          string
}

type Store struct {
	now func() time.Time

	mu       sync.Mutex
	actors   map[string]access.Actor
	members  map[string]Member
	sessions map[string]Session
	bookings map[string]Booking
	audit    []Entry
	next     int
}

func New(now func() time.Time) *Store {
	return &Store{now: now, actors: map[string]access.Actor{}, members: map[string]Member{},
		sessions: map[string]Session{}, bookings: map[string]Booking{}}
}

func (s *Store) AddMember(m Member, token string, roles ...access.Role) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.members[m.ID] = m
	if token != "" {
		s.actors[token] = access.Actor{MemberID: m.ID, OrgID: m.OrgID, Roles: roles}
	}
}

func (s *Store) AddSession(session Session) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sessions[session.ID] = session
}

func (s *Store) Actor(token string) (access.Actor, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	actor, ok := s.actors[token]
	return actor, ok
}

// Audit returns the audit log of an organization, oldest first.
func (s *Store) Audit(orgID string) []Entry {
	s.mu.Lock()
	defer s.mu.Unlock()
	var entries []Entry
	for _, e := range s.audit {
		if e.OrgID == orgID {
			entries = append(entries, e)
		}
	}
	return entries
}

func (s *Store) Booking(orgID, id string) (Booking, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.booking(orgID, id)
}

// The methods in lower case need the lock.

func (s *Store) booking(orgID, id string) (Booking, error) {
	b, ok := s.bookings[id]
	if !ok || b.OrgID != orgID {
		return Booking{}, ErrNotFound
	}
	return b, nil
}

func (s *Store) started(sessionID string) bool {
	return !s.now().Before(s.sessions[sessionID].StartsAt)
}

// Book takes a place in a session for a member.
func (s *Store) Book(actor access.Actor, sessionID, memberID string) (Booking, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	session, ok := s.sessions[sessionID]
	if !ok || session.OrgID != actor.OrgID {
		return Booking{}, ErrNotFound
	}
	if m, ok := s.members[memberID]; !ok || m.OrgID != actor.OrgID {
		return Booking{}, ErrUnknownMember
	}
	if s.started(sessionID) {
		return Booking{}, ErrStarted
	}
	taken := 0
	for _, b := range s.bookings {
		if b.SessionID != sessionID || b.Status != Active {
			continue
		}
		if b.MemberID == memberID {
			return Booking{}, ErrAlreadyBooked
		}
		taken++
	}
	if taken >= session.Capacity {
		return Booking{}, ErrFull
	}
	s.next++
	b := Booking{ID: fmt.Sprintf("b%04d", s.next), OrgID: actor.OrgID, SessionID: sessionID, MemberID: memberID,
		Status: Active, CreatedAt: s.now()}
	s.bookings[b.ID] = b
	return b, nil
}

// Cancel frees the place of a booking.
func (s *Store) Cancel(actor access.Actor, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	b, err := s.booking(actor.OrgID, id)
	if err != nil {
		return err
	}
	if b.Status == Cancelled {
		return nil
	}
	if s.started(b.SessionID) {
		return ErrStarted
	}
	b.Status = Cancelled
	s.bookings[id] = b
	s.audit = append(s.audit, Entry{At: s.now(), OrgID: actor.OrgID, Action: "booking.cancelled",
		ActorID: actor.MemberID, BookingID: id})
	return nil
}
