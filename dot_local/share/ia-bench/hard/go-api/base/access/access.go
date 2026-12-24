// Package access decides who can do what.
package access

import "slices"

type Role string

const (
	RoleOwner  Role = "owner"
	RoleDesk   Role = "desk"
	RoleCoach  Role = "coach"
	RoleMember Role = "member"
)

type Action string

const (
	ManageBookings Action = "bookings.manage"
	OwnBookings    Action = "bookings.own"
	ManageSessions Action = "sessions.manage"
)

var grants = map[Role][]Action{
	RoleOwner:  {ManageBookings, OwnBookings, ManageSessions},
	RoleDesk:   {ManageBookings},
	RoleCoach:  {ManageSessions},
	RoleMember: {OwnBookings},
}

// Actor is who makes a request, inside one organization. A person can have several roles.
type Actor struct {
	MemberID string
	OrgID    string
	Roles    []Role
}

// Can reports whether any of the roles grants the action.
func (a Actor) Can(action Action) bool {
	for _, role := range a.Roles {
		if slices.Contains(grants[role], action) {
			return true
		}
	}
	return false
}
