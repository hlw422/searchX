package config

import (
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	Server        ServerConfig        `mapstructure:"server"`
	Services      ServerConfig        `mapstructure:"server"`
	Database      DatabaseConfig      `mapstructure:"database"`
	Elasticsearch ElasticsearchConfig `mapstructure:"database.elasticsearch"`
	Kafka         KafkaConfig         `mapstructure:"database.kafka"`
	MySQL         MySQLConfig         `mapstructure:"database.mysql"`
	Redis         RedisConfig         `mapstructure:"database.redis"`
	MinIO         MinIOConfig         `mapstructure:"database.minio"`
	JWT           JWTConfig           `mapstructure:"jwt"`
	Log           LogConfig           `mapstructure:"log"`
	Logger        LogConfig           `mapstructure:"log"`
	Metrics       MetricsConfig       `mapstructure:"metrics"`
	Tracing       TracingConfig       `mapstructure:"tracing"`
	Crawler       CrawlerConfig       `mapstructure:"crawler"`
	AI            AIConfig            `mapstructure:"ai"`
	Recommend     RecommendConfig     `mapstructure:"recommend"`
}

type ServerConfig struct {
	Gateway        ServiceConfig `mapstructure:"gateway"`
	UserService    ServiceConfig `mapstructure:"user_service"`
	SearchService  ServiceConfig `mapstructure:"search_service"`
	IndexService   ServiceConfig `mapstructure:"index_service"`
	CrawlerService ServiceConfig `mapstructure:"crawler_service"`
	ContentService ServiceConfig `mapstructure:"content_service"`
	RecommendService ServiceConfig `mapstructure:"recommend_service"`
	AnalyticsService ServiceConfig `mapstructure:"analytics_service"`
	AIService      ServiceConfig `mapstructure:"ai_service"`
}

type ServiceConfig struct {
	Host         string        `mapstructure:"host"`
	Port         int           `mapstructure:"port"`
	HTTPPort     int           `mapstructure:"http_port"`
	GRPCPort     int           `mapstructure:"grpc_port"`
	MetricsPort  int           `mapstructure:"metrics_port"`
	Mode         string        `mapstructure:"mode"`
	ReadTimeout  time.Duration `mapstructure:"read_timeout"`
	WriteTimeout time.Duration `mapstructure:"write_timeout"`
	IdleTimeout  time.Duration `mapstructure:"idle_timeout"`
}

type DatabaseConfig struct {
	MySQL       MySQLConfig       `mapstructure:"mysql"`
	Redis       RedisConfig       `mapstructure:"redis"`
	Elasticsearch ElasticsearchConfig `mapstructure:"elasticsearch"`
	Kafka       KafkaConfig       `mapstructure:"kafka"`
	MinIO       MinIOConfig       `mapstructure:"minio"`
}

type MySQLConfig struct {
	Host         string `mapstructure:"host"`
	Port         int    `mapstructure:"port"`
	Username     string `mapstructure:"username"`
	Password     string `mapstructure:"password"`
	Database     string `mapstructure:"database"`
	Charset      string `mapstructure:"charset"`
	ParseTime    bool   `mapstructure:"parse_time"`
	Loc          string `mapstructure:"loc"`
	MaxIdleConns int    `mapstructure:"max_idle_conns"`
	MaxOpenConns int    `mapstructure:"max_open_conns"`
	ConnMaxLifetime int `mapstructure:"conn_max_lifetime"`
}

type RedisConfig struct {
	Host         string        `mapstructure:"host"`
	Port         int           `mapstructure:"port"`
	Password     string        `mapstructure:"password"`
	DB           int           `mapstructure:"db"`
	PoolSize     int           `mapstructure:"pool_size"`
	MinIdleConns int           `mapstructure:"min_idle_conns"`
	DialTimeout  time.Duration `mapstructure:"dial_timeout"`
	ReadTimeout  time.Duration `mapstructure:"read_timeout"`
	WriteTimeout time.Duration `mapstructure:"write_timeout"`
	PoolTimeout  time.Duration `mapstructure:"pool_timeout"`
}

