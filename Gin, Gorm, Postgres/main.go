package main

import (
	"fmt"
	"learn_gin_n_gorm/app/route"
	"learn_gin_n_gorm/common/config"
	"learn_gin_n_gorm/common/handler/log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/gin-gonic/gin"
	"github.com/spf13/viper"
)

func init() {
	config.Environment()

	config.SetupOpen([]string{"postgres"})
}

func main() {
	ginEngine := gin.Default()

	ginEngine.GET("/ping", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, "berhasil terkoneksi")
	})

	route.DomainItem(ginEngine)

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
