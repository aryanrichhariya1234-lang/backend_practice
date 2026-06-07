package config

import (
	"context"
	"log"
	"os"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var DB *mongo.Database

func ConnectDB() {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*10)
	defer cancel()

	MongoDBUrl := os.Getenv("MONGODB_URL")
	client, err := mongo.Connect(context.Background(), options.Client().ApplyURI(MongoDBUrl))
	if err != nil {
		log.Println("Can't connect to the database ", err)
	}
	err = client.Ping(ctx, nil)
	if err != nil {
		log.Println("Database not resposnding ")
	}
	DB = client.Database("test")
}
