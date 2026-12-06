package app

import (
	"fmt"

	"github.com/spf13/viper"
)

// Config 应用总配置
type Config struct {
	Server    ServerConfig               `mapstructure:"server"`
	Database  DatabaseConfig             `mapstructure:"database"`
	Redis     RedisConfig                `mapstructure:"redis"`
	JWT       JWTConfig                  `mapstructure:"jwt"`
	RBAC      RBACConfig                 `mapstructure:"rbac"`
	Log       LogConfig                  `mapstructure:"log"`
	Tracing   TracingConfig              `mapstructure:"tracing"`
	Metrics   MetricsConfig              `mapstructure:"metrics"`
	RateLimit RateLimitConfig            `mapstructure:"ratelimit"`
	Storage   StorageConfig              `mapstructure:"storage"`
	Cron      CronConfig                 `mapstructure:"cron"`
	XXLJob    XXLJobConfig               `mapstructure:"xxljob"`
	Profiles  map[string]ProfileOverride `mapstructure:"profiles"`
}

// XXLJobConfig xxl-job 执行器配置
type XXLJobConfig struct {
	Enabled      bool   `mapstructure:"enabled"`
	ServerAddr   string `mapstructure:"server_addr"`   // 调度中心地址，如 http://127.0.0.1:8080/xxl-job-admin
	AccessToken  string `mapstructure:"access_token"`  // 通信令牌
	ExecutorIP   string `mapstructure:"executor_ip"`   // 执行器 IP，为空自动获取
	ExecutorPort string `mapstructure:"executor_port"` // 执行器端口，默认 9999
	RegistryKey  string `mapstructure:"registry_key"`  // 执行器名称（AppName）
	LogDir       string `mapstructure:"log_dir"`       // 任务日志目录
}

// ServerConfig 服务器配置
type ServerConfig struct {
	HTTPPort int    `mapstructure:"http_port"`
	GRPCPort int    `mapstructure:"grpc_port"`
	Mode     string `mapstructure:"mode"`
}

// DatabaseConfig 数据库配置
type DatabaseConfig struct {
	Driver   string `mapstructure:"driver"`
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	DBName   string `mapstructure:"dbname"`
	User     string `mapstructure:"user"`
	Password string `mapstructure:"password"`
}

// RedisConfig Redis 配置
type RedisConfig struct {
	Addr     string `mapstructure:"addr"`
	Password string `mapstructure:"password"`
	DB       int    `mapstructure:"db"`
}

// JWTConfig JWT 鉴权配置
type JWTConfig struct {
	Secret    string `mapstructure:"secret"`
	ExpiresIn int    `mapstructure:"expires_in"`
}

// LogConfig 日志配置
type LogConfig struct {
	Level  string `mapstructure:"level"`
	Format string `mapstructure:"format"`
}

// RBACConfig RBAC 权限配置
type RBACConfig struct {
	SeedEnabled bool `mapstructure:"seed_enabled"`
}

// TracingConfig 分布式追踪配置
type TracingConfig struct {
	Enabled     bool   `mapstructure:"enabled"`
	ServiceName string `mapstructure:"service_name"`
	Endpoint    string `mapstructure:"endpoint"` // OTLP HTTP endpoint
	Insecure    bool   `mapstructure:"insecure"` // 开发环境跳过 TLS
}

// MetricsConfig Prometheus 指标配置
type MetricsConfig struct {
	Enabled   bool   `mapstructure:"enabled"`
	Path      string `mapstructure:"path"`      // 默认 /metrics
	Namespace string `mapstructure:"namespace"` // 指标名前缀，留空则不加前缀
}

// RateLimitConfig 请求限流配置
type RateLimitConfig struct {
	Enabled   bool    `mapstructure:"enabled"`
	Rate      float64 `mapstructure:"rate"`       // 每秒请求数
	Burst     int     `mapstructure:"burst"`      // 突发上限
	Backend   string  `mapstructure:"backend"`    // memory / redis
	KeyPrefix string  `mapstructure:"key_prefix"` // Redis key 前缀，默认 "rl:"
}

// StorageConfig 文件存储配置
type StorageConfig struct {
	Driver string             `mapstructure:"driver"` // local / oss
	Local  LocalStorageConfig `mapstructure:"local"`
	OSS    OSSStorageConfig   `mapstructure:"oss"`
}

// LocalStorageConfig 本地磁盘存储配置
type LocalStorageConfig struct {
	BaseDir string `mapstructure:"base_dir"` // 默认 ./uploads
	BaseURL string `mapstructure:"base_url"` // 如 /uploads
}

// OSSStorageConfig 阿里云 OSS 存储配置
type OSSStorageConfig struct {
	Endpoint        string `mapstructure:"endpoint"`
	AccessKeyID     string `mapstructure:"access_key_id"`
	AccessKeySecret string `mapstructure:"access_key_secret"`
	Bucket          string `mapstructure:"bucket"`
	Prefix          string `mapstructure:"prefix"`
	CDNURL          string `mapstructure:"cdn_url"`
}

// CronConfig 定时任务配置
type CronConfig struct {
	Enabled   bool   `mapstructure:"enabled"`
	Locker    string `mapstructure:"locker"`     // memory / redis
	KeyPrefix string `mapstructure:"key_prefix"` // Redis 锁 key 前缀
}

// GlobalConfig 全局配置实例（启动时加载一次）
var GlobalConfig *Config

// LoadConfig 加载配置文件
func LoadConfig(path string) (*Config, error) {
	viper.SetConfigFile(path)
	viper.SetConfigType("yaml")

	// 支持环境变量覆盖（前缀 DD_）
	viper.SetEnvPrefix("DD")
	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("read config failed: %w", err)
	}

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("unmarshal config failed: %w", err)
	}

	GlobalConfig = &cfg
	return &cfg, nil
}
