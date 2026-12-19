package dto

type ChangeDetailRequest struct {
	Id       int64  `json:"id"`
	Name     string `json:"name"`
	Username string `json:"username"`
}

type ChangePasswordRequest struct {
	Id               int64  `json:"id"`
	Current_Password string `json:"current_password"`
	New_Password     string `json:"new_password"`
	Confirm_Password string `json:"confirm_password"`
}
