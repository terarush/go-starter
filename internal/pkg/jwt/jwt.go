package jwt

import (
	"fmt"
	"time"

	gojwt "github.com/golang-jwt/jwt/v5"
)

type JWT interface {
	GenerateToken(data map[string]interface{}) (string, error)
	ValidateToken(token string) (bool, error)
	ParseToken(tokenString string) (map[string]interface{}, error)
}

type JWTImpl struct {
	SignatureKey string
	Expiration   int
}

func NewJWTImpl(signatureKey string, expiration int) JWT {
	return &JWTImpl{SignatureKey: signatureKey, Expiration: expiration}
}

func (j *JWTImpl) GenerateToken(data map[string]interface{}) (string, error) {
	now := time.Now()
	claims := gojwt.MapClaims{
		"iat": now.Unix(),
		"exp": now.Add(time.Duration(j.Expiration) * 24 * time.Hour).Unix(),
	}
	for key, value := range data {
		claims[key] = value
	}

	token := gojwt.NewWithClaims(gojwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(j.SignatureKey))
	if err != nil {
		return "", err
	}
	return tokenString, nil
}

func (j *JWTImpl) keyFunc(token *gojwt.Token) (interface{}, error) {
	if _, ok := token.Method.(*gojwt.SigningMethodHMAC); !ok {
		return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
	}
	return []byte(j.SignatureKey), nil
}

func (j *JWTImpl) ValidateToken(tokenString string) (bool, error) {
	token, err := gojwt.Parse(tokenString, j.keyFunc,
		gojwt.WithValidMethods([]string{"HS256"}),
		gojwt.WithExpirationRequired())
	if err != nil {
		return false, err
	}

	claims, ok := token.Claims.(gojwt.MapClaims)
	if !ok || !token.Valid {
		return false, nil
	}

	exp, ok := claims["exp"].(float64)
	if !ok || time.Now().Unix() > int64(exp) {
		return false, nil
	}

	return true, nil
}

func (j *JWTImpl) ParseToken(tokenString string) (map[string]interface{}, error) {
	token, err := gojwt.Parse(tokenString, j.keyFunc,
		gojwt.WithValidMethods([]string{"HS256"}),
		gojwt.WithExpirationRequired())
	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(gojwt.MapClaims)
	if !ok || !token.Valid {
		return nil, fmt.Errorf("invalid token")
	}

	return claims, nil
}
