package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

// Config содержит всю конфигурацию приложения
type Config struct {
	Server      ServerConfig      `yaml:"server"`
	Database    DatabaseConfig    `yaml:"database"`
	S3          S3Config          `yaml:"s3"`
	ExternalAPI ExternalAPIConfig `yaml:"external_api"`
	Session     SessionConfig     `yaml:"session"`
	Cleanup     CleanupConfig     `yaml:"cleanup"`
	Logging     LoggingConfig     `yaml:"logging"`
}

// ServerConfig конфигурация HTTP сервера
type ServerConfig struct {
	Port         int           `yaml:"port"`
	Host         string        `yaml:"host"`
	ReadTimeout  time.Duration `yaml:"read_timeout"`
	WriteTimeout time.Duration `yaml:"write_timeout"`
	IdleTimeout  time.Duration `yaml:"idle_timeout"`
}

// DatabaseConfig конфигурация PostgreSQL
type DatabaseConfig struct {
	Host         string        `yaml:"host"`
	Port         int           `yaml:"port"`
	User         string        `yaml:"user"`
	Password     string        `yaml:"password"`
	DBName       string        `yaml:"dbname"`
	SSLMode      string        `yaml:"sslmode"`
	MaxOpenConns int           `yaml:"max_open_conns"`
	MaxIdleConns int           `yaml:"max_idle_conns"`
	MaxLifetime  time.Duration `yaml:"max_lifetime"`
}

// S3Config конфигурация S3-совместимого хранилища
type S3Config struct {
	Endpoint  string          `yaml:"endpoint"`
	AccessKey string          `yaml:"access_key"`
	SecretKey string          `yaml:"secret_key"`
	UseSSL    bool            `yaml:"use_ssl"`
	Buckets   S3BucketsConfig `yaml:"buckets"`
}

// S3BucketsConfig названия bucket'ов
type S3BucketsConfig struct {
	PostImages    string `yaml:"post_images"`
	CommentImages string `yaml:"comment_images"`
}

// ExternalAPIConfig конфигурация внешних API
type ExternalAPIConfig struct {
	RickMortyBaseURL string        `yaml:"rick_morty_base_url"`
	RequestTimeout   time.Duration `yaml:"request_timeout"`
	MaxRetries       int           `yaml:"max_retries"`
}

// SessionConfig конфигурация сессий
type SessionConfig struct {
	CookieName string `yaml:"cookie_name"`
	MaxAge     int    `yaml:"max_age"`
	Secure     bool   `yaml:"secure"`
	HTTPOnly   bool   `yaml:"http_only"`
	SameSite   string `yaml:"same_site"`
}

// CleanupConfig конфигурация очистки постов
type CleanupConfig struct {
	Interval                 time.Duration `yaml:"interval"`
	PostNoCommentsLifetime   time.Duration `yaml:"post_no_comments_lifetime"`
	PostWithCommentsLifetime time.Duration `yaml:"post_with_comments_lifetime"`
}

// LoggingConfig конфигурация логирования
type LoggingConfig struct {
	Level  string `yaml:"level"`
	Format string `yaml:"format"`
	Output string `yaml:"output"`
}

