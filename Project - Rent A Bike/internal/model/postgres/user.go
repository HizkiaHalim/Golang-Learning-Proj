package postgres

import "time"

type Users struct {
	Id        int64     `json:"id" gorm:"column:id;primaryKey;autoIncrement"`
	Name      string    `json:"name" gorm:"column:name;type:varchar(255)"`
	Username  string    `json:"username" gorm:"column:username;type:varchar(255)"`
	Role      string    `json:"role" gorm:"column:role;type:varchar(255)"`
	Password  string    `json:"password,omitempty" gorm:"column:password;type:text"`
	CreatedAt time.Time `json:"created_at" gorm:"column:created_at;autoCreateTime"`
	UpdatedAt time.Time `json:"updated_at,omitempty" gorm:"column:updated_at"`
	DeletedAt time.Time `json:"deleted_at,omitempty" gorm:"column:deleted_at"`
	CreatedBy int64     `json:"created_by,omitempty" gorm:"column:created_by"`
	UpdatedBy int64     `json:"updated_by,omitempty" gorm:"column:updated_by"`
	DeletedBy int64     `json:"deleted_by,omitempty" gorm:"column:deleted_by"`
}

func (Users) TableName() string {
	return "users"
}
