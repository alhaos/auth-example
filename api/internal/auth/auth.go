package auth

import (
	"auth-example-api/model/dto"
	"github.com/golang-jwt/jwt/v5"
	"time"
)

const (
	tokenDuration = 15
	secret        = "secret"
)

type tokenClaims struct {
	username string
	jwt.RegisteredClaims
}

type Auth struct {
}

func (a *Auth) Token(username string) (string, error) {

	cl := tokenClaims{
		username: username,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    "alhaos",
			Subject:   "alhaos subject",
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Minute * tokenDuration)),
			NotBefore: jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, cl)

	ss, err := token.SignedString([]byte(secret))
	if err != nil {
		return "", err
	}

	return ss, nil
}

func (a *Auth) ValidateToken(ss string) (*dto.User, error) {
	token, err := jwt.ParseWithClaims(ss, &tokenClaims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(secret), nil
	})
	if err != nil {
		return nil, err
	}

	if !token.Valid {
		return nil, nil
	}

	claims, ok := token.Claims.(*tokenClaims)
	if !ok {
		return nil, nil
	}

	return &dto.User{Name: claims.username}, nil
}
