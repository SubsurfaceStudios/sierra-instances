package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/spf13/viper"
)

func getRouter(config *viper.Viper) *gin.Engine {
	router := gin.Default()

	return router
}

func getServer(config *viper.Viper) (*http.Server, *gin.Engine) {
	router := getRouter(config)

	server := &http.Server{
		Addr:    ":8080", // TODO use config
		Handler: router.Handler(),
	}

	return server, router
}
