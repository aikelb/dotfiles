package booking

import (
	"errors"
	"fmt"
	"math/rand"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"example.com/ropes/rules"
)

type recorder struct {
	mu   sync.Mutex
	got  []string
	hook func(Booking)
}

func (r *recorder) Promoted(b Booking) {
	r.mu.Lock()
	r.got = append(r.got, b.Person)
	r.mu.Unlock()
	if r.hook != nil {
		r.hook(b)
	}
}

func setup() (*Service, *recorder) {
	r := &recorder{}
	return New(r), r
}

func must(t *testing.T, s *Service, session, person string, role rules.Role, want Status) Booking {
	t.Helper()
	b, err := s.Book(session, person, role)
	if err != nil || b.Status != want {
		t.Fatalf("book %s: %v %v, want %s", person, b.Status, err, want)
	}
	return b
}

func state(s *Service, session string) string {
	var parts []string
	for _, b := range s.List(session) {
		parts = append(parts, b.Person+":"+string(b.Status))
	}
	slices.Sort(parts)
	return strings.Join(parts, " ")
}

func expect(t *testing.T, s *Service, session, want string) {
	t.Helper()
	if got := state(s, session); got != want {
		t.Errorf("%s: got %q, want %q", session, got, want)
	}
}

// inTime fails if the function does not finish.
func inTime(t *testing.T, f func()) {
	t.Helper()
	done := make(chan struct{})
	go func() { defer close(done); f() }()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("blocked")
	}
}

func active(s *Service, session string) (c rules.Counts) {
	for _, b := range s.List(session) {
		if b.Status == Active {
			c = c.Add(b.Role)
		}
	}
	return c
}

func TestHiddenNoOverbooking(t *testing.T) {
	for range 40 {
		s, _ := setup()
		s.AddSession("mon", rules.Limits{Capacity: 7, Balanced: true, Margin: 1})
		var wg sync.WaitGroup
		for i := range 60 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				_, _ = s.Book("mon", fmt.Sprint("p", i), []rules.Role{rules.Climber, rules.Belayer}[i%2])
			}()
		}
		wg.Wait()
		if c := active(s, "mon"); c.Total != 7 || c.Climbers-c.Belayers > 1 || c.Belayers-c.Climbers > 1 {
			t.Fatalf("%+v", c)
		}
	}
	samePersonAtOnce(t)
}

// Part of TestHiddenNoOverbooking: on its own it could pass by chance.
func samePersonAtOnce(t *testing.T) {
	for range 60 {
		s, _ := setup()
		s.AddSession("mon", rules.Limits{Capacity: 9})
		var wg sync.WaitGroup
		for range 8 {
			wg.Add(1)
			go func() { defer wg.Done(); _, _ = s.Book("mon", "ana", rules.Climber) }()
		}
		wg.Wait()
		if n := len(s.List("mon")); n != 1 {
			t.Fatalf("%d bookings", n)
		}
	}
}

func TestHiddenDuplicateWhileWaiting(t *testing.T) {
	s, _ := setup()
	s.AddSession("mon", rules.Limits{Capacity: 1})
	must(t, s, "mon", "ana", rules.Climber, Active)
	must(t, s, "mon", "ben", rules.Climber, Waiting)
	if _, err := s.Book("mon", "ben", rules.Climber); !errors.Is(err, ErrDuplicate) {
		t.Error(err)
	}
}

func TestHiddenWaitingListRespectsBalance(t *testing.T) {
	s, r := setup()
	s.AddSession("mon", rules.Limits{Capacity: 4, Balanced: true, Margin: 1})
	must(t, s, "mon", "b1", rules.Belayer, Active)
	a := must(t, s, "mon", "c1", rules.Climber, Active)
	must(t, s, "mon", "b2", rules.Belayer, Active)
	must(t, s, "mon", "e1", rules.Either, Active)
	must(t, s, "mon", "b3", rules.Belayer, Waiting)
	must(t, s, "mon", "c2", rules.Climber, Waiting)
	if err := s.Cancel(a.ID); err != nil {
		t.Fatal(err)
	}
	expect(t, s, "mon", "b1:active b2:active b3:waiting c2:active e1:active")
	if fmt.Sprint(r.got) != "[c2]" {
		t.Error(r.got)
	}
}

