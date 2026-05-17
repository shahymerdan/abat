-- Migration 003: align products/variants/images schema with domain

-- products: rename base_price → price, replace status with is_active
ALTER TABLE products RENAME COLUMN base_price TO price;
ALTER TABLE products DROP COLUMN IF EXISTS status;
ALTER TABLE products ADD COLUMN IF NOT EXISTS is_active BOOLEAN NOT NULL DEFAULT true;

-- product_images: add is_primary flag
ALTER TABLE product_images ADD COLUMN IF NOT EXISTS is_primary BOOLEAN NOT NULL DEFAULT false;

-- product_variants: add color_hex, make sku nullable, drop price (not on Variant domain type)
ALTER TABLE product_variants ADD COLUMN IF NOT EXISTS color_hex VARCHAR(20) NOT NULL DEFAULT '';
ALTER TABLE product_variants DROP COLUMN IF EXISTS price;
ALTER TABLE product_variants ALTER COLUMN sku DROP NOT NULL;

-- Re-create sku unique index allowing nulls (NULL != NULL in SQL)
ALTER TABLE product_variants DROP CONSTRAINT IF EXISTS product_variants_sku_key;
CREATE UNIQUE INDEX IF NOT EXISTS idx_variants_sku_unique ON product_variants (sku) WHERE sku IS NOT NULL;
