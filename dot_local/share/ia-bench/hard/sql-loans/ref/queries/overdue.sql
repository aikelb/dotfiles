-- The loans that should have come back.
-- $1 timestamptz: now
SELECT loans.id AS loan_id, items.name AS item, members.name AS member, loans.due_at,
       floor(extract(epoch FROM $1::timestamptz - loans.due_at) / 86400)::integer AS days_late
FROM loans
JOIN items ON items.id = loans.item_id
JOIN members ON members.id = loans.member_id
WHERE loans.returned_at IS NULL AND loans.due_at < $1::timestamptz
ORDER BY loans.due_at, items.name, loans.id;
