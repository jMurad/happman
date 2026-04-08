CREATE TABLE routings (
    id TEXT PRIMARY KEY,
    uuid TEXT NOT NULL,
    payload BYTEA,
    user_id TEXT NOT NULL,
    name TEXT NOT NULL,
    created_at TIMESTAMP DEFAULT NOW(),

    CONSTRAINT fk_routings_user
        FOREIGN KEY(user_id)
        REFERENCES users(id)
        ON DELETE CASCADE
);
