BEGIN;
CREATE TABLE chain_scan_cursors (
    chain_id bigint PRIMARY KEY CHECK (chain_id > 0),
    contract_address bytea NOT NULL CHECK (octet_length(contract_address)=20),
    next_block bigint NOT NULL CHECK (next_block >= 0),
    updated_at timestamptz NOT NULL DEFAULT now()
);
COMMIT;
