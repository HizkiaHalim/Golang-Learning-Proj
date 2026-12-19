package usecase

import (
	postgreRepo "rent_a_bike/app/features/authorization/repository/postgres"
	dtoFeature "rent_a_bike/app/features/authorization/utils/dto"
	dtoCommon "rent_a_bike/common/dto"
)

type UsecaseLoginInterface interface {
	Login(req dtoFeature.LoginRequest) (dtoCommon.MetaUsecaseResponse, dtoFeature.LoginResponse)
	Register(req dtoFeature.RegisterRequest) (dtoCommon.MetaUsecaseResponse, dtoFeature.RegisterResponse)
	ChangeDetail(req dtoFeature.ChangeDetailRequest) (dtoCommon.MetaUsecaseResponse, dtoFeature.RegisterResponse)
	ChangePassword(req dtoFeature.ChangePasswordRequest) (dtoCommon.MetaUsecaseResponse, dtoFeature.RegisterResponse)
	Logout(UserId uint) dtoCommon.MetaUsecaseResponse
}

type UsecaseLoginStruct struct {
	RepositoryPostgreLogin postgreRepo.RepositoryLoginInterface
}

func NewUsecaseLogin(RepositoryPostgreLogin postgreRepo.RepositoryLoginInterface) UsecaseLoginInterface {
	return &UsecaseLoginStruct{
		RepositoryPostgreLogin: RepositoryPostgreLogin,
	}
}
