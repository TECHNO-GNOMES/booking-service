package refresh_token

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/nurgal1ev/booking-service/internal/repository/refresh_token"
	"github.com/nurgal1ev/booking-service/internal/repository/user"
)

type RefreshTokenService struct {
	refreshTokenRepo *refresh_token.RefreshTokenRepo
	userRepo         *user.UserRepo
	jwtSecret        string
}

func NewRefreshTokenService(refreshTokenRepo *refresh_token.RefreshTokenRepo, userRepo *user.UserRepo, jwtSecret string) *RefreshTokenService {
	return &RefreshTokenService{refreshTokenRepo, userRepo, jwtSecret}
}

func (s *RefreshTokenService) Refresh(ctx context.Context, refresh string) (refreshToken string, accessToken string, err error) {
	token, err := jwt.Parse(refresh, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}

		return s.jwtSecret, nil
	})

	if err != nil || !token.Valid {
		return "", "", err
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return "", "", err
	}

	userID := claims["user_id"].(uint)
	claimsType := claims["type"].(string)

	if claimsType != "refresh" {
		return "", "", err
	}

	findToken, err := s.refreshTokenRepo.FindByToken(ctx, refresh)
	if err != nil {
		return "", "", err
	}

	if findToken.Revoked == true {
		return "", "", err
	}

	if findToken.UserID != userID {
		return "", "", err
	}

	if time.Now().After(findToken.ExpiresAt) {
		return "", "", errors.New("refresh token expired")
	}

	user, err := s.userRepo.FindByID(ctx, findToken.UserID)

	if err != nil {
		return "", "", err
	}

	if user == nil {
		return "", "", errors.New("user not found")
	}
}
