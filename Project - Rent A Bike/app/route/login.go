package route

import (
	"rent_a_bike/app/features/authorization/handler"
	"rent_a_bike/app/features/authorization/repository/postgres"
	"rent_a_bike/app/features/authorization/usecase"
	"rent_a_bike/common/config/postgre"
	"rent_a_bike/common/handler/middleware"

	redisConn "rent_a_bike/common/config/redis"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type DependencyLogin struct {
	DbUser *gorm.DB
	Redis  *redis.Client
}

func setupLogin() (DependencyLogin, error) {
	return DependencyLogin{
		DbUser: postgre.ClientPostgre,
		Redis:  redisConn.ClientsRedis,
	}, nil
}

func DomainLogin(ginEngine *gin.Engine) {
	dep, err := setupLogin()
	if err != nil {
		panic(err)
	}

	repositoryLogin := postgres.NewRepositoryLogin(dep.DbUser)
	usecaseLogin := usecase.NewUsecaseLogin(repositoryLogin)
	handlerLogin := handler.NewHandlerLogin(usecaseLogin)

	v1 := ginEngine.Group("/rent_a_bike/authorization/v1")

	v1.POST("/login", handlerLogin.Login)
	v1.POST("/register", handlerLogin.Register)

	v1.GET("/log-out", middleware.Exec, handlerLogin.Logout)
	v1.PATCH("/change-username", middleware.Exec, handlerLogin.ChangeUserDetail)
	v1.PATCH("/change-password", middleware.Exec, handlerLogin.ChangePassword)
}
