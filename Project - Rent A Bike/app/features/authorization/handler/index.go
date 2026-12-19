package handler

import (
	"rent_a_bike/app/features/authorization/usecase"

	"github.com/gin-gonic/gin"
)

type HandlerLoginInterface interface {
	Login(c *gin.Context)
	Register(c *gin.Context)
	ChangeUserDetail(c *gin.Context)
	ChangePassword(c *gin.Context)
	Logout(c *gin.Context)
}

type HandlerLoginStruct struct {
	UsecaseLogin usecase.UsecaseLoginInterface
}

func NewHandlerLogin(
	UsecaseLogin usecase.UsecaseLoginInterface,
) HandlerLoginInterface {
	return &HandlerLoginStruct{
		UsecaseLogin: UsecaseLogin,
	}
}
