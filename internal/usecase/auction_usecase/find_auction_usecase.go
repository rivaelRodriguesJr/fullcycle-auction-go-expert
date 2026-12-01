package auction_usecase

import (
	"context"
	"fullcycle-auction-go/internal/entity/auction_entity"
	"fullcycle-auction-go/internal/internal_error"
	"fullcycle-auction-go/internal/usecase/bid_usecase"
)

func (au *AuctionUsecase) FindAuctionById(
	ctx context.Context, id string) (*AcutionOutputDTO, *internal_error.InternalError) {
	auctionEntity, err := au.auctionRepository.FindAuctionById(ctx, id)

	if err != nil {
		return nil, err
	}

	return &AcutionOutputDTO{
		Id:          auctionEntity.Id,
		ProductName: auctionEntity.ProductName,
		Category:    auctionEntity.Category,
		Description: auctionEntity.Description,
		Condition:   ProductCondition(auctionEntity.Condition),
		Status:      AcutionStatus(auctionEntity.Status),
		Timestamp:   auctionEntity.Timestamp,
	}, nil
}

func (au *AuctionUsecase) FindAuction(
	ctx context.Context,
	status AcutionStatus,
	category, productName string) ([]AcutionOutputDTO, *internal_error.InternalError) {
	auctionEntities, err := au.auctionRepository.FindAuction(
		ctx, auction_entity.AcutionStatus(status), category, productName)

	if err != nil {
		return nil, err
	}

	auctionOutputs := make([]AcutionOutputDTO, 0, len(auctionEntities))
	for _, value := range auctionEntities {
		auctionOutputs = append(auctionOutputs, AcutionOutputDTO{
			Id:          value.Id,
			ProductName: value.ProductName,
			Category:    value.Category,
			Description: value.Description,
			Condition:   ProductCondition(value.Condition),
			Status:      AcutionStatus(value.Status),
			Timestamp:   value.Timestamp,
		})
	}

	return auctionOutputs, nil
}

func (au *AuctionUsecase) FindWinningBidByAuctionId(
	ctx context.Context,
	auctionId string) (*WinningInfoOutputDTO, *internal_error.InternalError) {
	auction, err := au.auctionRepository.FindAuctionById(ctx, auctionId)
	if err != nil {
		return nil, err
	}

	acutionOutputDTO := AcutionOutputDTO{
		Id:          auction.Id,
		ProductName: auction.ProductName,
		Category:    auction.Category,
		Description: auction.Description,
		Condition:   ProductCondition(auction.Condition),
		Status:      AcutionStatus(auction.Status),
		Timestamp:   auction.Timestamp,
	}

	bidWinning, err := au.bidRepository.FindWinningBidByAuctionId(ctx, auctionId)
	if err != nil {
		return &WinningInfoOutputDTO{Auction: acutionOutputDTO, Bid: nil}, nil
	}

	bidOutputDTO := &bid_usecase.BidOutputDTO{
		Id:        bidWinning.Id,
		UserId:    bidWinning.UserId,
		AuctionId: bidWinning.AuctionId,
		Amount:    bidWinning.Amount,
		Timestamp: bidWinning.Timestamp,
	}

	return &WinningInfoOutputDTO{Auction: acutionOutputDTO, Bid: bidOutputDTO}, nil
}
