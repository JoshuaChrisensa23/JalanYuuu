package database

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"jalanyuu-be/internal/config"
)

// ConnectMongo initializes the MongoDB client and returns the target database.
func ConnectMongo(cfg *config.Config) (*mongo.Client, *mongo.Database, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	client, err := mongo.Connect(options.Client().ApplyURI(cfg.MongoURI))
	if err != nil {
		return nil, nil, err
	}

	if err := client.Ping(ctx, nil); err != nil {
		return nil, nil, err
	}

	db := client.Database(cfg.MongoDB)
	photos := db.Collection("destination_photos")
	_, _ = photos.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys: bson.D{
			{Key: "destination_id", Value: 1},
			{Key: "is_official", Value: -1},
			{Key: "uploader_level", Value: -1},
			{Key: "created_at", Value: -1},
		},
	})

	metadata := db.Collection("destination_metadata")
	_, _ = metadata.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{
			Keys:    bson.D{{Key: "destination_id", Value: 1}},
			Options: options.Index().SetUnique(true),
		},
		{
			Keys: bson.D{{Key: "province", Value: 1}},
		},
		{
			Keys: bson.D{{Key: "source", Value: 1}},
		},
	})

	return client, db, nil
}
