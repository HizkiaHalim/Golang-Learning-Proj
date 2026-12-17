package dto

type StoreCache struct {
	Key     string `json:"key" bson:"key" validate:"required"`
	Value   string `json:"value" bson:"value" validate:"required"`
	Exp     int    `json:"exp" bson:"exp"`
	TypeExp string `json:"type_exp" bson:"type_exp" validate:"required,oneof=hour minute second no"` // hour, minute, second, no
}

type GetCache struct {
	Key   string `json:"key" bson:"key"`
	Value string `json:"value" bson:"value"`
}
