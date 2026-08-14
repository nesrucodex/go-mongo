package dto

import "github.com/nesrucodex/mongodb/internal/models"

type CreateUserDto struct {
	Username string `json:"username" validate:"required,min=3,max=20"`
	Password string `json:"password" validate:"required,min=3,max=20"`
}

type GetUsersResponseDto struct {
	Users      []models.User  `json:"users"`
	Pagination models.Pagination `json:"pagination"`
}

type LoginDto struct {
	Username string `json:"username" validate:"required,min=3,max=20"`
	Password string `json:"password" validate:"required,min=3,max=20"`
}

type LoginResponseDto struct {
	AccessToken string `json:"accessToken" validate:"required"`
	User        models.User `json:"user"`
}
