CREATE TABLE IF NOT EXISTS daily_checkins (
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    period_date DATE NOT NULL,
    reward DECIMAL(20, 8) NOT NULL CHECK (reward > 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (user_id, period_date)
);
