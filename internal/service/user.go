package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/nesrucodex/mongodb/internal/config"
	"github.com/nesrucodex/mongodb/internal/db"
	"github.com/nesrucodex/mongodb/internal/dto"
	"github.com/nesrucodex/mongodb/internal/models"
	"github.com/nesrucodex/mongodb/internal/utils"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type UserService struct {
	collection *mongo.Collection
	validator  *validator.Validate
	config     *config.Config
}

func NewUserService(db *db.DB, cfg *config.Config) *UserService {
	return &UserService{
		collection: db.Users,
		validator:  validator.New(),
		config:     cfg,
	}
}

func (us *UserService) GetUsers(ctx context.Context, fq dto.FilterQuery) (dto.GetUsersResponseDto, error) {
	err := us.validator.Struct(fq)
	if err != nil {
		return dto.GetUsersResponseDto{}, fmt.Errorf("validate filter query: %w", err)
	}

	query := bson.M{}
	if fq.Search != "" {
		query = bson.M{
			"$or": []bson.M{
				{"name": bson.M{"$regex": fq.Search, "$options": "i"}},
				{"email": bson.M{"$regex": fq.Search, "$options": "i"}},
			},
		}
	}

	skip := int64((fq.Pagination.Page - 1) * fq.Pagination.Limit)
	limit := int64(fq.Pagination.Limit)

	cursor, err := us.collection.Find(ctx, query, options.Find().SetSkip(skip).SetLimit(limit))
	if err != nil {
		return dto.GetUsersResponseDto{}, fmt.Errorf("find users: %w", err)
	}

	var users []models.User
	if err = cursor.All(ctx, &users); err != nil {
		return dto.GetUsersResponseDto{}, fmt.Errorf("cursor all: %w", err)
	}

	count, err := us.collection.CountDocuments(ctx, query)
	if err != nil {
		return dto.GetUsersResponseDto{}, fmt.Errorf("count documents: %w", err)
	}

	resp := dto.GetUsersResponseDto{
		Users: users,
		Pagination: models.Pagination{
			Page:    fq.Pagination.Page,
			Limit:   fq.Pagination.Limit,
			Sort:    fq.Pagination.Sort,
			Order:   fq.Pagination.Order,
			Total:   count,
			HasNext: int(fq.Pagination.Page)*int(fq.Pagination.Limit) < int(count),
			HasPrev: fq.Pagination.Page > 1,
		},
	}

	err = us.validator.Struct(resp)
	if err != nil {
		return dto.GetUsersResponseDto{}, fmt.Errorf("validate response: %w", err)
	}

	return resp, nil
}

func (us *UserService) GetUserByUsername(ctx context.Context, username string) (*models.User, error) {
	timeoutCtx, cancel := context.WithTimeout(ctx, time.Second*10)
	defer cancel()

	var user models.User
	err := us.collection.FindOne(timeoutCtx, bson.M{"username": username}).Decode(&user)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, fmt.Errorf("user not found")
		}
		return nil, fmt.Errorf("find user: %w", err)
	}

	return &user, nil
}

func (us *UserService) Create(userDto dto.CreateUserDto) (*models.User, error) {
	// validation
	err := us.validator.Struct(userDto)
	if err != nil {
		return nil, fmt.Errorf("validate user: %w", err)
	}

	id := bson.NewObjectID()

	newUser := models.User{
		ID:       id,
		Username: userDto.Username,
		Password: userDto.Password,
		Role:     utils.UserRole.User,
	}

	if err = newUser.HashPassword(); err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	if err = us.validator.Struct(newUser); err != nil {
		return nil, fmt.Errorf("validate user: %w", err)
	}

	timeoutCtx, cancel := context.WithTimeout(context.Background(), time.Second*10)
	defer cancel()

	_, err = us.collection.InsertOne(timeoutCtx, newUser)
	if err != nil {
		return nil, fmt.Errorf("insert user: %w", err)
	}

	return &newUser, nil
}

func (us *UserService) Login(ctx context.Context, loginDto dto.LoginDto) (dto.LoginResponseDto, error) {
	err := us.validator.Struct(loginDto)
	if err != nil {
		return dto.LoginResponseDto{}, fmt.Errorf("validate login: %w", err)
	}

	user, err := us.GetUserByUsername(ctx, loginDto.Username)
	if err != nil {
		return dto.LoginResponseDto{}, err
	}

	if !user.ComparePassword(loginDto.Password) {
		return dto.LoginResponseDto{}, fmt.Errorf("invalid password")
	}

	accessToken, err := utils.GenerateToken(user.ID, user.Username, user.Role, us.config.JWTSecret)
	if err != nil {
		return dto.LoginResponseDto{}, fmt.Errorf("generate token: %w", err)
	}

	resp := dto.LoginResponseDto{
		AccessToken: accessToken,
		User:        *user,
	}

	if err = us.validator.Struct(resp); err != nil {
		return dto.LoginResponseDto{}, fmt.Errorf("validate response: %w", err)
	}

	return resp, nil
}
