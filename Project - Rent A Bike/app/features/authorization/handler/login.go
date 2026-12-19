package handler

import (
	"net/http"
	"rent_a_bike/app/features/authorization/utils/dto"
	"rent_a_bike/common/handler/api"

	"github.com/gin-gonic/gin"
)

func (h *HandlerLoginStruct) Login(c *gin.Context) {
	var loginReq dto.LoginRequest
	err := c.ShouldBindBodyWithJSON(&loginReq)
	if err != nil {
		api.ApiResponse(c, http.StatusBadRequest, "Bad Request", "Request Data Failed", err, nil)
	}

	meta, data := h.UsecaseLogin.Login(loginReq)
	if meta.Error != nil {
		api.ApiResponse(c, http.StatusUnauthorized, meta.Title, meta.Message, meta.Error, nil)
		return
	}

	api.ApiResponse(c, http.StatusOK, "Success", "Login Success", nil, data)
}
