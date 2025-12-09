package main

import (
    "fmt"
   
    "github.com/gin-gonic/gin"
    "go-app/internal/routes"


)

func main() {
    server := gin.Default()

    // Register all routes
    routes.RegisterAll(server)

    fmt.Println("Server is running on port 6000")
    server.Run(":6000")
}
