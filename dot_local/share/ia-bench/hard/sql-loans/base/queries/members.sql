-- The members of the club whose name contains a text.
-- $1 text: what to look for
SELECT id, name
FROM members
WHERE position(lower($1::text) IN lower(name)) > 0
ORDER BY name, id;
