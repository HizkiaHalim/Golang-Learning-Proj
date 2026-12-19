package usecase

import (
	"fmt"
	"rent_a_bike/app/features/catalog/utils/dto"
	dtoFeature "rent_a_bike/app/features/catalog/utils/dto"
	dtoCommon "rent_a_bike/common/dto"
	"strings"

	"gorm.io/gorm"
)

func (u *UsecaseItemStruct) AddItem(req dto.AddItem) (meta dtoCommon.MetaUsecaseResponse, res dtoFeature.ItemResponse) {

	data, _ := u.RepositoryPostgreItems.FindItem(gorm.Expr("UPPER(name) = ?", strings.ToUpper(req.Name)))
	if data.Id > 0 {
		return dtoCommon.MetaUsecaseResponse{
			Title:   "Failed To Add",
			Message: "Item name already exist, please use another name",
			Error:   fmt.Errorf("Item name exist"),
		}, res
	}

	addData, errData := u.RepositoryPostgreItems.AddItem(req)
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
	}, addData
}
