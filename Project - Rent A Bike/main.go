package main

import (
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"rent_a_bike/app/route"
	"rent_a_bike/common/config"
	"rent_a_bike/common/handler/log"
	"syscall"

	"github.com/gin-gonic/gin"
	"github.com/spf13/viper"
)

func init() {
	config.Environment()

	config.SetupOpen([]string{"postgres", "redis"})
}

func main() {
	ginEngine := gin.Default()

	ginEngine.GET("/ping", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, "berhasil terkoneksi")
	})

	route.DomainItem(ginEngine)
	route.DomainLogin(ginEngine)
	route.DomainRental(ginEngine)

	go func() {
		if err := ginEngine.Run(viper.GetString("server.port")); err != nil {
			log.Logrus("info", fmt.Sprintf("Server stopped: %v", err))
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	config.SetupClose([]string{"postgres"})

	log.Logrus("info", "Database connection closed")
}
