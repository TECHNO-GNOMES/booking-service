package refresh_token

import (
	"context"
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/nurgal1ev/booking-service/internal/models"
	"github.com/nurgal1ev/booking-service/internal/repository/refresh_token"
	"github.com/nurgal1ev/booking-service/internal/repository/user"
	jwt2 "github.com/nurgal1ev/booking-service/internal/service/jwt"
	"gorm.io/gorm"
)

type RefreshTokenService struct {
	refreshTokenRepo *refresh_token.RefreshTokenRepo
	userRepo         *user.UserRepo
	jwtService       *jwt2.JWTService
	db               *gorm.DB
}

func NewRefreshTokenService(refreshTokenRepo *refresh_token.RefreshTokenRepo, userRepo *user.UserRepo, jwtService *jwt2.JWTService, db *gorm.DB) *RefreshTokenService {
	return &RefreshTokenService{refreshTokenRepo, userRepo, jwtService, db}
}

func (s *RefreshTokenService) Refresh(ctx context.Context, refresh string) (accessToken string, refreshToken string, err error) {
	token, err := s.jwtService.ValidateToken(refresh)
	if err != nil {
		return "", "", err
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return "", "", err
	}

	userIDvalue, ok := claims["user_id"].(float64)
	if !ok || userIDvalue <= 0 || userIDvalue != float64(uint(userIDvalue)) {
		return "", "", errors.New("invalid user id claim")
	}

	userID := uint(userIDvalue)

	claimsType, ok := claims["type"].(string)
	if !ok {
		return "", "", errors.New("invalid token type claim")
	}

	if claimsType != "refresh" {
		return "", "", errors.New("invalid token type")
	}

	findToken, err := s.refreshTokenRepo.FindByToken(ctx, refresh)
	if err != nil {
		return "", "", err
	}

	if findToken == nil {
		return "", "", errors.New("refresh token not found")
	}

	if findToken.Revoked == true {
		return "", "", errors.New("refresh token revoked")
	}

	if findToken.UserID != userID {
		return "", "", errors.New("invalid user id")
	}

	if !time.Now().Before(findToken.ExpiresAt) {
		return "", "", errors.New("refresh token expired")
	}

	user, err := s.userRepo.FindByID(ctx, findToken.UserID)

	if err != nil {
		return "", "", err
	}

	if user == nil {
		return "", "", errors.New("user not found")
	}

	generateAccess, err := s.jwtService.GenerateToken(user.ID, user.Email, user.Role)
	if err != nil {
		return "", "", err
	}

	generateRefresh, err := s.jwtService.GenerateRefreshToken(user.ID)
	if err != nil {
		return "", "", err
	}

	err = s.db.Transaction(func(tx *gorm.DB) error {
		if err := s.refreshTokenRepo.Revoke(ctx, tx, refresh); err != nil {
			return err
		}

		if err := s.refreshTokenRepo.Create(ctx, tx, &models.RefreshToken{
			UserID:    user.ID,
			Token:     generateRefresh,
			ExpiresAt: time.Now().Add(30 * 24 * time.Hour),
			Revoked:   false,
		}); err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		return "", "", err
	}

	return generateAccess, generateRefresh, nil

}
