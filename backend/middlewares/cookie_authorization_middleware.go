package middlewares

import (
	"errors"

	"github.com/labstack/echo/v4"
	"github.com/marcelgrundig/Food/models"
	"github.com/marcelgrundig/Food/shared"
	"gorm.io/gorm"
)

func (appMiddleware AppMiddleware) CookieAuthMiddleware(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		c.Response().Header().Add("Vary", "Authorization")

		// Get the access_token from the cookie
		cookie, err := c.Cookie("access_token")
		if err != nil || cookie.Value == "" {
			// Cookie not found or empty
			return shared.SendUnauthorizedResponse(c, "Unauthorized: Missing access token")
		}

		accessToken := cookie.Value

		claims, err := shared.ParseJWTSignedAccessToken(accessToken)
		if err != nil {
			return shared.SendUnauthorizedResponse(c, err.Error())
		}

		if shared.IsClaimExpired(claims) {
			shared.SendUnauthorizedResponse(c, "Token is expired")
		}

		var user models.UserModel
		result := appMiddleware.DB.First(&user, claims.ID)
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return shared.SendUnauthorizedResponse(c, "Invalid Token")
		}
		if result.Error != nil {
			return shared.SendUnauthorizedResponse(c, "Invalid Token")
		}
		c.Set("user", user)

		return next(c)
	}
}
