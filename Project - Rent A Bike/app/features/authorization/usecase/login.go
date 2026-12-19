package usecase

import (
	"fmt"
	dtoFeature "rent_a_bike/app/features/authorization/utils/dto"
	dtoCommon "rent_a_bike/common/dto"
	"rent_a_bike/common/handler/log"
	"rent_a_bike/common/handler/middleware"
	helper_manipulate "rent_a_bike/common/helper/manipulate"
	"strconv"
	"strings"

	"gorm.io/gorm"
)

func (u *UsecaseLoginStruct) Login(req dtoFeature.LoginRequest) (dtoCommon.MetaUsecaseResponse, dtoFeature.LoginResponse) {

	data, err := u.RepositoryPostgreLogin.Login(gorm.Expr("UPPER(username) = ?", strings.ToUpper(req.Username)))
	if err != nil {
		log.Logrus("error", "Someoene tried to log in but failed")
		return dtoCommon.MetaUsecaseResponse{
			Title:   "Failed",
			Message: "Wrong Username or Password",
			Error:   fmt.Errorf("error login : %s", err),
		}, dtoFeature.LoginResponse{}
	}

	passwordCheck := helper_manipulate.BcryptCheck(req.Password, data.Password)
	if !passwordCheck {
		log.Logrus("error", "Someoene tried to log in but failed")
		return dtoCommon.MetaUsecaseResponse{
			Title:   "Failed",
			Message: "Wrong Username or Password",
			Error:   fmt.Errorf("error login : %s", err),
		}, dtoFeature.LoginResponse{}
	}

	token, err := middleware.CreateToken(uint(data.Id), data.Role)
	if err != nil {
		log.Logrus("error", "Token generation failed for successful log in")
		return dtoCommon.MetaUsecaseResponse{
			Title:   "Failed",
			Message: "Token Generation Failed",
			Error:   fmt.Errorf("error login : %s", err),
		}, dtoFeature.LoginResponse{}
	}

	return dtoCommon.MetaUsecaseResponse{
			Title:   "Success",
			Message: "Success",
		}, dtoFeature.LoginResponse{
			Token:  token.Token,
			Role:   data.Role,
			UserId: strconv.Itoa(int(data.Id)),
		}
}
