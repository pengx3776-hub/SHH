BEGIN;
CREATE TABLE order_delivery_refs (
    order_id uuid PRIMARY KEY REFERENCES orders(id) ON DELETE CASCADE,
    submitted_by uuid NOT NULL REFERENCES accounts(id),
    delivery_ref text NOT NULL CHECK (length(btrim(delivery_ref)) BETWEEN 8 AND 512),
    created_at timestamptz NOT NULL DEFAULT now()
);
COMMIT;
