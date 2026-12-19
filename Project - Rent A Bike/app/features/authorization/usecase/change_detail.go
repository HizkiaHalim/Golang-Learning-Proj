package usecase

import (
	"fmt"
	dtoFeature "rent_a_bike/app/features/authorization/utils/dto"
	dtoCommon "rent_a_bike/common/dto"
	"strings"

	"gorm.io/gorm"
)

func (u *UsecaseLoginStruct) ChangeDetail(req dtoFeature.ChangeDetailRequest) (meta dtoCommon.MetaUsecaseResponse, res dtoFeature.RegisterResponse) {

	data, _ := u.RepositoryPostgreLogin.Login(gorm.Expr("UPPER(username) = ? AND id != ?", strings.ToUpper(req.Username), req.Id))
	if data.Id > 0 {
		return dtoCommon.MetaUsecaseResponse{
			Title:   "Failed To Update",
			Message: "Username already exist, please use another username",
			Error:   fmt.Errorf("Username already exist"),
		}, res
	}

	updateData, errData := u.RepositoryPostgreLogin.UpdateUser(req)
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
