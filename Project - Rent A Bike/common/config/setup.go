package config

import (
	"rent_a_bike/common/config/postgre"
	"rent_a_bike/common/config/redis"
	"rent_a_bike/common/handler/log"

	"github.com/spf13/viper"
)

func Environment() {
	log.Logrus("info", "🚀 starting load environment")

	viper.SetConfigName("config")
	viper.SetConfigType("json")
	viper.AddConfigPath("environment")

	if err := viper.ReadInConfig(); err != nil {
		log.Logrus("error", "   ❌ error load config")
		panic(err)
	}

	log.Logrus("info", "✅ finish load environment")
}

func SetupOpen(connection []string) {
	for _, ls := range connection {
		switch ls {
		case "postgres":
			postgre.Postgre{}.Connect(viper.GetString("database.postgre.url"))
		case "redis":
			redis.Redis{}.Connect(viper.GetString("redis.host"), viper.GetString("redis.password"), viper.GetInt("redis.db"))
		}
	}
}

func SetupClose(connection []string) {
	for _, ls := range connection {
		switch ls {
		case "postgres":
			postgre.Postgre{}.Close()
		}
	}
}
