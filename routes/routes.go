package routes

import (
	"github.com/Rishu-89/go-backend-rest-api-sql-project/middleware"
	"github.com/gin-gonic/gin"
)

func RegisteredRoutes(server *gin.Engine){
	server.GET("/events",getEvents)
	server.GET("/events/:id",getEvent)
	server.POST("/signup",signup)
	server.POST("/login",login)


	authenticated:=server.Group("/")
	authenticated.Use(middleware.Authenticate)
	authenticated.POST("/events",createEvent)
	authenticated.PUT("/events/:id",updateEvent)
	authenticated.DELETE("/events/:id",deleteEvent)
	authenticated.POST("/events/:id/register",registerForEvent)
	authenticated.DELETE("/events/:id/register",cancelRegistration)
}