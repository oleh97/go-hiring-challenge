ALTER TABLE products
ADD COLUMN IF NOT EXISTS category_id INTEGER NULL REFERENCES categories(id);

CREATE INDEX IF NOT EXISTS idx_products_category_id ON products(category_id);
CREATE INDEX IF NOT EXISTS idx_products_price ON products(price);

