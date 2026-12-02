-- Period tracking: local calendar start and optional stop dates (YYYY-MM-DD).

CREATE TABLE periods (
    id         INTEGER PRIMARY KEY,
    account_id INTEGER NOT NULL DEFAULT 0,
    start_date TEXT NOT NULL,
    end_date   TEXT,
    notes      TEXT,
    created_at TEXT NOT NULL,
    deleted_at TEXT
);

CREATE INDEX idx_periods_account_start
    ON periods (account_id, start_date DESC, id DESC)
    WHERE deleted_at IS NULL;

CREATE UNIQUE INDEX one_active_period
    ON periods (account_id)
    WHERE end_date IS NULL AND deleted_at IS NULL;
