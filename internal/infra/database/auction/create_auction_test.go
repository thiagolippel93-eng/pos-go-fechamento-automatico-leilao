package auction_test

import (
	"context"
	"fullcycle-auction_go/configuration/database/mongodb"
	"fullcycle-auction_go/internal/entity/auction_entity"
	"fullcycle-auction_go/internal/infra/database/auction"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/joho/godotenv"
	"github.com/stretchr/testify/assert"
)

func getProjectRoot() string {
	_, filename, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(filename), "..", "..", "..", "..")
}

func TestAuctionAutoClose(t *testing.T) {
	rootDir := getProjectRoot()
	envPath := filepath.Join(rootDir, "cmd", "auction", ".env")

	if err := godotenv.Load(envPath); err != nil {
		t.Skipf("Skipping integration test: .env file not found at %s", envPath)
	}

	connectCtx, connectCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer connectCancel()

	databaseConnection, err := mongodb.NewMongoDBConnection(connectCtx)
	if err != nil {
		t.Skipf("Skipping integration test: could not connect to MongoDB: %v", err)
	}

	ctx := context.Background()

	os.Setenv("AUCTION_DURATION", "2s")
	defer os.Unsetenv("AUCTION_DURATION")

	repo := auction.NewAuctionRepository(databaseConnection)

	auctionEntity, createErr := auction_entity.CreateAuction(
		"Test Product",
		"Electronics",
		"This is a test auction product description for testing purposes",
		auction_entity.New,
	)
	assert.Nil(t, createErr)
	assert.NotNil(t, auctionEntity)

	insertErr := repo.CreateAuction(ctx, auctionEntity)
	assert.Nil(t, insertErr)

	foundAuction, findErr := repo.FindAuctionById(ctx, auctionEntity.Id)
	assert.Nil(t, findErr)
	assert.Equal(t, auction_entity.Active, foundAuction.Status)

	time.Sleep(3 * time.Second)

	foundAuctionAfter, findErrAfter := repo.FindAuctionById(ctx, auctionEntity.Id)
	assert.Nil(t, findErrAfter)
	assert.Equal(t, auction_entity.Completed, foundAuctionAfter.Status)

	databaseCollection := databaseConnection.Collection("auctions")
	_, _ = databaseCollection.DeleteOne(ctx, map[string]string{"_id": auctionEntity.Id})
}
