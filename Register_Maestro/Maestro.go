
package registro_maestro

import (
	"database/sql"
	"log"
	"net/http"

	_ "github.com/denisenkom/go-mssqldb"
	"github.com/gin-gonic/gin"
	"Registros/Configuracion"
)

// Estructura principal del maestro
type Maestro struct {
	Id_Maestro    int    `json:"Id_Maestro"`
	Nombre_Maestro string `json:"Nombre_Maestro"`
	Edad           int    `json:"Edad"`
	Profesion      string `json:"Profesion"`
	Correo         string `json:"Correo"`
	Password       string `json:"Password"`
}

// Configuración de rutas
func SetupRouter(r *gin.Engine) {

	// CREATE (POST)
	r.POST("/RegistroMaestro/maestro", func(c *gin.Context) {
		var maestro Maestro

		if err := c.BindJSON(&maestro); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Datos inválidos"})
			return
		}

		if configuracion.Db == nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "BD no inicializada"})
			return
		}

		_, err := configuracion.Db.Exec(
			`INSERT INTO Registro_Maestro (Nombre_Maestro, Edad, Profesion, Correo, Password)
			 VALUES (@Nombre_Maestro, @Edad, @Profesion, @Correo, @Password)`,
			sql.Named("Nombre_Maestro", maestro.Nombre_Maestro),
			sql.Named("Edad", maestro.Edad),
			sql.Named("Profesion", maestro.Profesion),
			sql.Named("Correo", maestro.Correo),
			sql.Named("Password", maestro.Password),
		)

		if err != nil {
			log.Println("Error en INSERT:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "No se pudo registrar el maestro"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"mensaje": "Maestro registrado con éxito"})
	})

	// READ (GET)
	r.GET("/RegistroMaestro/maestro/:id", func(c *gin.Context) {
		id := c.Param("id")
		var maestro Maestro

		if configuracion.Db == nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "BD no inicializada"})
			return
		}

		err := configuracion.Db.QueryRow(
			`SELECT Id_Maestro, Nombre_Maestro, Edad, Profesion, Correo, Password 
			 FROM Registro_Maestro WHERE Id_Maestro = @Id_Maestro`,
			sql.Named("Id_Maestro", id),
		).Scan(&maestro.Id_Maestro, &maestro.Nombre_Maestro, &maestro.Edad, &maestro.Profesion, &maestro.Correo, &maestro.Password)

		if err != nil {
			if err == sql.ErrNoRows {
				c.JSON(http.StatusNotFound, gin.H{"error": "Maestro no encontrado"})
			} else {
				log.Println("Error en SELECT:", err)
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Error interno del servidor"})
			}
			return
		}

		c.JSON(http.StatusOK, gin.H{"Maestro": maestro})
	})

	// UPDATE (PUT)
	r.PUT("/RegistroMaestro/maestro/:id", func(c *gin.Context) {
		id := c.Param("id")
		var maestro Maestro

		if err := c.BindJSON(&maestro); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Datos inválidos"})
			return
		}

		if configuracion.Db == nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "BD no inicializada"})
			return
		}

		result, err := configuracion.Db.Exec(
			`UPDATE Registro_Maestro
			 SET Nombre_Maestro=@Nombre_Maestro, Edad=@Edad, Profesion=@Profesion, Correo=@Correo, Password=@Password
			 WHERE Id_Maestro=@Id_Maestro`,
			sql.Named("Nombre_Maestro", maestro.Nombre_Maestro),
			sql.Named("Edad", maestro.Edad),
			sql.Named("Profesion", maestro.Profesion),
			sql.Named("Correo", maestro.Correo),
			sql.Named("Password", maestro.Password),
			sql.Named("Id_Maestro", id),
		)

		if err != nil {
			log.Println("Error en UPDATE:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "No se pudo actualizar el maestro"})
			return
		}

		rows, _ := result.RowsAffected()
		if rows == 0 {
			c.JSON(http.StatusNotFound, gin.H{"error": "Maestro no encontrado"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"mensaje": "Maestro actualizado con éxito"})
	})

	// DELETE
	r.DELETE("/RegistroMaestro/maestro/:id", func(c *gin.Context) {
		id := c.Param("id")

		if configuracion.Db == nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "BD no inicializada"})
			return
		}

		result, err := configuracion.Db.Exec(
			`DELETE FROM Registro_Maestro WHERE Id_Maestro=@Id_Maestro`,
			sql.Named("Id_Maestro", id),
		)

		if err != nil {
			log.Println("Error en DELETE:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "No se pudo eliminar el maestro"})
			return
		}

		rows, _ := result.RowsAffected()
		if rows == 0 {
			c.JSON(http.StatusNotFound, gin.H{"error": "Maestro no encontrado"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"mensaje": "Maestro eliminado con éxito"})
	})
}

