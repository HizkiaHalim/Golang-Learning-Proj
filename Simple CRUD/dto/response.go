package dto

type ResponseClient struct {
	Meta Meta `json:"meta"`
	Data any  `json:"data"`
}

type Meta struct {
	Message string `json:"message"`
	Error   error  `json:"error"`
}
