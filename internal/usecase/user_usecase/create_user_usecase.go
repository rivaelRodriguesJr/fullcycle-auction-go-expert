package user_usecase

import (
	"context"
	"fullcycle-auction-go/internal/entity/user_entity"
	"fullcycle-auction-go/internal/internal_error"
)

type UserInputDTO struct {
	Name string `json:"name" binding:"required,min=2"`
}

func (u *UserUseCase) CreateUser(
	ctx context.Context, userInput UserInputDTO) (*UserOutputDTO, *internal_error.InternalError) {
	user, err := user_entity.CreateUser(userInput.Name)
	if err != nil {
		return nil, err
	}

	if err := u.UserRepository.CreateUser(ctx, *user); err != nil {
		return nil, err
	}

	return &UserOutputDTO{
		Id:   user.Id,
		Name: user.Name,
	}, nil
}
