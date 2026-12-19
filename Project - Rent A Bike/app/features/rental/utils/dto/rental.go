package dto

import (
	"rent_a_bike/common/dto"
	"time"
)

type RentalRequest struct {
	UserId    int64     `json:"user_id" validate:"required"`
	ItemId    int64     `json:"item_id" validate:"required"`
	StartDate time.Time `json:"start_date" validate:"required"`
	EndDate   time.Time `json:"end_date" validate:"required"`
	Price     int       `json:"price" validate:"required"`
}

type RentalResponse struct {
	RentalId   int64  `json:"rental_id"`
	Name       string `json:"name"`
	ItemName   string `json:"item_name"`
	DailyPrice int    `json:"daily_price"`
	TotalPrice int    `json:"total_price"`
	RentalDays int    `json:"rental_days"`
}

type RentalPaginatedResponse struct {
	Pagination dto.Pagination   `json:"pagination"`
	List       []RentalResponse `json:"list"`
}
