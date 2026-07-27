package handler

import (
	"errors"

	"github.com/eddy/matrix-pipeline/go-api/internal/model"
	"github.com/eddy/matrix-pipeline/go-api/internal/service"
	"github.com/gofiber/fiber/v2"
)

type MatrixHandler struct {
	qr    *service.QRService
	stats *service.StatsClient
}

func NewMatrixHandler(qr *service.QRService, stats *service.StatsClient, _ string) *MatrixHandler {
	return &MatrixHandler{qr: qr, stats: stats}
}

func (h *MatrixHandler) Factorize(c *fiber.Ctx) error {
	var req model.MatrixRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid JSON body")
	}

	result, err := h.qr.Factorize(req.Matrix)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrEmptyMatrix),
			errors.Is(err, service.ErrJaggedMatrix),
			errors.Is(err, service.ErrInvalidValue),
			errors.Is(err, service.ErrZeroColumns),
			errors.Is(err, service.ErrWideMatrix):
			return fiber.NewError(fiber.StatusBadRequest, err.Error())
		default:
			return fiber.NewError(fiber.StatusBadRequest, err.Error())
		}
	}

	token, _ := c.Locals("token").(string)
	stats, err := h.stats.Compute(c.UserContext(), token, result.Q, result.R)
	if err != nil {
		return fiber.NewError(fiber.StatusBadGateway, "failed to compute statistics: "+err.Error())
	}

	return c.JSON(model.QRResponse{
		Q:     result.Q,
		R:     result.R,
		Stats: stats,
	})
}
