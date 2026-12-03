package config

import (
	loggers "blog/logger"
	"fmt"
	"os"

	"go.uber.org/zap"
	"gopkg.in/yaml.v3"
)

type Config struct {
	Server   ServerConfig   `mapstructure:"server"`
	Database DatabaseConfig `mapstructure:"database"`
	JWT      JWTConfig      `mapstructure:"jwt"`
	LogDB    LogDBConfig    `yaml:"logdb"`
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
	MaxIdleConns    int    `yaml:"max_idle_conns"`
	MaxOpenConns    int    `yaml:"max_open_conns"`
	ConnMaxLifetime int    `yaml:"conn_max_lifetime"`  // 连接最大存活时间（秒）
	ConnMaxIdleTime int    `yaml:"conn_max_idle_time"` // 空闲连接最大存活时间（秒）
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
	Path  string `yaml:"path"`  // 日志文件路径
	Level string `yaml:"level"` // 日志级别：debug/info/warn/error
}

var AppConfig *Config

func Load() *Config {
	// 简化配置加载，实际应该使用 Viper
	cfg := &Config{}

	data, err := os.ReadFile("config.yaml")
	if err != nil {
		loggers.Log.Fatal("❌ Failed to read config file", zap.Error(err))
		os.Exit(1)
	}

	if err := yaml.Unmarshal(data, cfg); err != nil {
		loggers.Log.Fatal("❌ Failed to parse config file", zap.Error(err))
		os.Exit(1)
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
	loggers.Log.Info(sprintf)
	return sprintf
}
