-- Write side
CREATE SCHEMA IF NOT EXISTS core;

CREATE TABLE IF NOT EXISTS core.equipment (
    id TEXT PRIMARY KEY,
    name VARCHAR(125) NOT NULL,
    units VARCHAR(25) NOT NULL,
    category VARCHAR(64) NOT NULL
);

CREATE TABLE IF NOT EXISTS core.lines (
    id TEXT PRIMARY KEY,
    name VARCHAR(125) NOT NULL
);

CREATE TABLE IF NOT EXISTS core.specifications (
    id TEXT PRIMARY KEY,
    code VARCHAR(25) NOT NULL,
    description VARCHAR(255) NOT NULL,
    deprecated BOOLEAN NOT NULL DEFAULT FALSE
);

CREATE TABLE IF NOT EXISTS core.workshifts (
    id TEXT PRIMARY KEY,
    name VARCHAR(125) NOT NULL,
    status VARCHAR(24) NOT NULL,
    started_at TIMESTAMPTZ NOT NULL,
    finished_at TIMESTAMPTZ NOT NULL,
    duration BIGINT NOT NULL DEFAULT 0
);

CREATE UNIQUE INDEX IF NOT EXISTS unique_active_workshift_idx
ON core.workshifts ((1)) WHERE status = 'active';

CREATE TABLE IF NOT EXISTS core.intervals (
    id TEXT PRIMARY KEY,
    equipment_id TEXT NOT NULL REFERENCES core.equipment(id),
    status VARCHAR(24) NOT NULL,
    category VARCHAR(24) NOT NULL,
    started_at TIMESTAMPTZ NOT NULL,
    finished_at TIMESTAMPTZ NOT NULL,
    duration BIGINT NOT NULL DEFAULT 0
);

CREATE UNIQUE INDEX IF NOT EXISTS unique_active_interval_idx
ON core.intervals (equipment_id) WHERE status = 'active';

CREATE TABLE IF NOT EXISTS core.lines_equipment (
    line_id TEXT NOT NULL REFERENCES core.lines(id),
    equipment_id TEXT NOT NULL REFERENCES core.equipment(id),
    position INTEGER NOT NULL,
    PRIMARY KEY (line_id, equipment_id)
);

CREATE TABLE IF NOT EXISTS core.qualification_rules (
    equipment_id TEXT NOT NULL REFERENCES core.equipment(id),
    specification_id TEXT NOT NULL REFERENCES core.specifications(id),
    PRIMARY KEY (equipment_id, specification_id)
);

CREATE TABLE IF NOT EXISTS core.downtime_qualifications (
    downtime_id TEXT PRIMARY KEY REFERENCES core.intervals(id),
    specification_id TEXT NOT NULL REFERENCES core.specifications(id),
    modification VARCHAR(64) NOT NULL,
    comment VARCHAR(255) NOT NULL
);

CREATE TABLE IF NOT EXISTS core.production (
    interval_id TEXT NOT NULL REFERENCES core.intervals(id),
    category TEXT NOT NULL,
    amount BIGINT NOT NULL DEFAULT 0,
    PRIMARY KEY (interval_id, category)
);

-- Read side
CREATE SCHEMA IF NOT EXISTS workstations;

CREATE TABLE IF NOT EXISTS workstations.session (
    id TEXT NOT NULL PRIMARY KEY,
    name TEXT NOT NULL,
    started_at TIMESTAMPTZ NOT NULL
);

CREATE TABLE IF NOT EXISTS workstations.meta (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    line TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS workstations.states (
    workstation_id TEXT PRIMARY KEY REFERENCES workstations.meta (id),
    value VARCHAR(64) NOT NULL DEFAULT 'undefined',
    updated_at TIMESTAMPTZ NOT NULL
);

CREATE TABLE IF NOT EXISTS workstations.downtimes (
    id TEXT NOT NULL,
    workstation_id TEXT NOT NULL REFERENCES workstations.meta (id),
    started_at TIMESTAMPTZ NOT NULL,
    finished_at TIMESTAMPTZ NOT NULL,
    duration BIGINT NOT NULL,
    PRIMARY KEY (id, workstation_id)
);

CREATE INDEX IF NOT EXISTS workstation_downtime_idx
ON workstations.downtimes (workstation_id);

CREATE TABLE IF NOT EXISTS workstations.reasons (
    id TEXT NOT NULL,
    workstation_id TEXT NOT NULL REFERENCES workstations.meta (id),
    description TEXT NOT NULL,
    PRIMARY KEY (id, workstation_id)
);

CREATE INDEX IF NOT EXISTS workstation_reason_idx
ON workstations.reasons (workstation_id);
