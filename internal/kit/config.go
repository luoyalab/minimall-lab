package kit

import (
	"flag"
	"fmt"
	"strings"

	"github.com/spf13/viper"
)

type Config struct {
	Service       ServiceConfig       `mapstructure:"service"`
	HTTP          HTTPConfig          `mapstructure:"http"`
	GRPC          GRPCConfig          `mapstructure:"grpc"`
	Etcd          EtcdConfig          `mapstructure:"etcd"`
	MySQL         MySQLConfig         `mapstructure:"mysql"`
	Redis         RedisConfig         `mapstructure:"redis"`
	MinIO         MinIOConfig         `mapstructure:"minio"`
	NATS          NATSConfig          `mapstructure:"nats"`
	Outbox        OutboxConfig        `mapstructure:"outbox"`
	ReadModel     ReadModelConfig     `mapstructure:"readModel"`
	CDC           CDCConfig           `mapstructure:"cdc"`
	Gateway       GatewayConfig       `mapstructure:"gateway"`
	Observability ObservabilityConfig `mapstructure:"observability"`
}

type ObservabilityConfig struct {
	TracingEnabled  bool   `mapstructure:"tracingEnabled"`
	OTLPEndpoint    string `mapstructure:"otlpEndpoint"`
	TracingInsecure bool   `mapstructure:"tracingInsecure"`
}

type ServiceConfig struct {
	Name string `mapstructure:"name"`
}

type HTTPConfig struct {
	Addr      string `mapstructure:"addr"`
	PublicURL string `mapstructure:"publicURL"`
}

type GRPCConfig struct {
	Addr      string `mapstructure:"addr"`
	PublicURL string `mapstructure:"publicURL"`
}

type EtcdConfig struct {
	Endpoints []string `mapstructure:"endpoints"`
	TTL       int64    `mapstructure:"ttl"`
}

// MySQLConfig holds the single database owned by this service process.
// Each RPC service config must set only mysql.dsn for its own logical database.
type MySQLConfig struct {
	DSN string `mapstructure:"dsn"`
}

type RedisConfig struct {
	Addr     string `mapstructure:"addr"`
	Password string `mapstructure:"password"`
	DB       int    `mapstructure:"db"`
}

type MinIOConfig struct {
	Endpoint  string `mapstructure:"endpoint"`
	AccessKey string `mapstructure:"accessKey"`
	SecretKey string `mapstructure:"secretKey"`
	Bucket    string `mapstructure:"bucket"`
	UseSSL    bool   `mapstructure:"useSSL"`
}

type NATSConfig struct {
	URL       string `mapstructure:"url"`
	Mode      string `mapstructure:"mode"`      // core | jetstream; chosen per service
	JetStream bool   `mapstructure:"jetstream"` // deprecated: use mode: jetstream
}

type GatewayConfig struct {
	JWTEnabled         bool   `mapstructure:"jwtEnabled"`
	JWTSecret          string `mapstructure:"jwtSecret"`
	RateLimitPerSecond int    `mapstructure:"rateLimitPerSecond"`
	AdminAPIKey        string `mapstructure:"adminAPIKey"`
	AdminUsername      string `mapstructure:"adminUsername"`
	AdminPassword      string `mapstructure:"adminPassword"`
	EtcdConfigKey      string `mapstructure:"etcdConfigKey"`
}

type OutboxConfig struct {
	Enabled bool `mapstructure:"enabled"`
}

type ReadModelConfig struct {
	Enabled bool `mapstructure:"enabled"`
}

// CDCConfig is used by cdc-sync-service for MySQL binlog replication.
type CDCConfig struct {
	Addr       string   `mapstructure:"addr"`
	User       string   `mapstructure:"user"`
	Password   string   `mapstructure:"password"`
	ServerID   uint32   `mapstructure:"serverID"`
	StreamName string   `mapstructure:"streamName"`
	Tables     []string `mapstructure:"tables"`
	// SourceDSN is root/application DSN for bootstrap SELECT (cross-schema).
	SourceDSN string `mapstructure:"sourceDSN"`
}

func LoadConfig(defaultPath string) (Config, error) {
	var path string
	flag.StringVar(&path, "c", defaultPath, "config file path")
	flag.Parse()

	v := viper.New()
	v.SetConfigFile(path)
	v.SetEnvPrefix("MINIMALL")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	if err := v.ReadInConfig(); err != nil {
		return Config{}, fmt.Errorf("read config %s: %w", path, err)
	}
	bindEnvKeys(v)

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return Config{}, fmt.Errorf("unmarshal config: %w", err)
	}
	applyEnvOverrides(v, &cfg)

	if cfg.Etcd.TTL == 0 {
		cfg.Etcd.TTL = 10
	}

	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}

	return cfg, nil
}

func (c Config) Validate() error {
	if c.Service.Name == "" {
		return fmt.Errorf("service.name is required")
	}
	return nil
}

// bindEnvKeys ensures docker-compose MINIMALL_* env vars override yaml during Unmarshal.
func bindEnvKeys(v *viper.Viper) {
	keys := []string{
		"observability.tracingEnabled",
		"observability.otlpEndpoint",
		"observability.tracingInsecure",
		"outbox.enabled",
		"nats.url",
		"nats.mode",
		"redis.addr",
		"redis.password",
		"redis.db",
	}
	for _, key := range keys {
		_ = v.BindEnv(key)
	}
}

func applyEnvOverrides(v *viper.Viper, cfg *Config) {
	if v.IsSet("observability.tracingEnabled") {
		cfg.Observability.TracingEnabled = v.GetBool("observability.tracingEnabled")
	}
	if v.IsSet("observability.otlpEndpoint") {
		cfg.Observability.OTLPEndpoint = v.GetString("observability.otlpEndpoint")
	}
	if v.IsSet("observability.tracingInsecure") {
		cfg.Observability.TracingInsecure = v.GetBool("observability.tracingInsecure")
	}
	if v.IsSet("outbox.enabled") {
		cfg.Outbox.Enabled = v.GetBool("outbox.enabled")
	}
}
