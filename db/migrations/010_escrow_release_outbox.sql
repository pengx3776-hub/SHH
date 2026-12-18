BEGIN;
ALTER TABLE orders DROP CONSTRAINT IF EXISTS orders_state_check;
ALTER TABLE orders ADD CONSTRAINT orders_state_check
    CHECK (state IN ('created','payment_authorized','funded','delivered','release_pending','disputed','resolution_pending','released','refunded','cancelled'));

CREATE TABLE escrow_outbox (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    order_id uuid NOT NULL REFERENCES orders(id),
    action text NOT NULL CHECK (action IN ('release','refund')),
    status text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending','processing','submitted','confirmed','failed')),
    attempts integer NOT NULL DEFAULT 0 CHECK (attempts >= 0),
    tx_hash bytea CHECK (tx_hash IS NULL OR octet_length(tx_hash)=32),
    last_error text,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE(order_id, action)
);
CREATE INDEX escrow_outbox_pending_idx ON escrow_outbox(status, created_at) WHERE status IN ('pending','failed');
COMMIT;
