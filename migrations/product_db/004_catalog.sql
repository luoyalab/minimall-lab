-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS categories (
  category_id VARCHAR(64) PRIMARY KEY,
  name VARCHAR(128) NOT NULL,
  parent_id VARCHAR(64) NOT NULL DEFAULT '',
  sort_order INT NOT NULL DEFAULT 0,
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  INDEX idx_category_parent (parent_id, sort_order)
);

CREATE TABLE IF NOT EXISTS brands (
  brand_id VARCHAR(64) PRIMARY KEY,
  name VARCHAR(128) NOT NULL,
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS spus (
  spu_id VARCHAR(64) PRIMARY KEY,
  title VARCHAR(256) NOT NULL,
  category_id VARCHAR(64) NOT NULL DEFAULT '',
  brand_id VARCHAR(64) NOT NULL DEFAULT '',
  description TEXT NULL,
  status VARCHAR(32) NOT NULL DEFAULT 'ON_SALE',
  image_object_key VARCHAR(255) NOT NULL DEFAULT '',
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  INDEX idx_spu_category (category_id, status),
  INDEX idx_spu_brand (brand_id, status)
);

CREATE TABLE IF NOT EXISTS skus (
  sku_id VARCHAR(64) PRIMARY KEY,
  spu_id VARCHAR(64) NOT NULL,
  spec VARCHAR(256) NOT NULL DEFAULT '',
  price BIGINT NOT NULL,
  status VARCHAR(32) NOT NULL DEFAULT 'ON_SALE',
  image_object_key VARCHAR(255) NOT NULL DEFAULT '',
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  INDEX idx_sku_spu (spu_id, status),
  CONSTRAINT fk_sku_spu FOREIGN KEY (spu_id) REFERENCES spus(spu_id)
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS skus;
DROP TABLE IF EXISTS spus;
DROP TABLE IF EXISTS brands;
DROP TABLE IF EXISTS categories;
-- +goose StatementEnd
