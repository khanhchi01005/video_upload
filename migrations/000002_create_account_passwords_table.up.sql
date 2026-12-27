CREATE TABLE account_passwords (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    of_account_id BIGINT UNSIGNED NOT NULL UNIQUE,
    hashed_password VARCHAR(255) NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT fk_account_passwords_accounts
        FOREIGN KEY (of_account_id)
        REFERENCES accounts(id)
        ON DELETE CASCADE
);