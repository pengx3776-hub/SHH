BEGIN;

CREATE TABLE merchant_review_events (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    merchant_account_id uuid NOT NULL REFERENCES merchant_profiles(account_id) ON DELETE RESTRICT,
    reviewer_account_id uuid NOT NULL REFERENCES accounts(id) ON DELETE RESTRICT,
    previous_status text NOT NULL CHECK (previous_status = 'pending'),
    decision text NOT NULL CHECK (decision IN ('approved','rejected')),
    note text,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX merchant_review_events_merchant_idx ON merchant_review_events(merchant_account_id, created_at DESC);
CREATE INDEX merchant_review_events_reviewer_idx ON merchant_review_events(reviewer_account_id, created_at DESC);

COMMIT;
