BEGIN;
ALTER TABLE orders ADD COLUMN stock_reserved bigint NOT NULL DEFAULT 0 CHECK (stock_reserved >= 0);
COMMIT;
