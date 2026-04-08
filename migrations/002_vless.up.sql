CREATE TABLE vless (
    id TEXT PRIMARY KEY,
    user_id TEXT NOT NULL,
    uuid TEXT NOT NULL,
    payload BYTEA,
    created_at TIMESTAMP DEFAULT NOW(),

    CONSTRAINT fk_vless_user
        FOREIGN KEY (user_id)
        REFERENCES users(id)
        ON DELETE CASCADE
);

