package dto

import "rent_a_bike/common/dto"

type AddItem struct {
	Name          string        `json:"name" validate:"required"`
	VehicleNumber string        `json:"vehicle_number" validate:"required"`
	Price         int           `json:"price" validate:"required"`
	Description   string        `json:"description" validate:"required"`
	VehicleDetail VehicleDetail `json:"vehicle_detail" validate:"required"`
}

type ItemResponse struct {
	Id            int64         `json:"id"`
	Name          string        `json:"name"`
	VehicleNumber string        `json:"vehicle_number"`
	Price         int           `json:"price"`
	Description   string        `json:"description"`
	VehicleDetail VehicleDetail `json:"vehicle_detail"`
}

type ItemPaginatedResponse struct {
	Pagination dto.Pagination `json:"pagination"`
	List       []ItemResponse `json:"list"`
}

type UpdateItem struct {
	Id            int64         `json:"id" validate:"required"`
	Name          string        `json:"name" validate:"required"`
	VehicleNumber string        `json:"vehicle_number" validate:"required"`
	Price         int           `json:"price" validate:"required"`
	Description   string        `json:"description" validate:"required"`
	VehicleDetail VehicleDetail `json:"vehicle_detail" validate:"required"`
}

type VehicleDetail struct {
	Id            int64  `json:"id"`
	VehicleId     int64  `json:"vehicle_id"`
	BodyNumber    string `json:"body_number"`
	MachineNumber string `json:"machine_number"`
	Color         string `json:"color"`
	CC            int    `json:"cc"`
}
