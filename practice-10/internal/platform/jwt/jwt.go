package jwt

import (
	"time"
	"github.com/golang-jwt/jwt/v5"
)

type Validator interface {
	Sign(userID int64, email, role string) (string, error)
	SignRefresh(userID int64, email, role string) (string, error) // <-- ДОБАВИЛИ
	Parse(tokenStr string) (jwt.MapClaims, error)
}

type HS256 struct {
	secret     []byte
	ttl        time.Duration
	refreshTTL time.Duration // <-- ДОБАВИЛИ
}

// Обновили конструктор
func NewHS256(secret []byte, ttl time.Duration, refreshTTL time.Duration) *HS256 {
	return &HS256{secret: secret, ttl: ttl, refreshTTL: refreshTTL}
}

func (h *HS256) Sign(userID int64, email, role string) (string, error) {
	now := time.Now()
	claims := jwt.MapClaims{
		"sub":   userID,
		"email": email,
		"role":  role,
		"typ":   "access", // <-- Помечаем тип
		"iat":   now.Unix(),
		"exp":   now.Add(h.ttl).Unix(),
		"iss":   "pz10-auth",
		"aud":   "pz10-clients",
	}
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return t.SignedString(h.secret)
}

// Новый метод для Refresh
func (h *HS256) SignRefresh(userID int64, email, role string) (string, error) {
	now := time.Now()
	claims := jwt.MapClaims{
		"sub":   userID,
		"email": email,
		"role":  role,
		"typ":   "refresh", // <-- Помечаем тип
		"iat":   now.Unix(),
		"exp":   now.Add(h.refreshTTL).Unix(), // <-- Используем 7 дней
		"iss":   "pz10-auth",
		"aud":   "pz10-clients",
	}
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return t.SignedString(h.secret)
}

// Parse оставляем без изменений
func (h *HS256) Parse(tokenStr string) (jwt.MapClaims, error) {
	t, err := jwt.Parse(tokenStr, func(t *jwt.Token) (any, error) { return h.secret, nil },
		jwt.WithValidMethods([]string{"HS256"}),
		jwt.WithAudience("pz10-clients"),
		jwt.WithIssuer("pz10-auth"),
	)
	if err != nil || !t.Valid { return nil, err }
	return t.Claims.(jwt.MapClaims), nil
}