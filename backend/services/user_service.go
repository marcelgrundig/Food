package services

import (
	"errors"
	"fmt"

	"github.com/marcelgrundig/Food/models"
	"github.com/marcelgrundig/Food/requests"
	"github.com/marcelgrundig/Food/shared"
	"gorm.io/gorm"
)

type UserService struct {
	DB *gorm.DB
}

func NewUserService(db *gorm.DB) *UserService {
	return &UserService{DB: db}
}

func (userService *UserService) RegisterUser(userRequest requests.RegisterUserRequest) (*models.UserModel, error) {

	// Hash the password
	hashedPassword, err := shared.HashPassword(userRequest.Password)
	if err != nil {
		fmt.Println(err)
		return nil, errors.New("user registration failed: error hashing password")
	}

	// Create the user model
	createdUser := models.UserModel{
		FirstName: &userRequest.FirstName,
		LastName:  &userRequest.LastName,
		Email:     userRequest.Email,
		Password:  hashedPassword,
	}

	// Insert the new user into the database
	result := userService.DB.Create(&createdUser)
	if result.Error != nil {
		fmt.Println(result.Error)
		return nil, errors.New("registration failed: error creating user in database")
	}

	// Return the created user after all operations are successful
	return &createdUser, nil
}

func (userService *UserService) GetAllUsers() ([]models.UserModel, error) {
	var users []models.UserModel
	result := userService.DB.Find(&users)
	if result.Error != nil {
		return nil, result.Error
	}
	return users, nil
}

func (userService *UserService) GetUserByEmail(email string) (*models.UserModel, error) {
	var user models.UserModel
	result := userService.DB.Where("email = ?", email).First(&user)
	if result.Error != nil {
		return nil, result.Error
	}
	return &user, nil
}

func (userService *UserService) GetUserByCookie(cookie string) (*models.UserModel, error) {

	// Step 1: Parse the JWT token
	claims, err := shared.ParseJWTSignedAccessToken(cookie)
	if err != nil {
		return nil, fmt.Errorf("invalid token: %w", err)
	}

	// Step 2: Check if the token is expired
	if shared.IsClaimExpired(claims) {
		return nil, fmt.Errorf("token is expired")
	}

	// Step 3: Query the database using the user ID from the claims
	var user models.UserModel
	result := userService.DB.First(&user, claims.ID)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("user not found")
		}
		return nil, fmt.Errorf("database error: %w", result.Error)
	}

	return &user, nil
}

func (userService *UserService) ChangeUserPassword(newPassword string, user models.UserModel) error {
	hashedPassword, err := shared.HashPassword(newPassword)
	if err != nil {
		fmt.Println(err)
		return errors.New("password change failed")
	}

	result := userService.DB.Model(user).Update("Password", hashedPassword)
	if result.Error != nil {
		fmt.Println(result.Error)
		return errors.New("password change failed")
	}
	return nil
}
