
CREATE TABLE IF NOT EXISTS proveedores (
    id INT AUTO_INCREMENT PRIMARY KEY,
    nombre VARCHAR(255) NOT NULL,
    rfc VARCHAR(13) UNIQUE NOT NULL,
    telefono VARCHAR(15),
    direccion VARCHAR(255)
);

INSERT INTO proveedores (nombre, rfc, telefono, direccion) VALUES
('Tech Solutions', 'TSL190101XYZ', '5511223344', 'Calle Prueba #12'),
('Logística Rápida', 'LRAP881212ABC', '5598765432', 'Avenida Central #300');