package dto

import "github.com/golang-jwt/jwt/v5"

type JwtClaims struct {
	UserID uint   `json:"user_id"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

type TokenEntity struct {
	Id    uint   `json:"id" bson:"id"`
	Role  string `json:"role"`
	Token string `json:"token" bson:"token"`
}
