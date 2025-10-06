package router

import (
	"github.com/gin-gonic/gin"
)

func Initialize() {
	// Initialize the router
	router := gin.Default()

	//Routes
	Routes(router)

	//Run the server
	router.Run()
}
