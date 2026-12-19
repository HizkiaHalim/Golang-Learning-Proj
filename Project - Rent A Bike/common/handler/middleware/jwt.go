package middleware

import (
	"errors"
	"strconv"
	"time"

	"rent_a_bike/common/dto"

	"github.com/golang-jwt/jwt/v5"
)

var jwtSecretKey = []byte("p9eG7R9IoaFCHGB3HcikAaCyR5QSraCGXnwcMcA1vGHkSvfrDcMDLhMXwxpZ")

func GenerateToken(userId uint, role string) (string, error) {
	timeNow := time.Now()

	claims := dto.JwtClaims{
		UserID: userId,
		Role:   role,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   strconv.FormatUint(uint64(userId), 10),
			ExpiresAt: jwt.NewNumericDate(timeNow.Add(15 * time.Minute)),
			IssuedAt:  jwt.NewNumericDate(timeNow),
			NotBefore: jwt.NewNumericDate(timeNow),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(jwtSecretKey)
}

func Verify(token string) (response dto.JwtClaims, respError error) {

	claims := dto.JwtClaims{}

	tkn, err := jwt.ParseWithClaims(
		token, &claims,
		func(token *jwt.Token) (interface{}, error) {
			return []byte(jwtSecretKey), nil
		})

	if err != nil {
		respError = err
	} else {
		if tkn.Valid {
			response = claims
		} else {
			respError = errors.New("invalid token")
		}
	}

	return
}
