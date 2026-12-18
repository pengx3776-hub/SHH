CREATE TABLE product_review_events (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    product_id uuid NOT NULL REFERENCES products(id),
    reviewer_id uuid NOT NULL REFERENCES accounts(id),
    decision text NOT NULL CHECK (decision IN ('approve','reject')),
    note text NOT NULL CHECK (char_length(note) <= 1000 AND (decision <> 'reject' OR char_length(btrim(note)) > 0)),
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX product_review_events_product_idx ON product_review_events(product_id, id);
