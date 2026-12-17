package usecase

import (
	postgreRepo "learn_gin_n_gorm/app/features/catalog/repository/postgres"
	dtoFeature "learn_gin_n_gorm/app/features/catalog/utils/dto"
	"learn_gin_n_gorm/common/dto"
	dtoCommon "learn_gin_n_gorm/common/dto"
)

type UsecaseItemInterface interface {
	AllItem(req dto.Datatable) (meta dtoCommon.MetaUsecaseResponse, res dtoFeature.ItemPaginatedResponse)
	GetDetail(itemId string) (meta dtoCommon.MetaUsecaseResponse, res dtoFeature.ItemResponse)
	AddItem(req dtoFeature.AddItem) (meta dtoCommon.MetaUsecaseResponse, res dtoFeature.ItemResponse)
	DeleteItem(itemId string) (meta dtoCommon.MetaUsecaseResponse, res dtoFeature.ItemResponse)
	UpdateItem(req dtoFeature.UpdateItem) (meta dtoCommon.MetaUsecaseResponse, res dtoFeature.ItemResponse)
}

type UsecaseItemStruct struct {
	RepositoryPostgreItems postgreRepo.RepositoryItemInterface
}

func NewUsecaseItem(RepositoryPostgreItems postgreRepo.RepositoryItemInterface) UsecaseItemInterface {
	return &UsecaseItemStruct{
		RepositoryPostgreItems: RepositoryPostgreItems,
	}
}
