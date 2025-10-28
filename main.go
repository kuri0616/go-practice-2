package main

import (
	"gin-freemarket/models"

	"github.com/gin-gonic/gin"
)

func main() {
	items := []models.Item{
		{ID: 1, Name: "商品1", Price: 1000, Description: "説明1", SoldOut: true},
		{ID: 2, Name: "商品2", Price: 2000, Description: "説明2", SoldOut: false},
		{ID: 3, Name: "商品3", Price: 3000, Description: "説明3", SoldOut: true},
	}

	router := gin.Default()
	router.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": items[0],
		})
	})
	router.Run("localhost:8080") // デフォルトで0.0.0.0:8080で待機します
}
