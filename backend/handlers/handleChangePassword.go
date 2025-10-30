package handlers

import (
	"fmt"

	"github.com/labstack/echo/v4"
	"github.com/marcelgrundig/Food/models"
	"github.com/marcelgrundig/Food/requests"
	"github.com/marcelgrundig/Food/services"
	"github.com/marcelgrundig/Food/shared"
)

func (h *Handler) ChangeUserPassword(c echo.Context) error {
	user, ok := c.Get("user").(models.UserModel)
	if !ok {
		return shared.SendInternalServerErrorResponse(c, "User authentication failed")
	}

	payload := new(requests.ChangePasswordRequest)
	err := h.BindBodyRequest(c, payload)
	if err != nil {
		c.Logger().Error(err)
		return shared.SendBadRequestResponse(c, err.Error())
	}

	validationErrors := h.ValidateBodyRequest(c, *payload)

	if validationErrors != nil {
		return shared.SendFailedValidationResponse(c, validationErrors)
	}
	fmt.Println(user)

	if !shared.CheckPasswordHash(payload.CurrentPassword, user.Password) {
		return shared.SendBadRequestResponse(c, "Password does not match the current password.")
	}

	userService := services.NewUserService(h.DB)
	err = userService.ChangeUserPassword(payload.Password, user)
	if err != nil {
		return shared.SendBadRequestResponse(c, err.Error())
	}

	return shared.SendSuccessResponse(c, "Password change succesfully", nil)
}
