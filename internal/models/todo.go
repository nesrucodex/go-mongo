package models

import (
	"go.mongodb.org/mongo-driver/v2/bson"
)

type Todo struct {
	ID          bson.ObjectID `bson:"_id,omitempty" json:"id,omitempty"`
	UserID      bson.ObjectID `bson:"user_id" json:"userId"`
	Title       string        `bson:"title" json:"title"`
	Description string `bson:"description" json:"description"`
	Completed   bool          `bson:"completed" json:"completed"`
}
