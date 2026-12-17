package usecase

import (
	"fmt"
	dtoFeature "learn_gin_n_gorm/app/features/catalog/utils/dto"
	dtoCommon "learn_gin_n_gorm/common/dto"
	"strings"

	"gorm.io/gorm"
)

func (u *UsecaseItemStruct) UpdateItem(req dtoFeature.UpdateItem) (meta dtoCommon.MetaUsecaseResponse, res dtoFeature.ItemResponse) {

	data, _ := u.RepositoryPostgreItems.FindItem(gorm.Expr("UPPER(name) = ? AND id != ?", strings.ToUpper(req.Name), req.Id))
	if data.Id > 0 {
		return dtoCommon.MetaUsecaseResponse{
			Title:   "Failed To Update",
			Message: "Item name already exist, please use another name",
			Error:   fmt.Errorf("Item name exist"),
		}, res
	}

	updateData, errData := u.RepositoryPostgreItems.UpdateItem(req)
	if errData != nil {
		return dtoCommon.MetaUsecaseResponse{
			Title:   "Failed",
			Message: "Failed to update item",
			Error:   errData,
		}, res
	}

	return dtoCommon.MetaUsecaseResponse{
		Title:   "Success",
		Message: "Success",
	}, updateData
}