type ElasticsearchConfig struct {
	Addresses    []string `mapstructure:"addresses"`
	Username     string   `mapstructure:"username"`
	Password     string   `mapstructure:"password"`
	MaxIdleConns int      `mapstructure:"max_idle_conns"`
	MaxOpenConns int      `mapstructure:"max_open_conns"`
}

type KafkaConfig struct {
	Brokers  []string          `mapstructure:"brokers"`
	GroupID  string            `mapstructure:"group_id"`
	ClientID string            `mapstructure:"client_id"`
	Topics   map[string]string `mapstructure:"topics"`
}

type MinIOConfig struct {
	Endpoint   string `mapstructure:"endpoint"`
	AccessKey  string `mapstructure:"access_key"`
	SecretKey  string `mapstructure:"secret_key"`
	UseSSL     bool   `mapstructure:"use_ssl"`
	BucketName string `mapstructure:"bucket_name"`
}

type JWTConfig struct {
	Secret        string        `mapstructure:"secret"`
	AccessTokenTTL time.Duration `mapstructure:"access_token_ttl"`
	RefreshTokenTTL time.Duration `mapstructure:"refresh_token_ttl"`
}

type LogConfig struct {
	Level  string    `mapstructure:"level"`
	Format string    `mapstructure:"format"`
	Output string    `mapstructure:"output"`
	File   FileLog   `mapstructure:"file"`
}

type FileLog struct {
	Path       string `mapstructure:"path"`
	MaxSize    int    `mapstructure:"max_size"`
	MaxBackups int    `mapstructure:"max_backups"`
	MaxAge     int    `mapstructure:"max_age"`
	Compress   bool   `mapstructure:"compress"`
}

type MetricsConfig struct {
	Enabled bool   `mapstructure:"enabled"`
	Path    string `mapstructure:"path"`
	Port    int    `mapstructure:"port"`
}

type TracingConfig struct {
	Enabled bool         `mapstructure:"enabled"`
	Jaeger  JaegerConfig `mapstructure:"jaeger"`
}

type JaegerConfig struct {
	Endpoint    string  `mapstructure:"endpoint"`
	SamplerType string  `mapstructure:"sampler_type"`
	SamplerParam float64 `mapstructure:"sampler_param"`
}

type CrawlerConfig struct {
	UserAgent       string        `mapstructure:"user_agent"`
	MaxDepth        int           `mapstructure:"max_depth"`
	MaxPages        int           `mapstructure:"max_pages"`
	Concurrency     int           `mapstructure:"concurrency"`
	Delay           time.Duration `mapstructure:"delay"`
	Timeout         time.Duration `mapstructure:"timeout"`
	RespectRobotsTxt bool         `mapstructure:"respect_robots_txt"`
}

type AIConfig struct {
	Embedding  EmbeddingConfig  `mapstructure:"embedding"`
	VectorDB   VectorDBConfig   `mapstructure:"vector_db"`
}

type EmbeddingConfig struct {
	Model     string `mapstructure:"model"`
	Dimension int    `mapstructure:"dimension"`
	BatchSize int    `mapstructure:"batch_size"`
}

type VectorDBConfig struct {
	Type          string                `mapstructure:"type"`
	Elasticsearch VectorESConfig        `mapstructure:"elasticsearch"`
}

type VectorESConfig struct {
	Index      string `mapstructure:"index"`
	Similarity string `mapstructure:"similarity"`
}

type RecommendConfig struct {
	HotArticles           HotArticlesConfig           `mapstructure:"hot_articles"`
	CollaborativeFiltering CollaborativeFilteringConfig `mapstructure:"collaborative_filtering"`
}

type HotArticlesConfig struct {
	WeightPV     float64 `mapstructure:"weight_pv"`
	WeightUV     float64 `mapstructure:"weight_uv"`
	WeightClick  float64 `mapstructure:"weight_click"`
	WeightTime   float64 `mapstructure:"weight_time"`
}

type CollaborativeFilteringConfig struct {
	SimilarityThreshold float64 `mapstructure:"similarity_threshold"`
	MaxRecommendations  int     `mapstructure:"max_recommendations"`
}

func Load(path string) (*Config, error) {
	viper.SetConfigFile(path)
	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err != nil {
		return nil, err
	}

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}