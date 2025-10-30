package middlewares

import (
	"errors"
	"strings"

	"github.com/labstack/echo/v4"
	"github.com/marcelgrundig/Food/models"
	"github.com/marcelgrundig/Food/shared"
	"gorm.io/gorm"
)

type AppMiddleware struct {
	Logger echo.Logger
	DB     *gorm.DB
}

func (appMiddleware AppMiddleware) AuthenticationMiddleware(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		c.Response().Header().Add("Vary", "Authorization")
		authHeader := c.Request().Header.Get("Authorization")
		if !strings.HasPrefix(authHeader, "Bearer ") {
			return shared.SendUnauthorizedResponse(c, "Unauthorized")
		}
		authHeaderSplit := strings.Split(authHeader, " ")
		accessToken := authHeaderSplit[1]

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
