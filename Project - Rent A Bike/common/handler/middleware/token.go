package middleware

import (
	"encoding/json"
	"errors"
	"fmt"

	"rent_a_bike/common/dto"
	"rent_a_bike/common/handler/cache"

	"github.com/gin-gonic/gin"
)

func GetToken(token string) (string, bool) {
	tokenString := token
	if tokenString == "" {
		return "", false
	}
	tokenString = tokenString[len("Bearer "):]

	if len(tokenString) > 2 {
		return tokenString, true
	}
	return "", false
}

func CreateToken(userId uint, role string) (res dto.TokenEntity, err error) {

	token, errToken := GenerateToken(userId, role)
	if errToken != nil {
		err = errToken
		return
	}

	dataStoreCache := dto.TokenEntity{
		Id:    userId,
		Role:  role,
		Token: token,
	}
	dataVal, _ := json.Marshal(dataStoreCache)

	keyCache := fmt.Sprintf("user:auth:%v", userId)
	resp, errRedis := cache.CacheRedis{}.Store(dto.StoreCache{
		Key:     keyCache,
		Value:   string(dataVal),
		Exp:     5,
		TypeExp: "minute",
	})

	if resp {
		return dataStoreCache, nil
	}
	return dto.TokenEntity{}, errRedis

}

func TokenVerify(token string) (res dto.TokenEntity, err error) {

	jwtResponse, errVerify := Verify(token)
	if errVerify != nil {
		err = errVerify
		return
	}

	userId := jwtResponse.UserID

	keyCache := fmt.Sprintf("user:auth:%v", userId)
	data, err := cache.CacheRedis{}.Get(keyCache)
	if err != nil {
		err = errors.New("User already logged out")
		return
	}

	var dataToken dto.TokenEntity
	json.Unmarshal([]byte(data), &dataToken)
	if dataToken.Token != token {
		err = errors.New("Token mismatch")
		return
	}
	return dataToken, nil
}

func GetUserID(c *gin.Context) string {
	if v, ok := c.Get("user_id"); ok {
		if id, okCast := v.(string); okCast {
			return id
		}
	}
	return ""
}

func GetUserRole(c *gin.Context) string {
	if v, ok := c.Get("user_role"); ok {
		if id, okCast := v.(string); okCast {
			return id
		}
	}
	return ""
}
