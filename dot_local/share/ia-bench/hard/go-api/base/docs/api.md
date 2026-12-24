# API

All answers are JSON. Errors are `{"error": "<code>"}`, with `"field"` when one field of the request is to blame.
Every request needs `Authorization: Bearer <token>`; without a valid one: 401 `unauthorized`.
The `{org}` of the path must be the one of the token; otherwise 404 `not_found`.
A body that is not valid JSON, or has the wrong types: 422 `invalid_body`.

A booking is `{"id", "session_id", "member_id", "status", "created_at"}`; `status` is `active` or `cancelled`.

## POST /orgs/{org}/bookings

Body `{"session_id", "member_id"}`. Members book for themselves (`bookings.own`) and staff for anyone
(`bookings.manage`). 201 with the booking.

Errors: 403 `forbidden`; 404 `not_found` (the session); 422 `unknown_member` (field `member_id`); 409 `started`,
`full` or `already_booked`.

## DELETE /orgs/{org}/bookings/{id}

204. Errors: 404 `not_found`; 403 `forbidden`; 409 `started`. Cancelling twice is fine.

## POST /orgs/{org}/bookings/{id}/transfer

Gives a booking to another member. Body `{"member_id"}`. 200 with the booking.

Checks, in this order:

1. The booking exists in the organization, or 404 `not_found`.
2. The actor has `bookings.manage`, or has `bookings.own` and the booking is theirs, or 403 `forbidden`.
3. `member_id` is not empty, or 422 `required`; it is a member of the organization, or 422 `unknown_member`; and is
   active, or 422 `inactive_member`. The three with field `member_id`.
4. The booking is not cancelled, or 409 `cancelled`.
5. The session has not started, or 409 `started`. A session starting right now has started.
6. The booking already belongs to that member: 200, and nothing changes or is recorded.
7. That member has no other active booking in the session, or 409 `already_booked`.

A transfer keeps the id and `created_at`, does not need free places, and adds to the audit log an entry with the action
`booking.transferred`, the actor, the booking, and the members `from` and `to`.

## GET /orgs/{org}/bookings

`{"bookings": [...], "next": "..."}`, newest first (`created_at`, then id, both descending).

- With `bookings.manage`, the bookings of the organization; with only `bookings.own`, just the actor's; with neither,
  403 `forbidden`.
- Filters: `session` (a session id) and `status` (`active` or `cancelled`; anything else is 422 `invalid`, field
  `status`).
- `limit` from 1 to 100, 20 by default; anything else is 422 `invalid`, field `limit`.
- `cursor` is the `next` of the previous page; one that cannot be read is 422 `invalid`, field `cursor`. Bookings made
  or cancelled between two pages never repeat or skip others.
- `next` is only present when there are more. `bookings` is `[]`, never null, when there is nothing.
