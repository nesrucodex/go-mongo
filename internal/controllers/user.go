package controllers

import (
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/nesrucodex/mongodb/internal/dto"
	"github.com/nesrucodex/mongodb/internal/service"
	"github.com/nesrucodex/mongodb/internal/utils"
)

type UserController struct {
	service   *service.UserService
	validator *validator.Validate
}

func NewUserController(service *service.UserService) *UserController {
	return &UserController{service: service, validator: validator.New()}
}

func (uc *UserController) GetUsers(c *fiber.Ctx) error {
	fq := dto.FilterQuery{
		Pagination: dto.PaginationQuery{
			Page:  1,
			Limit: 10,
		},
	}

	if err := c.QueryParser(&fq); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ApiResponse{
			Message: "Invalid query parameters",
			Error:   err.Error(),
			Status:  fiber.StatusBadRequest,
			Success: false,
		})
	}

	if err := uc.validator.Struct(fq); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ApiResponse{
			Message: "Validation failed",
			Error:   err.Error(),
			Status:  fiber.StatusBadRequest,
			Success: false,
		})
	}

	res, err := uc.service.GetUsers(c.UserContext(), fq)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(dto.ApiResponse{
			Message: "Failed to fetch users",
			Error:   err.Error(),
			Status:  fiber.StatusInternalServerError,
			Success: false,
		})
	}

	safeData, err := utils.OmitDeep(res, "password")
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(dto.ApiResponse{
			Message: "Failed to process data",
			Error:   err.Error(),
			Status:  fiber.StatusInternalServerError,
			Success: false,
		})
	}

	return c.Status(fiber.StatusOK).JSON(dto.ApiResponse{
		Message: "Users fetched successfully",  
		Data:   safeData,
		Status:  fiber.StatusOK,
		Success: true,
	})
}

func (uc *UserController) CreateUser(c *fiber.Ctx) error {
	userDto := new(dto.CreateUserDto)

	if err := c.BodyParser(userDto); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ApiResponse{
			Message: "Invalid request body",
			Error:   err.Error(),
			Status:  fiber.StatusBadRequest,
			Success: false,
		})
	}

	if err := uc.validator.Struct(userDto); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ApiResponse{
			Message: "Validation failed",
			Error:   err.Error(),
			Status:  fiber.StatusBadRequest,
			Success: false,
		})
	}

	user, err := uc.service.Create(*userDto)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(dto.ApiResponse{
			Message: "Failed to create user",
			Error:   err.Error(),
			Status:  fiber.StatusInternalServerError,
			Success: false,
		})
	}

	return c.Status(fiber.StatusCreated).JSON(dto.ApiResponse{
		Message: "User created successfully",
		Data:    user,
		Status:  fiber.StatusCreated,
		Success: true,
	})
}

func (uc *UserController) Login(c *fiber.Ctx) error {
	loginDto := new(dto.LoginDto)

	if err := c.BodyParser(loginDto); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ApiResponse{
			Message: "Invalid request body",
			Error:   err.Error(),
			Status:  fiber.StatusBadRequest,
			Success: false,
		})
	}

	if err := uc.validator.Struct(loginDto); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ApiResponse{
			Message: "Validation failed",
			Error:   err.Error(),
			Status:  fiber.StatusBadRequest,
			Success: false,
		})
	}

	res, err := uc.service.Login(c.UserContext(), *loginDto)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(dto.ApiResponse{
			Message: "Login failed",
			Error:   err.Error(),
			Status:  fiber.StatusUnauthorized,
			Success: false,
		})
	}

	return c.Status(fiber.StatusOK).JSON(dto.ApiResponse{
		Message: "User logged in successfully",
		Data:    res,
		Status:  fiber.StatusOK,
		Success: true,
	})
}
