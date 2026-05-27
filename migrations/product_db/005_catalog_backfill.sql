-- +goose Up
-- +goose StatementBegin
INSERT IGNORE INTO spus (spu_id, title, category_id, brand_id, description, status, image_object_key)
SELECT CONCAT('spu-', product_id), name, '', '', '', 'ON_SALE', image_object_key FROM products;

INSERT IGNORE INTO skus (sku_id, spu_id, spec, price, status, image_object_key)
SELECT product_id, CONCAT('spu-', product_id), '默认', price, 'ON_SALE', image_object_key FROM products;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DELETE FROM skus WHERE spu_id IN (SELECT CONCAT('spu-', product_id) FROM products);
DELETE FROM spus WHERE spu_id IN (SELECT CONCAT('spu-', product_id) FROM products);
-- +goose StatementEnd
