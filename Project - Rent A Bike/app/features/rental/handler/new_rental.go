package handler

import (
	"net/http"
	"rent_a_bike/app/features/rental/utils/dto"
	"rent_a_bike/common/handler/api"
	"rent_a_bike/common/handler/middleware"
	"strconv"

	"github.com/gin-gonic/gin"
)

func (h *HandlerRentalStruct) NewRental(c *gin.Context) {
	var req dto.RentalRequest

	IdToken, _ := strconv.Atoi(middleware.GetUserID(c))
	req.UserId = int64(IdToken)

	err := c.ShouldBindBodyWithJSON(&req)
	if err != nil {
		api.ApiResponse(c, http.StatusBadRequest, "Bad Request", "Request Data Failed", err, nil)
	}

	meta, data := h.UsecaseRental.NewRental(req)
	if meta.Error != nil {
		api.ApiResponse(c, http.StatusUnauthorized, meta.Title, meta.Message, meta.Error, nil)
		return
	}

	api.ApiResponse(c, http.StatusOK, "Success", "New Rental Successfully Added", nil, data)
}
