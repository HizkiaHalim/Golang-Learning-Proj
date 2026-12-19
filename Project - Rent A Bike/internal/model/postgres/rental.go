package postgres

import "time"

type Rentals struct {
	Id         int64     `json:"id" gorm:"column:id;primaryKey;autoIncrement"`
	UserId     int64     `json:"user_id" gorm:"column:user_id;not null"`
	ItemId     int64     `json:"item_id" gorm:"column:item_id;not null"`
	StartDate  time.Time `json:"start_date,omitempty" gorm:"column:start_date"`
	EndDate    time.Time `json:"end_date,omitempty" gorm:"column:end_date"`
	DailyPrice int       `json:"daily_price" gorm:"column:daily_price"`
	TotalPrice int       `json:"total_price" gorm:"column:total_price"`
	CreatedAt  time.Time `json:"created_at" gorm:"column:created_at;autoCreateTime"`
	UpdatedAt  time.Time `json:"updated_at,omitempty" gorm:"column:updated_at"`
	DeletedAt  time.Time `json:"deleted_at,omitempty" gorm:"column:deleted_at"`
	CreatedBy  int64     `json:"created_by,omitempty" gorm:"column:created_by"`
	UpdatedBy  int64     `json:"updated_by,omitempty" gorm:"column:updated_by"`
	DeletedBy  int64     `json:"deleted_by,omitempty" gorm:"column:deleted_by"`
}

func (Rentals) TableName() string {
	return "rentals"
}
