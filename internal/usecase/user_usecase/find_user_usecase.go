package user_usecase

import (
	"context"
	"fullcycle-auction-go/internal/entity/user_entity"
	"fullcycle-auction-go/internal/internal_error"
)

type UserUseCase struct {
	UserRepository user_entity.UserRepositoryInterface
}

func NewUserUseCase(userRepository user_entity.UserRepositoryInterface) UserUseCase {
	return UserUseCase{
		UserRepository: userRepository,
	}
}

type UserOutputDTO struct {
	Id   string `json:"id"`
	Name string `json:"name"`
}

type UserUseCaseIterface interface {
	FindUserById(ctx context.Context, id string) (*UserOutputDTO, internal_error.InternalError)
}

func (u *UserUseCase) FindUserById(ctx context.Context, id string) (*UserOutputDTO, *internal_error.InternalError) {

	userEntity, err := u.UserRepository.FindUserById(ctx, id)
	if err != nil {
		return nil, err
	}

	return &UserOutputDTO{
		Id:   userEntity.Id,
		Name: userEntity.Name,
	}, nil
}
