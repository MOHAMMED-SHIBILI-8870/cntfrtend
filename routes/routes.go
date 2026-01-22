package routes

import (
	"cntfrtend/handlers"
	"cntfrtend/middleware"

	"github.com/gin-gonic/gin"
)

func Routes(r *gin.Engine){
	r.POST("/register",handlers.Register)
	r.POST("/login",handlers.Login)

	user:=r.Group("/user")

	user.Use(middleware.AuthMiddleware())
	{
		user.GET("/logout")
	}

}