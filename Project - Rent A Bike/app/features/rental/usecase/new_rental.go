package usecase

import (
	"fmt"
	dtoFeature "rent_a_bike/app/features/rental/utils/dto"
	dtoCommon "rent_a_bike/common/dto"
	"rent_a_bike/internal/model/postgres"

	"gorm.io/gorm"
)

func (u *UsecaseRentalStruct) NewRental(req dtoFeature.RentalRequest) (meta dtoCommon.MetaUsecaseResponse, res dtoFeature.RentalResponse) {
	data, _ := u.RepositoryPostgreRental.GetRental(gorm.Expr("r.start_date < ? AND r.end_date > ? AND r.item_id = ?", req.EndDate, req.StartDate, req.ItemId))
	if data.RentalId > 0 {
		return dtoCommon.MetaUsecaseResponse{
			Title:   "Failed To Add",
			Message: "Item not available to be rented",
			Error:   fmt.Errorf("Item not available"),
		}, res
	}

	rentalDays := int(req.EndDate.Sub(req.StartDate).Hours() / 24)
	if rentalDays < 1 {
		return dtoCommon.MetaUsecaseResponse{
			Title:   "Failed To Add",
			Message: "Total Rental Days must be > 1",
			Error:   fmt.Errorf("Invalid Rental Days"),
		}, res
	}

	add := postgres.Rentals{
		UserId:     req.UserId,
		ItemId:     req.ItemId,
		StartDate:  req.StartDate,
		EndDate:    req.EndDate,
		DailyPrice: req.Price,
		TotalPrice: rentalDays * req.Price,
	}

	addData, errData := u.RepositoryPostgreRental.AddRental(add)
	if errData != nil {
		return dtoCommon.MetaUsecaseResponse{
			Title:   "Failed",
			Message: "Failed to add rental",
			Error:   errData,
		}, res
	}

	return dtoCommon.MetaUsecaseResponse{
		Title:   "Success",
		Message: "Success",
	}, addData
}
