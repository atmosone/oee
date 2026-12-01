CREATE TABLE IF NOT EXISTS quality_metrics (
    workshift_id TEXT NOT NULL REFERENCES workshifts(id),
    equipment_id TEXT NOT NULL REFERENCES equipment(id),
    status VARCHAR(24) NOT NULL,
    good BIGINT NOT NULL DEFAULT 0,
    defect BIGINT NOT NULL DEFAULT 0,
    total BIGINT NOT NULL DEFAULT 0,
    quality DOUBLE PRECISION NOT NULL DEFAULT 1,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL,
    PRIMARY KEY (workshift_id, equipment_id)
);

CREATE INDEX IF NOT EXISTS equipment_quality_idx
ON quality_metrics (equipment_id);