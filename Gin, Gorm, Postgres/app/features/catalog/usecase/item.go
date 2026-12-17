package usecase

import (
	dtoFeature "learn_gin_n_gorm/app/features/catalog/utils/dto"
	"learn_gin_n_gorm/common/dto"
	dtoCommon "learn_gin_n_gorm/common/dto"
)

func (u *UsecaseItemStruct) AllItem(req dto.Datatable) (meta dtoCommon.MetaUsecaseResponse, res dtoFeature.ItemPaginatedResponse) {

	data, err := u.RepositoryPostgreItems.FindAllItem(req)
	if err != nil {
		return dtoCommon.MetaUsecaseResponse{
			Title:   "Oh no",
			Message: "Item list is empty",
			Error:   err,
		}, data
	}

	return dtoCommon.MetaUsecaseResponse{
		Title:   "Success",
		Message: "Success",
	}, data
}
