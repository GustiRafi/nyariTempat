package router

import (
	"nyariTempat/internal/handler"

	"github.com/gin-gonic/gin"
)

func Setup(placeHandler *handler.PlaceHandler) *gin.Engine {
	r := gin.Default()

	// Enable CORS
	r.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})

	// Health check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// API v1 routes
	api := r.Group("/api/v1")
	{
		// Categories
		api.GET("/categories", placeHandler.GetCategories)

		// Places
		api.GET("/places", placeHandler.GetPlaces)
		api.GET("/places/search", placeHandler.SearchPlaces)
		api.GET("/places/nearby", placeHandler.GetNearbyPlaces)
		api.GET("/places/:slug", placeHandler.GetPlaceDetail)
	}

	// Serve static files from web directory
	r.Static("/css", "./web/css")
	r.Static("/js", "./web/js")
	r.StaticFile("/", "./web/index.html")
	r.StaticFile("/index.html", "./web/index.html")
	r.StaticFile("/detail.html", "./web/detail.html")
	r.StaticFile("/category.html", "./web/category.html")
	r.StaticFile("/nearby.html", "./web/nearby.html")

	return r
}
