package auction_usecase

import (
	"context"
	"fullcycle-auction-go/internal/entity/auction_entity"
	"fullcycle-auction-go/internal/entity/bid_entity"
	"fullcycle-auction-go/internal/internal_error"
	"fullcycle-auction-go/internal/usecase/bid_usecase"
	"time"
)

type AcutionInputDTO struct {
	ProductName string           `json:"product_name" binding:"required,min=1"`
	Category    string           `json:"category" binding:"required,min=2"`
	Description string           `json:"description" binding:"required,min=10,max=200"`
	Condition   ProductCondition `json:"condition" binding:"oneof=0 1 2"`
}

type AcutionOutputDTO struct {
	Id          string           `json:"id"`
	ProductName string           `json:"product_name"`
	Category    string           `json:"category"`
	Description string           `json:"description"`
	Condition   ProductCondition `json:"condition"`
	Status      AcutionStatus    `json:"status"`
	Timestamp   time.Time        `json:"timestamp" time_format:"2006-01-02 15:04:05"`
}

type WinningInfoOutputDTO struct {
	Auction AcutionOutputDTO          `json:"auction"`
	Bid     *bid_usecase.BidOutputDTO `json:"bid,omitempty"`
}

type ProductCondition int64
type AcutionStatus int64

type AuctionUsecase struct {
	auctionRepository auction_entity.AuctionRepositoryInterface
	bidRepository     bid_entity.BidEntityRepository
}

func NewAuctionUseCase(
	auctionRepository auction_entity.AuctionRepositoryInterface,
	bidRepository bid_entity.BidEntityRepository) AuctionUsecaseInterface {
	return &AuctionUsecase{
		auctionRepository: auctionRepository,
		bidRepository:     bidRepository,
	}
}

type AuctionUsecaseInterface interface {
	CreateAuction(ctx context.Context, auctionInput AcutionInputDTO) *internal_error.InternalError
	FindAuctionById(
		ctx context.Context, id string) (*AcutionOutputDTO, *internal_error.InternalError)
	FindAuction(
		ctx context.Context,
		status AcutionStatus,
		category, productName string) ([]AcutionOutputDTO, *internal_error.InternalError)
	FindWinningBidByAuctionId(
		ctx context.Context,
		auctionId string) (*WinningInfoOutputDTO, *internal_error.InternalError)
}

func (au *AuctionUsecase) CreateAuction(ctx context.Context, auctionInput AcutionInputDTO) *internal_error.InternalError {
	auction, err := auction_entity.CreateAuction(
		auctionInput.ProductName,
		auctionInput.Category,
		auctionInput.Description,
		auction_entity.ProductCondition(auctionInput.Condition))

	if err != nil {
		return err
	}

	if err := au.auctionRepository.CreateAuction(ctx, *auction); err != nil {
		return err
	}

	return nil
}
