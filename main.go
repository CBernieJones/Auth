package main

import (
	auth "github.com/CBernieJones/Auth/Auth"
	config "github.com/CBernieJones/Auth/config"
	"github.com/gin-gonic/gin"
)

func main() {

	router := setupRouter()
	router.Run(":8080")
}

func setupRouter() *gin.Engine {
	router := gin.Default()
	_, err := loadConfig()
	if err != nil {
		return nil
	}

	auth.CompleteRouter(router)
	return router
}

func loadConfig() (*config.Config, error) {
	cfg, err := config.LoadConfig(".")
	if err != nil {
		return nil, err
	}
	return &cfg, nil
}
