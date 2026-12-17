package api

import (
	"fmt"
	"learn_gin_n_gorm/common/dto"
	helper_time "learn_gin_n_gorm/common/helper/time"

	"github.com/gin-gonic/gin"
)

func ApiResponse(ctx *gin.Context, httpCode int, title, message string, err error, data any) {
	errorMessage := ""
	if err != nil {
		fmt.Println("error : ", err)
		errorMessage = err.Error()
	}

	responseApi := dto.ApiResponse{
		Meta: dto.ApiResponseMeta{
			Title:   title,
			Message: message,
			Error:   errorMessage,
			Time:    helper_time.TimeRfc3339(),
		},
		Data: data,
	}

	ctx.AbortWithStatusJSON(httpCode, responseApi)
}
