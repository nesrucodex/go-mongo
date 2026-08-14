package controllers

import (
	"github.com/gofiber/fiber/v2"
	"github.com/nesrucodex/mongodb/internal/dto"
	"github.com/nesrucodex/mongodb/internal/service"
)
type GeneralController struct {
	service *service.GeneralService
}

func NewGeneralController(service *service.GeneralService) *GeneralController {
	return &GeneralController{service: service}
}

func (gc *GeneralController) HealthCheck(c *fiber.Ctx) error {
	return c.Status(fiber.StatusOK).JSON(dto.ApiResponse{
		Message: "API is running",
		Data:    gc.service.HealthCheck(),
		Status:  fiber.StatusOK,
		Success: true,
	})
}
	
