package infrastructure

import (
    "time"

    "github.com/golang-jwt/jwt/v5"
)

var ACCESS_SECRET = []byte("access-secret")
var REFRESH_SECRET = []byte("refresh-secret")

func GenerateAccessToken(userID int) (string, error) {
    claims := jwt.MapClaims{
        "user_id": userID,
        "exp":     time.Now().Add(time.Minute * 15).Unix(),
    }

    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    return token.SignedString(ACCESS_SECRET)
}

func GenerateRefreshToken(userID int) (string, error) {
    claims := jwt.MapClaims{
        "user_id": userID,
        "exp":     time.Now().Add(time.Hour * 24 * 7).Unix(),
    }

    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    return token.SignedString(REFRESH_SECRET)
}

func ParseAccessToken(tokenStr string) (*jwt.Token, error) {
    return jwt.Parse(tokenStr, func(token *jwt.Token) (interface{}, error) {
        return ACCESS_SECRET, nil
    })
}

func ParseRefreshToken(tokenStr string) (*jwt.Token, error) {
    return jwt.Parse(tokenStr, func(token *jwt.Token) (interface{}, error) {
        return REFRESH_SECRET, nil
    })
}