package routers

import (
	"Blogging-Platform-API/Deliver/controllers"

	"github.com/gin-gonic/gin"
)

func SetupRouter(
	postController *controllers.PostController,
) *gin.Engine {
	router := gin.Default()

	postRoutes := router.Group("/posts")
	{
		postRoutes.POST("", postController.CreatePost)
		postRoutes.GET("", postController.GetAllPosts)
		postRoutes.GET("/:id", postController.GetPostByID)
		postRoutes.PUT("/:id", postController.UpdatePost)
		postRoutes.DELETE("/:id", postController.DeletePost)
	}
	return router
}
