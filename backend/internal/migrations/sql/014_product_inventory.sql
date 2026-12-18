BEGIN;
ALTER TABLE products ADD COLUMN stock_available bigint CHECK (stock_available >= 0);
ALTER TABLE orders ADD COLUMN product_id uuid REFERENCES products(id);
CREATE INDEX orders_product_id_idx ON orders(product_id) WHERE product_id IS NOT NULL;
COMMIT;
