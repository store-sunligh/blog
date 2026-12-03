package database

import (
	"fmt"
	"log"
	"time"

	"blog/config"
	loggers "blog/logger"
	"blog/models"

	"go.uber.org/zap"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// DB 全局数据库实例
var DB *gorm.DB

// Init 初始化数据库连接
func Init(cfg *config.Config) {
	// 1. 拼接 DSN
	dsn := cfg.Database.DSN()

	// 2. 配置日志级别
	var logLevel logger.LogLevel
	switch cfg.LogDB.Level {
	case "silent":
		logLevel = logger.Silent
	case "error":
		logLevel = logger.Error
	case "warn":
		logLevel = logger.Warn
	default:
		logLevel = logger.Info
	}

	// 3. 自定义 GORM Logger
	newLogger := logger.New(
		log.New(&gormLogWriter{}, "", log.LstdFlags),
		logger.Config{
			SlowThreshold:             time.Duration(cfg.LogDB.SlowThreshold) * time.Millisecond,
			LogLevel:                  logLevel,
			IgnoreRecordNotFoundError: true,
			Colorful:                  cfg.LogDB.Colorful,
		},
	)

	// 4. 连接数据库
	var err error
	DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: newLogger,
		// 跳过默认事务（提升单条写操作性能）
		SkipDefaultTransaction: true,
		// 预编译语句缓存（提升重复查询性能）
		PrepareStmt: true,
		// 禁用外键约束检查（提升批量操作性能，按需开启）
		DisableForeignKeyConstraintWhenMigrating: true,
	})
	if err != nil {
		loggers.Log.Fatal("❌ Failed to connect database", zap.Error(err))
	}

	// 5. 设置连接池（可选，推荐）
	sqlDB, err := DB.DB()
	if err != nil {
		loggers.Log.Fatal("❌ Failed to get sql.DB", zap.Error(err))
	}
	// 设置连接池参数
	sqlDB.SetMaxIdleConns(cfg.Database.MaxIdleConns)                                    // 最大空闲连接数
	sqlDB.SetMaxOpenConns(cfg.Database.MaxOpenConns)                                    // 最大打开连接数
	sqlDB.SetConnMaxLifetime(time.Duration(cfg.Database.ConnMaxLifetime) * time.Second) // 连接最大存活时间
	sqlDB.SetConnMaxIdleTime(time.Duration(cfg.Database.ConnMaxIdleTime) * time.Second)

	// 6. 测试连接
	if err := sqlDB.Ping(); err != nil {
		loggers.Log.Fatal("❌ Failed to ping database", zap.Error(err))
	}
	// 7. 自动迁移
	if err := DB.AutoMigrate(
		&models.User{},
		&models.Post{},
		&models.Comment{},
		// 后续新增模型在这里追加，例如 &models.Post{},
	); err != nil {
		loggers.Log.Fatal("❌ Failed to migrate database", zap.Error(err))
	}

	loggers.Log.Info("✅ Database connected and migrated successfully",
		zap.Int("max_idle_conns", cfg.Database.MaxIdleConns),
		zap.Int("max_open_conns", cfg.Database.MaxOpenConns),
	)
}

// Close 关闭数据库连接
func Close() error {
	if DB == nil {
		return nil
	}
	sqlDB, err := DB.DB()
	if err != nil {
		return fmt.Errorf("failed to get sql.DB: %w", err)
	}
	return sqlDB.Close()
}

type gormLogWriter struct{}

func (w *gormLogWriter) Write(p []byte) (n int, err error) {
	loggers.Log.Info(string(p))
	return len(p), nil
}
