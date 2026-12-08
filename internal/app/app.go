package app

import (
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/nurgal1ev/booking-service/internal/config"
	"github.com/nurgal1ev/booking-service/internal/infrastructure/seaweedfs"
	"github.com/nurgal1ev/booking-service/internal/repository/property"
	"github.com/nurgal1ev/booking-service/internal/repository/refresh_token"
	userRepo "github.com/nurgal1ev/booking-service/internal/repository/user"
	jwt2 "github.com/nurgal1ev/booking-service/internal/service/jwt"
	propertyService "github.com/nurgal1ev/booking-service/internal/service/property"
	userService "github.com/nurgal1ev/booking-service/internal/service/user"
	"github.com/nurgal1ev/booking-service/internal/transport/httpv1"
	propertyHandler "github.com/nurgal1ev/booking-service/internal/transport/httpv1/handler/property"
	userHandler "github.com/nurgal1ev/booking-service/internal/transport/httpv1/handler/user"
	"gorm.io/gorm"

	refreshTokenService "github.com/nurgal1ev/booking-service/internal/service/refresh_token"
)

func InitHandlers(db *gorm.DB, cfg *config.Config, s3Client *s3.Client) httpv1.Handlers {
	filestorage := seaweedfs.NewFileStorage(s3Client, cfg.S3Config.S3Endpoint, cfg.S3Config.S3PublicEndpoint)

	refreshTokenRepository := refresh_token.NewRefreshTokenRepo(db)
	userRepository := userRepo.NewUserRepo(db)

	jwtService := jwt2.NewJWTService(cfg.Auth.Secret)

	userService := userService.NewUserService(userRepository, cfg.Auth.Secret, refreshTokenRepository, jwtService, db)
	refreshService := refreshTokenService.NewRefreshTokenService(refreshTokenRepository, userRepository, jwtService, db)

	userHandler := userHandler.NewUserHandler(userService, filestorage, jwtService, refreshService)

	propertyRepository := property.NewPropertyRepo(db)
	propertyService := propertyService.NewPropertyService(propertyRepository, userRepository)
	propertyHandler := propertyHandler.NewPropertyHandler(propertyService)

	//bookingRepo := bookingRepo.NewBookingRepo(db)
	//bookingService := bookingService.NewBookingService(bookingRepo, unitRepo)
	//bookingHandler := bookingHandler.NewBookingHandler(bookingService)

	return httpv1.Handlers{
		User:     userHandler,
		Property: propertyHandler,
		//Booking:  bookingHandler,
	}
}
