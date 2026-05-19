package routes

import (
	"net/http"
	"github.com/Rishu-89/go-backend-rest-api-sql-project/models"
	"github.com/Rishu-89/go-backend-rest-api-sql-project/utils"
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


func login(context *gin.Context){
	var user models.User
		err:=context.ShouldBindJSON(&user)
		if err!=nil{
			context.JSON(http.StatusBadRequest,gin.H{
			"message":"could not prase request data.",
		})
		return
		}

			err=user.ValidateCredentials()

			if err!=nil{
				context.JSON(http.StatusUnauthorized,gin.H{
			"message":"could not authenticate user.",
		})
		return
			}

			token,err:=utils.GenarateToken(user.Email,user.ID)

			context.JSON(http.StatusOK,gin.H{"message":"Login sucessfully","token":token})

}


