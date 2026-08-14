package models

import (
	"go.mongodb.org/mongo-driver/v2/bson"
	"golang.org/x/crypto/bcrypt"
)

type User struct {
	ID       bson.ObjectID `bson:"_id,omitempty" json:"id,omitempty" validate:"omitempty"`
	Username string        `bson:"username" json:"username" validate:"required,min=3,max=20"`
	Password string        `bson:"password" json:"password" validate:"required,min=3"`
	Role     string        `bson:"role" json:"role" validate:"required,oneof=user admin"`
}

func (u *User) ComparePassword(password string) bool {
	if err := bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(password)); err == nil {
		return true
	}
	return u.Password == password
}

func (u *User) HashPassword() error {
	bytes, err := bcrypt.GenerateFromPassword([]byte(u.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	u.Password = string(bytes)
	return nil
}
