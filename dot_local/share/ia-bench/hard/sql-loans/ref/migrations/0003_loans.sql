-- Loans of items to members. See docs/LOANS.md.

-- +up
-- Targets of the references with club_id
ALTER TABLE items ADD CONSTRAINT items_club_id_id_key UNIQUE (club_id, id);

CREATE TABLE loans (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    club_id     uuid NOT NULL REFERENCES clubs (id) ON DELETE CASCADE,
    item_id     uuid NOT NULL,
    member_id   uuid NOT NULL,
    starts_at   timestamptz NOT NULL,
    due_at      timestamptz NOT NULL,
    returned_at timestamptz,
    fee_cents   integer NOT NULL DEFAULT 0 CHECK (fee_cents >= 0),
    created_at  timestamptz NOT NULL DEFAULT now(),
    CHECK (due_at > starts_at),
    CHECK (returned_at >= starts_at),
    -- NO ACTION and not RESTRICT: deleting a club deletes the three tables in one statement
    FOREIGN KEY (club_id, item_id) REFERENCES items (club_id, id),
    FOREIGN KEY (club_id, member_id) REFERENCES members (club_id, id),
    EXCLUDE USING gist (item_id WITH =, tstzrange(starts_at, coalesce(returned_at, due_at)) WITH &&)
);

CREATE INDEX loans_member_idx ON loans (club_id, member_id, starts_at);

ALTER TABLE loans ENABLE ROW LEVEL SECURITY;
CREATE POLICY loans_club ON loans TO gear_app
    USING (club_id = current_club()) WITH CHECK (club_id = current_club());
GRANT SELECT, INSERT, UPDATE (due_at, returned_at, fee_cents) ON loans TO gear_app;

-- +down
DROP TABLE loans;
ALTER TABLE items DROP CONSTRAINT items_club_id_id_key;
