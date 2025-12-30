package routes

import (
	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine{
	r:=gin.Default()

	AdminRoutes(r)
	MediaRoutes(r)
	




	r.Run(":8080")

	return r
}