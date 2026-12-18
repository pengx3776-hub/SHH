BEGIN;
CREATE TABLE auth_challenges (
 nonce text PRIMARY KEY CHECK (length(nonce) = 48),
 domain text NOT NULL,
 uri text NOT NULL,
 address text NOT NULL CHECK (address ~ '^0x[0-9a-f]{40}$'),
 chain_id bigint NOT NULL CHECK (chain_id > 0),
 issued_at timestamptz NOT NULL,
 expires_at timestamptz NOT NULL CHECK (expires_at > issued_at)
);
CREATE INDEX auth_challenges_expiry_idx ON auth_challenges(expires_at);
COMMIT;
-- Expired rows should be periodically deleted; never log challenge nonces.
