package postgres

import (
	"rent_a_bike/app/features/rental/utils/dto"
	dtoFeature "rent_a_bike/app/features/rental/utils/dto"
	dtoCommon "rent_a_bike/common/dto"
	"rent_a_bike/internal/model/postgres"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type RepositoryRentalInterface interface {
	GetRental(where clause.Expr) (data dtoFeature.RentalResponse, err error)
	AddRental(req postgres.Rentals) (data dtoFeature.RentalResponse, err error)
	RentalList(datatable dtoCommon.Datatable) (data dto.RentalPaginatedResponse, err error)
}

type RepositoryRentalStruct struct {
	DBUsers *gorm.DB
}

func NewRepositoryRental(dbUser *gorm.DB) RepositoryRentalInterface {
	return &RepositoryRentalStruct{
		DBUsers: dbUser,
	}
}
