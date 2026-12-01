package bid_controller

import (
	"context"
	"fullcycle-auction-go/configuration/rest_err"
	"fullcycle-auction-go/internal/infra/api/web/validation"
	"fullcycle-auction-go/internal/usecase/bid_usecase"
	"net/http"

	"github.com/gin-gonic/gin"
)

type BidController struct {
	bidUseCase bid_usecase.BidUsecaseInterface
}

func NewBidController(bidUseCase bid_usecase.BidUsecaseInterface) *BidController {
	return &BidController{
		bidUseCase: bidUseCase,
	}
}

func (u *BidController) CreateBid(c *gin.Context) {
	var bidInputDTO bid_usecase.BidInputDTO

	if err := c.ShouldBindJSON(&bidInputDTO); err != nil {
		errRest := validation.ValidateErr(err)
		c.JSON(errRest.Code, errRest)
		return
	}

	if err := u.bidUseCase.CreateBid(context.Background(), bidInputDTO); err != nil {
		errRest := rest_err.ConverError(err)
		c.JSON(errRest.Code, errRest)
		return
	}

	c.Status(http.StatusCreated)
}
