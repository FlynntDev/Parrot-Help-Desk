package config

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/joho/godotenv"
	"github.com/spf13/viper"
)

const (
	envProd     = "prod"
	envLocal    = "local"
	defaultPath = "./internal/config"
)

type Config struct {
	Server   ServerConfig
	Postgres PostgresConfig
	Logger   LoggerConfig
	Auth     AuthConfig
}

type ServerConfig struct {
	Port int    `mapstructure:"port"`
	Host string `mapstructure:"host"`
}

type PostgresConfig struct {
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	User     string `mapstructure:"user"`
	Password string `mapstructure:"password"`
	DBName   string `mapstructure:"dbname"`
	MaxConns int    `mapstructure:"maxconns"`
	SSLmode  string `mapstructure:"sslmode"`
}

type LoggerConfig struct {
	Level  string `mapstructure:"level"`
	Format string `mapstructure:"format"`
	Output string `mapstructure:"output"`
}

type AuthConfig struct {
	AccessExpireMin   int `mapstructure:"access_expire_min"`
	RefreshExpireHour int `mapstructure:"refresh_expire_hour"`

	AccessExpire  time.Duration `mapstructure:"-"`
	RefreshExpire time.Duration `mapstructure:"-"`

	JWTSecret string `mapstructure:"-"`
}

func LoadConfig() (*Config, error) {
	env := strings.TrimSpace(os.Getenv("APP_MODE"))
	if env == "" {
		env = envLocal
	}

	if env != envLocal && env != envProd {
		return nil, fmt.Errorf("invalid APP_MODE %q: supported values are %q and %q", env, envLocal, envProd)
	}

	if env == envLocal {
		// Local env file is optional for development setup.
		_ = godotenv.Load(".env.local")
	}

	if env == envProd {
		// Prod env file is optional; system/container env vars still work without it.
		_ = godotenv.Load(".env.prod")
	}

	cfgName := "config.local"
	if env == envProd {
		cfgName = "config.prod"
	}

	rawCfg, err := os.ReadFile(defaultPath + "/" + cfgName + ".yaml")
	if err != nil {
		return nil, fmt.Errorf("cannot read config file: %w", err)
	}

	envConfig := os.ExpandEnv(string(rawCfg))

	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	viper.AutomaticEnv()
	viper.SetConfigType("yaml")

	if err := viper.ReadConfig(strings.NewReader(envConfig)); err != nil {
		return nil, fmt.Errorf("error reading config: %w", err)
	}

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("error unmarshaling config: %w", err)
	}

	jwtSecret := os.Getenv("AUTH_JWT_SECRET")
	if jwtSecret == "" {
		return nil, fmt.Errorf("AUTH_JWT_SECRET is required but not set")
	}
	cfg.Auth.JWTSecret = jwtSecret

	// post-processing
	cfg.Auth.AccessExpire = time.Duration(cfg.Auth.AccessExpireMin) * time.Minute
	cfg.Auth.RefreshExpire = time.Duration(cfg.Auth.RefreshExpireHour) * time.Hour

	if err := cfg.ValidateConfig(); err != nil {
		return nil, err
	}

	return &cfg, nil
}

func (c *Config) ValidateConfig() error {
	if c.Server.Port <= 0 || c.Server.Port > 65535 {
		return fmt.Errorf("invalid server port: %d", c.Server.Port)
	}
	if c.Server.Host == "" {
		return fmt.Errorf("server host not specified")
	}

	if c.Postgres.Host == "" || c.Postgres.DBName == "" {
		return fmt.Errorf("postgres config incomplete")
	}

	if c.Auth.JWTSecret == "" {
		return fmt.Errorf("JWT secret not specified")
	}

	if c.Auth.AccessExpireMin <= 0 {
		return fmt.Errorf("access_expire_min must be > 0")
	}
	if c.Auth.RefreshExpireHour <= 0 {
		return fmt.Errorf("refresh_expire_hour must be > 0")
	}

	if c.Auth.AccessExpire <= 0 || c.Auth.RefreshExpire <= 0 {
		return fmt.Errorf("invalid auth token durations")
	}

	return nil
}
