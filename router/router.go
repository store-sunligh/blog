package router

import (
	"blog/controller"
	"blog/database"
	"blog/middleware"
	"blog/repository"
	"blog/service"

	"github.com/gin-gonic/gin"
)

func Setup(r *gin.Engine) {
	// 依赖注入
	userRepo := repository.NewUserRepository(database.DB)
	userSvc := service.NewUserService(userRepo)
	userCtrl := controller.NewUserController(userSvc)

	postRepo := repository.NewPostRepository(database.DB)
	postSvc := service.NewPostService(postRepo)
	postCtrl := controller.NewPostController(postSvc)

	commentRepo := repository.NewCommentRepository(database.DB)
	commentSvc := service.NewCommentService(commentRepo, postRepo)
	commentCtrl := controller.NewCommentController(commentSvc)

	api := r.Group("/api")
	{
		// ========== 公开接口（无需鉴权）==========
		auth := api.Group("/auth")
		{
			auth.POST("/login", userCtrl.Login) // 登录
			// 注册接口（公开）
			auth.POST("/register", userCtrl.Create)
		}

		// ========== 需鉴权接口 ==========
		authorized := api.Group("")
		authorized.Use(middleware.AuthMiddleware()) // 应用 JWT 中间件
		{
			// 文章管理
			posts := authorized.Group("/post")
			{
				posts.POST("", postCtrl.CreatePost)
				posts.GET("", postCtrl.QueryPosts)
				posts.GET("/:id", postCtrl.QueryPost)
				posts.PUT("/:id", postCtrl.UpdatePost)
				posts.DELETE("/:id", postCtrl.DeletePost)
			}
			commnets := authorized.Group("/posts/:id/comments")
			{
				commnets.POST("", commentCtrl.CreateComment)
				commnets.GET("", commentCtrl.GetComments)
			}

		}
	}
}
