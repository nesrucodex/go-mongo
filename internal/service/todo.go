package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/go-playground/validator/v10"
	"github.com/nesrucodex/mongodb/internal/db"
	"github.com/nesrucodex/mongodb/internal/dto"
	"github.com/nesrucodex/mongodb/internal/models"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type TodoService struct {
	users     *mongo.Collection
	collection *mongo.Collection
	validator *validator.Validate
}

func NewTodoService(db *db.DB) *TodoService {
	return &TodoService{
		users:      db.Users,
		collection: db.Todos,
		validator:  validator.New(),
	}
}

func (s *TodoService) Create(ctx context.Context, userID bson.ObjectID, input dto.CreateTodoDTO) (*models.Todo, error) {
	if err := s.validator.Struct(input); err != nil {
		return nil, fmt.Errorf("validate todo: %w", err)
	}

	if err := s.users.FindOne(ctx, bson.M{"_id": userID}).Err(); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, fmt.Errorf("user %s does not exist", userID.Hex())
		}
		return nil, fmt.Errorf("find todo owner: %w", err)
	}

	todo := models.Todo{
		ID:          bson.NewObjectID(),
		UserID:      userID,
		Title:       input.Title,
		Description: input.Description,
	}

	if _, err := s.collection.InsertOne(ctx, todo); err != nil {
		return nil, fmt.Errorf("insert todo: %w", err)
	}

	return &todo, nil
}

func (s *TodoService) ListByUserID(ctx context.Context, userID bson.ObjectID) ([]models.Todo, error) {
	cursor, err := s.collection.Find(ctx, bson.M{"user_id": userID})
	if err != nil {
		return nil, fmt.Errorf("find user todos: %w", err)
	}
	defer cursor.Close(ctx)

	var todos []models.Todo
	if err := cursor.All(ctx, &todos); err != nil {
		return nil, fmt.Errorf("decode user todos: %w", err)
	}

	return todos, nil
}
