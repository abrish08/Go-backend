package routes

import "github.com/gin-gonic/gin"

func init() {
    RegisterRoute(func(r *gin.Engine) {
        r.GET("/products", func(c *gin.Context) {
            c.JSON(200, gin.H{"message": "products endpoint"})
        })
    })
}