// LoadConfig загружает конфигурацию из переменных окружения с значениями по умолчанию
func LoadConfig() (*Config, error) {
	config := &Config{
		Server: ServerConfig{
			Port:         getEnvAsInt("PORT", 8080),
			Host:         getEnv("HOST", "0.0.0.0"),
			ReadTimeout:  getEnvAsDuration("READ_TIMEOUT", "30s"),
			WriteTimeout: getEnvAsDuration("WRITE_TIMEOUT", "30s"),
			IdleTimeout:  getEnvAsDuration("IDLE_TIMEOUT", "120s"),
		},
		Database: DatabaseConfig{
			Host:         getEnv("DB_HOST", "localhost"),
			Port:         getEnvAsInt("DB_PORT", 5432),
			User:         getEnv("DB_USER", "leetboard"),
			Password:     getEnv("DB_PASSWORD", "leetboard123"),
			DBName:       getEnv("DB_NAME", "leetboard"),
			SSLMode:      getEnv("DB_SSLMODE", "disable"),
			MaxOpenConns: getEnvAsInt("DB_MAX_OPEN_CONNS", 25),
			MaxIdleConns: getEnvAsInt("DB_MAX_IDLE_CONNS", 5),
			MaxLifetime:  getEnvAsDuration("DB_MAX_LIFETIME", "15m"),
		},
		S3: S3Config{
			Endpoint:  getEnv("S3_ENDPOINT", "localhost:9000"),
			AccessKey: getEnv("S3_ACCESS_KEY", "minioadmin"),
			SecretKey: getEnv("S3_SECRET_KEY", "minioadmin"),
			UseSSL:    getEnvAsBool("S3_USE_SSL", false),
			Buckets: S3BucketsConfig{
				PostImages:    getEnv("S3_BUCKET_POST_IMAGES", "post-images"),
				CommentImages: getEnv("S3_BUCKET_COMMENT_IMAGES", "comment-images"),
			},
		},
		ExternalAPI: ExternalAPIConfig{
			RickMortyBaseURL: getEnv("RICK_MORTY_API_URL", "https://rickandmortyapi.com/api"),
			RequestTimeout:   getEnvAsDuration("API_REQUEST_TIMEOUT", "10s"),
			MaxRetries:       getEnvAsInt("API_MAX_RETRIES", 3),
		},
		Session: SessionConfig{
			CookieName: getEnv("SESSION_COOKIE_NAME", "leetboard_session"),
			MaxAge:     getEnvAsInt("SESSION_MAX_AGE", 604800), // 7 days
			Secure:     getEnvAsBool("SESSION_SECURE", false),
			HTTPOnly:   getEnvAsBool("SESSION_HTTP_ONLY", true),
			SameSite:   getEnv("SESSION_SAME_SITE", "Lax"),
		},
		Cleanup: CleanupConfig{
			Interval:                 getEnvAsDuration("CLEANUP_INTERVAL", "5m"),
			PostNoCommentsLifetime:   getEnvAsDuration("POST_NO_COMMENTS_LIFETIME", "10m"),
			PostWithCommentsLifetime: getEnvAsDuration("POST_WITH_COMMENTS_LIFETIME", "15m"),
		},
		Logging: LoggingConfig{
			Level:  getEnv("LOG_LEVEL", "info"),
			Format: getEnv("LOG_FORMAT", "json"),
			Output: getEnv("LOG_OUTPUT", "stdout"),
		},
	}

	// Валидация обязательных полей
	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("config validation failed: %w", err)
	}

	return config, nil
}

// Validate проверяет корректность конфигурации
func (c *Config) Validate() error {
	if c.Server.Port <= 0 || c.Server.Port > 65535 {
		return fmt.Errorf("invalid server port: %d", c.Server.Port)
	}

	if c.Database.Host == "" {
		return fmt.Errorf("database host is required")
	}

	if c.Database.User == "" {
		return fmt.Errorf("database user is required")
	}

	if c.Database.DBName == "" {
		return fmt.Errorf("database name is required")
	}

	if c.S3.Endpoint == "" {
		return fmt.Errorf("S3 endpoint is required")
	}

	if c.S3.AccessKey == "" {
		return fmt.Errorf("S3 access key is required")
	}

	if c.S3.SecretKey == "" {
		return fmt.Errorf("S3 secret key is required")
	}

	if c.ExternalAPI.RickMortyBaseURL == "" {
		return fmt.Errorf("Rick and Morty API URL is required")
	}

	// Валидация уровня логирования
	validLogLevels := map[string]bool{
		"debug": true, "info": true, "warn": true, "error": true,
	}
	if !validLogLevels[c.Logging.Level] {
		return fmt.Errorf("invalid log level: %s", c.Logging.Level)
	}

	return nil
}

// GetDSN возвращает строку подключения к PostgreSQL
func (c *DatabaseConfig) GetDSN() string {
	return fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		c.Host, c.Port, c.User, c.Password, c.DBName, c.SSLMode,
	)
}

// Вспомогательные функции для работы с переменными окружения

func getEnv(key, defaultVal string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultVal
}

func getEnvAsInt(key string, defaultVal int) int {
	valueStr := os.Getenv(key)
	if value, err := strconv.Atoi(valueStr); err == nil {
		return value
	}
	return defaultVal
}

func getEnvAsBool(key string, defaultVal bool) bool {
	valueStr := os.Getenv(key)
	if value, err := strconv.ParseBool(valueStr); err == nil {
		return value
	}
	return defaultVal
}

func getEnvAsDuration(key string, defaultVal string) time.Duration {
	valueStr := os.Getenv(key)
	if valueStr == "" {
		valueStr = defaultVal
	}
	duration, err := time.ParseDuration(valueStr)
	if err != nil {
		// Если не удалось парсить, используем значение по умолчанию
		duration, _ = time.ParseDuration(defaultVal)
	}
	return duration
}
