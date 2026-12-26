package api

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var jwtKey []byte
var hashKey []byte
var allowTestToken bool

func hashPassword(pass string) string {
	mac := hmac.New(sha256.New, hashKey)
	// hash.Hash.Write never returns an error.
	mac.Write([]byte(pass))

	return hex.EncodeToString(mac.Sum(nil))
}

func createToken(pass string) (string, error) {
	claims := jwt.MapClaims{
		"password_hash": hashPassword(pass),
		"exp":           time.Now().Add(8 * time.Hour).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	return token.SignedString(jwtKey)
}

func getJWTKey(token *jwt.Token) (any, error) {
	return jwtKey, nil
}

func validateToken(tokenString, pass string) bool {
	options := []jwt.ParserOption{jwt.WithValidMethods([]string{"HS256"})}
	if !allowTestToken {
		options = append(options, jwt.WithExpirationRequired())
	}
	token, err := jwt.Parse(tokenString, getJWTKey, options...)
	if err != nil || token == nil || !token.Valid {
		return false
	}
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return false
	}
	hash, ok := claims["password_hash"].(string)
	if !ok {
		return false
	}

	return hmac.Equal([]byte(hash), []byte(hashPassword(pass)))
}
