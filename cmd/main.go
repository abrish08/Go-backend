package main

import (
	"fmt"

	"go-app/config"
	"go-app/internal/routes"
	"go-app/internal/models"

	"github.com/gin-gonic/gin"
)

func main() {
    server := gin.Default()





    // Register all routes
    routes.RegisterAll(server)
config.ConnectDB()



config.DB.AutoMigrate(

    &models.User{},
    &models.Product{},
)

    

    fmt.Println("Server is running on port 6000")
    server.Run(":6000")
}
