package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	JWT      JWTConfig
	AWS      AWSConfig
	Upload   UploadConfig
}

type ServerConfig struct {
	Port    string
	GinMode string
}

type DatabaseConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	Name     string
	SSLMode  string
}

type JWTConfig struct {
	Secret              string
	ExpiresIn           time.Duration
	RefreshTokenExpires time.Duration
}

type AWSConfig struct {
	Region          string
	AccessKeyID     string
	SecretAccessKey string
	S3Bucket        string
	S3Endpoint      string
	EventQueueName  string
}

type UploadConfig struct {
	Path           string
	MaxFileSize    int64
	UploadProvider string
}

func Load() (*Config, error) {
	jwtExpiresIn, _ := time.ParseDuration(GetString("JWT_EXPIRES_IN", "24h"))
	refreshTokenExpires, _ := time.ParseDuration(GetString("REFRESH_TOKEN_EXPIRES_IN", "720h"))
	maxUploadSize := GetInt("MAX_UPLOAD_SIZE", 10_485_760)

	return &Config{
		Server: ServerConfig{
			Port:    GetString("APP_PORT", "8080"),
			GinMode: GetString("GIN_MODE", "debug"),
		},
		Database: DatabaseConfig{
			Host:     GetString("DB_HOST", "localhost"),
			Port:     GetString("DB_PORT", "5432"),
			User:     GetString("DB_USER", "postgres"),
			Password: GetString("DB_PASSWORD", "postgres"),
			Name:     GetString("DB_NAME", "crzx-eccomerce"),
			SSLMode:  GetString("DB_SSLMODE", "disable"),
		},
		JWT: JWTConfig{
			Secret:              GetString("JWT_SECRET", "tour-secret-key"),
			ExpiresIn:           jwtExpiresIn,
			RefreshTokenExpires: refreshTokenExpires,
		},
		AWS: AWSConfig{
			Region:          GetString("AWS_REGION", "us-east-1"),
			AccessKeyID:     GetString("AWS_ACCESS_KEY_ID", ""),
			SecretAccessKey: GetString("AWS_SECRET_ACCESS_KEY", ""),
			S3Bucket:        GetString("AWS_S3_BUCKET", ""),
			S3Endpoint:      GetString("AWS_S3_ENDPOINT", ""),
			EventQueueName:  GetString("AWS_EVENT_QUEUE_NAME", ""),
		},
		Upload: UploadConfig{
			Path:           GetString("UPLOAD_PATH", "./uploads"),
			MaxFileSize:    maxUploadSize,
			UploadProvider: GetString("UPLOAD_PROVIDER", "s3"),
		},
	}, nil
}

func GetString(key, fallback string) string {
	val, ok := os.LookupEnv(key)
	if !ok {
		return fallback
	}

	return val
}

func GetInt(key string, fallback int64) int64 {
	val, ok := os.LookupEnv(key)
	if !ok {
		return fallback
	}

	valAsInt, err := strconv.ParseInt(val, 10, 64)
	if err != nil {
		return fallback
	}

	return valAsInt
}

func GetBool(key string, fallback bool) bool {
	val, ok := os.LookupEnv(key)
	if !ok {
		return fallback
	}

	boolVar, err := strconv.ParseBool(val)
	if err != nil {
		return fallback
	}

	return boolVar
}
