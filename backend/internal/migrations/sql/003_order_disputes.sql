BEGIN;
CREATE TABLE order_disputes (
 id uuid PRIMARY KEY,
 order_id uuid NOT NULL REFERENCES orders(id),
 opened_by uuid NOT NULL REFERENCES accounts(id),
 reason text NOT NULL CHECK (length(reason) BETWEEN 20 AND 2000),
 evidence_refs jsonb NOT NULL DEFAULT '[]'::jsonb CHECK (jsonb_typeof(evidence_refs)='array'),
 status text NOT NULL DEFAULT 'open' CHECK (status IN ('open','under_review','resolved')),
 created_at timestamptz NOT NULL DEFAULT now(),
 resolved_at timestamptz
);
CREATE INDEX order_disputes_order_idx ON order_disputes(order_id,created_at DESC);
CREATE UNIQUE INDEX order_disputes_one_open_per_order ON order_disputes(order_id) WHERE status IN ('open','under_review');
COMMIT;
