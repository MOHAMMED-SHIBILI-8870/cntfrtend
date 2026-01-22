package middleware

import (
	"cntfrtend/config"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func AuthMiddleware() gin.HandlerFunc{
	return func(c *gin.Context){
		header:=c.GetHeader("Authorization")

		if header == ""{
			c.JSON(http.StatusUnauthorized,gin.H{
				"error":"enter the header",
			})
			c.Abort()
			return 
		}

		tokenstr :=strings.Replace(header,"Bearer ","",1)

		claims:=jwt.MapClaims{}

		token,err :=jwt.ParseWithClaims(tokenstr,claims,func (t *jwt.Token) (interface{},error) {
			return []byte(config.GetEnv("JWT_ACCESS","access")),nil
			
		})

		if err != nil || !token.Valid{
			c.JSON(http.StatusUnauthorized,gin.H{
				"err":"invalid creadentials",
			})
			c.Abort()
			return 
		}
		c.Set("user_id",uint(claims["user_id"].(float64)))
		c.Set("user_name",claims["user_name"])
		c.Set("user_email",claims["user_email"])
		c.Next()			
		
	}
}