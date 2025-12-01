package bootstrap

import (
	"context"
	"log/slog"

	"github.com/joho/godotenv"
	"github.com/sethvargo/go-envconfig"
)

type Env struct {
	AppName  string `env:"APP_NAME" default:"boilerplate-go-clean-architecture"`
	AppEnv   string `env:"APP_ENV" default:"development"`
	Port     string `env:"APP_PORT" default:"8080"`
	LogLevel string `env:"LOG_LEVEL" default:"info"`

	DBHost string `env:"DB_HOST" default:"localhost"`
	DBPort string `env:"DB_PORT" default:"5432"`
	DBUser string `env:"DB_USER" default:"postgres"`
	DBPass string `env:"DB_PASS" default:"postgres"`
	DBName string `env:"DB_NAME" default:"postgres"`
	DBSSL  string `env:"DB_SSL" default:"disable"`

	ContextTimeout int `env:"CONTEXT_TIMEOUT" default:"10"`

	REDIS_HOSTS    []string `env:"REDIS_HOSTS" default:"localhost:6379"`
	REDIS_USERNAME string   `env:"REDIS_USERNAME" default:""`
	REDIS_PASSWORD string   `env:"REDIS_PASSWORD" default:""`
	REDIS_DB       int      `env:"REDIS_DB" default:"0"`

	// Kafka base configs
	KafkaBrokers  []string `env:"KAFKA_BROKERS" default:"localhost:9092"`
	KafkaClientID string   `env:"KAFKA_CLIENT_ID" default:"myapp"`
	KafkaVersion  string   `env:"KAFKA_VERSION" default:"2.8.0"`

	// Kafka producer configs
	KafkaProducerAcks           string `env:"KAFKA_PRODUCER_ACKS" default:"all"`
	KafkaProducerIdempotent     bool   `env:"KAFKA_PRODUCER_IDEMPOTENT" default:"true"`
	KafkaProducerMaxRetries     int    `env:"KAFKA_PRODUCER_MAX_RETRIES" default:"5"`
	KafkaProducerRetryBackoffMs int    `env:"KAFKA_PRODUCER_RETRY_BACKOFF_MS" default:"100"`

	// Kafka consumer configs
	KafkaConsumerSessionTimeoutMs    int    `env:"KAFKA_CONSUMER_SESSION_TIMEOUT_MS" default:"30000"`
	KafkaConsumerHeartbeatIntervalMs int    `env:"KAFKA_CONSUMER_HEARTBEAT_INTERVAL_MS" default:"3000"`
	KafkaConsumerOffsetAutoReset     string `env:"KAFKA_CONSUMER_OFFSET_AUTO_RESET" default:"earliest"`

	// Kafka topics
	KafkaMainTopic   string `env:"KAFKA_MAIN_TOPIC" default:"myapp.event.v1"`
	KafkaRetry1Topic string `env:"KAFKA_RETRY1_TOPIC" default:"myapp.event.v1.retry.1"`
	KafkaRetry2Topic string `env:"KAFKA_RETRY2_TOPIC" default:"myapp.event.v1.retry.2"`
	KafkaRetry3Topic string `env:"KAFKA_RETRY3_TOPIC" default:"myapp.event.v1.retry.3"`
	KafkaDlqTopic    string `env:"KAFKA_DLQ_TOPIC" default:"myapp.event.v1.dlq"`

	// Kafka consumer groups
	KafkaMainConsumerGroup   string `env:"KAFKA_MAIN_CG" default:"myapp.event.v1.cg"`
	KafkaRetry1ConsumerGroup string `env:"KAFKA_RETRY1_CG" default:"myapp.event.v1.retry.1.cg"`
	KafkaRetry2ConsumerGroup string `env:"KAFKA_RETRY2_CG" default:"myapp.event.v1.retry.2.cg"`
	KafkaRetry3ConsumerGroup string `env:"KAFKA_RETRY3_CG" default:"myapp.event.v1.retry.3.cg"`
	KafkaDlqConsumerGroup    string `env:"KAFKA_DLQ_CG" default:"myapp.event.v1.dlq.cg"`

	//mongo config
	MongoHost string `env:"MONGO_HOST" default:"localhost"`
	MongoPort string `env:"MONGO_PORT" default:"27017"`
	MongoUser string `env:"MONGO_USER" default:"admin"`
	MongoPass string `env:"MONGO_PASS" default:"password"`
	MongoDB   string `env:"MONGO_DB" default:"sso-management"`

	CryptoAESKey  string `env:"CRYPTO_AES_KEY" default:""`
	CryptoHMACKey string `env:"CRYPTO_HMAC_KEY" default:""`

	JWTAccessTokenSecret  string `env:"JWT_ACCESS_TOKEN_SECRET" default:""`
	JWTRefreshTokenSecret string `env:"JWT_REFRESH_TOKEN_SECRET" default:""`

	SSOStateHMACKey     string `env:"SSO_STATE_HMAC_KEY" default:""`
	SSOAuthCodeHMACKey  string `env:"SSO_AUTH_CODE_HMAC_KEY" default:""`
	ClientSecretHMACKey string `env:"CLIENT_SECRET_HMAC_KEY" default:""`
}

func NewEnv(ctx context.Context) *Env {
	if err := godotenv.Load(); err != nil {
		slog.WarnContext(ctx, "failed to load env file")
	}

	env := new(Env)
	if err := envconfig.Process(ctx, env); err != nil {
		slog.WarnContext(ctx, "failed to process env vars")
	}

	return env
}
