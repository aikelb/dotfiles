package api

import (
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"example.com/basecamp/access"
	"example.com/basecamp/store"
)

func TestBookAndCancel(t *testing.T) {
	now := time.Date(2026, 5, 1, 10, 0, 0, 0, time.UTC)
	s := store.New(func() time.Time { return now })
	s.AddMember(store.Member{ID: "ana", OrgID: "north", Active: true}, "t-ana", access.RoleMember)
	s.AddMember(store.Member{ID: "eva", OrgID: "south", Active: true}, "t-eva", access.RoleOwner)
	s.AddSession(store.Session{ID: "s1", OrgID: "north", StartsAt: now.Add(time.Hour), Capacity: 1})
	server := New(s)
	for _, c := range []struct {
		method, path, token, body string
		status                    int
	}{
		{"POST", "/orgs/north/bookings", "", `{}`, 401},
		{"POST", "/orgs/north/bookings", "t-eva", `{"session_id":"s1","member_id":"eva"}`, 404},
		{"POST", "/orgs/south/bookings", "t-eva", `{"session_id":"s1","member_id":"eva"}`, 404},
		{"POST", "/orgs/north/bookings", "t-ana", `{"session_id":"s1","member_id":"ana"}`, 201},
		{"POST", "/orgs/north/bookings", "t-ana", `{"session_id":"s1","member_id":"ana"}`, 409},
		{"DELETE", "/orgs/south/bookings/b0001", "t-eva", ``, 404},
		{"DELETE", "/orgs/north/bookings/b0001", "t-ana", ``, 204},
	} {
		r := httptest.NewRequest(c.method, c.path, strings.NewReader(c.body))
		r.Header.Set("Authorization", "Bearer "+c.token)
		w := httptest.NewRecorder()
		server.ServeHTTP(w, r)
		if w.Code != c.status {
			t.Errorf("%s %s as %q: %d, want %d: %s", c.method, c.path, c.token, w.Code, c.status, w.Body)
		}
	}
}
