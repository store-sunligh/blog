//go:generate swag init -g main.go -o ./docs
package main

import (
	"blog/config"
	"blog/database"
	"blog/logger"
	"blog/middleware"
	"blog/response"
	"blog/router"
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "blog/docs"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"go.uber.org/zap"
)

// @title           Blog Project API
// @version         1.0
// @description     基于 Gin + GORM + JWT 的用户管理系统 API 文档
// @termsOfService  http://swagger.io/terms/

// @contact.name    API Support
// @contact.url     http://www.swagger.io/support
// @contact.email   support@example.com

// @license.name    Apache 2.0
// @license.url     http://www.apache.org/licenses/LICENSE-2.0.html

// @host            localhost:8080
// @BasePath        /api

// @securityDefinitions.apikey  BearerAuth
// @in                          header
// @name                        Authorization
// @description                 请输入 Bearer {token} 格式的 JWT Token
func main() {
	// ==================== 1. 加载配置 ====================
	cfg := config.Load()
	// ==================== 2. 初始化日志（必须最先执行）====================
	logger.Init(cfg.Log.Path, cfg.Log.Level, cfg.Server.Mode)
	defer logger.Sync() // 程序退出时刷新日志缓冲区，防止日志丢失
	// ==================== 3. 初始化数据库 ====================
	database.Init(cfg)
	defer func() {
		if err := database.Close(); err != nil {
			logger.Log.Error("❌ Database close error", zap.Error(err))
		}
		logger.Log.Info("✅ Database connection closed")
	}()

	// ==================== 4. 设置 Gin 模式 ====================
	if cfg.Server.Mode == "release" {
		gin.SetMode(gin.ReleaseMode)
	} else {
		gin.SetMode(gin.DebugMode)
	}

	// ==================== 5. 创建路由引擎 ====================
	r := gin.New()

	// ==================== 6. 注册全局中间件 ====================
	// 6.1 恢复 Panic（防止单个请求崩溃导致整个服务宕机）
	r.Use(gin.Recovery())

	// 6.2 结构化日志中间件（Zap）
	r.Use(middleware.Logger())

	// 6.3 跨域中间件
	r.Use(middleware.CORS())

	//6.4 全局处理err
	r.Use(middleware.ErrorHandler())

	// ==================== 7. 注册路由 ====================
	// 7.1 Swagger 文档路由（仅非生产环境开放）
	if cfg.Server.Mode != "release" {
		r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
		logger.Log.Info("✅ Swagger docs available at /swagger/index.html")
	}

	// 7.2 健康检查接口（用于负载均衡器/K8s 探针）
	r.GET("/health", func(c *gin.Context) {
		response.Success(c, gin.H{
			"status":  "ok",
			"service": "my-project",
			"time":    time.Now().Format(time.RFC3339),
		})
	})
	// 7.3 业务路由（从 router 包注册）
	router.Setup(r)

	// ==================== 8. 创建 HTTP Server ====================
	// 不要使用 r.Run()，手动创建 http.Server 以获得更多控制权
	srv := &http.Server{
		Addr:         ":" + cfg.Server.Port,
		Handler:      r,
		ReadTimeout:  15 * time.Second, // 读取请求超时
		WriteTimeout: 30 * time.Second, // 写入响应超时
		IdleTimeout:  60 * time.Second, // 空闲连接超时
	}

	// ==================== 9. 在 Goroutine 中启动服务器 ====================
	go func() {
		logger.Log.Info("✅ Server is running",
			zap.String("addr", srv.Addr),
		)
		/*		log.Printf("🚀 Server starting at http://localhost%s", srv.Addr)
				log.Printf("📖 Swagger docs at http://localhost%s/swagger/index.html", srv.Addr)*/
		logger.Log.Info("🚀 Server starting",
			zap.String("url", "http://localhost"+srv.Addr),
		)

		logger.Log.Info("📖 Swagger docs available",
			zap.String("swagger_url", "http://localhost"+srv.Addr+"/swagger/index.html"),
		)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Log.Fatal("❌ Server failed to start", zap.Error(err))
		}
	}()

	// ==================== 10. 优雅关闭（Graceful Shutdown）====================
	// 监听系统信号，实现零停机部署
	quit := make(chan os.Signal, 1)
	// SIGINT: Ctrl+C
	// SIGTERM: docker stop / k8s pod termination / kill -15
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	sig := <-quit

	logger.Log.Info("📥 Received shutdown signal, shutting down gracefully...",
		zap.String("signal", sig.String()),
	)

	// 给正在处理的请求一个宽限期（最多 30 秒）
	// 超过此时间将强制关闭
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Shutdown 做了三件事：
	// 1. 停止接受新连接
	// 2. 等待已有连接上的请求处理完毕
	// 3. 超时后强制关闭
	if err := srv.Shutdown(ctx); err != nil {
		logger.Log.Error("⚠️ Server forced shutdown", zap.Error(err))
	}

	logger.Log.Info("✅ Server exited gracefully")
}
