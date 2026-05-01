package auction

import (
	"context"
	"github.com/MaiconPereira/desafio-auction/internal/entity/auction_entity"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/integration/mtest"
)

func TestCreateAuctionClosesAutomaticallyAfterConfiguredDuration(t *testing.T) {
	mt := mtest.New(t, mtest.NewOptions().ClientType(mtest.Mock))

	mt.Run("closes auction automatically", func(mt *mtest.T) {
		auctionEntity := &auction_entity.Auction{
			Id:          "auction-1",
			ProductName: "Notebook",
			Category:    "Eletronicos",
			Description: "Notebook em excelente estado",
			Condition:   auction_entity.New,
			Status:      auction_entity.Active,
			Timestamp:   time.Now(),
		}

		mt.AddMockResponses(
			mtest.CreateSuccessResponse(),
			bson.D{
				{Key: "ok", Value: 1},
				{Key: "n", Value: 1},
				{Key: "nModified", Value: 1},
			},
		)

		repository := NewAuctionRepository(mt.DB)
		repository.auctionDuration = 20 * time.Millisecond

		if err := repository.CreateAuction(context.Background(), auctionEntity); err != nil {
			t.Fatalf("expected auction to be created, got error: %v", err)
		}

		if !waitUntil(500*time.Millisecond, func() bool {
			return len(mt.GetAllStartedEvents()) >= 2
		}) {
			t.Fatalf("expected automatic close update to be executed")
		}

		startedEvents := mt.GetAllStartedEvents()
		insertCommand := startedEvents[0].Command
		if insertCommand.Lookup("insert").StringValue() != "auctions" {
			t.Fatalf("expected first command to insert auction, got %s", insertCommand)
		}

		updateCommand := startedEvents[1].Command
		updates, ok := updateCommand.Lookup("updates").ArrayOK()
		if !ok {
			t.Fatalf("expected update command to contain updates array")
		}

		firstUpdate, err := updates.IndexErr(0)
		if err != nil {
			t.Fatalf("expected at least one update operation: %v", err)
		}

		updateDoc := firstUpdate.Value().Document()
		filterDoc := updateDoc.Lookup("q").Document()
		if filterDoc.Lookup("_id").StringValue() != auctionEntity.Id {
			t.Fatalf("expected update filter to use auction id %s", auctionEntity.Id)
		}
		if auction_entity.AuctionStatus(filterDoc.Lookup("status").Int32()) != auction_entity.Active {
			t.Fatalf("expected update filter to close only active auctions")
		}

		setDoc := updateDoc.Lookup("u").Document().Lookup("$set").Document()
		closedStatus := auction_entity.AuctionStatus(setDoc.Lookup("status").Int32())
		if closedStatus != auction_entity.Completed {
			t.Fatalf("expected auction status to be %v, got %v", auction_entity.Completed, closedStatus)
		}
	})
}

func TestGetAuctionDuration(t *testing.T) {
	t.Setenv("AUCTION_DURATION", "30ms")
	t.Setenv("AUCTION_INTERVAL", "1h")

	if duration := getAuctionDuration(); duration != 30*time.Millisecond {
		t.Fatalf("expected AUCTION_DURATION to be preferred, got %v", duration)
	}
}

func TestGetAuctionDurationFallbackToAuctionInterval(t *testing.T) {
	t.Setenv("AUCTION_DURATION", "")
	t.Setenv("AUCTION_INTERVAL", "45ms")

	if duration := getAuctionDuration(); duration != 45*time.Millisecond {
		t.Fatalf("expected AUCTION_INTERVAL fallback, got %v", duration)
	}
}

func waitUntil(timeout time.Duration, condition func() bool) bool {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if condition() {
			return true
		}
		time.Sleep(5 * time.Millisecond)
	}

	return condition()
}
