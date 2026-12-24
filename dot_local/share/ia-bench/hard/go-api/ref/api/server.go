// Package api is the HTTP API. See docs/api.md.
package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"example.com/basecamp/access"
	"example.com/basecamp/store"
)

type Server struct {
	store *store.Store
	mux   *http.ServeMux
}

func New(s *store.Store) *Server {
	server := &Server{store: s, mux: http.NewServeMux()}
	server.mux.HandleFunc("POST /orgs/{org}/bookings", server.withActor(server.createBooking))
	server.mux.HandleFunc("DELETE /orgs/{org}/bookings/{id}", server.withActor(server.cancelBooking))
	server.mux.HandleFunc("POST /orgs/{org}/bookings/{id}/transfer", server.withActor(server.transferBooking))
	server.mux.HandleFunc("GET /orgs/{org}/bookings", server.withActor(server.listBookings))
	return server
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) { s.mux.ServeHTTP(w, r) }

type handler func(w http.ResponseWriter, r *http.Request, actor access.Actor)

// withActor finds out who asks and checks that the organization of the path is theirs.
func (s *Server) withActor(next handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		actor, known := s.store.Actor(token)
		if !ok || !known {
			writeError(w, http.StatusUnauthorized, "unauthorized", "")
			return
		}
		if r.PathValue("org") != actor.OrgID {
			writeError(w, http.StatusNotFound, "not_found", "")
			return
		}
		next(w, r, actor)
	}
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func writeError(w http.ResponseWriter, status int, code, field string) {
	body := map[string]string{"error": code}
	if field != "" {
		body["field"] = field
	}
	writeJSON(w, status, body)
}

// writeStoreError turns an error of the store into an answer.
func writeStoreError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found", "")
	case errors.Is(err, store.ErrUnknownMember), errors.Is(err, store.ErrInactive), errors.Is(err, store.ErrRequired):
		writeError(w, http.StatusUnprocessableEntity, err.Error(), "member_id")
	case errors.Is(err, store.ErrStarted), errors.Is(err, store.ErrFull), errors.Is(err, store.ErrCancelled),
		errors.Is(err, store.ErrAlreadyBooked):
		writeError(w, http.StatusConflict, err.Error(), "")
	case errors.Is(err, store.ErrForbidden):
		writeError(w, http.StatusForbidden, "forbidden", "")
	default:
		writeError(w, http.StatusInternalServerError, "internal", "")
	}
}
