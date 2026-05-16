-- Migration 002: add image_url and sort_order to categories
ALTER TABLE categories
  ADD COLUMN IF NOT EXISTS image_url  TEXT,
  ADD COLUMN IF NOT EXISTS sort_order INT NOT NULL DEFAULT 0;

CREATE INDEX IF NOT EXISTS idx_categories_sort ON categories(sort_order, name);
