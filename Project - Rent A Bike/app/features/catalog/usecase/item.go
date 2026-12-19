package usecase

import (
	dtoFeature "rent_a_bike/app/features/catalog/utils/dto"
	"rent_a_bike/common/dto"
	dtoCommon "rent_a_bike/common/dto"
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
