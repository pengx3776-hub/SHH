BEGIN;
CREATE TABLE account_wallets (
 account_id uuid NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
 wallet_address text NOT NULL CHECK (wallet_address ~ '^0x[0-9a-f]{40}$'),
 chain_id bigint NOT NULL CHECK (chain_id > 0),
 verified_at timestamptz NOT NULL DEFAULT now(),
 PRIMARY KEY(account_id,wallet_address,chain_id),
 UNIQUE(wallet_address,chain_id)
);
CREATE INDEX account_wallets_account_idx ON account_wallets(account_id);
COMMIT;
