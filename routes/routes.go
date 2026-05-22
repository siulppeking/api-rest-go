package routes

import (
    "api-rest-go/controllers"

    "github.com/gin-gonic/gin"
)

func SetupRoutes(router *gin.Engine) {

    api := router.Group("/api")

    {
        api.GET("/categories", controllers.GetCategories)
        api.GET("/categories/:id", controllers.GetCategoryById)
        api.POST("/categories", controllers.CreateCategory)
        api.PUT("/categories/:id", controllers.UpdateCategory)
        api.DELETE("/categories/:id", controllers.DeleteCategory)
    }
}