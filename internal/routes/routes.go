package routes

import "github.com/gin-gonic/gin"

// RouteFunc defines the signature for a route registration function
type RouteFunc func(*gin.Engine)

var routeRegistry []RouteFunc

func registerRoute(rf RouteFunc) {
    routeRegistry = append(routeRegistry, rf)
}

func RegisterRoute(rf RouteFunc) {
    registerRoute(rf)
}

func RegisterAll(r *gin.Engine) {
    for _, route := range routeRegistry {
        route(r)
    }
}
