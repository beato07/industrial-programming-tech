package config

import (
	"log"
	"os"
	"time"
)

type Config struct {
	Port          string
	JWTSecret     []byte
	JWTTTL        time.Duration // Время жизни access-токена
	JWTRefreshTTL time.Duration // Время жизни refresh-токена (НОВОЕ)
}

func Load() Config {
	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8080"
	}

	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		log.Fatal("JWT_SECRET is required")
	}

	// Загрузка TTL для Access-токена (по умолчанию 15 минут)
	ttl := os.Getenv("JWT_TTL")
	if ttl == "" {
		ttl = "15m"
	}
	dur, err := time.ParseDuration(ttl)
	if err != nil {
		log.Fatal("bad JWT_TTL")
	}

	// Загрузка TTL для Refresh-токена (по умолчанию 7 дней = 168 часов)
	refreshTTLStr := os.Getenv("JWT_REFRESH_TTL")
	if refreshTTLStr == "" {
		refreshTTLStr = "168h"
	}
	refreshDur, err := time.ParseDuration(refreshTTLStr)
	if err != nil {
		log.Fatal("bad JWT_REFRESH_TTL")
	}

	// Возвращаем конфиг со всеми полями
	return Config{
		Port:          ":" + port,
		JWTSecret:     []byte(secret),
		JWTTTL:        dur,
		JWTRefreshTTL: refreshDur, // <-- Не забыли добавить сюда!
	}
}