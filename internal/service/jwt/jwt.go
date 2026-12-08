package jwt

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type JWTService struct {
	jwtSecret string
}

func NewJWTService(jwtSecret string) *JWTService {
	return &JWTService{jwtSecret: jwtSecret}
}

func generateJWT(userID uint, email string, role string, secret string) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": userID,
		"email":   email,
		"role":    role,
		"type":    "access_token",
		"exp":     time.Now().Add(15 * time.Minute).Unix(),
	})

	return token.SignedString([]byte(secret))
}

func (s *JWTService) GenerateToken(userID uint, email string, role string) (string, error) {
	return generateJWT(userID, email, role, s.jwtSecret)
}

func generateRefreshToken(userID uint, secret string) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": userID,
		"type":    "refresh",
		"exp":     time.Now().Add(30 * 24 * time.Hour).Unix(),
	})

	return token.SignedString([]byte(secret))
}

func (s *JWTService) GenerateRefreshToken(userID uint) (string, error) {
	return generateRefreshToken(userID, s.jwtSecret)
}

func (s *JWTService) ValidateToken(tokenString string) (*jwt.Token, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if token.Method != jwt.SigningMethodHS256 {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}

		return []byte(s.jwtSecret), nil
	},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
	)

	if err != nil {
		return nil, err
	}

	if !token.Valid {
		return nil, errors.New("invalid token")
	}

	return token, nil
}
