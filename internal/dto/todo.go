package dto

type CreateTodoDTO struct {
	Title       string `validate:"required,min=1,max=200"`
	Description string `validate:"max=2000"`
}
