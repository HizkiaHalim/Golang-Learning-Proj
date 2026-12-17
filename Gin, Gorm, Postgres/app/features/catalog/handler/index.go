package handler

import (
	"learn_gin_n_gorm/app/features/catalog/usecase"

	"github.com/gin-gonic/gin"
)

type HandlerItemInterface interface {
	GetAllItem(c *gin.Context)
	GetItemDetail(c *gin.Context)
	AddItem(c *gin.Context)
	DeleteItem(c *gin.Context)
	UpdateItem(c *gin.Context)
}

type HandlerItemStruct struct {
	UsecaseItem usecase.UsecaseItemInterface
}

func NewHandlerItem(
	UsecaseItem usecase.UsecaseItemInterface,
) HandlerItemInterface {
	return &HandlerItemStruct{
		UsecaseItem: UsecaseItem,
	}
}
