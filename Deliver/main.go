package main

import (
	"Blogging-Platform-API/Deliver/controllers"
	"Blogging-Platform-API/Deliver/routers"
	infrastructure "Blogging-Platform-API/Infrastructure"
	usecases "Blogging-Platform-API/Usecases"
	"context"
	"fmt"
	"log"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func main() {
	client, err := mongo.Connect(context.TODO(), options.Client().ApplyURI("mongodb://localhost:27017"))
	if err != nil {
		log.Fatal(err)
	}

	if err := client.Ping(context.TODO(), nil); err != nil {
		log.Fatal(err)
	}
	fmt.Println("Connected to MongoDB!")

	db := client.Database("blog_db")

	repo := infrastructure.NewMongoPostRepository(db)
	usecase := usecases.NewPostUsecase(repo)
	controller := controllers.NewPostController(usecase)

	r := routers.SetupRouter(controller)
	r.Run(":8080")
}
