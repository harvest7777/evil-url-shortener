CREATE TABLE links (
    hash         text        PRIMARY KEY,
    original_url text        NOT NULL,
    created_at   timestamptz NOT NULL DEFAULT now()
);
