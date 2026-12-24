-- The gear that can be rented.

-- +up
CREATE EXTENSION IF NOT EXISTS btree_gist;

CREATE TABLE items (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    club_id    uuid NOT NULL REFERENCES clubs (id) ON DELETE CASCADE,
    name       text NOT NULL,
    retired_at timestamptz
);

ALTER TABLE items ENABLE ROW LEVEL SECURITY;
CREATE POLICY items_club ON items TO gear_app
    USING (club_id = current_club()) WITH CHECK (club_id = current_club());
GRANT SELECT, INSERT, UPDATE, DELETE ON items TO gear_app;

-- +down
DROP TABLE items;
