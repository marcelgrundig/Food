package handlers

import (
	"encoding/base64"
	"errors"
	"net/url"

	"github.com/labstack/echo/v4"
	"github.com/marcelgrundig/Food/mailer"
	"github.com/marcelgrundig/Food/requests"
	"github.com/marcelgrundig/Food/services"
	"github.com/marcelgrundig/Food/shared"
	"gorm.io/gorm"
)

func (h *Handler) HandleForgotPassword(c echo.Context) error {
	payload := new(requests.ForgotPasswordRequest)
	err := h.BindBodyRequest(c, payload)
	if err != nil {
		c.Logger().Error(err)
		return shared.SendBadRequestResponse(c, err.Error())
	}

	//c.Logger().Print(payload)
	validationErrors := h.ValidateBodyRequest(c, *payload)

	if validationErrors != nil {
		return shared.SendFailedValidationResponse(c, validationErrors)
	}

	userService := services.NewUserService(h.DB)
	appTokenService := services.NewAppTokenService(h.DB)

	userRetrieved, err := userService.GetUserByEmail(payload.Email)

	if err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return shared.SendNotFoundResponse(c, "Record not found")
		}
		return shared.SendInternalServerErrorResponse(c, "Record not found")
	}

	token, err := appTokenService.GenerateResetPasswordToken(*userRetrieved)

	if err != nil {
		return shared.SendInternalServerErrorResponse(c, "An Error occured, try again later")
	}

	encodedEmail := base64.RawURLEncoding.EncodeToString([]byte(userRetrieved.Email))

	frontendUrl, err := url.Parse(payload.FrontendURL)

	if err != nil {
		return shared.SendBadRequestResponse(c, "Invalid Frontend URL")
	}

	query := url.Values{}
	query.Set("email", encodedEmail)
	query.Set("token", token.Token)
	frontendUrl.RawQuery = query.Encode()
	mailData := mailer.EmailData{
		Subject: "Request for Password Reset",
		Meta: struct {
			Token       string
			FrontendUrl string
		}{
			Token:       token.Token,
			FrontendUrl: frontendUrl.String(),
		},
	}
	err = h.Mailer.Send(payload.Email, "password-reset.html", mailData)

	if err != nil {
		h.Logger.Error(err)
		return err
	}

	return shared.SendSuccessResponse(c, "Forgot Password Email has been sent", nil)

}

func (h *Handler) HandleResetPassword(c echo.Context) error {
	payload := new(requests.ResetPasswordRequest)
	err := h.BindBodyRequest(c, payload)
	if err != nil {
		c.Logger().Error(err)
		return shared.SendBadRequestResponse(c, err.Error())
	}

	validationErrors := h.ValidateBodyRequest(c, *payload)

	if validationErrors != nil {
		return shared.SendFailedValidationResponse(c, validationErrors)
	}

	email, err := base64.RawURLEncoding.DecodeString(payload.Meta)

	if err != nil {
		return shared.SendBadRequestResponse(c, "An error ocurred, try again later")
	}

	userService := services.NewUserService(h.DB)
	appTokenService := services.NewAppTokenService(h.DB)

	userRetrieved, err := userService.GetUserByEmail(string(email))

	if err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return shared.SendNotFoundResponse(c, "Invalid passwort reset token")
		}
		return shared.SendInternalServerErrorResponse(c, "An error ocurred, try again later")
	}

	appToken, err := appTokenService.ValidateResetPassswordToken(*userRetrieved, payload.Token)

	if err != nil {
		return shared.SendInternalServerErrorResponse(c, err.Error())
	}

	err = userService.ChangeUserPassword(payload.Password, *userRetrieved)

	if err != nil {
		return shared.SendInternalServerErrorResponse(c, err.Error())
	}

	appTokenService.InvalidateToken(userRetrieved.ID, *appToken)
	return shared.SendSuccessResponse(c, "Password has been successfully resetet", nil)
}
