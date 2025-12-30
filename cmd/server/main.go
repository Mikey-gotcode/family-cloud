package main

import (
	"log"
	"net/http"

	"family-cloud/internal/config"
	//"ma3_tracker/internal/logger"
	"family-cloud/internal/middleware"
	"family-cloud/internal/routes"

	"github.com/gin-gonic/gin"
//ginlog "github.com/gin-contrib/logger"
)


func main() {
	// Initialize structured logging to file
	//logger.Setup()

	// Connect to the database
	config.InitDB()

	// Setup Gin router
	r := routes.SetupRouter()

	// Recovery middleware
	r.Use(gin.Recovery())
	

	    // Request logging middleware
   // r.Use(ginlog.SetLogger())

    // Wrap with CORS
	handler := middleware.EnableCORS(r)

	log.Println("🚀 Server running at :8080")
	log.Fatal(http.ListenAndServe("0.0.0.0:8080", handler))
}