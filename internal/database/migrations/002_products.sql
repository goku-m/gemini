-- =========================================================
-- Hand-woven Bag Shop (Products Only)
-- FINAL PostgreSQL Schema (Images as JSONB)
-- =========================================================

CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- -----------------------------
-- 1) Categories
-- -----------------------------
CREATE TABLE categories (
  id          UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
  name        TEXT NOT NULL,
  slug        TEXT NOT NULL UNIQUE,
  description TEXT,
  sort_order  INT NOT NULL DEFAULT 0,
  is_active   BOOLEAN NOT NULL DEFAULT TRUE,
  created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Prevent duplicate category names (case-insensitive)
CREATE UNIQUE INDEX uq_categories_name
ON categories (LOWER(name));

-- -----------------------------
-- 2) Products
-- -----------------------------
CREATE TABLE products (
  id            UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
  category_id   UUID REFERENCES categories(id) ON DELETE SET NULL,

  name          TEXT NOT NULL,
  slug          TEXT NOT NULL UNIQUE,
  description   TEXT,

  material      TEXT,   -- raffia, straw, leather trim, etc.
  origin        TEXT,   -- e.g. "Bolgatanga, Ghana"
  care_notes    TEXT,

  -- Images stored as structured JSON
  -- Example:
  -- [
  --   {"url":"https://cdn.site.com/bag1.jpg","alt":"Front view","is_primary":true,"sort_order":1},
  --   {"url":"https://cdn.site.com/bag2.jpg","alt":"Side view","sort_order":2}
  -- ]
  images        JSONB NOT NULL DEFAULT '[]'::jsonb,

  sort_order    INT NOT NULL DEFAULT 0,

  is_active     BOOLEAN NOT NULL DEFAULT TRUE,
  is_featured   BOOLEAN NOT NULL DEFAULT FALSE,

  created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_products_category_id ON products(category_id);
CREATE INDEX idx_products_is_active ON products(is_active);
CREATE INDEX idx_products_is_featured ON products(is_featured);

-- Prevent duplicate product names per category (case-insensitive)
CREATE UNIQUE INDEX uq_products_category_name
ON products (category_id, LOWER(name));

-- Optional: speed up JSON image queries
CREATE INDEX idx_products_images_gin
ON products USING gin (images);

-- -----------------------------
-- 3) Product Variants
--    (price + stock live here)
-- -----------------------------
CREATE TABLE product_variants (
  id              UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
  product_id      UUID NOT NULL REFERENCES products(id) ON DELETE CASCADE,

  sku             TEXT UNIQUE,
  variant_name    TEXT, -- "Default", "Medium / Natural / Leather"

  color           TEXT,
  size            TEXT,
  handle_type     TEXT,

  price_cents     INT NOT NULL CHECK (price_cents >= 0),
  currency        CHAR(3) NOT NULL DEFAULT 'GHS',

  stock_quantity  INT NOT NULL DEFAULT 0 CHECK (stock_quantity >= 0),
  low_stock_at    INT NOT NULL DEFAULT 3 CHECK (low_stock_at >= 0),

  is_active       BOOLEAN NOT NULL DEFAULT TRUE,

  created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at      TIMESTAMPTZ NOT NULL DEFAULT now(),

  -- Prevent duplicate variants for the same product
  UNIQUE (product_id, color, size, handle_type)
);

CREATE INDEX idx_variants_product_id ON product_variants(product_id);
CREATE INDEX idx_variants_is_active ON product_variants(is_active);

-- =========================================================
-- RECOMMENDED USAGE PATTERNS
-- =========================================================

-- 1) Always create ONE default variant per product
-- INSERT INTO product_variants (product_id, variant_name, price_cents, stock_quantity)
-- VALUES ('<product_uuid>', 'Default', 25000, 10);

-- 2) Primary image query example
-- SELECT
--   id,
--   name,
--   (
--     SELECT img->>'url'
--     FROM jsonb_array_elements(images) img
--     WHERE (img->>'is_primary')::boolean IS TRUE
--     LIMIT 1
--   ) AS primary_image
-- FROM products;

-- 3) Fallback primary image (first image if none marked)
-- COALESCE(
--   primary_image,
--   images->0->>'url'
-- )

















