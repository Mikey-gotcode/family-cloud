package routes

import (
    "family-cloud/internal/config"
    "family-cloud/internal/handlers"
    "family-cloud/internal/middleware"
    "github.com/gin-gonic/gin"
)

func MediaRoutes(r *gin.Engine) {
    media := r.Group("/api/media")
    
    // Change this to your actual auth middleware when ready
    media.Use(middleware.RequireAuthWithRole("family")) 
    {
        // These now correctly receive the DB and return the Handler
        media.GET("/", handlers.ListMedia(config.DB))
        media.POST("/upload", handlers.UploadMedia(config.DB))
        media.PUT("/:id", handlers.UpdateMedia(config.DB))
        
        // This one is passed directly because it doesn't use the DB factory
        media.GET("/stream", handlers.StreamMedia) 
    }
}