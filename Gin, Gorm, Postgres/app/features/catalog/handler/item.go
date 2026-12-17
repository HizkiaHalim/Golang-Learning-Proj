package handler

import (
	"learn_gin_n_gorm/common/dto"
	"learn_gin_n_gorm/common/handler/api"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func (h *HandlerItemStruct) GetAllItem(c *gin.Context) {

	limit, _ := strconv.Atoi(c.Query("limit"))
	page, _ := strconv.Atoi(c.Query("page"))

	req := dto.Datatable{
		Limit:  int32(limit),
		Page:   int32(page),
		Search: c.Query("search"),
		Order:  c.Query("order"),
		Sort:   c.Query("sort"),
	}

	meta, data := h.UsecaseItem.AllItem(req)

	// return error if meta.Error != nil
	if meta.Error != nil {
		api.ApiResponse(c, http.StatusUnauthorized, meta.Title, meta.Message, meta.Error, nil)
		return
	}

	// return json to client
	api.ApiResponse(c, http.StatusOK, "Success", "Get Data Success", nil, data)
}
