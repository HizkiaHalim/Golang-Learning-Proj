package handler

import (
	"net/http"
	"rent_a_bike/app/features/authorization/utils/dto"
	"rent_a_bike/common/handler/api"

	"github.com/gin-gonic/gin"
)

func (h *HandlerLoginStruct) Register(c *gin.Context) {
	var registerReq dto.RegisterRequest
	err := c.ShouldBindBodyWithJSON(&registerReq)
	if err != nil {
		api.ApiResponse(c, http.StatusBadRequest, "Bad Request", "Request Data Failed", err, nil)
	}

	meta, data := h.UsecaseLogin.Register(registerReq)
	if meta.Error != nil {
		api.ApiResponse(c, http.StatusUnauthorized, meta.Title, meta.Message, meta.Error, nil)
		return
	}

	api.ApiResponse(c, http.StatusOK, "Success", "Register New User Success", nil, data)
}
