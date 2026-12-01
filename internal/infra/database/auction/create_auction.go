package auction

import (
	"context"
	"fullcycle-auction-go/configuration/logger"
	"fullcycle-auction-go/internal/entity/auction_entity"
	"fullcycle-auction-go/internal/internal_error"
	"os"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type AcutionEntityMongo struct {
	Id          string                          `bson:"_id"`
	ProductName string                          `bson:"product_name"`
	Category    string                          `bson:"category"`
	Description string                          `bson:"description"`
	Condition   auction_entity.ProductCondition `bson:"condition"`
	Status      auction_entity.AcutionStatus    `bson:"status"`
	Timestamp   int64                           `bson:"timestamp"`
}

type AuctionRepository struct {
	Collection *mongo.Collection
}

func NewAcutionRepository(database *mongo.Database) *AuctionRepository {
	return &AuctionRepository{
		Collection: database.Collection("auctions"),
	}
}

func (ar *AuctionRepository) CreateAuction(
	ctx context.Context,
	auctionEntity auction_entity.Acution) *internal_error.InternalError {

	acutionEntityMongo := &AcutionEntityMongo{
		Id:          auctionEntity.Id,
		ProductName: auctionEntity.ProductName,
		Category:    auctionEntity.Category,
		Description: auctionEntity.Description,
		Condition:   auctionEntity.Condition,
		Status:      auctionEntity.Status,
		Timestamp:   auctionEntity.Timestamp.Unix(),
	}

	_, err := ar.Collection.InsertOne(ctx, acutionEntityMongo)
	if err != nil {
		logger.Error("Error trying to insert auction", err)
		return internal_error.NewInternalServerError("Error trying to insert auction")
	}

	// Agenda o fechamento em background, sem bloquear a requisição.
	go ar.closeAuctionAfter(auctionEntity.Id, getAuctionDuration())

	return nil
}

// closeAuctionAfter aguarda a duração do leilão e então o marca como fechado.
func (ar *AuctionRepository) closeAuctionAfter(id string, duration time.Duration) {
	timer := time.NewTimer(duration)
	defer timer.Stop()
	<-timer.C

	// Contexto próprio: o da requisição já foi cancelado neste ponto.
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	_, err := ar.Collection.UpdateOne(ctx,
		bson.M{"_id": id},
		bson.M{"$set": bson.M{"status": auction_entity.Completed}})
	if err != nil {
		logger.Error("Error trying to close auction", err)
	}
}

// getAuctionDuration lê AUCTION_DURATION (ex.: 30s, 5m). Padrão: 5m.
func getAuctionDuration() time.Duration {
	duration, err := time.ParseDuration(os.Getenv("AUCTION_DURATION"))
	if err != nil || duration <= 0 {
		return 5 * time.Minute
	}
	return duration
}
