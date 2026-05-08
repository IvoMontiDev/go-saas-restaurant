-- Demo-safe admin schema for the showcase.
CREATE TABLE IF NOT EXISTS tenants (
  id INT PRIMARY KEY AUTO_INCREMENT,
  name VARCHAR(255) NOT NULL,
  db_name VARCHAR(255) NOT NULL UNIQUE,
  active BOOLEAN NOT NULL DEFAULT TRUE,
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

INSERT INTO tenants (id, name, db_name, active)
VALUES (1, 'Demo Restaurant', 'restaurant_tenant_demo', TRUE)
ON DUPLICATE KEY UPDATE name = VALUES(name), db_name = VALUES(db_name), active = VALUES(active);
