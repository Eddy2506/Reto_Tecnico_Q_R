package handler

import (
	"errors"

	"github.com/eddy/matrix-pipeline/go-api/internal/model"
	"github.com/gofiber/fiber/v2"
)

func ErrorHandler(c *fiber.Ctx, err error) error {
	code := fiber.StatusInternalServerError
	msg := "internal server error"
	details := ""

	var fe *fiber.Error
	if errors.As(err, &fe) {
		code = fe.Code
		msg = fe.Message
	} else {
		details = err.Error()
	}

	return c.Status(code).JSON(model.APIError{
		Error:   msg,
		Details: details,
	})
}
