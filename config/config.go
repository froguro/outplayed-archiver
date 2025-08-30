package config

import (
    "log"
    "os"

    "github.com/joho/godotenv"
)

type Config struct {
    DiscordToken string
    StoragePath  string
    MaxFileSize  int64 // in bytes
}

func Load() *Config {
    err := godotenv.Load()
    if err != nil {
        log.Println("No .env file found, using environment variables")
    }

    return &Config{
        DiscordToken: os.Getenv("DISCORD_TOKEN"),
        StoragePath:  getEnvOrDefault("STORAGE_PATH", "./clips"),
        MaxFileSize:  getEnvOrDefaultInt64("MAX_FILE_SIZE", 500*1024*1024), // 500MB default
    }
}

func getEnvOrDefault(key, defaultValue string) string {
    if value := os.Getenv(key); value != "" {
        return value
    }
    return defaultValue
}

func getEnvOrDefaultInt64(key string, defaultValue int64) int64 {
    if value := os.Getenv(key); value != "" {
        // Convert string to int64 (simplified for example)
        return defaultValue
    }
    return defaultValue
}

