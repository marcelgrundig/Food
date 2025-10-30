package handlers

import (
	"errors"
	"net/http"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/marcelgrundig/Food/models"
	"github.com/marcelgrundig/Food/requests"
	"github.com/marcelgrundig/Food/services"
	"github.com/marcelgrundig/Food/shared"
	"gorm.io/gorm"
)

type JSONSuccessResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}

func (h *Handler) HandleRegister(c echo.Context) error {
	payload := new(requests.RegisterUserRequest)
	err := h.BindBodyRequest(c, payload)
	if err != nil {
		c.Logger().Error(err)
		return shared.SendBadRequestResponse(c, err.Error())
	}

	c.Logger().Print(payload)
	validationErrors := h.ValidateBodyRequest(c, *payload)

	if validationErrors != nil {
		return shared.SendFailedValidationResponse(c, validationErrors)
	}

	userService := services.NewUserService(h.DB)

	_, err = userService.GetUserByEmail(payload.Email)

	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return shared.SendBadRequestResponse(c, "Email already exists")
	}

	registeredUser, err := userService.RegisterUser(*payload)
	if err != nil {
		return shared.SendInternalServerErrorResponse(c, err.Error())
	}
	/* MAILER
	mailData := mailer.EmailData{
		Subject: "Welcome",
		Meta: struct {
			FirstName string
			LoginLink string
		}{
			FirstName: *registeredUser.FirstName,
			LoginLink: "#",
		},
	}
	err = h.Mailer.Send(payload.Email, "welcome.html", mailData)

	if err != nil {
		h.Logger.Error(err)
		return err
	}*/

	return shared.SendSuccessResponse(c, "User registered", registeredUser)
}

func (h *Handler) HandleLogin(c echo.Context) error {
	payload := new(requests.LoginUserRequest)
	err := (&echo.DefaultBinder{}).BindBody(c, payload)
	if err != nil {
		c.Logger().Error(err)
		return shared.SendBadRequestResponse(c, err.Error())
	}

	validationErrors := h.ValidateBodyRequest(c, *payload)

	if validationErrors != nil {
		return shared.SendFailedValidationResponse(c, validationErrors)
	}

	userService := services.NewUserService(h.DB)
	userRetrieved, err := userService.GetUserByEmail(payload.Email)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return shared.SendBadRequestResponse(c, "Ivalid email or password")
	}
	if !shared.CheckPasswordHash(payload.Password, userRetrieved.Password) {
		return shared.SendBadRequestResponse(c, "Ivalid email or password")
	}

	accessToken, refreshToken, err := shared.GenereateJWT(*userRetrieved)
	if err != nil {
		return shared.SendInternalServerErrorResponse(c, err.Error())
	}

	cookie := new(http.Cookie)
	cookie.Name = "access_token"
	cookie.Value = *accessToken
	cookie.HttpOnly = true
	cookie.Path = "/"
	cookie.Expires = time.Now().Add(24 * time.Hour)
	//cookie.SameSite = http.SameSiteNoneMode
	//cookie.Secure = false
	c.SetCookie(cookie)

	//return c.String(http.StatusOK, "write a cookie")

	return c.JSON(http.StatusOK, JSONSuccessResponse{
		Success: true,
		Message: "message",
		Data: map[string]interface{}{
			"access_token":  accessToken,
			"refresh_token": refreshToken,
			"user":          userRetrieved,
		},
	})
}

func (h *Handler) HandleLogout(c echo.Context) error {
	// Clear the access_token cookie
	cookie := new(http.Cookie)
	cookie.Name = "access_token"
	cookie.Value = "" // Set the value to empty to invalidate the cookie
	cookie.HttpOnly = true
	cookie.Path = "/"
	cookie.Expires = time.Unix(0, 0) // Set expiry in the past to ensure the browser deletes it
	c.SetCookie(cookie)

	// Optionally, you can also send a response indicating the user has logged out
	return c.JSON(http.StatusOK, JSONSuccessResponse{
		Success: true,
		Message: "User logged out successfully",
	})
}

func (h Handler) GetAllUsers(c echo.Context) error {
	userService := services.NewUserService(h.DB)
	usersRetrieved, err := userService.GetAllUsers()
	if err != nil {
		return shared.SendInternalServerErrorResponse(c, "Failed to retrieve users")
	}
	return shared.SendSuccessResponse(c, "All Users successfully fetched", usersRetrieved)
}

func (h Handler) GetAuthenticatedUser(c echo.Context) error {
	user, ok := c.Get("user").(models.UserModel)
	if !ok {
		return shared.SendInternalServerErrorResponse(c, "User authentication failed")
	}
	return shared.SendSuccessResponse(c, "AUTHENTICATED", user)
}
