package routes

import (
	"net/http"

	"github.com/Rishu-89/go-backend-rest-api-sql-project/models"
	"github.com/gin-gonic/gin"
)

func signup(context *gin.Context){
	var user models.User
	err:=context.ShouldBindJSON(&user)

	if err!=nil{
		context.JSON(http.StatusBadRequest,gin.H{
			"message":"could not prase request data.",
		})
		return
	}
	err=user.Save()
	if err!=nil{
		context.JSON(http.StatusInternalServerError,gin.H{"message":"could not create user. Try again later"})
		return
	}
	context.JSON(http.StatusCreated,gin.H{
		"message":"user created",
	})
}