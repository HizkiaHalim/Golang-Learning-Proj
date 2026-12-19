package usecase

import (
	dtoFeature "rent_a_bike/app/features/rental/utils/dto"
	"rent_a_bike/common/dto"
	dtoCommon "rent_a_bike/common/dto"
)

func (u *UsecaseRentalStruct) RentalList(req dto.Datatable) (meta dtoCommon.MetaUsecaseResponse, res dtoFeature.RentalPaginatedResponse) {

	data, err := u.RepositoryPostgreRental.RentalList(req)
	if err != nil {
		return dtoCommon.MetaUsecaseResponse{
			Title:   "Oh no",
			Message: "There is no rental yet",
			Error:   err,
		}, data
	}

	return dtoCommon.MetaUsecaseResponse{
		Title:   "Success",
		Message: "Success",
	}, data
}
