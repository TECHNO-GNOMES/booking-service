package user

import (
	"context"
	"errors"
	"time"

	"github.com/nurgal1ev/booking-service/internal/models"
	"github.com/nurgal1ev/booking-service/internal/repository/refresh_token"
	"github.com/nurgal1ev/booking-service/internal/repository/user"
	"github.com/nurgal1ev/booking-service/internal/service/jwt"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type User struct {
	ID        uint
	Avatar    string
	FirstName string
	LastName  string
	Gender    string
	City      string
	Birthday  *time.Time
	Address   string
	Phone     string
	Email     string
	Password  string
	Role      string
}

type UpdateUserRequest struct {
	Avatar    *string
	FirstName *string
	LastName  *string
	Gender    *string
	City      string
	Birthday  *time.Time
	Address   *string
	Phone     *string
	Email     *string
}

type UserService struct {
	userRepo         *user.UserRepo
	refreshTokenRepo *refresh_token.RefreshTokenRepo
	jwtService       *jwt.JWTService
	jwtSecret        string
	db               *gorm.DB
}

func NewUserService(userRepo *user.UserRepo, jwtSecret string, refreshTokenRepo *refresh_token.RefreshTokenRepo, jwtService *jwt.JWTService, db *gorm.DB) *UserService {
	return &UserService{
		userRepo:         userRepo,
		jwtSecret:        jwtSecret,
		refreshTokenRepo: refreshTokenRepo,
		jwtService:       jwtService,
		db:               db,
	}
}

func (s *UserService) Create(ctx context.Context, u *User) (*models.User, error) {
	if err := u.Validate(); err != nil {
		return nil, err
	}

	userEmail, err := s.userRepo.FindByEmail(ctx, u.Email)
	if err != nil {
		return nil, err
	}

	if userEmail != nil {
		return nil, errors.New("user with this email already exists")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(u.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	var user = models.User{
		Email:    u.Email,
		Password: string(hashedPassword),
		Role:     u.Role,
	}

	err = s.userRepo.Create(ctx, &user)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (s *UserService) FindByID(ctx context.Context, id uint) (*models.User, error) {
	if id == 0 {
		return nil, errors.New("invalid id")
	}

	user, err := s.userRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if user == nil {
		return nil, err
	}

	return user, err
}

func (s *UserService) FindByEmail(ctx context.Context, email string) (*models.User, error) {
	if email == "" {
		return nil, errors.New("invalid email")
	}

	user, err := s.userRepo.FindByEmail(ctx, email)
	if err != nil {
		return nil, err
	}

	if user == nil {
		return nil, err
	}

	return user, err
}

func (s *UserService) Login(ctx context.Context, email *string, phone *string, password string) (string, string, error) {
	var user *models.User
	var err error

	if email != nil {
		user, err = s.userRepo.FindByEmail(ctx, *email)
		if err != nil {
			return "", "", err
		}
	} else if phone != nil {
		user, err = s.userRepo.FindByPhone(ctx, *phone)
		if err != nil {
			return "", "", err
		}
	} else {
		return "", "", errors.New("invalid credentials")
	}

	if user == nil {
		return "", "", errors.New("invalid credentials")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return "", "", errors.New("invalid credentials")
	}

	token, err := s.jwtService.GenerateToken(user.ID, user.Email, user.Role)
	if err != nil {
		return "", "", err
	}

	refreshToken, err := s.jwtService.GenerateRefreshToken(user.ID)
	if err != nil {
		return "", "", err
	}

	if err := s.refreshTokenRepo.Create(ctx, s.db, &models.RefreshToken{
		UserID:    user.ID,
		Token:     refreshToken,
		ExpiresAt: time.Now().Add(30 * 24 * time.Hour),
		Revoked:   false,
	}); err != nil {
		return "", "", err
	}

	return token, refreshToken, nil
}

func (s *UserService) Update(ctx context.Context, id uint, req *UpdateUserRequest) (*models.User, error) {
	userID, err := s.userRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if userID == nil {
		return nil, errors.New("user not found")
	}

	if req.Email != nil && *req.Email != userID.Email {
		existing, err := s.userRepo.FindByEmail(ctx, *req.Email)
		if err != nil {
			return nil, err
		}
		if existing != nil {
			return nil, errors.New("email already taken")
		}
	}

	request := &user.UpdateUserRequest{
		Avatar:    req.Avatar,
		FirstName: req.FirstName,
		LastName:  req.LastName,
		Gender:    req.Gender,
		City:      req.City,
		Birthday:  req.Birthday,
		Address:   req.Address,
		Phone:     req.Phone,
		Email:     req.Email,
	}

	err = s.userRepo.Update(ctx, id, request)
	if err != nil {
		return nil, err
	}

	return s.userRepo.FindByID(ctx, id)
}

func (s *UserService) GetProfile(ctx context.Context, userID uint) (*models.User, error) {
	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	if user == nil {
		return nil, errors.New("user not found")
	}

	return user, nil
}