func TestHiddenSkippedKeepsTheTurn(t *testing.T) {
	s, r := setup()
	s.AddSession("mon", rules.Limits{Capacity: 4, Balanced: true, Margin: 1})
	must(t, s, "mon", "c1", rules.Climber, Active)
	b1 := must(t, s, "mon", "b1", rules.Belayer, Active)
	must(t, s, "mon", "c2", rules.Climber, Active)
	must(t, s, "mon", "c3", rules.Climber, Waiting)
	must(t, s, "mon", "b2", rules.Belayer, Active)
	must(t, s, "mon", "b3", rules.Belayer, Waiting)
	must(t, s, "mon", "e1", rules.Either, Waiting)
	_ = s.Cancel(b1.ID)
	// 2 climbers and 1 belayer, one place: c3 does not fit, b3 does
	expect(t, s, "mon", "b2:active b3:active c1:active c2:active c3:waiting e1:waiting")
	if fmt.Sprint(r.got) != "[b3]" {
		t.Error(r.got)
	}
}

func TestHiddenLeavingTheWaitingList(t *testing.T) {
	s, r := setup()
	s.AddSession("mon", rules.Limits{Capacity: 1})
	must(t, s, "mon", "ana", rules.Climber, Active)
	b := must(t, s, "mon", "ben", rules.Climber, Waiting)
	must(t, s, "mon", "cai", rules.Climber, Waiting)
	if err := s.Cancel(b.ID); err != nil {
		t.Error(err)
	}
	expect(t, s, "mon", "ana:active cai:waiting")
	if err := s.Cancel(b.ID); !errors.Is(err, ErrNotFound) {
		t.Error("cancelled twice:", err)
	}
	if len(r.got) != 0 {
		t.Error(r.got)
	}
}

func TestHiddenFailedMove(t *testing.T) {
	s, _ := setup()
	s.AddSession("mon", rules.Limits{Capacity: 1})
	s.AddSession("tue", rules.Limits{Capacity: 1})
	a := must(t, s, "mon", "ana", rules.Climber, Active)
	must(t, s, "mon", "ben", rules.Climber, Waiting)
	must(t, s, "tue", "cai", rules.Climber, Active)
	if err := s.Move(a.ID, "tue"); !errors.Is(err, rules.ErrFull) {
		t.Error(err)
	}
	if err := s.Move(a.ID, "nowhere"); !errors.Is(err, ErrNotFound) {
		t.Error(err)
	}
	expect(t, s, "mon", "ana:active ben:waiting")
	expect(t, s, "tue", "cai:active")
	must(t, s, "tue", "ana", rules.Climber, Waiting)
	if err := s.Move(a.ID, "tue"); !errors.Is(err, ErrDuplicate) {
		t.Error("waiting there:", err)
	}
}

func TestHiddenMove(t *testing.T) {
	s, r := setup()
	s.AddSession("mon", rules.Limits{Capacity: 1})
	s.AddSession("tue", rules.Limits{Capacity: 1})
	a := must(t, s, "mon", "ana", rules.Climber, Active)
	must(t, s, "mon", "ben", rules.Climber, Waiting)
	_ = s.HandlePayment(Payment{"p1", a.ID, 1, true})
	if err := s.Move(a.ID, "tue"); err != nil {
		t.Fatal(err)
	}
	expect(t, s, "mon", "ben:active")
	expect(t, s, "tue", "ana:active")
	if b, err := s.Get(a.ID); err != nil || b.Session != "tue" || b.Status != Active || !b.Paid {
		t.Errorf("%+v %v", b, err)
	}
	if fmt.Sprint(r.got) != "[ben]" {
		t.Error(r.got)
	}
}

func TestHiddenCrossedMoves(t *testing.T) {
	s, _ := setup()
	s.AddSession("mon", rules.Limits{Capacity: 40})
	s.AddSession("tue", rules.Limits{Capacity: 40})
	var ids []string
	for i := range 40 {
		ids = append(ids, must(t, s, []string{"mon", "tue"}[i%2], fmt.Sprint("p", i), rules.Climber, Active).ID)
	}
	inTime(t, func() {
		var wg sync.WaitGroup
		for i, id := range ids {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for k := range 40 {
					_ = s.Move(id, []string{"mon", "tue"}[(i+k+1)%2])
				}
			}()
		}
		wg.Wait()
	})
	total := active(s, "mon").Total + active(s, "tue").Total
	if total != 40 {
		t.Errorf("%d places", total)
	}
}

