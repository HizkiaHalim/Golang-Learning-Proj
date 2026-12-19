package usecase

import (
	postgreRepo "rent_a_bike/app/features/rental/repository/postgres"
	dtoFeature "rent_a_bike/app/features/rental/utils/dto"
	"rent_a_bike/common/dto"
	dtoCommon "rent_a_bike/common/dto"
)

type UsecaseRentalInterface interface {
	NewRental(req dtoFeature.RentalRequest) (dtoCommon.MetaUsecaseResponse, dtoFeature.RentalResponse)
	RentalList(req dto.Datatable) (meta dtoCommon.MetaUsecaseResponse, res dtoFeature.RentalPaginatedResponse)
}

type UsecaseRentalStruct struct {
	RepositoryPostgreRental postgreRepo.RepositoryRentalInterface
}

func NewUsecaseRental(RepositoryPostgreRental postgreRepo.RepositoryRentalInterface) UsecaseRentalInterface {
	return &UsecaseRentalStruct{
		RepositoryPostgreRental: RepositoryPostgreRental,
	}
}
