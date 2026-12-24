-- The fees of the last months, also the ones without loans.
-- $1 date: any day of the last month
-- $2 integer: how many months
SELECT month::date AS month, coalesce(sum(loans.fee_cents), 0)::bigint AS cents
FROM generate_series(date_trunc('month', $1::date::timestamp) - make_interval(months => $2::integer - 1),
                     date_trunc('month', $1::date::timestamp), interval '1 month') AS month
LEFT JOIN loans ON loans.starts_at >= month AT TIME ZONE 'Atlantic/Canary'
    AND loans.starts_at < (month + interval '1 month') AT TIME ZONE 'Atlantic/Canary'
GROUP BY month
ORDER BY month;
