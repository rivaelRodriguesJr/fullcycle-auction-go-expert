package auction

import (
	"context"
	"fullcycle-auction-go/internal/entity/auction_entity"
	"os"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func TestAuctionAutoClose(t *testing.T) {
	t.Setenv("AUCTION_DURATION", "2s")

	url := os.Getenv("MONGODB_URL")
	if url == "" {
		url = "mongodb://admin:password123@localhost:27017/?authSource=admin"
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	client, err := mongo.Connect(ctx, options.Client().ApplyURI(url))
	if err == nil {
		err = client.Ping(ctx, nil)
	}
	if err != nil {
		t.Skipf("MongoDB indisponível: %v", err)
	}
	defer client.Disconnect(context.Background())

	db := client.Database("auctions_test")
	defer db.Drop(context.Background())
	repo := NewAcutionRepository(db)

	a, ierr := auction_entity.CreateAuction("Produto teste", "Categoria", "Descricao longa do produto", auction_entity.New)
	if ierr != nil {
		t.Fatalf("entity: %v", ierr)
	}
	if ierr := repo.CreateAuction(context.Background(), *a); ierr != nil {
		t.Fatalf("create: %v", ierr)
	}

	got, ierr := repo.FindAuctionById(context.Background(), a.Id)
	if ierr != nil || got.Status != auction_entity.Active {
		t.Fatalf("esperava leilão ativo logo após criar, got %v err %v", got, ierr)
	}

	time.Sleep(3 * time.Second)

	got, ierr = repo.FindAuctionById(context.Background(), a.Id)
	if ierr != nil {
		t.Fatalf("find: %v", ierr)
	}
	if got.Status != auction_entity.Completed {
		t.Fatalf("esperava leilão fechado, status=%v", got.Status)
	}
}
