package api

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"strconv"

	"example.com/basecamp/access"
	"example.com/basecamp/store"
)

func (s *Server) transferBooking(w http.ResponseWriter, r *http.Request, actor access.Actor) {
	var body struct {
		MemberID string `json:"member_id"`
	}
	if json.NewDecoder(r.Body).Decode(&body) != nil {
		writeError(w, http.StatusUnprocessableEntity, "invalid_body", "")
		return
	}
	booking, err := s.store.Transfer(actor, r.PathValue("id"), body.MemberID)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, booking)
}

func (s *Server) listBookings(w http.ResponseWriter, r *http.Request, actor access.Actor) {
	query := r.URL.Query()
	filter := store.Filter{SessionID: query.Get("session"), Status: query.Get("status"), Limit: 20}
	switch {
	case actor.Can(access.ManageBookings):
	case actor.Can(access.OwnBookings):
		filter.MemberID = actor.MemberID
	default:
		writeError(w, http.StatusForbidden, "forbidden", "")
		return
	}
	invalid := func(field string) { writeError(w, http.StatusUnprocessableEntity, "invalid", field) }
	if query.Has("status") && filter.Status != store.Active && filter.Status != store.Cancelled {
		invalid("status")
		return
	}
	if query.Has("limit") {
		limit, err := strconv.Atoi(query.Get("limit"))
		if err != nil || limit < 1 || limit > 100 {
			invalid("limit")
			return
		}
		filter.Limit = limit
	}
	if query.Has("cursor") {
		data, err := base64.RawURLEncoding.DecodeString(query.Get("cursor"))
		var after store.Position
		if err != nil || json.Unmarshal(data, &after) != nil || after.ID == "" {
			invalid("cursor")
			return
		}
		filter.After = &after
	}
	bookings, more := s.store.Bookings(actor.OrgID, filter)
	answer := map[string]any{"bookings": bookings}
	if more {
		last := bookings[len(bookings)-1]
		data, _ := json.Marshal(store.Position{CreatedAt: last.CreatedAt, ID: last.ID})
		answer["next"] = base64.RawURLEncoding.EncodeToString(data)
	}
	writeJSON(w, http.StatusOK, answer)
}
