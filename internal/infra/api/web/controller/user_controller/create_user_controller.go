package user_controller

import (
	"context"
	"fullcycle-auction-go/configuration/rest_err"
	"fullcycle-auction-go/internal/infra/api/web/validation"
	"fullcycle-auction-go/internal/usecase/user_usecase"
	"net/http"

	"github.com/gin-gonic/gin"
)

func (u *UserController) CreateUser(c *gin.Context) {
	var userInputDTO user_usecase.UserInputDTO

	if err := c.ShouldBindJSON(&userInputDTO); err != nil {
		errRest := validation.ValidateErr(err)
		c.JSON(errRest.Code, errRest)
		return
	}

	userData, err := u.userUseCase.CreateUser(context.Background(), userInputDTO)
	if err != nil {
		errRest := rest_err.ConverError(err)
		c.JSON(errRest.Code, errRest)
		return
	}

	c.JSON(http.StatusCreated, userData)
}
