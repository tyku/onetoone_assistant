-- The owner of the local workspace is an internal participant.
INSERT INTO team_members (id, name) VALUES ('local-owner', 'Я');

CREATE TABLE meetings (
    id TEXT PRIMARY KEY NOT NULL,
    lead_id TEXT NOT NULL REFERENCES team_members(id),
    employee_id TEXT NOT NULL REFERENCES team_members(id),
    meeting_date TEXT NOT NULL,
    template_key TEXT NOT NULL,
    template_version INTEGER NOT NULL CHECK (template_version > 0),
    status TEXT NOT NULL CHECK (status IN ('draft', 'completed')),
    CHECK (lead_id <> employee_id)
);

CREATE TABLE metric_ratings (
    meeting_id TEXT NOT NULL REFERENCES meetings(id),
    metric_key TEXT NOT NULL,
    score INTEGER NOT NULL CHECK (score BETWEEN 1 AND 5),
    PRIMARY KEY (meeting_id, metric_key)
);
