BEGIN;
CREATE TABLE wallet_sessions (
 token_hash bytea PRIMARY KEY CHECK (octet_length(token_hash)=32),
 wallet_address text NOT NULL CHECK (wallet_address ~ '^0x[0-9a-f]{40}$'),
 chain_id bigint NOT NULL CHECK (chain_id > 0),
 created_at timestamptz NOT NULL DEFAULT now(),
 expires_at timestamptz NOT NULL,
 revoked_at timestamptz,
 CHECK (expires_at > created_at)
);
CREATE INDEX wallet_sessions_expiry_idx ON wallet_sessions(expires_at) WHERE revoked_at IS NULL;
COMMIT;
