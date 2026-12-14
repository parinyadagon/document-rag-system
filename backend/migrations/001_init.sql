-- +goose Up
CREATE TABLE IF NOT EXISTS knowledge_bases (
    id  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name TEXT NOT NULL CHECK (btrim(name) <> ''),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
