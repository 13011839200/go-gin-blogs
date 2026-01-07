package router

import (
	"go-gin-blogs/api/handler"
	"go-gin-blogs/pkg/middleware"

	"github.com/gin-gonic/gin"
)

func Init() *gin.Engine {
	r := gin.Default()
	// 全局中间件
	r.Use(middleware.LoggerMiddleware())

	// 公开接口
	public := r.Group("/api/v1")
	{
		authHandler := handler.NewAuthHandler()
		public.POST("/register", authHandler.Register)
		public.POST("/login", authHandler.Login)

		postHandler := handler.NewPostHandler()
		public.GET("/posts", postHandler.GetList)
		public.GET("/posts/:id", postHandler.GetByID)
	}

	// 需认证接口
	private := r.Group("/api/v1")
	private.Use(middleware.AuthMiddleware())
	{
		postHandler := handler.NewPostHandler()
		private.POST("/posts", postHandler.Create)
		private.PUT("/posts/:id", postHandler.Update)
		private.DELETE("/posts/:id", postHandler.Delete)

		commentHandler := handler.NewCommentHandler()
		private.POST("/posts/comments/:post_id", commentHandler.Create)
		private.GET("/posts/comments/:post_id", commentHandler.GetList)
		private.DELETE("/posts/comments/:post_id", commentHandler.ClearCommentsByPostId)
	}

	return r
}
