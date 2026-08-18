package auction

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/Izabelly-Melo/goexpert/leiao/internal/entity/auction_entity"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func getTestMongoConnection(t *testing.T) *mongo.Database {
	t.Helper()

	mongoURL := os.Getenv("MONGODB_URL")
	if mongoURL == "" {
		mongoURL = "mongodb://admin:admin@localhost:27017/auctions?authSource=admin"
	}

	mongoDB := os.Getenv("MONGODB_DB")
	if mongoDB == "" {
		mongoDB = "auctions_test"
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	client, err := mongo.Connect(ctx, options.Client().ApplyURI(mongoURL))
	if err != nil {
		t.Skipf("pulando teste: não foi possível conectar ao mongodb em %s: %v", mongoURL, err)
	}

	if err := client.Ping(ctx, nil); err != nil {
		t.Skipf("pulando teste: mongodb não respondeu em %s: %v", mongoURL, err)
	}

	return client.Database(mongoDB)
}

func TestAuctionIsClosedAutomaticallyAfterAuctionInterval(t *testing.T) {
	os.Setenv("AUCTION_INTERVAL", "3s")

	database := getTestMongoConnection(t)
	auctionRepository := NewAuctionRepository(database)

	defer func() {
		_, _ = auctionRepository.Collection.DeleteMany(context.Background(), bson.M{})
	}()

	auctionEntity, err := auction_entity.CreateAuction(
		"Playstation 5",
		"Eletrônicos",
		"Console em ótimo estado, acompanha um controle e todos os cabos originais",
		auction_entity.New,
	)
	if err != nil {
		t.Fatalf("erro ao criar a entidade do leilão: %v", err)
	}

	if auctionEntity.Status != auction_entity.Active {
		t.Fatalf("esperava status Active na criação, obteve %v", auctionEntity.Status)
	}

	if err := auctionRepository.CreateAuction(context.Background(), auctionEntity); err != nil {
		t.Fatalf("erro ao persistir o leilão: %v", err)
	}

	createdAuction, errFind := auctionRepository.FindAuctionById(context.Background(), auctionEntity.Id)
	if errFind != nil {
		t.Fatalf("erro ao buscar o leilão recém-criado: %v", errFind)
	}
	if createdAuction.Status != auction_entity.Active {
		t.Fatalf("esperava leilão ainda Active logo após a criação, obteve %v", createdAuction.Status)
	}

	time.Sleep(5 * time.Second)

	closedAuction, errFind := auctionRepository.FindAuctionById(context.Background(), auctionEntity.Id)
	if errFind != nil {
		t.Fatalf("erro ao buscar o leilão após o intervalo: %v", errFind)
	}

	if closedAuction.Status != auction_entity.Completed {
		t.Fatalf("esperava que o leilão fosse fechado automaticamente (Completed) após AUCTION_INTERVAL, obteve status %v", closedAuction.Status)
	}
}
