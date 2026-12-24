package booking

import (
	"errors"
	"testing"

	"example.com/ropes/rules"
)

type silent struct{}

func (silent) Promoted(Booking) {}

func TestBookAndWait(t *testing.T) {
	s := New(silent{})
	s.AddSession("mon", rules.Limits{Capacity: 1})
	a, _ := s.Book("mon", "ana", rules.Climber)
	b, _ := s.Book("mon", "ben", rules.Climber)
	if a.Status != Active || b.Status != Waiting {
		t.Fatal(a.Status, b.Status)
	}
	if _, err := s.Book("mon", "ana", rules.Belayer); !errors.Is(err, ErrDuplicate) {
		t.Error(err)
	}
	if err := s.Cancel(a.ID); err != nil {
		t.Fatal(err)
	}
	if b, _ = s.Get(b.ID); b.Status != Active {
		t.Error("ben has no place")
	}
	if err := s.HandlePayment(Payment{ID: "p1", Booking: b.ID, Seq: 1, Paid: true}); err != nil {
		t.Error(err)
	}
	if b, _ = s.Get(b.ID); !b.Paid {
		t.Error("not paid")
	}
}
