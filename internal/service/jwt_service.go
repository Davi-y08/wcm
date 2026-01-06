package service

import (
	"errors"
	"os"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var jwt_key []byte

func LoadJwtConfig() {
	jwt_key_aux := os.Getenv("JWT_SECRET_KEY")

	if jwt_key_aux == "" {
		panic("JWT_SECRET_KEY não configurada")
	}

	jwt_key = []byte(jwt_key_aux)
}


func GenerateTokenJwt(userID uint) (string, error) {
    claims := jwt.RegisteredClaims{
        Subject:   strconv.FormatUint(uint64(userID), 10),
        Issuer:    "minha-api",
        IssuedAt:  jwt.NewNumericDate(time.Now()),
        ExpiresAt: jwt.NewNumericDate(time.Now().Add(7 * 24 * time.Hour)),
    }

    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

    tokenString, err := token.SignedString(jwt_key)
    if err != nil {
        return "", errors.New("não foi possível gerar o token")
    }

    return tokenString, nil
}
