package routes

import (
	"family-cloud/internal/handlers"
	"family-cloud/internal/config"   // 1. Import your config package
	"family-cloud/internal/middleware"

	"github.com/gin-gonic/gin"
)


func AdminRoutes (r *gin.Engine){

	admin := r.Group("/admin")
	admin.Use(middleware.RequireAuthWithRole("admin"))
	{
		admin.POST("/users",handlers.CreateUser(config.DB))
	}




}