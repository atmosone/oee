CREATE SCHEMA IF NOT EXISTS timelines;

CREATE TABLE IF NOT EXISTS timelines.groups (
    id TEXT NOT NULL PRIMARY KEY,
    class_name TEXT NOT NULL,
    content TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS timelines.timelines (
    id TEXT NOT NULL PRIMARY KEY,
    started_at TIMESTAMPTZ NOT NULL,
    finished_at TIMESTAMPTZ NOT NULL
);

CREATE TABLE IF NOT EXISTS timelines.items (
    id TEXT NOT NULL,
    timeline_id TEXT NOT NULL REFERENCES timelines.timelines (id),
    group_id TEXT NOT NULL REFERENCES timelines.groups (id),
    class_name TEXT NOT NULL,
    content TEXT NOT NULL,
    started_at TIMESTAMPTZ NOT NULL,
    finished_at TIMESTAMPTZ NOT NULL,
    PRIMARY KEY (id, timeline_id)
);

CREATE INDEX IF NOT EXISTS group_timeline_idx 
ON timelines.items (timeline_id, group_id);