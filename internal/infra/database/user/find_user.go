package user

import (
	"context"
	"errors"
	"fmt"
	"fullcycle-auction-go/configuration/logger"
	"fullcycle-auction-go/internal/entity/user_entity"
	"fullcycle-auction-go/internal/internal_error"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type UserEntityMongo struct {
	Id   string `bson:"_id"`
	Name string `bson:"name"`
}

type UserRepository struct {
	Collection mongo.Collection
}

func NewUserRepository(database *mongo.Database) *UserRepository {
	return &UserRepository{
		Collection: *database.Collection("users"),
	}
}

func (ur *UserRepository) FindUserById(ctx context.Context, userId string) (*user_entity.User, *internal_error.InternalError) {
	filter := bson.M{"_id": userId}

	var userEntityMongo UserEntityMongo
	err := ur.Collection.FindOne(ctx, filter).Decode(&userEntityMongo)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			errMsg := fmt.Sprintf("User not found with this id = %s", userId)
			logger.Error(errMsg, err)
			return nil, internal_error.NewNotFoundError(errMsg)
		}

		errMsg := "Error trying to find user by userId"
		logger.Error(errMsg, err)
		return nil, internal_error.NewInternalServerError(errMsg)
	}

	userEntity := &user_entity.User{
		Id:   userEntityMongo.Id,
		Name: userEntityMongo.Name,
	}

	return userEntity, nil
}
