package middleware

import (
	"fmt"
	"net/http"
	"strconv"

	"rent_a_bike/common/handler/api"

	"github.com/gin-gonic/gin"
)

func Exec(c *gin.Context) {
	tokenString := c.GetHeader("Authorization")
	if len(tokenString) == 0 {
		api.ApiResponse(c, http.StatusUnauthorized, "User unauthorized", "Token not found", fmt.Errorf("Authorization failed"), nil)
		return
	}

	token, cek := GetToken(tokenString)
	if !cek {
		api.ApiResponse(c, http.StatusUnauthorized, "User unauthorized", "Authorization failed", fmt.Errorf("Authorization failed"), nil)
		return
	}

	tokenEntity, err := TokenVerify(token)
	if err != nil {
		api.ApiResponse(c, http.StatusUnauthorized, "User unauthorized", "Authorization error", err, nil)
		return
	}

	c.Set("user_id", strconv.Itoa(int(tokenEntity.Id)))
	c.Set("user_role", tokenEntity.Role)

	c.Writer.Header().Set("Authorization", "Bearer "+token)
	c.Next()
}

func AdminCheck(c *gin.Context) {
	tokenString := c.GetHeader("Authorization")
	if len(tokenString) == 0 {
		api.ApiResponse(c, http.StatusUnauthorized, "User unauthorized", "Token not found", fmt.Errorf("Authorization failed"), nil)
		return
	}

	token, cek := GetToken(tokenString)
	if !cek {
		api.ApiResponse(c, http.StatusUnauthorized, "User unauthorized", "Authorization failed", fmt.Errorf("Authorization failed"), nil)
		return
	}

	tokenEntity, err := TokenVerify(token)
	if err != nil {
		api.ApiResponse(c, http.StatusUnauthorized, "User unauthorized", "Authorization error", err, nil)
		return
	}

	if tokenEntity.Role != "admin" {
		api.ApiResponse(c, http.StatusUnauthorized, "User must be admin to access", "Authorization error", err, nil)
		return
	}

	c.Set("user_id", strconv.Itoa(int(tokenEntity.Id)))
	c.Set("user_role", tokenEntity.Role)

	c.Writer.Header().Set("Authorization", "Bearer "+token)
	c.Next()

}
