BEGIN;
CREATE TABLE accounts (
 id uuid PRIMARY KEY,
 created_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE orders (
 id uuid PRIMARY KEY,
 buyer_id uuid NOT NULL REFERENCES accounts(id),
 seller_id uuid NOT NULL REFERENCES accounts(id),
 chain_id bigint NOT NULL CHECK (chain_id > 0),
 token_address bytea NOT NULL CHECK (octet_length(token_address)=20),
 amount numeric(78,0) NOT NULL CHECK (amount > 0 AND amount < power(2::numeric,256)),
 state text NOT NULL DEFAULT 'created' CHECK (state IN ('created','payment_authorized','funded','delivered','disputed','resolution_pending','released','refunded','cancelled')),
 compliance_hold boolean NOT NULL DEFAULT true,
 version bigint NOT NULL DEFAULT 0 CHECK (version >= 0),
 created_at timestamptz NOT NULL DEFAULT now(),
 CHECK (buyer_id <> seller_id)
);
CREATE INDEX orders_buyer_idx ON orders(buyer_id);
CREATE INDEX orders_seller_idx ON orders(seller_id);
CREATE TABLE chain_events (
 chain_id bigint NOT NULL CHECK (chain_id > 0),
 tx_hash bytea NOT NULL CHECK (octet_length(tx_hash)=32),
 log_index integer NOT NULL CHECK (log_index >= 0),
 block_hash bytea NOT NULL CHECK (octet_length(block_hash)=32),
 order_id uuid REFERENCES orders(id),
 finalized boolean NOT NULL DEFAULT false,
 PRIMARY KEY(chain_id,tx_hash,log_index)
);
CREATE TABLE order_audit (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 order_id uuid NOT NULL REFERENCES orders(id),
 actor_id uuid REFERENCES accounts(id),
 action text NOT NULL,
 old_state text,
 new_state text,
 created_at timestamptz NOT NULL DEFAULT now()
);
COMMIT;
-- Prototype only. Application authorization, transition enforcement, reorg handling and audit permissions are required before use.
