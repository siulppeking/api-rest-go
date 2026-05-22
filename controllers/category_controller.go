package controllers

import (
    "api-rest-go/config"
    "api-rest-go/models"
    "net/http"

    "github.com/gin-gonic/gin"
)

func GetCategories(c *gin.Context) {

    var categories []models.Category

    config.DB.Find(&categories)

    c.JSON(http.StatusOK, categories)
}

func GetCategoryById(c *gin.Context) {

    id := c.Param("id")

    var category models.Category

    result := config.DB.First(&category, id)

    if result.Error != nil {
        c.JSON(http.StatusNotFound, gin.H{
            "message": "Category no encontrada",
        })
        return
    }

    c.JSON(http.StatusOK, category)
}

func CreateCategory(c *gin.Context) {

    var category models.Category

    if err := c.ShouldBindJSON(&category); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{
            "message": err.Error(),
        })
        return
    }

    config.DB.Create(&category)

    c.JSON(http.StatusCreated, category)
}

func UpdateCategory(c *gin.Context) {

    id := c.Param("id")

    var category models.Category

    result := config.DB.First(&category, id)

    if result.Error != nil {
        c.JSON(http.StatusNotFound, gin.H{
            "message": "Category no encontrada",
        })
        return
    }

    var body models.Category

    if err := c.ShouldBindJSON(&body); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{
            "message": err.Error(),
        })
        return
    }

    category.Name = body.Name
    category.Slug = body.Slug
    category.Enabled = body.Enabled

    config.DB.Save(&category)

    c.JSON(http.StatusOK, category)
}

func DeleteCategory(c *gin.Context) {

    id := c.Param("id")

    var category models.Category

    result := config.DB.First(&category, id)

    if result.Error != nil {
        c.JSON(http.StatusNotFound, gin.H{
            "message": "Category no encontrada",
        })
        return
    }

    config.DB.Delete(&category)

    c.JSON(http.StatusOK, gin.H{
        "message": "Category eliminada",
    })
}