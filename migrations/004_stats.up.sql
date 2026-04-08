CREATE TABLE stats (
    id TEXT PRIMARY KEY,
    user_id TEXT PRIMARY KEY,
    uplink BIGINT NOT NULL DEFAULT 0,
    downlink BIGINT NOT NULL DEFAULT 0,
    updated_at TIMESTAMP DEFAULT NOW(),

    CONSTRAINT fk_stats_user
        FOREIGN KEY (user_id)
        REFERENCES users(id)
        ON DELETE CASCADE
);