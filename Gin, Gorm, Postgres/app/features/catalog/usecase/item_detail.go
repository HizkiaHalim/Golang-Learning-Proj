package usecase

import (
	dtoFeature "learn_gin_n_gorm/app/features/catalog/utils/dto"
	dtoCommon "learn_gin_n_gorm/common/dto"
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
