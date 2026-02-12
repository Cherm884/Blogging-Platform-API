package usecases

import (
	domain "Blogging-Platform-API/Domain"
	repositories "Blogging-Platform-API/Repositories"
)

type PostUsecase struct {
	repo repositories.PostRepository
}

func NewPostUsecase(repo repositories.PostRepository) *PostUsecase {
	return &PostUsecase{repo: repo}
}

func (u *PostUsecase) CreatePost(post *domain.Post) (*domain.Post, error) {
	return u.repo.CreatePost(post)
}

func (u *PostUsecase) GetPostByID(id string) (*domain.Post, error) {
	return u.repo.GetPostByID(id)
}

func (u *PostUsecase) GetAllPosts() ([]*domain.Post, error) {
	return u.repo.GetAllPosts()
}
func (u *PostUsecase) UpdatePost(post *domain.Post) (*domain.Post, error) {
	return u.repo.UpdatePost(post)
}

func (u *PostUsecase) DeletePost(id string) error {
	return u.repo.DeletePost(id)
}
