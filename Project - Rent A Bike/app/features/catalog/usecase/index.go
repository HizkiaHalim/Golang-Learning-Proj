package usecase

import (
	postgreRepo "rent_a_bike/app/features/catalog/repository/postgres"
	dtoFeature "rent_a_bike/app/features/catalog/utils/dto"
	"rent_a_bike/common/dto"
	dtoCommon "rent_a_bike/common/dto"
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
