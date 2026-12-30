CREATE TABLE sessions (
    id_hash CHAR(64) CHARACTER SET ascii COLLATE ascii_bin PRIMARY KEY,
    of_account_id BIGINT UNSIGNED NOT NULL,
    expires_at DATETIME NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,

    INDEX idx_sessions_account_expires (of_account_id, expires_at),

    CONSTRAINT fk_sessions_accounts
        FOREIGN KEY (of_account_id)
        REFERENCES accounts(id)
        ON DELETE CASCADE
);