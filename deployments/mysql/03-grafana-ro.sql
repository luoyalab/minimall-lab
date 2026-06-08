-- Read-only user for Grafana MySQL datasource (SELECT-only dashboards).
CREATE USER IF NOT EXISTS 'grafana'@'%' IDENTIFIED BY 'grafana';
GRANT SELECT ON user_db.* TO 'grafana'@'%';
GRANT SELECT ON product_db.* TO 'grafana'@'%';
GRANT SELECT ON inventory_db.* TO 'grafana'@'%';
GRANT SELECT ON order_db.* TO 'grafana'@'%';
GRANT SELECT ON payment_db.* TO 'grafana'@'%';
GRANT SELECT ON read_db.* TO 'grafana'@'%';
GRANT SELECT ON flash_sale_db.* TO 'grafana'@'%';
FLUSH PRIVILEGES;
