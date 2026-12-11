-- Accounts and sign-in sessions (step 8).

CREATE TABLE users (
    id            bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    -- Stored lower-case (the CHECK enforces it), so UNIQUE also rejects
    -- "Ann@Example.com" when "ann@example.com" exists.
    email         text NOT NULL UNIQUE CHECK (email = lower(email)),
    -- bcrypt output: the algorithm, cost, random salt and hash in one string.
    -- The password itself is never stored.
    password_hash text NOT NULL,
    created_at    timestamptz NOT NULL DEFAULT now()
);

-- One row per signed-in browser. The browser holds a random token in a cookie;
-- only the token's SHA-256 hash is stored here, so someone who reads this table
-- (a leaked backup, say) cannot use the sessions they find.
CREATE TABLE sessions (
    token_hash bytea PRIMARY KEY, -- the primary key's index makes each lookup fast
    -- ON DELETE CASCADE: deleting a user deletes their sessions with them.
    user_id    bigint NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    expires_at timestamptz NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);
