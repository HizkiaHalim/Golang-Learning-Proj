package handler

import (
	"rent_a_bike/app/features/rental/usecase"

	"github.com/gin-gonic/gin"
)

type HandlerRentalInterface interface {
	NewRental(c *gin.Context)
	GetRentalList(c *gin.Context)
}

type HandlerRentalStruct struct {
	UsecaseRental usecase.UsecaseRentalInterface
}

func NewHandlerRental(
	UsecaseRental usecase.UsecaseRentalInterface,
) HandlerRentalInterface {
	return &HandlerRentalStruct{
		UsecaseRental: UsecaseRental,
	}
}
