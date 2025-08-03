package main

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	// Inicializar base de datos
	if err := initDB(); err != nil {
		log.Fatal("Error al inicializar la base de datos:", err)
	}
	defer closeDB()

	r := gin.Default()

	// Configurar CORS
	r.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	})

	// Rutas de la API
	api := r.Group("/api")
	{
		api.POST("/register", registerHandler)
		api.POST("/login", loginHandler)
	}

	log.Println("Servidor iniciado en http://localhost:8080")
	r.Run(":8080")
}
