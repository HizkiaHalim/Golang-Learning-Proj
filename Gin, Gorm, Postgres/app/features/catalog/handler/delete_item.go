package handler

import (
	"learn_gin_n_gorm/common/handler/api"
	"net/http"

	"github.com/gin-gonic/gin"
)

func (h *HandlerItemStruct) DeleteItem(c *gin.Context) {

	item_id := c.Query("itemId")

	meta, data := h.UsecaseItem.DeleteItem(item_id)

	// return error if meta.Error != nil
	if meta.Error != nil {
		api.ApiResponse(c, http.StatusUnauthorized, meta.Title, meta.Message, meta.Error, nil)
		return
	}

	// return json to client
	api.ApiResponse(c, http.StatusOK, "Success", "Get Data Success", nil, data)
}
