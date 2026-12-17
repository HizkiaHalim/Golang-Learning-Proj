package route

import (
	"learn_gin_n_gorm/app/features/catalog/handler"
	"learn_gin_n_gorm/app/features/catalog/repository/postgres"
	"learn_gin_n_gorm/app/features/catalog/usecase"
	"learn_gin_n_gorm/common/config/postgre"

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

	v1 := ginEngine.Group("/learn_gin_n_gorm/catalog/v1")

	v1.GET("/item-list", handlerItem.GetAllItem)
	v1.GET("/item", handlerItem.GetItemDetail)

	v1.POST("/add-item", handlerItem.AddItem)

	v1.DELETE("/delete-item", handlerItem.DeleteItem)

	v1.PUT("/edit-item", handlerItem.UpdateItem)
}
