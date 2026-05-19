package kit

import (
	"flag"
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Service   ServiceConfig   `yaml:"service"`
	HTTP      HTTPConfig      `yaml:"http"`
	GRPC      GRPCConfig      `yaml:"grpc"`
	Etcd      EtcdConfig      `yaml:"etcd"`
	MySQL     MySQLConfig     `yaml:"mysql"`
	NATS      NATSConfig      `yaml:"nats"`
	Outbox    OutboxConfig    `yaml:"outbox"`
	ReadModel ReadModelConfig `yaml:"readModel"`
}

type ServiceConfig struct {
	Name string `yaml:"name"`
}

type HTTPConfig struct {
	Addr      string `yaml:"addr"`
	PublicURL string `yaml:"publicURL"`
}

type GRPCConfig struct {
	Addr      string `yaml:"addr"`
	PublicURL string `yaml:"publicURL"`
}

type EtcdConfig struct {
	Endpoints []string `yaml:"endpoints"`
	TTL       int64    `yaml:"ttl"`
}

type MySQLConfig struct {
	UserDSN      string `yaml:"userDSN"`
	ProductDSN   string `yaml:"productDSN"`
	InventoryDSN string `yaml:"inventoryDSN"`
	OrderDSN     string `yaml:"orderDSN"`
	PaymentDSN   string `yaml:"paymentDSN"`
	ReadDSN      string `yaml:"readDSN"`
}

type NATSConfig struct {
	URL string `yaml:"url"`
}

type OutboxConfig struct {
	Enabled bool `yaml:"enabled"`
}

type ReadModelConfig struct {
	Enabled bool `yaml:"enabled"`
}

func LoadConfig(defaultPath string) (Config, error) {
	var path string
	flag.StringVar(&path, "c", defaultPath, "config file")
	flag.Parse()
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, err
	}
	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return Config{}, err
	}
	if cfg.Etcd.TTL == 0 {
		cfg.Etcd.TTL = 10
	}
	return cfg, nil
}
