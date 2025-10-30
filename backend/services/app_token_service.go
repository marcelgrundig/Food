package services

import (
	"errors"
	"math/rand"
	"strconv"
	"time"

	"github.com/marcelgrundig/Food/models"
	"gorm.io/gorm"
)

type AppTokenService struct {
	db *gorm.DB
}

func NewAppTokenService(db *gorm.DB) *AppTokenService {
	return &AppTokenService{db: db}
}

func (appTokenService *AppTokenService) getToken() int {
	rand.New(rand.NewSource(time.Now().UnixNano()))

	return rand.Intn(99999-10000+1) + 10000
}

func (appTokenService *AppTokenService) GenerateResetPasswordToken(user models.UserModel) (*models.AppTokenModel, error) {
	tokenCreated := models.AppTokenModel{
		TargetId:  user.ID,
		Type:      "reset_password",
		Token:     strconv.Itoa(appTokenService.getToken()),
		Used:      false,
		ExpiresAt: time.Now().Add(time.Hour * 24),
	}
	result := appTokenService.db.Create(&tokenCreated)
	if result.Error != nil {
		return nil, result.Error
	}
	return &tokenCreated, nil
}

func (appTokenService *AppTokenService) ValidateResetPassswordToken(user models.UserModel, token string) (*models.AppTokenModel, error) {
	var retrievedToken models.AppTokenModel
	result := appTokenService.db.Where(&models.AppTokenModel{
		TargetId: user.ID,
		Type:     "reset_password",
		Token:    token,
	}).First(&retrievedToken)

	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, errors.New("invalid passwort reset token")
		}
		return nil, result.Error
	}

	if retrievedToken.Used {
		return nil, errors.New("passwort reset token has already been used")
	}

	if retrievedToken.ExpiresAt.Before(time.Now()) {
		return nil, errors.New("passwort reset token expired, please re-iniate forgot password")
	}

	return &retrievedToken, nil
}

func (appTokenService *AppTokenService) InvalidateToken(user_id uint, appToken models.AppTokenModel) {
	appTokenService.db.Model(&models.AppTokenModel{}).Where("target_id = ? AND token = ?", user_id, appToken.Token).Update("used", true)
}
