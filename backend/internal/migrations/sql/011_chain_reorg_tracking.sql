BEGIN;
ALTER TABLE chain_events ADD COLUMN block_number bigint CHECK (block_number IS NULL OR block_number >= 0);
ALTER TABLE chain_events ADD COLUMN canonical boolean NOT NULL DEFAULT true;
ALTER TABLE chain_events ADD COLUMN finalized_at timestamptz;
CREATE INDEX chain_events_block_idx ON chain_events(chain_id, block_number) WHERE canonical=true;
CREATE TABLE chain_reorg_incidents (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    chain_id bigint NOT NULL CHECK (chain_id > 0),
    tx_hash bytea NOT NULL CHECK (octet_length(tx_hash)=32),
    log_index integer NOT NULL CHECK (log_index >= 0),
    order_id uuid REFERENCES orders(id),
    old_block_hash bytea NOT NULL CHECK (octet_length(old_block_hash)=32),
    detected_at timestamptz NOT NULL DEFAULT now(),
    resolution_status text NOT NULL DEFAULT 'open' CHECK (resolution_status IN ('open','reviewing','resolved'))
);
COMMIT;
