package controllers

import (
	domain "Blogging-Platform-API/Domain"
	usecases "Blogging-Platform-API/Usecases"
	"net/http"

	"github.com/gin-gonic/gin"
)

type PostController struct {
	postUsecase *usecases.PostUsecase
}

func NewPostController(postUsecase *usecases.PostUsecase) *PostController {
	return &PostController{postUsecase: postUsecase}
}

func (pc *PostController) CreatePost(c *gin.Context) {
	var post domain.Post
	if err := c.ShouldBindJSON(&post); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := pc.postUsecase.CreatePost(&post)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, result)
}

func (pc *PostController) GetAllPosts(c *gin.Context) {
	posts, err := pc.postUsecase.GetAllPosts()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, posts)
}

func (pc *PostController) GetPostByID(c *gin.Context) {
	id := c.Param("id")
	post, err := pc.postUsecase.GetPostByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, post)
}

func (pc *PostController) UpdatePost(c *gin.Context) {
	id := c.Param("id")
	var post domain.Post
	if err := c.ShouldBindJSON(&post); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	post.ID = id
	updated, err := pc.postUsecase.UpdatePost(&post)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, updated)
}

func (pc *PostController) DeletePost(c *gin.Context) {
	id := c.Param("id")
	if err := pc.postUsecase.DeletePost(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.Status(http.StatusNoContent)
}
