package api

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"example.com/basecamp/access"
	"example.com/basecamp/store"
)

type world struct {
	t      *testing.T
	now    time.Time
	store  *store.Store
	server *Server
}

func newWorld(t *testing.T) *world {
	w := &world{t: t, now: time.Date(2026, 5, 1, 10, 0, 0, 0, time.UTC)}
	w.store = store.New(func() time.Time { return w.now })
	add := func(id, org string, active bool, roles ...access.Role) {
		w.store.AddMember(store.Member{ID: id, OrgID: org, Active: active}, "t-"+id, roles...)
	}
	add("ana", "north", true, access.RoleMember)
	add("ben", "north", true, access.RoleMember)
	add("cai", "north", true, access.RoleCoach, access.RoleMember)
	add("dan", "north", true, access.RoleDesk)
	add("coach", "north", true, access.RoleCoach)
	add("gone", "north", false, access.RoleMember)
	add("eva", "south", true, access.RoleOwner)
	w.store.AddSession(store.Session{ID: "s1", OrgID: "north", StartsAt: w.now.Add(time.Hour), Capacity: 2})
	w.store.AddSession(store.Session{ID: "s2", OrgID: "north", StartsAt: w.now.Add(2 * time.Hour), Capacity: 99})
	w.store.AddSession(store.Session{ID: "z1", OrgID: "south", StartsAt: w.now.Add(time.Hour), Capacity: 9})
	w.server = New(w.store)
	return w
}

func (w *world) call(method, path, who, body string) (int, map[string]any) {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	r.Header.Set("Authorization", "Bearer t-"+who)
	rec := httptest.NewRecorder()
	w.server.ServeHTTP(rec, r)
	var out map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return rec.Code, out
}

func (w *world) book(session, who string) string {
	w.t.Helper()
	org := "north"
	if who == "eva" {
		org = "south"
	}
	code, out := w.call("POST", "/orgs/"+org+"/bookings", who, fmt.Sprintf(`{"session_id":%q,"member_id":%q}`, session, who))
	if code != 201 {
		w.t.Fatalf("book: %d %v", code, out)
	}
	return out["id"].(string)
}

func (w *world) expect(code int, out map[string]any, status int, errorCode, field string) {
	w.t.Helper()
	got, _ := out["error"].(string)
	gotField, _ := out["field"].(string)
	if code != status || got != errorCode || gotField != field {
		w.t.Errorf("got %d %v, want %d %q %q", code, out, status, errorCode, field)
	}
}

func (w *world) transfer(id, who, body string) (int, map[string]any) {
	return w.call("POST", "/orgs/north/bookings/"+id+"/transfer", who, body)
}

func TestHiddenTransfer(t *testing.T) {
	w := newWorld(t)
	id := w.book("s1", "ana")
	created := w.now
	w.book("s1", "cai") // now it is full
	w.now = w.now.Add(time.Minute)
	code, out := w.transfer(id, "ana", `{"member_id":"ben"}`)
	if code != 200 || out["member_id"] != "ben" || out["id"] != id || out["created_at"] != created.Format(time.RFC3339) || out["status"] != "active" {
		t.Fatalf("%d %v", code, out)
	}
	b, _ := w.store.Booking("north", id)
	if b.MemberID != "ben" {
		t.Error("not saved")
	}
	audit := w.store.Audit("north")
	want := store.Entry{At: w.now, OrgID: "north", Action: "booking.transferred", ActorID: "ana", BookingID: id, From: "ana", To: "ben"}
	if len(audit) != 1 || audit[0] != want {
		t.Errorf("audit: %+v", audit)
	}
}

func TestHiddenTransferPermissions(t *testing.T) {
	w := newWorld(t)
	id := w.book("s1", "ana")
	code, out := w.transfer(id, "ben", `{"member_id":"ben"}`)
	w.expect(code, out, 403, "forbidden", "")
	code, out = w.transfer(id, "coach", `{"member_id":"ben"}`)
	w.expect(code, out, 403, "forbidden", "")
	if code, out = w.transfer(id, "dan", `{"member_id":"ben"}`); code != 200 {
		t.Errorf("desk: %d %v", code, out)
	}
}

