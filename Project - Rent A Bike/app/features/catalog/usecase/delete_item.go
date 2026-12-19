package usecase

import (
	"fmt"
	dtoFeature "rent_a_bike/app/features/catalog/utils/dto"
	dtoCommon "rent_a_bike/common/dto"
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
