package infrastructure

import (
	domain "Blogging-Platform-API/Domain"
	repositories "Blogging-Platform-API/Repositories"
	"context"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type MongoPostRepository struct {
	collection *mongo.Collection
}

func NewMongoPostRepository(db *mongo.Database) repositories.PostRepository {
	return &MongoPostRepository{
		collection: db.Collection("posts"),
	}
}

// CreatePost implements [repositories.PostRepository].
func (m *MongoPostRepository) CreatePost(post *domain.Post) (*domain.Post, error) {
	post.CreatedAt = time.Now()
	post.UpdatedAt = time.Now()
	result, err := m.collection.InsertOne(context.TODO(), post)
	if err != nil {
		return nil, err
	}

	post.ID = result.InsertedID.(primitive.ObjectID).Hex()
	return post, nil
}

// DeletePost implements [repositories.PostRepository].
func (m *MongoPostRepository) DeletePost(id string) error {
	// try ObjectID first, fall back to string _id if needed
	objectID, err := primitive.ObjectIDFromHex(id)
	var result *mongo.DeleteResult
	if err == nil {
		result, err = m.collection.DeleteOne(context.TODO(), bson.M{"_id": objectID})
	} else {
		result, err = m.collection.DeleteOne(context.TODO(), bson.M{"_id": id})
	}
	if err != nil {
		return err
	}
	if result.DeletedCount == 0 {
		return errors.New("post not found")
	}
	return nil
}

// GetAllPosts implements [repositories.PostRepository].
func (m *MongoPostRepository) GetAllPosts() ([]*domain.Post, error) {
	var posts []*domain.Post

	cursor, err := m.collection.Find(context.TODO(), bson.M{})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.TODO())

	if err = cursor.All(context.TODO(), &posts); err != nil {
		return nil, err
	}
	return posts, nil
}

// GetPostByID implements [repositories.PostRepository].
func (m *MongoPostRepository) GetPostByID(id string) (*domain.Post, error) {
	var post domain.Post
	// try ObjectID lookup first, then fall back to string _id
	objectID, err := primitive.ObjectIDFromHex(id)
	if err == nil {
		err = m.collection.FindOne(context.TODO(), bson.M{"_id": objectID}).Decode(&post)
		if err == nil {
			return &post, nil
		}
		if err != mongo.ErrNoDocuments {
			return nil, err
		}
	}

	// fallback: try matching _id as a string
	err = m.collection.FindOne(context.TODO(), bson.M{"_id": id}).Decode(&post)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, errors.New("post not found")
		}
		return nil, err
	}
	return &post, nil
}

// UpdatePost implements [repositories.PostRepository].
func (m *MongoPostRepository) UpdatePost(post *domain.Post) (*domain.Post, error) {
	objectID, err := primitive.ObjectIDFromHex(post.ID)
	if err != nil {
		return nil, errors.New("invalid post id")
	}

	post.UpdatedAt = time.Now()

	update := bson.M{
		"$set": bson.M{
			"title":     post.Title,
			"content":   post.Content,
			"category":  post.Category,
			"tags":      post.Tags,
			"updatedAt": post.UpdatedAt,
		},
	}
	_, err = m.collection.UpdateOne(context.TODO(), bson.M{"_id": objectID}, update)
	if err != nil {
		return nil, err
	}

	return post, nil
}
