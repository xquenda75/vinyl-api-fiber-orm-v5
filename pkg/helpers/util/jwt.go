package util

import (
	"time"
	"vinyl-api/pkg/domain/model"

	"github.com/golang-jwt/jwt/v5"
)

type responseLogin struct {
	Token string `json:"token"`
}

func CretateToken(username string, signedKey string) (model.TokenResponse, error) {

	timeExp := time.Now().Add(time.Hour * 1).Unix()

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"username": username,
		"exp":      timeExp,
	})
	tokenString, err := token.SignedString([]byte(signedKey))

	return model.TokenResponse{
		Token:   tokenString,
		Expires: timeExp,
	}, err
}
