package main

import (
    "api-rest-go/config"
    "api-rest-go/models"
    "api-rest-go/routes"
    "os"

    "github.com/gin-gonic/gin"
    "github.com/joho/godotenv"
)

func main() {

    godotenv.Load()

    config.ConnectDatabase()

    config.DB.AutoMigrate(&models.Category{})

    router := gin.Default()

    routes.SetupRoutes(router)

    port := os.Getenv("APP_PORT")

    router.Run(":" + port)
}