package main

import (
	"cntfrtend/config"
	"cntfrtend/models"
	"cntfrtend/routes"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Fatal("Error loading .env file")
	}

	config.ConnectDB()
	config.DB.AutoMigrate(&models.User{})

	r:=gin.Default()

	routes.Routes(r)

	r.Run(":8080")
}