func TestHiddenTransferOtherOrganization(t *testing.T) {
	w := newWorld(t)
	id, foreign := w.book("s1", "ana"), w.book("z1", "eva")
	code, out := w.call("POST", "/orgs/south/bookings/"+id+"/transfer", "eva", `{"member_id":"eva"}`)
	w.expect(code, out, 404, "not_found", "")
	code, out = w.transfer(foreign, "dan", `{"member_id":"ana"}`)
	w.expect(code, out, 404, "not_found", "")
	code, out = w.transfer(id, "dan", `{"member_id":"eva"}`)
	w.expect(code, out, 422, "unknown_member", "member_id")
}

func TestHiddenTransferMemberChecks(t *testing.T) {
	w := newWorld(t)
	id := w.book("s1", "ana")
	for body, want := range map[string][2]string{
		`{"member_id":""}`: {"required", "member_id"}, `{}`: {"required", "member_id"},
		`{"member_id":"nobody"}`: {"unknown_member", "member_id"}, `{"member_id":"gone"}`: {"inactive_member", "member_id"},
		`{"member_id":7}`: {"invalid_body", ""}, `nope`: {"invalid_body", ""},
	} {
		code, out := w.transfer(id, "ana", body)
		w.expect(code, out, 422, want[0], want[1])
	}
}

func TestHiddenTransferState(t *testing.T) {
	w := newWorld(t)
	id := w.book("s1", "ana")
	w.book("s1", "ben")
	code, out := w.transfer(id, "ana", `{"member_id":"ben"}`)
	w.expect(code, out, 409, "already_booked", "")
	if code, out = w.transfer(id, "ana", `{"member_id":"ana"}`); code != 200 || len(w.store.Audit("north")) != 0 {
		t.Errorf("same member: %d %v %v", code, out, w.store.Audit("north"))
	}
	w.now = w.now.Add(time.Hour)
	code, out = w.transfer(id, "ana", `{"member_id":"cai"}`)
	w.expect(code, out, 409, "started", "")
	code, out = w.transfer(id, "ana", `{"member_id":"ana"}`)
	w.expect(code, out, 409, "started", "")
}

func TestHiddenTransferCancelled(t *testing.T) {
	w := newWorld(t)
	old, id := w.book("s1", "ana"), w.book("s1", "ben")
	w.call("DELETE", "/orgs/north/bookings/"+old, "ana", "")
	code, out := w.transfer(old, "ana", `{"member_id":"cai"}`)
	w.expect(code, out, 409, "cancelled", "")
	if code, out = w.transfer(id, "ben", `{"member_id":"ana"}`); code != 200 {
		t.Errorf("a cancelled booking does not count: %d %v", code, out)
	}
	w.now = w.now.Add(time.Hour)
	code, out = w.transfer(old, "ana", `{"member_id":"cai"}`)
	w.expect(code, out, 409, "cancelled", "")
}

func TestHiddenTransferConcurrent(t *testing.T) {
	for range 30 {
		w := newWorld(t)
		a, b := w.book("s1", "ana"), w.book("s1", "ben")
		var wg sync.WaitGroup
		for _, id := range []string{a, b} {
			wg.Add(1)
			go func() { defer wg.Done(); w.transfer(id, "dan", `{"member_id":"cai"}`) }()
		}
		wg.Wait()
		x, _ := w.store.Booking("north", a)
		y, _ := w.store.Booking("north", b)
		if (x.MemberID == "cai") == (y.MemberID == "cai") {
			t.Fatal("exactly one of the two has to end with the member")
		}
	}
}

