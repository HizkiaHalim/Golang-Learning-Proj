package usecase

import (
	"fmt"
	dtoFeature "learn_gin_n_gorm/app/features/catalog/utils/dto"
	dtoCommon "learn_gin_n_gorm/common/dto"
	"strconv"

	"gorm.io/gorm"
)

func (u *UsecaseItemStruct) DeleteItem(itemId string) (meta dtoCommon.MetaUsecaseResponse, res dtoFeature.ItemResponse) {
	itemIdUse, _ := strconv.Atoi(itemId)

	data, err := u.RepositoryPostgreItems.FindItem(gorm.Expr("id = ?", itemIdUse))
	if err != nil {
		return dtoCommon.MetaUsecaseResponse{
			Title:   "Failed To Delete",
			Message: "Item id cannot be found",
			Error:   fmt.Errorf("Item id doesn't exist"),
		}, res
	}

	errData := u.RepositoryPostgreItems.DeleteItem(itemIdUse)
	if errData != nil {
		return dtoCommon.MetaUsecaseResponse{
			Title:   "Failed",
			Message: "Failed to register item",
			Error:   errData,
		}, res
	}

	return dtoCommon.MetaUsecaseResponse{
		Title:   "Success",
		Message: "Success",
	}, data
}
