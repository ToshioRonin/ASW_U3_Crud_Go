package handler

import (
	"net/http"
	"strconv"

	"ASW_U3_Crud_Go/pkg/model"
	"ASW_U3_Crud_Go/pkg/repository"

	"github.com/gin-gonic/gin"
)

// ProveedorHandler contiene la lógica de manejo de HTTP.
type ProveedorHandler struct {
	Repo *repository.ProveedorRepository
}

// NewProveedorHandler crea una nueva instancia del handler.
func NewProveedorHandler(repo *repository.ProveedorRepository) *ProveedorHandler {
	return &ProveedorHandler{Repo: repo}
}

// CreateProveedor maneja la creación de un nuevo proveedor (POST /proveedores)
func (h *ProveedorHandler) CreateProveedor(c *gin.Context) {
	var nuevoProveedor model.Proveedor
	if err := c.ShouldBindJSON(&nuevoProveedor); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "JSON inválido: " + err.Error()})
		return
	}

	id, err := h.Repo.CreateProveedor(nuevoProveedor)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al guardar el proveedor"})
		return
	}

	nuevoProveedor.ID = id
	c.JSON(http.StatusCreated, nuevoProveedor)
}

// GetProveedorByID maneja la obtención de un proveedor (GET /proveedores/:id)
func (h *ProveedorHandler) GetProveedorByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID de proveedor inválido"})
		return
	}

	proveedor, err := h.Repo.GetProveedorByID(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al obtener el proveedor"})
		return
	}

	if proveedor.ID == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Proveedor no encontrado"})
		return
	}

	c.JSON(http.StatusOK, proveedor)
}

// GetAllProveedores maneja la obtención de todos (GET /proveedores)
func (h *ProveedorHandler) GetAllProveedores(c *gin.Context) {
	proveedores, err := h.Repo.GetAllProveedores()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al obtener la lista de proveedores"})
		return
	}
	c.JSON(http.StatusOK, proveedores)
}

// UpdateProveedor maneja la actualización (PUT /proveedores/:id)
func (h *ProveedorHandler) UpdateProveedor(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID de proveedor inválido"})
		return
	}

	var proveedorActualizado model.Proveedor
	if err := c.ShouldBindJSON(&proveedorActualizado); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "JSON inválido"})
		return
	}

	// Comprobar si existe antes de actualizar (opcional, pero buena práctica)
	if _, err := h.Repo.GetProveedorByID(id); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Proveedor no encontrado para actualizar"})
		return
	}
	
	err = h.Repo.UpdateProveedor(id, proveedorActualizado)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al actualizar el proveedor"})
		return
	}

	proveedorActualizado.ID = id
	c.JSON(http.StatusOK, proveedorActualizado)
}

// DeleteProveedor maneja la eliminación (DELETE /proveedores/:id)
func (h *ProveedorHandler) DeleteProveedor(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID de proveedor inválido"})
		return
	}

	err = h.Repo.DeleteProveedor(id)
	if err != nil {
		if err.Error() == "sql: no rows in result set" {
			c.JSON(http.StatusNotFound, gin.H{"error": "Proveedor no encontrado para eliminar"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al eliminar el proveedor"})
		return
	}

	c.JSON(http.StatusNoContent, nil) // 204 No Content es común para DELETE exitoso
}