package postgres

import "time"

type Items struct {
	Id          int64     `json:"id" gorm:"column:id;primaryKey;autoIncrement"`
	Name        string    `json:"name" gorm:"column:name;type:varchar(255)"`
	Sku         string    `json:"sku" gorm:"column:sku;type:varchar(255)"`
	Price       int       `json:"price" gorm:"column:price;type:int"`
	Description string    `json:"description" gorm:"column:description;type:text"`
	Category    string    `json:"category" gorm:"column:category;not null"`
	CreatedAt   time.Time `json:"created_at" gorm:"column:created_at;autoCreateTime"`
	UpdatedAt   time.Time `json:"updated_at,omitempty" gorm:"column:updated_at"`
	DeletedAt   time.Time `json:"deleted_at,omitempty" gorm:"column:deleted_at"`
	CreatedBy   int64     `json:"created_by,omitempty" gorm:"column:created_by"`
	UpdatedBy   int64     `json:"updated_by,omitempty" gorm:"column:updated_by"`
	DeletedBy   int64     `json:"deleted_by,omitempty" gorm:"column:deleted_by"`
}

func (Items) TableName() string {
	return "items"
}

type ItemResponse struct {
	Id          int64  `json:"id"`
	Name        string `json:"name"`
	Sku         string `json:"sku"`
	Price       string `json:"price"`
	Description string `json:"description"`
	Category    string `json:"category"`
}
