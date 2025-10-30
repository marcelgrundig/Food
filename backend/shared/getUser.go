package shared

import (
	"errors"
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/marcelgrundig/Food/models"
	"gorm.io/gorm"
)

// GetUserFromCookie retrieves a UserModel from the cookie in the request.
func GetUserFromCookie(c echo.Context, db *gorm.DB) (*models.UserModel, error) {
	// Get the cookie from the context
	cookie, err := c.Cookie("access_token")
	if err != nil {
		if errors.Is(err, http.ErrNoCookie) {
			return nil, errors.New("authentication required: cookie not found")
		}
		return nil, errors.New("invalid cookie")
	}

	// Parse the JWT in the cookie
	claims, err := ParseJWTSignedAccessToken(cookie.Value)
	if err != nil {
		return nil, errors.New("invalid or expired token")
	}

	// Check if the token has expired
	if IsClaimExpired(claims) {
		return nil, errors.New("token has expired")
	}

	// Fetch the user from the database
	var user models.UserModel
	if err := db.First(&user, claims.ID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("user not found")
		}
		return nil, err
	}

	return &user, nil
}
