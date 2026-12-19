package usecase

import (
	"fmt"
	dtoCommon "rent_a_bike/common/dto"
	"rent_a_bike/common/handler/cache"
)

func (u *UsecaseLoginStruct) Logout(UserId uint) (meta dtoCommon.MetaUsecaseResponse) {
	keyCache := fmt.Sprintf("user:auth:%v", UserId)
	_, err := cache.CacheRedis{}.Get(keyCache)
	if err != nil {
		return dtoCommon.MetaUsecaseResponse{
			Title:   "Failed",
			Message: "User already logged out",
			Error:   fmt.Errorf("error logout : %s", err),
		}
	}

	cache.CacheRedis{}.Delete(keyCache)
	return dtoCommon.MetaUsecaseResponse{
		Title:   "Success",
		Message: "User logged out",
	}
}
