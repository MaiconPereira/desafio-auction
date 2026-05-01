package auction

import (
	"context"
	"github.com/MaiconPereira/desafio-auction/configuration/logger"
	"github.com/MaiconPereira/desafio-auction/internal/entity/auction_entity"
	"github.com/MaiconPereira/desafio-auction/internal/internal_error"
	"os"
	"time"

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
	Collection      *mongo.Collection
	auctionDuration time.Duration
}

func NewAuctionRepository(database *mongo.Database) *AuctionRepository {
	return &AuctionRepository{
		Collection:      database.Collection("auctions"),
		auctionDuration: getAuctionDuration(),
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

	go ar.scheduleAuctionClosing(auctionEntity.Id, auctionEntity.Timestamp)

	return nil
}

func (ar *AuctionRepository) scheduleAuctionClosing(auctionID string, createdAt time.Time) {
	durationUntilClose := time.Until(createdAt.Add(ar.auctionDuration))
	if durationUntilClose < 0 {
		durationUntilClose = 0
	}

	timer := time.NewTimer(durationUntilClose)
	defer timer.Stop()

	<-timer.C

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	filter := bson.M{
		"_id":    auctionID,
		"status": auction_entity.Active,
	}
	update := bson.M{
		"$set": bson.M{
			"status": auction_entity.Completed,
		},
	}

	if _, err := ar.Collection.UpdateOne(ctx, filter, update); err != nil {
		logger.Error("Error trying to close auction automatically", err)
	}
}

func getAuctionDuration() time.Duration {
	if duration := parseDurationFromEnv("AUCTION_DURATION"); duration > 0 {
		return duration
	}
	if duration := parseDurationFromEnv("AUCTION_INTERVAL"); duration > 0 {
		return duration
	}

	return 5 * time.Minute
}

func parseDurationFromEnv(envName string) time.Duration {
	duration, err := time.ParseDuration(os.Getenv(envName))
	if err != nil {
		return 0
	}

	return duration
}
