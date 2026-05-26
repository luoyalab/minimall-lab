-- +goose Up
ALTER TABLE products ADD COLUMN image_object_key VARCHAR(255) NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE products DROP COLUMN image_object_key;
