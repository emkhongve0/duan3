package config

import (
	"github.com/spf13/viper"
)

// Config lưu trữ tất cả cấu hình của ứng dụng.
// Các giá trị được đọc bởi Viper từ một file config hoặc biến môi trường.
type Config struct {
	AppPort    string `mapstructure:"APP_PORT"`
	DBHost     string `mapstructure:"DB_HOST"`
	DBPort     string `mapstructure:"DB_PORT"`
	DBUser     string `mapstructure:"DB_USER"`
	DBPassword string `mapstructure:"DB_PASSWORD"`
	DBName     string `mapstructure:"DB_NAME"`
	DBSslMode  string `mapstructure:"DB_SSL_MODE"`
	JWTAccessTokenSecret  string `mapstructure:"JWT_ACCESS_TOKEN_SECRET"`
	JWTAccessTokenExpiresIn  string `mapstructure:"JWT_ACCESS_TOKEN_EXPIRES_IN"`
	JWTRefreshTokenSecret string `mapstructure:"JWT_REFRESH_TOKEN_SECRET"`
	JWTRefreshTokenExpiresIn string `mapstructure:"JWT_REFRESH_TOKEN_EXPIRES_IN"`
}

// LoadConfig đọc cấu hình từ file hoặc biến môi trường.
func LoadConfig(path string) (config Config, err error) {
	viper.AddConfigPath(path)
	viper.SetConfigName(".env")
	viper.SetConfigType("env")

	viper.AutomaticEnv()

	err = viper.ReadInConfig()
	if err != nil {
		return
	}

	err = viper.Unmarshal(&config)
	return
}