package api

import (
	"encoding/json"
	"net/http"

	"example.com/basecamp/access"
)

func (s *Server) createBooking(w http.ResponseWriter, r *http.Request, actor access.Actor) {
	var body struct {
		SessionID string `json:"session_id"`
		MemberID  string `json:"member_id"`
	}
	if json.NewDecoder(r.Body).Decode(&body) != nil {
		writeError(w, http.StatusUnprocessableEntity, "invalid_body", "")
		return
	}
	own := actor.Can(access.OwnBookings) && body.MemberID == actor.MemberID
	if !own && !actor.Can(access.ManageBookings) {
		writeError(w, http.StatusForbidden, "forbidden", "")
		return
	}
	booking, err := s.store.Book(actor, body.SessionID, body.MemberID)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, booking)
}

func (s *Server) cancelBooking(w http.ResponseWriter, r *http.Request, actor access.Actor) {
	booking, err := s.store.Booking(actor.OrgID, r.PathValue("id"))
	if err != nil {
		writeStoreError(w, err)
		return
	}
	own := actor.Can(access.OwnBookings) && booking.MemberID == actor.MemberID
	if !own && !actor.Can(access.ManageBookings) {
		writeError(w, http.StatusForbidden, "forbidden", "")
		return
	}
	if err := s.store.Cancel(actor, booking.ID); err != nil {
		writeStoreError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
