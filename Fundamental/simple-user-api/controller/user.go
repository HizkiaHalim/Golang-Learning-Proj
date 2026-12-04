package controller

import "simple-user-api/dto"

type UserController struct {
	User dto.User
}

var UserVar = UserController{
	User: dto.User{
		ID:      1,
		Name:    "Wawan",
		Email:   "Wawan@gmail.com",
		Address: "Kampung Ayam, no. 5",
	},
}

func (u UserController) GetUsername() string {
	return u.User.Name
}

func (u *UserController) ChangeEmail(email string) string {
	if u.User.Email != email {
		u.User.Email = email

		return u.User.Email
	} else {
		return "Email sudah pernah berubah..."
	}
}

func (u *UserController) AddPushData() string {
	return "Halo, " + u.User.Name + "! Email kamu saat ini: " + u.User.Email + ". Kamu tinggal di: " + u.User.Address
}
