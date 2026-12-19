package handler

import (
	"net/http"
	"rent_a_bike/common/handler/api"

	"github.com/gin-gonic/gin"
)

func (h *HandlerItemStruct) GetItemDetail(c *gin.Context) {

	item_id := c.Query("itemId")

	meta, data := h.UsecaseItem.GetDetail(item_id)

	if meta.Error != nil {
		api.ApiResponse(c, http.StatusUnauthorized, meta.Title, meta.Message, meta.Error, nil)
		return
	}

	api.ApiResponse(c, http.StatusOK, "Success", "Get Data Success", nil, data)
}
