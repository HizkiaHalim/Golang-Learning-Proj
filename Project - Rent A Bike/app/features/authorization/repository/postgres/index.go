package postgres

import (
	dtoFeature "rent_a_bike/app/features/authorization/utils/dto"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type RepositoryLoginInterface interface {
	Login(where clause.Expr) (data dtoFeature.UserResponse, err error)
	AddUser(req dtoFeature.RegisterRequest) (data dtoFeature.RegisterResponse, err error)
	UpdateUser(req dtoFeature.ChangeDetailRequest) (data dtoFeature.RegisterResponse, err error)
	UpdatePassword(req dtoFeature.ChangePasswordRequest) (data dtoFeature.RegisterResponse, err error)
}

type RepositoryLoginStruct struct {
	DBUsers *gorm.DB
}

func NewRepositoryLogin(dbUser *gorm.DB) RepositoryLoginInterface {
	return &RepositoryLoginStruct{
		DBUsers: dbUser,
	}
}
