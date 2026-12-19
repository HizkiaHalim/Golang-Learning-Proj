package handler

import (
	"net/http"
	"rent_a_bike/app/features/authorization/utils/dto"
	"rent_a_bike/common/handler/api"
	"rent_a_bike/common/handler/middleware"
	"strconv"

	"github.com/gin-gonic/gin"
)

func (h *HandlerLoginStruct) ChangeUserDetail(c *gin.Context) {
	var changeReq dto.ChangeDetailRequest

	IdToken, _ := strconv.Atoi(middleware.GetUserID(c))
	changeReq.Id = int64(IdToken)

	err := c.ShouldBindBodyWithJSON(&changeReq)
	if err != nil {
		api.ApiResponse(c, http.StatusBadRequest, "Bad Request", "Request Data Failed", err, nil)
	}

	meta, data := h.UsecaseLogin.ChangeDetail(changeReq)
	if meta.Error != nil {
		api.ApiResponse(c, http.StatusUnauthorized, meta.Title, meta.Message, meta.Error, nil)
		return
	}

	data.Role = middleware.GetUserRole(c)

	api.ApiResponse(c, http.StatusOK, "Success", "User Detail Change Success", nil, data)
}
