package handler

import (
	"learn_gin_n_gorm/app/features/catalog/utils/dto"
	"learn_gin_n_gorm/common/handler/api"
	"net/http"

	"github.com/gin-gonic/gin"
)

func (h *HandlerItemStruct) UpdateItem(c *gin.Context) {

	var req dto.UpdateItem
	err := c.ShouldBindBodyWithJSON(&req)
	if err != nil {
		api.ApiResponse(c, http.StatusBadRequest, "Bad Request", "Request Data Failed", err, nil)
	}

	meta, data := h.UsecaseItem.UpdateItem(req)

	// return error if meta.Error != nil
	if meta.Error != nil {
		api.ApiResponse(c, http.StatusUnauthorized, meta.Title, meta.Message, meta.Error, nil)
		return
	}

	// return json to client
	api.ApiResponse(c, http.StatusOK, "Success", "Update Item Success", nil, data)

}
