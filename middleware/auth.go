package middleware

import (
	"net/http"
	"github.com/Rishu-89/go-backend-rest-api-sql-project/utils"
	"github.com/gin-gonic/gin"
	
)

func Authenticate(context *gin.Context) {
	token:=context.Request.Header.Get("Authorization")
	if token==""{
		context.AbortWithStatusJSON(http.StatusUnauthorized,gin.H{"message":"Not Authorized"})
		return
	}
	uId,err:=utils.VerifyToken(token)

	if err !=nil{
		context.AbortWithStatusJSON(http.StatusUnauthorized,gin.H{"message":"Not Authorized"})
		return
	}

	context.Set("uId",uId)
	context.Next()
}