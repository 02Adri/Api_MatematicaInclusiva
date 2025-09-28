package main

import (
	"Registros/Configuracion"
	Register_Maestro "Registros/Register_Maestro"
 Registro_Estudiante "Registros/Registro_Estudiante"
	"fmt"
	"log"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	// Inicializar la base de datos
	configuracion.InitDB()

	// Validar que la base de datos esté lista
	if configuracion.Db == nil {
		log.Fatal("❌ Error crítico: la base de datos no se inicializó correctamente")
	}

	// Configurar Gin en modo release (producción)
	gin.SetMode(gin.ReleaseMode)

	// Crear router sin duplicar logger/recovery
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())

	// Configurar CORS (ejemplo: permitir Ionic o React Native en localhost)
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:8100", "http://localhost:3000"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Content-Type", "Authorization"},
		AllowCredentials: true,
	}))

	// Rutas de Estudiantes
	Registro_Estudiante.SetupRouter(r)

	// Rutas de Maestros
Register_Maestro.SetupRouter(r)

	// Inicializar el servidor
	port := ":8089"
	fmt.Println("✅ Servidor corriendo en http://localhost" + port)
	if err := r.Run(port); err != nil {
		log.Fatalf("❌ Error al inicializar el servidor: %v", err)
	}
}
