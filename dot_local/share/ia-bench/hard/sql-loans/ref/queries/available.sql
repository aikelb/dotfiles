-- The items nobody has during an interval.
-- $1 timestamptz: start, included
-- $2 timestamptz: end, excluded
SELECT id, name
FROM items
WHERE retired_at IS NULL AND NOT EXISTS (
    SELECT FROM loans
    WHERE loans.item_id = items.id
      AND tstzrange(loans.starts_at, coalesce(loans.returned_at, loans.due_at)) && tstzrange($1::timestamptz, $2::timestamptz)
)
ORDER BY name, id;
