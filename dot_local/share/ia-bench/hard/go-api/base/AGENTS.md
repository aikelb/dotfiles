# Basecamp API

Bookings for climbing gyms. One server holds many organizations.

- Go, standard library only.
- `docs/api.md` is the contract. An endpoint does what its section says, including the order of the checks.
- Every query to the store takes the organization. Data of another organization does not exist: answer 404, never 403.
- Permissions are checked with `Actor.Can`, never by looking at the roles.
- Handlers do not touch the maps of the store: they call its methods, which lock and return copies. What has to be
  checked and changed together goes in a single method of the store.
- New behaviour comes with tests, in a new file. Do not change the existing tests.
