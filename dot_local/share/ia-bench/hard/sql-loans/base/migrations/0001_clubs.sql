-- Clubs and their members.

-- +up
CREATE ROLE gear_app NOLOGIN;
GRANT USAGE ON SCHEMA public TO gear_app;

-- The club of the transaction (SET LOCAL app.club_id), or null.
CREATE FUNCTION current_club() RETURNS uuid
    LANGUAGE sql STABLE
    RETURN nullif(current_setting('app.club_id', true), '')::uuid;

CREATE TABLE clubs (
    id   uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    name text NOT NULL
);

CREATE TABLE members (
    id      uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    club_id uuid NOT NULL REFERENCES clubs (id) ON DELETE CASCADE,
    name    text NOT NULL,
    UNIQUE (club_id, id)
);

ALTER TABLE members ENABLE ROW LEVEL SECURITY;
CREATE POLICY members_club ON members TO gear_app
    USING (club_id = current_club()) WITH CHECK (club_id = current_club());
GRANT SELECT, INSERT, UPDATE, DELETE ON members TO gear_app;

-- +down
DROP TABLE members;
DROP TABLE clubs;
DROP FUNCTION current_club();
REVOKE USAGE ON SCHEMA public FROM gear_app;
DROP ROLE gear_app;
