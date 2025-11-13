package repository

import (
	"database/sql"
	"fmt"
	"log"
	"ASW_U3_Crud_Go/pkg/model"
)

// ProveedorRepository maneja las operaciones de base de datos para Proveedores.
type ProveedorRepository struct {
	DB *sql.DB
}

// NewProveedorRepository crea una nueva instancia del repositorio.
func NewProveedorRepository(db *sql.DB) *ProveedorRepository {
	return &ProveedorRepository{DB: db}
}

// Registrar nuevo proveedor.
func (r *ProveedorRepository) CreateProveedor(p model.Proveedor) (int, error) {
	query := "INSERT INTO proveedores (nombre, rfc, telefono, direccion) VALUES (?, ?, ?, ?)"
	res, err := r.DB.Exec(query, p.Nombre, p.RFC, p.Telefono, p.Direccion)
	if err != nil {
		return 0, fmt.Errorf("error al crear proveedor: %w", err)
	}
	id, _ := res.LastInsertId()
	return int(id), nil
}

// Obtener proveedor por su ID.
func (r *ProveedorRepository) GetProveedorByID(id int) (model.Proveedor, error) {
	var p model.Proveedor
	query := "SELECT id, nombre, rfc, telefono, direccion FROM proveedores WHERE id = ?"
	row := r.DB.QueryRow(query, id)
	err := row.Scan(&p.ID, &p.Nombre, &p.RFC, &p.Telefono, &p.Direccion)
	if err != nil {
		if err == sql.ErrNoRows {
			return p, nil
		}
		return p, fmt.Errorf("error al obtener proveedor: %w", err)
	}
	return p, nil
}

// Obtener todos los proveedores.
func (r *ProveedorRepository) GetAllProveedores() ([]model.Proveedor, error) {
	var proveedores []model.Proveedor
	query := "SELECT id, nombre, rfc, telefono, direccion FROM proveedores"
	rows, err := r.DB.Query(query)
	if err != nil {
		return nil, fmt.Errorf("error al obtener todos los proveedores: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var p model.Proveedor
		if err := rows.Scan(&p.ID, &p.Nombre, &p.RFC, &p.Telefono, &p.Direccion); err != nil {
			log.Printf("Error al escanear fila: %v", err)
			continue
		}
		proveedores = append(proveedores, p)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error en la iteración de filas: %w", err)
	}

	return proveedores, nil
}

// Actualizar los datos de un proveedor.
func (r *ProveedorRepository) UpdateProveedor(id int, p model.Proveedor) error {
	query := "UPDATE proveedores SET nombre = ?, rfc = ?, telefono = ?, direccion = ? WHERE id = ?"
	_, err := r.DB.Exec(query, p.Nombre, p.RFC, p.Telefono, p.Direccion, id)
	if err != nil {
		return fmt.Errorf("error al actualizar proveedor: %w", err)
	}
	return nil
}

// Eliminar un proveedor por su ID.
func (r *ProveedorRepository) DeleteProveedor(id int) error {
	query := "DELETE FROM proveedores WHERE id = ?"
	res, err := r.DB.Exec(query, id)
	if err != nil {
		return fmt.Errorf("error al eliminar proveedor: %w", err)
	}
	rowsAffected, _ := res.RowsAffected()
	if rowsAffected == 0 {
		return sql.ErrNoRows
	}
	return nil
}