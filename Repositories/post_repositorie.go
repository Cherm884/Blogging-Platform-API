package repositories

import domain "Blogging-Platform-API/Domain"

type PostRepository interface {
	// Define methods for interacting with the data source (e.g., database)
	CreatePost(post *domain.Post) (*domain.Post, error)
	GetPostByID(id string) (*domain.Post, error)
	UpdatePost(post *domain.Post) (*domain.Post, error)
	DeletePost(id string) error
	GetAllPosts() ([]*domain.Post, error)
}