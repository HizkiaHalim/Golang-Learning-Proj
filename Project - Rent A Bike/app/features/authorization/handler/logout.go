package handler

import (
	"net/http"
	"rent_a_bike/common/handler/api"
	"rent_a_bike/common/handler/middleware"
	"strconv"

	"github.com/gin-gonic/gin"
)

func (h *HandlerLoginStruct) Logout(c *gin.Context) {
	userId, _ := strconv.Atoi(middleware.GetUserID(c))

	meta := h.UsecaseLogin.Logout(uint(userId))
	if meta.Error != nil {
		api.ApiResponse(c, http.StatusUnauthorized, meta.Title, meta.Message, meta.Error, nil)
		return
	}

	api.ApiResponse(c, http.StatusOK, "Success", "User logged out", nil, nil)
}
