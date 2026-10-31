CREATE TABLE links (
    id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    long_url   TEXT NOT NULL CHECK (length(long_url) <= 2048),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
