package routes

import (
	"family-cloud/internal/config" // Uncommented
	"family-cloud/internal/handlers"
	"family-cloud/internal/middleware"

	"github.com/gin-gonic/gin"
)

func UserRoutes(r *gin.Engine) {
	// Authentication Group (Public)
	auth := r.Group("/auth")
	{
		// Pass config.DB to the factory functions
		auth.POST("/signup", handlers.SignupUser(config.DB))
		auth.POST("/login", handlers.LoginUser(config.DB))
	}

	// User Settings Group (Protected)
	protected := r.Group("/api")
	protected.Use(middleware.RequireAuthWithRole("family_member")) 
	{
		protected.PATCH("/profile", handlers.UpdateUserDetails(config.DB))
		protected.GET("/profile", handlers.GetMyProfile(config.DB))
		protected.PUT("/change-password", handlers.ChangePassword(config.DB))
	}
}