package route

import (
	"rent_a_bike/app/features/rental/handler"
	"rent_a_bike/app/features/rental/repository/postgres"
	"rent_a_bike/app/features/rental/usecase"
	"rent_a_bike/common/config/postgre"
	"rent_a_bike/common/handler/middleware"

	redisConn "rent_a_bike/common/config/redis"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type DependencyRental struct {
	DbUser *gorm.DB
	Redis  *redis.Client
}

func setupRental() (DependencyRental, error) {
	return DependencyRental{
		DbUser: postgre.ClientPostgre,
		Redis:  redisConn.ClientsRedis,
	}, nil
}

func DomainRental(ginEngine *gin.Engine) {
	dep, err := setupRental()
	if err != nil {
		panic(err)
	}

	repositoryRental := postgres.NewRepositoryRental(dep.DbUser)
	usecaseRental := usecase.NewUsecaseRental(repositoryRental)
	handlerRental := handler.NewHandlerRental(usecaseRental)

	v1 := ginEngine.Group("/rent_a_bike/rental/v1")

	v1.POST("/new-rental", middleware.Exec, handlerRental.NewRental)

	v1.GET("/rental-list", middleware.AdminCheck, handlerRental.GetRentalList)
}
