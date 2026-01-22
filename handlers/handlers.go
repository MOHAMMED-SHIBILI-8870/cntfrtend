package handlers

import (
	"cntfrtend/config"
	"cntfrtend/models"
	"cntfrtend/utils"
	"net/http"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

type Authentic struct {
	Name     string `json:"name" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=4"`
}

func Register(c *gin.Context){
	var input Authentic

	if err := c.ShouldBindJSON(&input);err!=nil{
		c.JSON(http.StatusBadRequest,gin.H{
			"err":err.Error(),

		})
		return
	}

	hash,_:=bcrypt.GenerateFromPassword([]byte(input.Password),bcrypt.DefaultCost)

	user:=models.User{Name: input.Name,Email: input.Email,Password:string(hash)}

	config.DB.Create(&user)

	c.JSON(http.StatusCreated,gin.H{
		"msg":"Registered",
	})
}

func Login(c *gin.Context){
	var input Authentic
	var user models.User

	if err := c.ShouldBindJSON(&input);err!=nil{
		c.JSON(http.StatusBadRequest,gin.H{
			"err":err.Error(),

		})
		return
	}

	if err:=config.DB.Where("email = ?",input.Email).First(&user).Error;
	err != nil{
		c.JSON(http.StatusUnauthorized,gin.H{
			"error":"email doesn't match",
		})
		return
	}

	err:=bcrypt.CompareHashAndPassword([]byte(user.Password),[]byte(input.Password))
	if err != nil{
		c.JSON(http.StatusUnauthorized,gin.H{
			"Error":"password doesn't match",
		})
		return
	}

	access,refresh,err := utils.GenerateToken(user.ID,input.Name,input.Email)
	if err != nil{
		c.JSON(http.StatusInternalServerError,gin.H{
			"Error":"invalid credentials",
		})
		return
	}

	config.DB.Model(&user).Update("refresh_token",refresh)

	c.JSON(http.StatusOK,gin.H{
		"access":access,
		"refresh":refresh,
		"msg":"login successfully",
	})
}

func Logout(c *gin.Context) {
	userID, _ := c.Get("user_id")

	result := config.DB.Model(&models.User{}).Where("id = ?", userID).Update("refresh_token", "")

	if result.RowsAffected == 0 {
		c.JSON(400, gin.H{"error": "Logout failed"})
		return
	}

	c.JSON(200, gin.H{
		"message": "Logged out successfully",
	})
}