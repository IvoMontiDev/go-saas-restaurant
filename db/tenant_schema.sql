-- Demo-safe tenant schema for the showcase.
CREATE TABLE IF NOT EXISTS mesas (
  id_mesa INT PRIMARY KEY AUTO_INCREMENT,
  n_mesa INT NOT NULL UNIQUE,
  estado ENUM('libre', 'ocupada', 'paga') NOT NULL DEFAULT 'libre',
  clave VARCHAR(50) NULL,
  id_mozo INT NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS productos (
  id_producto INT PRIMARY KEY AUTO_INCREMENT,
  nombre VARCHAR(255) NOT NULL,
  precio DECIMAL(10, 2) NOT NULL,
  id_categoria INT NOT NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS pedidos (
  id_pedido INT PRIMARY KEY AUTO_INCREMENT,
  id_cliente INT NULL,
  id_mesa INT NULL,
  id_mozo INT NULL,
  estado ENUM('iniciado', 'pendiente', 'en_cocina', 'listo', 'entregado', 'pago', 'cancelado') NOT NULL DEFAULT 'iniciado',
  fecha_hora TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  tipo_pedido INT NOT NULL DEFAULT 1,
  direccion VARCHAR(500) NULL,
  KEY idx_pedidos_mesa_estado (id_mesa, estado),
  FOREIGN KEY (id_mesa) REFERENCES mesas(id_mesa) ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS detallepedido (
  id_detalle INT PRIMARY KEY AUTO_INCREMENT,
  id_pedido INT NOT NULL,
  id_producto INT NOT NULL,
  cantidad INT NOT NULL DEFAULT 1,
  nuevo BOOLEAN NOT NULL DEFAULT TRUE,
  FOREIGN KEY (id_pedido) REFERENCES pedidos(id_pedido) ON DELETE CASCADE,
  FOREIGN KEY (id_producto) REFERENCES productos(id_producto)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

INSERT INTO mesas (id_mesa, n_mesa, estado, clave)
VALUES (1, 1, 'libre', NULL)
ON DUPLICATE KEY UPDATE estado = VALUES(estado), clave = VALUES(clave);

INSERT INTO productos (id_producto, nombre, precio, id_categoria)
VALUES (1, 'Demo Item', 10.00, 1)
ON DUPLICATE KEY UPDATE nombre = VALUES(nombre), precio = VALUES(precio);
