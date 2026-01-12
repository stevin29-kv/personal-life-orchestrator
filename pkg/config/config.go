package config

import "os"

type Config struct {
	ServiceName string
	Environment string

	GRPC GRPCConfig
	DB   DBConfig
}

type GRPCConfig struct {
	Port string
}

type DBConfig struct {
	Host string
	Port string
	Name string
	User string
	Pass string
}

func getEnv(key, defaultVal string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return defaultVal
}

func Load(serviceName string) *Config {
	return &Config{
		ServiceName: serviceName,
		Environment: getEnv("ENV", "local"),

		GRPC: GRPCConfig{
			Port: getEnv("GRPC_PORT", "50051"),
		},
		DB: DBConfig{
			Host: getEnv("DB_HOST", "localhost"),
			Port: getEnv("DB_PORT", "5432"),
			Name: getEnv("DB_NAME", serviceName),
			User: getEnv("DB_USER", "postgres"),
			Pass: getEnv("DB_PASS", "postgres"),
		},
	}
}

/*
Usage in main.go

logger.Init(cfg.ServiceName, cfg.Environment)
logger.L().Info("service starting")


*/
