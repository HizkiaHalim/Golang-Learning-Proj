package route

import (
	"rent_a_bike/app/features/catalog/handler"
	"rent_a_bike/app/features/catalog/repository/postgres"
	"rent_a_bike/app/features/catalog/usecase"
	"rent_a_bike/common/config/postgre"
	"rent_a_bike/common/handler/middleware"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type DependencyItem struct {
	DbUser *gorm.DB
}

func setupItem() (DependencyItem, error) {
	return DependencyItem{
		DbUser: postgre.ClientPostgre,
	}, nil
}

func DomainItem(ginEngine *gin.Engine) {
	dep, err := setupItem()
	if err != nil {
		panic(err)
	}

	repositoryItem := postgres.NewRepositoryItem(dep.DbUser)
	usecaseItem := usecase.NewUsecaseItem(repositoryItem)
	handlerItem := handler.NewHandlerItem(usecaseItem)

	v1 := ginEngine.Group("/rent_a_bike/catalog/v1")

	v1.GET("/item-list", handlerItem.GetAllItem)
	v1.GET("/item", handlerItem.GetItemDetail)

	//admin only route
	v1.POST("/add-item", middleware.AdminCheck, handlerItem.AddItem)
	v1.DELETE("/delete-item", middleware.AdminCheck, handlerItem.DeleteItem)
	v1.PUT("/edit-item", middleware.AdminCheck, handlerItem.UpdateItem)
}
