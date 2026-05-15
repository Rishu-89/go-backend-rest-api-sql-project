package main

import (
	"github.com/Rishu-89/go-backend-rest-api-sql-project/db"
	"github.com/Rishu-89/go-backend-rest-api-sql-project/routes"
	"github.com/gin-gonic/gin"
)

func main(){
	db.InitDB()
	server:=gin.Default()

	routes.RegisteredRoutes(server)

	server.Run(":8080")
}
