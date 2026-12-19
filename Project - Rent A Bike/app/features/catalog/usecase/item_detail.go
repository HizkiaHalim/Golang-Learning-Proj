package usecase

import (
	dtoFeature "rent_a_bike/app/features/catalog/utils/dto"
	dtoCommon "rent_a_bike/common/dto"
	"strconv"

	"gorm.io/gorm"
)

func (u *UsecaseItemStruct) GetDetail(itemId string) (meta dtoCommon.MetaUsecaseResponse, res dtoFeature.ItemResponse) {

	itemIdUse, _ := strconv.Atoi(itemId)

	data, err := u.RepositoryPostgreItems.FindItem(gorm.Expr("id = ?", itemIdUse))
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
