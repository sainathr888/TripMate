-- +goose Up
CREATE TABLE IF NOT EXISTS trips (
    id uuid PRIMARY KEY,
    name text NOT NULL CHECK (char_length(name) BETWEEN 1 AND 120),
    status text NOT NULL CHECK (status IN ('draft', 'planned', 'ongoing', 'completed', 'cancelled')),
    version bigint NOT NULL CHECK (version >= 1),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE IF EXISTS trips;
