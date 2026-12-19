package usecase

import (
	"fmt"
	dtoFeature "rent_a_bike/app/features/authorization/utils/dto"
	dtoCommon "rent_a_bike/common/dto"
	"rent_a_bike/common/handler/log"
	helper_manipulate "rent_a_bike/common/helper/manipulate"

	"gorm.io/gorm"
)

func (u *UsecaseLoginStruct) ChangePassword(req dtoFeature.ChangePasswordRequest) (meta dtoCommon.MetaUsecaseResponse, res dtoFeature.RegisterResponse) {

	data, err := u.RepositoryPostgreLogin.Login(gorm.Expr("id = ?", req.Id))
	if err != nil {
		return dtoCommon.MetaUsecaseResponse{
			Title:   "Failed To Update",
			Message: "User cannot be found",
			Error:   fmt.Errorf("User cannot be found"),
		}, res
	}

	checkPw := helper_manipulate.BcryptCheck(req.Current_Password, data.Password)
	if !checkPw {
		msg := fmt.Sprintf("User with ID %d tried to change their password with an incorrect current password", req.Id)

		log.Logrus("warning", msg)
		return dtoCommon.MetaUsecaseResponse{
			Title:   "Failed",
			Message: "Wrong Current Password",
			Error:   fmt.Errorf("Error password : %s", err),
		}, res
	}

	if req.New_Password != req.Confirm_Password {
		return dtoCommon.MetaUsecaseResponse{
			Title:   "Failed",
			Message: "New Password and Confirm Password doesn't match",
			Error:   fmt.Errorf("Error password : %s", err),
		}, res
	}

	newPw, _ := helper_manipulate.Bcrypt(req.New_Password)
	req.New_Password = newPw

	updateData, errData := u.RepositoryPostgreLogin.UpdatePassword(req)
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
