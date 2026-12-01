package auction_controller

import (
	"context"
	"fullcycle-auction-go/configuration/rest_err"
	"fullcycle-auction-go/internal/infra/api/web/validation"
	"fullcycle-auction-go/internal/usecase/auction_usecase"
	"net/http"

	"github.com/gin-gonic/gin"
)

type AuctionController struct {
	auctionUseCase auction_usecase.AuctionUsecaseInterface
}

func NewAuctionController(auctionUseCase auction_usecase.AuctionUsecaseInterface) *AuctionController {
	return &AuctionController{
		auctionUseCase: auctionUseCase,
	}
}

func (u *AuctionController) CreateAuction(c *gin.Context) {
	var auctionInputDTO auction_usecase.AcutionInputDTO

	if err := c.ShouldBindJSON(&auctionInputDTO); err != nil {
		errRest := validation.ValidateErr(err)
		c.JSON(errRest.Code, errRest)
		return
	}

	if err := u.auctionUseCase.CreateAuction(context.Background(), auctionInputDTO); err != nil {
		errRest := rest_err.ConverError(err)
		c.JSON(errRest.Code, errRest)
		return
	}

	c.Status(http.StatusCreated)
}
