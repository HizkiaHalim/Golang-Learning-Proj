package handler

import (
	"net/http"
	"rent_a_bike/common/dto"
	"rent_a_bike/common/handler/api"
	"strconv"

	"github.com/gin-gonic/gin"
)

func (h *HandlerRentalStruct) GetRentalList(c *gin.Context) {

	limit, _ := strconv.Atoi(c.Query("limit"))
	page, _ := strconv.Atoi(c.Query("page"))

	req := dto.Datatable{
		Limit:  int32(limit),
		Page:   int32(page),
		Search: c.Query("search"),
		Order:  c.Query("order"),
		Sort:   c.Query("sort"),
	}

	meta, data := h.UsecaseRental.RentalList(req)

	// return error if meta.Error != nil
	if meta.Error != nil {
		api.ApiResponse(c, http.StatusUnauthorized, meta.Title, meta.Message, meta.Error, nil)
		return
	}

	// return json to client
	api.ApiResponse(c, http.StatusOK, "Success", "Get Data Success", nil, data)

}
