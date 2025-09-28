
package registro_estudiante

import (
	"database/sql"
	"log"
	"net/http"

	_ "github.com/denisenkom/go-mssqldb"
	"github.com/gin-gonic/gin"
	"Registros/Configuracion"
)

// Estructura principal del estudiante
type Estudiante struct {
	Nombre_Estudiante   string `json:"Nombre_Estudiante"`
	Edad                int    `json:"Edad"`
	Codigo_Estudiante   string `json:"Codigo_Estudiante"`
	Proceso_Resultados  int    `json:"Proceso_Resultados"`
}

// Configuración de rutas
func SetupRouter(r *gin.Engine) {

	// CREATE (POST)
	r.POST("/RegistroEstudiante/estudiante", func(c *gin.Context) {
		var estudiante Estudiante

		if err := c.BindJSON(&estudiante); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Datos inválidos"})
			return
		}

		if configuracion.Db == nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "BD no inicializada"})
			return
		}

		_, err := configuracion.Db.Exec(
			`INSERT INTO Registro_Estudiante (Nombre_Estudiante, Edad, codigo_Estudiante, proceso_Resultados)
			 VALUES (@Nombre_Estudiante, @Edad, @Codigo_Estudiante, @Proceso_Resultados)`,
			sql.Named("Nombre_Estudiante", estudiante.Nombre_Estudiante),
			sql.Named("Edad", estudiante.Edad),
			sql.Named("Codigo_Estudiante", estudiante.Codigo_Estudiante),
			sql.Named("Proceso_Resultados", estudiante.Proceso_Resultados),
		)

		if err != nil {
			log.Println("Error en INSERT:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "No se pudo registrar el estudiante"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"mensaje": "Estudiante registrado con éxito"})
	})

	// READ (GET)
	r.GET("/RegistroEstudiante/estudiante/:codigo", func(c *gin.Context) {
		codigo := c.Param("codigo")
		var estudiante Estudiante

		if configuracion.Db == nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "BD no inicializada"})
			return
		}

		err := configuracion.Db.QueryRow(
			`SELECT Nombre_Estudiante, Edad, codigo_Estudiante, proceso_Resultados 
			 FROM Registro_Estudiante WHERE codigo_Estudiante = @Codigo_Estudiante`,
			sql.Named("Codigo_Estudiante", codigo),
		).Scan(&estudiante.Nombre_Estudiante, &estudiante.Edad, &estudiante.Codigo_Estudiante, &estudiante.Proceso_Resultados)

		if err != nil {
			if err == sql.ErrNoRows {
				c.JSON(http.StatusNotFound, gin.H{"error": "Estudiante no encontrado"})
			} else {
				log.Println("Error en SELECT:", err)
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Error interno del servidor"})
			}
			return
		}

		c.JSON(http.StatusOK, gin.H{"Estudiante": estudiante})
	})

	// UPDATE (PUT)
	r.PUT("/RegistroEstudiante/estudiante/:codigo", func(c *gin.Context) {
		codigo := c.Param("codigo")
		var estudiante Estudiante

		if err := c.BindJSON(&estudiante); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Datos inválidos"})
			return
		}

		if configuracion.Db == nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "BD no inicializada"})
			return
		}

		result, err := configuracion.Db.Exec(
			`UPDATE Registro_Estudiante
			 SET Nombre_Estudiante=@Nombre_Estudiante, Edad=@Edad, proceso_Resultados=@Proceso_Resultados
			 WHERE codigo_Estudiante=@Codigo_Estudiante`,
			sql.Named("Nombre_Estudiante", estudiante.Nombre_Estudiante),
			sql.Named("Edad", estudiante.Edad),
			sql.Named("Proceso_Resultados", estudiante.Proceso_Resultados),
			sql.Named("Codigo_Estudiante", codigo),
		)

		if err != nil {
			log.Println("Error en UPDATE:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "No se pudo actualizar el estudiante"})
			return
		}

		rows, _ := result.RowsAffected()
		if rows == 0 {
			c.JSON(http.StatusNotFound, gin.H{"error": "Estudiante no encontrado"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"mensaje": "Estudiante actualizado con éxito"})
	})

	// DELETE
	r.DELETE("/RegistroEstudiante/estudiante/:codigo", func(c *gin.Context) {
		codigo := c.Param("codigo")

		if configuracion.Db == nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "BD no inicializada"})
			return
		}

		result, err := configuracion.Db.Exec(
			`DELETE FROM Registro_Estudiante WHERE codigo_Estudiante=@Codigo_Estudiante`,
			sql.Named("Codigo_Estudiante", codigo),
		)

		if err != nil {
			log.Println("Error en DELETE:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "No se pudo eliminar el estudiante"})
			return
		}

		rows, _ := result.RowsAffected()
		if rows == 0 {
			c.JSON(http.StatusNotFound, gin.H{"error": "Estudiante no encontrado"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"mensaje": "Estudiante eliminado con éxito"})
	})
}