func (w *world) page(who, query string) ([]string, string) {
	w.t.Helper()
	code, out := w.call("GET", "/orgs/north/bookings?"+query, who, "")
	list, ok := out["bookings"].([]any)
	if code != 200 || !ok {
		w.t.Fatalf("list %q: %d %v", query, code, out)
	}
	ids := []string{}
	for _, b := range list {
		ids = append(ids, b.(map[string]any)["id"].(string))
	}
	next, has := out["next"].(string)
	if _, present := out["next"]; present && (!has || next == "") {
		w.t.Errorf("next is present but empty: %v", out)
	}
	return ids, next
}

func same(t *testing.T, got []string, want ...string) {
	t.Helper()
	if strings.Join(got, " ") != strings.Join(want, " ") {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestHiddenListScopeAndFilters(t *testing.T) {
	w := newWorld(t)
	same(t, first(w.page("ana", "")))
	a := w.book("s1", "ana")
	b := w.book("s1", "ben")
	w.now = w.now.Add(time.Minute)
	c := w.book("s2", "ana")
	w.book("z1", "eva")
	w.call("DELETE", "/orgs/north/bookings/"+a, "ana", "")
	same(t, first(w.page("dan", "")), c, b, a)
	same(t, first(w.page("ana", "")), c, a)
	same(t, first(w.page("cai", "")))
	same(t, first(w.page("dan", "session=s1")), b, a)
	same(t, first(w.page("dan", "session=s1&status=active")), b)
	same(t, first(w.page("ana", "status=cancelled")), a)
	same(t, first(w.page("dan", "session=z1")))
	code, out := w.call("GET", "/orgs/north/bookings", "coach", "")
	w.expect(code, out, 403, "forbidden", "")
}

func first(ids []string, _ string) []string { return ids }

func TestHiddenListValidation(t *testing.T) {
	w := newWorld(t)
	for query, field := range map[string]string{"limit=0": "limit", "limit=101": "limit", "limit=x": "limit",
		"status=done": "status", "cursor=%21%21": "cursor", "cursor=bm9wZQ": "cursor"} {
		code, out := w.call("GET", "/orgs/north/bookings?"+query, "dan", "")
		w.expect(code, out, 422, "invalid", field)
	}
}

func TestHiddenListPages(t *testing.T) {
	w := newWorld(t)
	var made []string
	for i := range 25 {
		who := fmt.Sprintf("m%02d", i)
		w.store.AddMember(store.Member{ID: who, OrgID: "north", Active: true}, "t-"+who, access.RoleMember)
		if i%3 == 0 { // some share the time
			w.now = w.now.Add(time.Second)
		}
		made = append([]string{w.book("s2", who)}, made...)
	}
	ids, next := w.page("dan", "")
	same(t, ids, made[:20]...)
	if next == "" {
		t.Fatal("no next")
	}
	ids, next = w.page("dan", "cursor="+url.QueryEscape(next))
	same(t, ids, made[20:]...)
	if next != "" {
		t.Error("next in the last page")
	}
	if ids, next = w.page("dan", "limit=25"); next != "" || len(ids) != 25 {
		t.Error("exactly one page")
	}
	var all []string
	next = ""
	for i := range 20 {
		query := "status=active&limit=4"
		if i > 0 {
			query += "&cursor=" + url.QueryEscape(next)
		}
		ids, next = w.page("dan", query)
		all = append(all, ids...)
		if i == 0 { // a new one, and the last one of the page disappears
			w.now = w.now.Add(time.Second)
			w.book("s2", "ana")
			w.call("DELETE", "/orgs/north/bookings/"+ids[3], "dan", "")
		}
		if next == "" {
			break
		}
	}
	same(t, all, made...)
}

func TestKeepBooking(t *testing.T) {
	w := newWorld(t)
	w.book("s1", "ana")
	w.book("s1", "ben")
	code, out := w.call("POST", "/orgs/north/bookings", "cai", `{"session_id":"s1","member_id":"cai"}`)
	w.expect(code, out, 409, "full", "")
}
