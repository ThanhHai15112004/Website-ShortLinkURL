package main

import (
	"context"
	"fmt"
	"log"
	"url-shortener/internal/config"
	"url-shortener/pkg/database"
)

func main() {
	cfg := config.LoadConfig()
	fmt.Println("Server dang chay tại cong:", cfg.Port)

	mongoClient, err := database.ConnectMongoDB(cfg.MongoURI)
	if err != nil {
		log.Fatalf("Khong the ket noi den MongoDB: %v", err)
	}

	defer func() {
		if err = mongoClient.Disconnect(context.TODO()); err != nil {
			panic(err)
		}
	}()
}
