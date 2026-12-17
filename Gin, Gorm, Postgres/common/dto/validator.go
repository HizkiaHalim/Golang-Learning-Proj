package dto

type IError struct {
	Field string `json:"field" bson:"field"`
	Tag   string `json:"tag" bson:"tag"`
	Value string `json:"value" bson:"value"`
}
