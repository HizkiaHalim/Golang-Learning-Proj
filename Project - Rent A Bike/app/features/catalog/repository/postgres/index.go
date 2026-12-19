package postgres

import (
	"rent_a_bike/app/features/catalog/utils/dto"
	dtoFeature "rent_a_bike/app/features/catalog/utils/dto"
	dtoCommon "rent_a_bike/common/dto"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type RepositoryItemInterface interface {
	FindAllItem(datatable dtoCommon.Datatable) (res dto.ItemPaginatedResponse, err error)
	FindItem(where clause.Expr) (res dto.ItemResponse, err error)
	AddItem(data dtoFeature.AddItem) (res dto.ItemResponse, err error)
	DeleteItem(itemId int) (err error)
	UpdateItem(data dtoFeature.UpdateItem) (res dto.ItemResponse, err error)
}

type RepositoryItemStruct struct {
	DBUsers *gorm.DB
}

func NewRepositoryItem(dbUser *gorm.DB) RepositoryItemInterface {
	return &RepositoryItemStruct{
		DBUsers: dbUser,
	}
}
