package auction

import (
	"context"
	"os"
	"time"

	"github.com/Izabelly-Melo/goexpert/leiao/configuration/logger"
	"github.com/Izabelly-Melo/goexpert/leiao/internal/entity/auction_entity"
	"github.com/Izabelly-Melo/goexpert/leiao/internal/internal_error"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type AuctionEntityMongo struct {
	Id          string                          `bson:"_id"`
	ProductName string                          `bson:"product_name"`
	Category    string                          `bson:"category"`
	Description string                          `bson:"description"`
	Condition   auction_entity.ProductCondition `bson:"condition"`
	Status      auction_entity.AuctionStatus    `bson:"status"`
	Timestamp   int64                           `bson:"timestamp"`
}
type AuctionRepository struct {
	Collection *mongo.Collection
}

func NewAuctionRepository(database *mongo.Database) *AuctionRepository {
	return &AuctionRepository{
		Collection: database.Collection("auctions"),
	}
}

func (ar *AuctionRepository) CreateAuction(
	ctx context.Context,
	auctionEntity *auction_entity.Auction) *internal_error.InternalError {
	auctionEntityMongo := &AuctionEntityMongo{
		Id:          auctionEntity.Id,
		ProductName: auctionEntity.ProductName,
		Category:    auctionEntity.Category,
		Description: auctionEntity.Description,
		Condition:   auctionEntity.Condition,
		Status:      auctionEntity.Status,
		Timestamp:   auctionEntity.Timestamp.Unix(),
	}
	_, err := ar.Collection.InsertOne(ctx, auctionEntityMongo)
	if err != nil {
		logger.Error("Error trying to insert auction", err)
		return internal_error.NewInternalServerError("Error trying to insert auction")
	}

	go func() {
		select {
		case <-time.After(getAuctionInterval()):
			closeCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			update := bson.M{"$set": bson.M{"status": auction_entity.Completed}}
			if _, err := ar.Collection.UpdateOne(closeCtx, bson.M{"_id": auctionEntity.Id}, update); err != nil {
				logger.Error("Error trying to update auction", err)
			}
		}
	}()

	return nil
}

func getAuctionInterval() time.Duration {
	auctionIntervalStr := os.Getenv("AUCTION_INTERVAL")
	if duration, err := time.ParseDuration(auctionIntervalStr); err == nil {
		return duration
	}
	return 5 * time.Minute
}
