package routes

import "github.com/gin-gonic/gin"

func init() {
    RegisterRoute(func(r *gin.Engine) {
        r.GET("/users", func(c *gin.Context) {
            c.JSON(200, gin.H{
                "message": "users endpoint",
            })
        })
    })


   RegisterRoute(func(r *gin.Engine) {
        r.POST("/users", func(c *gin.Context) {
            c.JSON(200, gin.H{
                "message": "users  Creation endpoint",
            })
        })
    })


}
