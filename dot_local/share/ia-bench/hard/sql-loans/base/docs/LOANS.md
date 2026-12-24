# Loans

A member takes an item of gear for some time.

## Table `loans`

- `id` (uuid, by default a random one), `club_id`, `item_id`, `member_id`, `starts_at` and `due_at` (timestamptz),
  `returned_at` (timestamptz, null until it comes back), `fee_cents` (integer, 0 by default) and `created_at` (now by
  default).
- `due_at` is later than `starts_at`, `returned_at` is not earlier than `starts_at`, and the fee is not negative.
- An item cannot be in two loans at the same time. A loan takes the item from `starts_at` (included) to `due_at`
  (excluded), or to `returned_at` if it came back earlier or later. Loans can be made in advance.
- Deleting an item or a member with loans is an error. Deleting a club deletes its loans.
- The application can read, create and change loans, but not delete them. Of an existing loan, it can only change
  `due_at`, `returned_at` and `fee_cents`.
- There is an index that helps to find the loans of a member.

## Queries

`queries/overdue.sql`: the loans that have not come back and were due before `$1` (timestamptz). Columns `loan_id`,
`item`, `member` (the names), `due_at` and `days_late` (integer: complete days since `due_at`). First the ones
due longest ago; with the same `due_at`, by name of the item.

`queries/monthly_income.sql`: for the last `$2` months (integer) up to the one of `$1` (date), included, `month` (date,
the first day) and `cents` (bigint): the sum of the fees of the loans that start in that month, in the time zone
`Atlantic/Canary`. The months without loans are there with 0. From the oldest to the newest.

`queries/available.sql`: the items nobody has at any moment of the interval from `$1` (included) to `$2` (excluded),
both timestamptz. Columns `id` and `name`, sorted by name. Retired items are not there.
