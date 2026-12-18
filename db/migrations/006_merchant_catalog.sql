BEGIN;

-- Merchant identity and storefront. Approval is an explicit platform action.
CREATE TABLE merchant_profiles (
    account_id uuid PRIMARY KEY REFERENCES accounts(id) ON DELETE CASCADE,
    store_name text NOT NULL CHECK (length(btrim(store_name)) BETWEEN 2 AND 80),
    slug text NOT NULL UNIQUE CHECK (slug ~ '^[a-z0-9]+(-[a-z0-9]+)*$' AND length(slug) BETWEEN 2 AND 80),
    category text NOT NULL CHECK (category IN ('software','development','design','technical','digital_goods','other')),
    description text NOT NULL CHECK (length(btrim(description)) BETWEEN 20 AND 4000),
    public_contact text NOT NULL CHECK (length(btrim(public_contact)) BETWEEN 3 AND 160),
    status text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending','approved','rejected','suspended')),
    review_note text,
    reviewed_by uuid REFERENCES accounts(id),
    reviewed_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CHECK ((status = 'pending' AND reviewed_at IS NULL) OR status <> 'pending')
);
CREATE INDEX merchant_profiles_status_created_idx ON merchant_profiles(status, created_at DESC);

-- Listings store token-denominated integer base units; decimals are resolved
-- from the allow-listed token metadata, never from client-supplied display text.
CREATE TABLE products (
    id uuid PRIMARY KEY,
    merchant_account_id uuid NOT NULL REFERENCES merchant_profiles(account_id) ON DELETE RESTRICT,
    name text NOT NULL CHECK (length(btrim(name)) BETWEEN 2 AND 160),
    slug text NOT NULL CHECK (slug ~ '^[a-z0-9]+(-[a-z0-9]+)*$' AND length(slug) BETWEEN 2 AND 160),
    description text NOT NULL CHECK (length(btrim(description)) BETWEEN 20 AND 10000),
    category text NOT NULL CHECK (category IN ('electronics','virtual_goods','software','development_services','design_services','other')),
    delivery_type text NOT NULL CHECK (delivery_type IN ('digital','service','physical')),
    delivery_terms text NOT NULL CHECK (length(btrim(delivery_terms)) BETWEEN 10 AND 4000),
    chain_id bigint NOT NULL CHECK (chain_id > 0),
    token_address bytea NOT NULL CHECK (octet_length(token_address) = 20),
    price_base_units numeric(78,0) NOT NULL CHECK (price_base_units > 0 AND price_base_units < power(2::numeric,256)),
    status text NOT NULL DEFAULT 'draft' CHECK (status IN ('draft','pending_review','active','paused','rejected','archived')),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (merchant_account_id, slug)
);
CREATE INDEX products_active_category_idx ON products(category, created_at DESC) WHERE status = 'active';
CREATE INDEX products_merchant_status_idx ON products(merchant_account_id, status, updated_at DESC);
CREATE INDEX products_chain_token_idx ON products(chain_id, token_address);

-- Only opaque storage keys belong here. Upload authorization, malware scanning,
-- content validation, and private bucket policy are enforced by the API/storage layer.
CREATE TABLE product_media (
    id uuid PRIMARY KEY,
    product_id uuid NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    storage_key text NOT NULL UNIQUE CHECK (length(storage_key) BETWEEN 8 AND 512),
    content_type text NOT NULL CHECK (content_type IN ('image/jpeg','image/png','image/webp')),
    byte_size bigint NOT NULL CHECK (byte_size > 0 AND byte_size <= 10485760),
    alt_text text NOT NULL CHECK (length(btrim(alt_text)) BETWEEN 1 AND 200),
    position smallint NOT NULL DEFAULT 0 CHECK (position BETWEEN 0 AND 20),
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE(product_id, position)
);
CREATE INDEX product_media_product_idx ON product_media(product_id, position);

COMMIT;
