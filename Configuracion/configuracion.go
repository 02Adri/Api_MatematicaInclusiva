package configuracion

import (
	"database/sql"
	"fmt"
	"log"
	//_ "github.com/denisenkom/go-mssqldb"
)

//inicializamos nuestrar base de datos
var Db *sql.DB

//Funcion para conectar la base de datos

func InitDB(){
	var err error 
	connectionString:="server=DESKTOP-58HBMDE;user=sserver;password=root;database=Matematica_Inclusiva"
	Db,err= sql.Open("sqlserver",connectionString)
	if err !=nil{
		log.Fatal("Error al conectarse a la basede datos")

	}
	err= Db.Ping()
	if err!=nil{
		log.Fatal("No se pudo conectar a la base de datos")
	}
	fmt.Println("Conexion exitosa a la base de datos")
}