package dto

type RegisterRequest struct {
	Name             string `json:"name" validate:"required"`
	Username         string `json:"username" validate:"required"`
	Role             string `json:"role" validate:"required,oneof=admin user"`
	Password         string `json:"password" validate:"required"`
	Confirm_Password string `json:"confirm_password" validate:"required"`
}

type RegisterResponse struct {
	Name     string `json:"name"`
	Username string `json:"username"`
	Role     string `json:"role"`
	UserId   int64  `json:"user_id"`
}
