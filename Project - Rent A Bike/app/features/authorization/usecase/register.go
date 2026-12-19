package usecase

import (
	"fmt"
	dtoFeature "rent_a_bike/app/features/authorization/utils/dto"
	dtoCommon "rent_a_bike/common/dto"
	helper_manipulate "rent_a_bike/common/helper/manipulate"

	"gorm.io/gorm"
)

func (u *UsecaseLoginStruct) Register(req dtoFeature.RegisterRequest) (meta dtoCommon.MetaUsecaseResponse, res dtoFeature.RegisterResponse) {

	data, _ := u.RepositoryPostgreLogin.Login(gorm.Expr("username = ?", req.Username))
	if data.Id > 0 {
		return dtoCommon.MetaUsecaseResponse{
			Title:   "Failed To Register",
			Message: "Username already exist, please use another username",
			Error:   fmt.Errorf("Username exist"),
		}, res
	}

	if req.Password != req.Confirm_Password {
		return dtoCommon.MetaUsecaseResponse{
			Title:   "Failed To Register",
			Message: "Password and Confirm password doesn't match",
			Error:   fmt.Errorf("Password doesn't match"),
		}, res
	}

	if len(req.Password) <= 8 {
		return dtoCommon.MetaUsecaseResponse{
			Title:   "Failed To Register",
			Message: "Password length must be longer than 8",
			Error:   fmt.Errorf("Password too short"),
		}, res
	}

	cryptPw, _ := helper_manipulate.Bcrypt(req.Password)
	req.Password = cryptPw

	addData, errData := u.RepositoryPostgreLogin.AddUser(req)
	if errData != nil {
		return dtoCommon.MetaUsecaseResponse{
			Title:   "Failed",
			Message: "Failed to register user",
			Error:   errData,
		}, res
	}

	return dtoCommon.MetaUsecaseResponse{
		Title:   "Success",
		Message: "Success",
	}, addData

}
