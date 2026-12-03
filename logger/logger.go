package logger

import (
	"os"
	"path/filepath"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gopkg.in/natefinch/lumberjack.v2"
)

var Log *zap.Logger

// Init 初始化日志
func Init(logPath string, level string, env string) {
	// 1. 设置日志级别
	var zapLevel zapcore.Level
	switch level {
	case "debug":
		zapLevel = zapcore.DebugLevel
	case "info":
		zapLevel = zapcore.InfoLevel
	case "warn":
		zapLevel = zapcore.WarnLevel
	case "error":
		zapLevel = zapcore.ErrorLevel
	default:
		zapLevel = zapcore.InfoLevel
	}

	// 2. 日志编码配置（人类可读格式）
	encoderConfig := zapcore.EncoderConfig{
		TimeKey:        "time",
		LevelKey:       "level",
		NameKey:        "logger",
		CallerKey:      "caller",
		FunctionKey:    zapcore.OmitKey,
		MessageKey:     "msg",
		StacktraceKey:  "stacktrace",
		LineEnding:     zapcore.DefaultLineEnding,
		EncodeLevel:    zapcore.CapitalColorLevelEncoder, // 控制台彩色输出
		EncodeTime:     zapcore.ISO8601TimeEncoder,
		EncodeDuration: zapcore.StringDurationEncoder,
		EncodeCaller:   zapcore.ShortCallerEncoder,
	}

	// 生产环境使用 JSON 格式（方便日志采集）
	if env == "production" {
		encoderConfig.EncodeLevel = zapcore.CapitalLevelEncoder
	}

	// 3. 控制台输出（开发环境）
	consoleWriter := zapcore.AddSync(os.Stdout)
	consoleCore := zapcore.NewCore(
		zapcore.NewConsoleEncoder(encoderConfig),
		consoleWriter,
		zapLevel,
	)

	// 4. 文件输出（日志轮转）
	if logPath != "" {
		// 确保日志目录存在
		logDir := filepath.Dir(logPath)
		os.MkdirAll(logDir, 0755)

		fileWriter := zapcore.AddSync(&lumberjack.Logger{
			Filename:   logPath,
			MaxSize:    100,  // 单个文件最大 100MB
			MaxBackups: 10,   // 最多保留 10 个备份
			MaxAge:     30,   // 最多保留 30 天
			Compress:   true, // 压缩旧日志
		})

		// 文件使用 JSON 格式
		jsonEncoder := zapcore.NewJSONEncoder(encoderConfig)
		fileCore := zapcore.NewCore(jsonEncoder, fileWriter, zapLevel)

		// 5. 同时输出到控制台和文件
		core := zapcore.NewTee(consoleCore, fileCore)
		Log = zap.New(core, zap.AddCaller(), zap.AddCallerSkip(1))
	} else {
		// 仅输出到控制台
		Log = zap.New(consoleCore, zap.AddCaller(), zap.AddCallerSkip(1))
	}

	// 6. 设置全局 logger
	zap.ReplaceGlobals(Log)
}

// Sync 刷新日志缓冲区（程序退出时调用）
func Sync() {
	if Log != nil {
		Log.Sync()
	}
}