func TestHiddenPayments(t *testing.T) {
	s, _ := setup()
	s.AddSession("mon", rules.Limits{Capacity: 9})
	b := must(t, s, "mon", "ana", rules.Climber, Active)
	paid := func(want bool) {
		t.Helper()
		if got, _ := s.Get(b.ID); got.Paid != want {
			t.Errorf("paid: %v", got.Paid)
		}
	}
	early := Payment{"p9", "b2", 1, true}
	if err := s.HandlePayment(early); !errors.Is(err, ErrNotFound) {
		t.Error(err)
	}
	other := must(t, s, "mon", "ben", rules.Climber, Active)
	if err := s.HandlePayment(early); err != nil {
		t.Error(err)
	}
	if got, _ := s.Get(other.ID); !got.Paid {
		t.Error("the repeated notification of a booking that did not exist was ignored")
	}
	for _, p := range []Payment{{"p2", b.ID, 2, false}, {"p1", b.ID, 1, true}} { // out of order
		if err := s.HandlePayment(p); err != nil {
			t.Error(err)
		}
	}
	paid(false)
	_ = s.HandlePayment(Payment{"p3", b.ID, 3, true})
	_ = s.HandlePayment(Payment{"p2", b.ID, 2, false})
	paid(true)
	_ = s.HandlePayment(Payment{"p1", b.ID, 9, false}) // a known id, whatever it says
	paid(true)
}

func TestHiddenNotifierCanCallBack(t *testing.T) {
	s, r := setup()
	s.AddSession("mon", rules.Limits{Capacity: 1})
	a := must(t, s, "mon", "ana", rules.Climber, Active)
	must(t, s, "mon", "ben", rules.Climber, Waiting)
	var seen Status
	r.hook = func(b Booking) {
		got, _ := s.Get(b.ID)
		seen = got.Status
	}
	inTime(t, func() { _ = s.Cancel(a.ID) })
	if seen != Active || len(r.got) != 1 {
		t.Error(seen, r.got)
	}
}

func TestHiddenSlowNotifier(t *testing.T) {
	s, r := setup()
	s.AddSession("mon", rules.Limits{Capacity: 1})
	a := must(t, s, "mon", "ana", rules.Climber, Active)
	must(t, s, "mon", "ben", rules.Climber, Waiting)
	started, release, finished := make(chan struct{}), make(chan struct{}), make(chan struct{})
	r.hook = func(Booking) { close(started); <-release }
	go func() { _ = s.Cancel(a.ID); close(finished) }()
	inTime(t, func() { <-started; _, _ = s.Book("mon", "cai", rules.Climber); _ = s.List("mon") })
	select {
	case <-finished:
		t.Error("Cancel did not wait for the notice")
	case <-time.After(20 * time.Millisecond):
	}
	close(release)
	inTime(t, func() { <-finished })
}

func TestHiddenRandom(t *testing.T) {
	s, r := setup()
	limits := rules.Limits{Capacity: 6, Balanced: true, Margin: 2}
	s.AddSession("mon", limits)
	s.AddSession("tue", limits)
	var wg sync.WaitGroup
	for w := range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			rng := rand.New(rand.NewSource(int64(w)))
			for i := range 200 {
				b, err := s.Book([]string{"mon", "tue"}[rng.Intn(2)], fmt.Sprint(w, "-", i), []rules.Role{rules.Climber, rules.Belayer, rules.Either}[rng.Intn(3)])
				if err != nil {
					continue
				}
				if rng.Intn(2) == 0 {
					_ = s.Move(b.ID, []string{"mon", "tue"}[rng.Intn(2)])
				}
				_ = s.Cancel(b.ID)
			}
		}()
	}
	inTime(t, wg.Wait)
	if state(s, "mon")+state(s, "tue") != "" {
		t.Error("something is left:", state(s, "mon"), state(s, "tue"))
	}
	slices.Sort(r.got)
	if len(slices.Compact(slices.Clone(r.got))) != len(r.got) {
		t.Error("somebody was told twice")
	}
}

func TestKeepUnknown(t *testing.T) {
	s, _ := setup()
	s.AddSession("mon", rules.Limits{Capacity: 1})
	if _, err := s.Book("sun", "ana", rules.Climber); !errors.Is(err, ErrNotFound) {
		t.Error(err)
	}
	if _, err := s.Book("mon", "ana", "driver"); !errors.Is(err, rules.ErrRole) {
		t.Error(err)
	}
	if err := s.Cancel("b9"); !errors.Is(err, ErrNotFound) {
		t.Error(err)
	}
}
