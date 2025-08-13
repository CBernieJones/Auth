package Auth

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

func CompleteRouter(router *gin.Engine) {

	router.GET("/users", getUsers)

	router.GET("/ping", pong)
}

func pong(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "pong",
	})
}

func getUsers(c *gin.Context) {
	fmt.Println("getting users")
	c.JSON(http.StatusOK, gin.H{
		"message": "Users fetched successfully",
	})
}
