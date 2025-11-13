 package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"time"

	"ASW_U3_Crud_Go/pkg/handler"
	"ASW_U3_Crud_Go/pkg/repository"

	"github.com/gin-gonic/gin"
	_ "github.com/go-sql-driver/mysql" 
)

func main() {
	// --- 1. Conexión a la Base de Datos ---
	var db *sql.DB
	var err error
	
	// Variables de entorno
	dbHost := os.Getenv("DB_HOST")
	dbPort := os.Getenv("DB_PORT")
	dbUser := os.Getenv("DB_USER")
	dbPassword := os.Getenv("DB_PASSWORD")
	dbName := os.Getenv("DB_NAME")
	
	// Cadena de conexión: [usuario]:[contraseña]@[tcp([host]:[puerto])]/[nombre_db]?charset=utf8mb4&parseTime=True&loc=Local
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local", 
		dbUser, dbPassword, dbHost, dbPort, dbName)

	maxRetries := 10
	for i := 0; i < maxRetries; i++ {
		db, err = sql.Open("mysql", dsn)
		if err != nil {
			log.Printf("Intento %d: Error al abrir la conexión: %v", i+1, err)
			time.Sleep(5 * time.Second)
			continue
		}

		err = db.Ping()
		if err == nil {
			log.Println("Conexión a MySQL exitosa!")
			break
		}
		log.Printf("Intento %d: Error al hacer ping a la DB: %v", i+1, err)
		db.Close()
		time.Sleep(5 * time.Second)

		if i == maxRetries-1 {
			log.Fatalf("No se pudo conectar a la base de datos después de %d intentos: %v", maxRetries, err)
		}
	}
	
	// --- 2. Inicializar y Crear Tabla ---
	if err := createTable(db); err != nil {
		log.Fatalf("Error al crear la tabla 'proveedores': %v", err)
	}

	// --- 3. Configurar Gin y Dependencias ---
	router := gin.Default()
	
	// Inicializar Repositorio y Handler
	repo := repository.NewProveedorRepository(db)
	handler := handler.NewProveedorHandler(repo)

	// --- 4. Definir Rutas (Endpoints CRUD) ---
	v1 := router.Group("/api/v1")
	{
		proveedores := v1.Group("/proveedores")
		{
			// POST /api/v1/proveedores  (Crear)
			proveedores.POST("", handler.CreateProveedor) 
			// GET /api/v1/proveedores/:id (Leer uno)
			proveedores.GET("/:id", handler.GetProveedorByID) 
			// GET /api/v1/proveedores (Leer todos)
			proveedores.GET("", handler.GetAllProveedores) 
			// PUT /api/v1/proveedores/:id (Actualizar)
			proveedores.PUT("/:id", handler.UpdateProveedor) 
			// DELETE /api/v1/proveedores/:id (Eliminar)
			proveedores.DELETE("/:id", handler.DeleteProveedor) 
		}
	}

	// --- 5. Arrancar el Servidor ---
	log.Fatal(router.Run(":8080")) // Gin usa el puerto 8080 por defecto
}

// createTable crea la tabla 'proveedores' si no existe.
func createTable(db *sql.DB) error {
	query := `
	CREATE TABLE IF NOT EXISTS proveedores (
		id INT AUTO_INCREMENT PRIMARY KEY,
		nombre VARCHAR(255) NOT NULL,
		rfc VARCHAR(13) NOT NULL UNIQUE,
		telefono VARCHAR(20),
		direccion VARCHAR(255)
	);`
	_, err := db.Exec(query)
	return err
}
