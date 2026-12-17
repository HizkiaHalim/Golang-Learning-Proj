package dto

import "learn_gin_n_gorm/common/dto"

type AddItem struct {
	Name        string `json:"name" validate:"required"`
	Sku         string `json:"sku" validate:"required"`
	Price       int    `json:"price" validate:"required"`
	Description string `json:"description" validate:"required"`
	Category    string `json:"category" validate:"required"`
}

type ItemResponse struct {
	Id          int64  `json:"id"`
	Name        string `json:"name"`
	Sku         string `json:"sku"`
	Price       int    `json:"price"`
	Description string `json:"description"`
	Category    string `json:"category"`
}

type ItemPaginatedResponse struct {
	Pagination dto.Pagination `json:"pagination"`
	List       []ItemResponse `json:"list"`
}

type UpdateItem struct {
	Id          int64  `json:"id" validate:"required"`
	Name        string `json:"name" validate:"required"`
	Sku         string `json:"sku" validate:"required"`
	Price       int    `json:"price" validate:"required"`
	Description string `json:"description" validate:"required"`
	Category    string `json:"category" validate:"required"`
}
