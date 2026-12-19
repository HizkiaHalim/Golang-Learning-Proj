package postgres

import (
	"time"

	"gorm.io/gorm"
)

type Items struct {
	Id            int64          `json:"id" gorm:"column:id;primaryKey;autoIncrement"`
	Name          string         `json:"name" gorm:"column:name;type:varchar(255)"`
	VehicleNumber string         `json:"vehicle_number" gorm:"column:vehicle_number;type:varchar(255)"`
	Price         int            `json:"price" gorm:"column:price;type:int"`
	Description   string         `json:"description" gorm:"column:description;type:text"`
	VehicleDetail VehicleDetail  `json:"vehicle_detail" gorm:"foreignKey:VehicleId;references:Id;constraint:OnDelete:CASCADE"`
	CreatedAt     time.Time      `json:"created_at" gorm:"column:created_at;autoCreateTime"`
	UpdatedAt     time.Time      `json:"updated_at,omitempty" gorm:"column:updated_at"`
	DeletedAt     gorm.DeletedAt `json:"deleted_at,omitempty" gorm:"column:deleted_at"`
	CreatedBy     int64          `json:"created_by,omitempty" gorm:"column:created_by"`
	UpdatedBy     int64          `json:"updated_by,omitempty" gorm:"column:updated_by"`
	DeletedBy     int64          `json:"deleted_by,omitempty" gorm:"column:deleted_by"`
}

func (Items) TableName() string {
	return "items"
}

type ItemResponse struct {
	Id            int64         `json:"id"`
	Name          string        `json:"name"`
	VehicleNumber string        `json:"vehicle_number"`
	Price         string        `json:"price"`
	Description   string        `json:"description"`
	VehicleDetail VehicleDetail `json:"vehicle_detail"`
}

type VehicleDetail struct {
	Id            int64  `json:"id" gorm:"column:id;primaryKey;autoIncrement"`
	VehicleId     int64  `json:"vehicle_id" gorm:"column:vehicle_id;uniqueIndex;not null"`
	BodyNumber    string `json:"body_number" gorm:"column:body_number"`
	MachineNumber string `json:"machine_number" gorm:"column:machine_number"`
	Color         string `json:"color" gorm:"column:color"`
	CC            int    `json:"cc" gorm:"column:cc"`
}

func (VehicleDetail) TableName() string {
	return "vehicle_details"
}
