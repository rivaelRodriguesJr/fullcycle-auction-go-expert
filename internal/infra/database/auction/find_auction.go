package auction

import (
	"context"
	"fmt"
	"fullcycle-auction-go/configuration/logger"
	"fullcycle-auction-go/internal/entity/auction_entity"
	"fullcycle-auction-go/internal/internal_error"
	"regexp"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func (ar *AuctionRepository) FindAuctionById(
	ctx context.Context, id string) (*auction_entity.Acution, *internal_error.InternalError) {

	filter := bson.M{"_id": id}

	var auctionEntityMongo AcutionEntityMongo
	if err := ar.Collection.FindOne(ctx, filter).Decode(&auctionEntityMongo); err != nil {
		logger.Error(fmt.Sprintf("Error trying to find auction by id %s", id), err)
		return nil, internal_error.NewInternalServerError(fmt.Sprintf("Error trying to find auction by id %s", id))
	}

	return &auction_entity.Acution{
		Id:          auctionEntityMongo.Id,
		ProductName: auctionEntityMongo.ProductName,
		Category:    auctionEntityMongo.Category,
		Description: auctionEntityMongo.Description,
		Condition:   auctionEntityMongo.Condition,
		Status:      auctionEntityMongo.Status,
		Timestamp:   time.Unix(auctionEntityMongo.Timestamp, 0),
	}, nil
}

func (ar *AuctionRepository) FindAuction(
	ctx context.Context,
	status auction_entity.AcutionStatus,
	category, productName string) ([]auction_entity.Acution, *internal_error.InternalError) {

	filter := bson.M{}

	if status != 0 {
		filter["status"] = status
	}

	if category != "" {
		filter["category"] = category
	}

	if productName != "" {
		filter["product_name"] = primitive.Regex{Pattern: regexp.QuoteMeta(productName), Options: "i"}
	}

	cursor, err := ar.Collection.Find(ctx, filter)
	if err != nil {
		logger.Error("Error finding auctions", err)
		return nil, internal_error.NewInternalServerError("Error finding auctions")
	}
	defer cursor.Close(ctx)

	var auctionsMongo []AcutionEntityMongo
	if err := cursor.All(ctx, &auctionsMongo); err != nil {
		logger.Error("Error decoding auctions", err)
		return nil, internal_error.NewInternalServerError("Error decoding auctions")
	}

	auctions := make([]auction_entity.Acution, 0, len(auctionsMongo))
	for _, a := range auctionsMongo {
		auctions = append(auctions, auction_entity.Acution{
			Id:          a.Id,
			ProductName: a.ProductName,
			Category:    a.Category,
			Description: a.Description,
			Condition:   a.Condition,
			Status:      a.Status,
			Timestamp:   time.Unix(a.Timestamp, 0),
		})
	}

	return auctions, nil
}
