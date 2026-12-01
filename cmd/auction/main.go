package main

import (
	"context"
	"fullcycle-auction-go/configuration/database/mongodb"
	"fullcycle-auction-go/internal/infra/api/web/controller/auction_controller"
	"fullcycle-auction-go/internal/infra/api/web/controller/bid_controller"
	"fullcycle-auction-go/internal/infra/api/web/controller/user_controller"
	"fullcycle-auction-go/internal/infra/database/auction"
	"fullcycle-auction-go/internal/infra/database/bid"
	"fullcycle-auction-go/internal/infra/database/user"
	"fullcycle-auction-go/internal/usecase/auction_usecase"
	"fullcycle-auction-go/internal/usecase/bid_usecase"
	"fullcycle-auction-go/internal/usecase/user_usecase"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/mongo"
)

func main() {
	ctx := context.Background()

	if err := godotenv.Load("cmd/auction/.env"); err != nil {
		log.Fatal("Error trying load env variables")
		return
	}

	databaseConnection, err := mongodb.NewMongoDBConnection(ctx)
	if err != nil {
		log.Fatal(err.Error())
		return
	}

	router := gin.Default()

	userController, bidController, auctionController := initDependencies(databaseConnection)

	router.StaticFile("/", "./web/index.html")
	router.Static("/static", "./web")

	router.GET("/auctions", auctionController.FindAuctions)
	router.GET("/auctions/:auctionId", auctionController.FindAuctionById)
	router.POST("/auctions", auctionController.CreateAuction)
	router.GET("/auction/winner/:auctionId", auctionController.FindWinningBidByAuctionId)
	router.GET("/bid/:auctionId", bidController.FindBidByAuctionId)
	router.POST("/bid", bidController.CreateBid)
	router.POST("/user", userController.CreateUser)
	router.GET("/user/:userId", userController.FindUserById)

	router.Run(":8081")
}

func initDependencies(database *mongo.Database) (
	userController *user_controller.UserController,
	bidController *bid_controller.BidController,
	auctionController *auction_controller.AuctionController) {

	auctionRepository := auction.NewAcutionRepository(database)
	bidRepository := bid.NewBidRepository(database, auctionRepository)
	userRepository := user.NewUserRepository(database)

	userController = user_controller.NewUserController(
		user_usecase.NewUserUseCase(userRepository))
	bidController = bid_controller.NewBidController(
		bid_usecase.NewBidUseCase(bidRepository))
	auctionController = auction_controller.NewAuctionController(
		auction_usecase.NewAuctionUseCase(auctionRepository, bidRepository))

	return userController, bidController, auctionController
}
