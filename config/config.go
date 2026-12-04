package config

import (
	loggers "blog/logger"
	"errors"
	"fmt"
	"strings"

	"github.com/spf13/viper"
	"go.uber.org/zap"
)

type Config struct {
	Server   ServerConfig   `mapstructure:"server"`
	Database DatabaseConfig `mapstructure:"database"`
	JWT      JWTConfig      `mapstructure:"jwt"`
	LogDB    LogDBConfig    `mapstructure:"logdb"`
	Log      LogConfig      `mapstructure:"log"`
}

type ServerConfig struct {
	Port string `mapstructure:"port"`
	Host string `mapstructure:"host"`
	Mode string `mapstructure:"mode"`
}
type DatabaseConfig struct {
	Host            string `mapstructure:"host"`
	Port            int    `mapstructure:"port"`
	User            string `mapstructure:"user"`
	Password        string `mapstructure:"password"`
	DBName          string `mapstructure:"dbname"`
	Charset         string `mapstructure:"charset"`
	Loc             string `mapstructure:"loc"`
	MaxIdleConns    int    `mapstructure:"max_idle_conns"`
	MaxOpenConns    int    `mapstructure:"max_open_conns"`
	ConnMaxLifetime int    `mapstructure:"conn_max_lifetime"`  // 连接最大存活时间（秒）
	ConnMaxIdleTime int    `mapstructure:"conn_max_idle_time"` // 空闲连接最大存活时间（秒）
}
type JWTConfig struct {
	Secret string `mapstructure:"secret"`
	Expire int    `mapstructure:"expire"` // 小时
	Issuer string `mapstructure:"issuer"`
}
type LogDBConfig struct {
	Level         string `mapstructure:"level"`
	SlowThreshold int    `mapstructure:"slow_threshold"`
	Colorful      bool   `mapstructure:"colorful"`
}
type LogConfig struct {
	Path  string `mapstructure:"path"`  // 日志文件路径
	Level string `mapstructure:"level"` // 日志级别：debug/info/warn/error
}

var AppConfig *Config

func Load() *Config {

	v := viper.New()

	// 1. 指定配置文件（config.yaml，格式由扩展名自动识别）
	v.SetConfigFile("config.yaml")

	// 2. 环境变量自动绑定：
	//    APP_DATABASE_PASSWORD → database.password
	//    APP_SERVER_PORT       → server.port
	v.SetEnvPrefix("APP")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	// 3. 兜底默认值（配置文件/环境变量都缺失时生效）
	v.SetDefault("server.port", "8080")
	v.SetDefault("server.mode", "debug")
	v.SetDefault("database.charset", "utf8mb4")
	v.SetDefault("database.loc", "Local")
	v.SetDefault("database.max_idle_conns", 10)
	v.SetDefault("database.max_open_conns", 100)
	v.SetDefault("database.conn_max_lifetime", 3600)
	v.SetDefault("log.level", "info")
	// 4. 读取配置文件（文件不存在不致命，仍可用环境变量/默认值运行）
	if err := v.ReadInConfig(); err != nil {
		var notFound viper.ConfigFileNotFoundError
		if !errors.As(err, &notFound) {
			// 非“文件缺失”类错误（如格式错误）才终止
			loggers.Log.Fatal("❌ Failed to read config file", zap.Error(err))
		}
		loggers.Log.Warn("config.yaml not found, falling back to env/defaults", zap.Error(err))
	}

	// 5. 反序列化到强类型结构体
	cfg := &Config{}
	if err := v.Unmarshal(cfg); err != nil {
		loggers.Log.Fatal("❌ Failed to parse config", zap.Error(err))
	}

	AppConfig = cfg
	return cfg
}

// DSN 生成数据库连接字符串
func (d *DatabaseConfig) DSN() string {
	sprintf := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=%s&parseTime=True&loc=%s",
		d.User,
		d.Password,
		d.Host,
		d.Port,
		d.DBName,
		d.Charset,
		d.Loc,
	)
	//loggers.Log.Info(sprintf)
	return sprintf
}
