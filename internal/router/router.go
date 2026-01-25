package router

import (
	"nyariTempat/internal/handler"
	"nyariTempat/internal/middleware"

	"github.com/gin-gonic/gin"
)

type Handlers struct {
	PlaceHandler *handler.PlaceHandler
	AuthHandler  *handler.AuthHandler
	AdminHandler *handler.AdminHandler
}

func Setup(h *Handlers, jwtSecret string) *gin.Engine {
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

	// API routes
	api := r.Group("/api")
	{
		// Public routes - Categories and Places
		api.GET("/categories", h.PlaceHandler.GetCategories)
		api.GET("/places", h.PlaceHandler.GetPlaces)
		api.GET("/places/search", h.PlaceHandler.SearchPlaces)
		api.GET("/places/nearby", h.PlaceHandler.GetNearbyPlaces)
		api.GET("/places/:slug", h.PlaceHandler.GetPlaceDetail)

		// Auth routes (public)
		auth := api.Group("/auth")
		{
			auth.POST("/login", h.AuthHandler.Login)
		}

		// Admin routes (protected)
		admin := api.Group("/admin")
		admin.Use(middleware.JWTAuthMiddleware(jwtSecret))
		{
			// Places management
			admin.GET("/places", h.AdminHandler.GetAllPlaces)
			admin.GET("/places/:id", h.AdminHandler.GetPlaceByID)
			admin.POST("/places", h.AdminHandler.CreatePlace)
			admin.PUT("/places/:id", h.AdminHandler.UpdatePlace)
			admin.DELETE("/places/:id", h.AdminHandler.DeletePlace)

			// Users management
			admin.GET("/users", h.AdminHandler.GetAllUsers)
			admin.GET("/users/:id", h.AdminHandler.GetUserByID)
			admin.POST("/users", h.AdminHandler.CreateUser)
			admin.PUT("/users/:id", h.AdminHandler.UpdateUser)
			admin.DELETE("/users/:id", h.AdminHandler.DeleteUser)
		}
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
