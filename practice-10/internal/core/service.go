package core

import (
	"encoding/json"
	"net/http"
	"github.com/golang-jwt/jwt/v5" // <--- ДОБАВИЛИ ИМПОРТ
)

type ContextKey string
const ClaimsKey ContextKey = "user_claims"

// Интерфейс репозитория
type userRepo interface {
	CheckPassword(email, pass string) (User, error) 
}

// Обновленный интерфейс для JWT
type jwtSigner interface {
	Sign(userID int64, email, role string) (string, error)
	SignRefresh(userID int64, email, role string) (string, error)
	Parse(tokenStr string) (jwt.MapClaims, error) // <--- ПОМЕНЯЛИ ТИП
}

// Структура сервиса
type Service struct {
	repo userRepo
	jwt  jwtSigner
}

func NewService(r userRepo, j jwtSigner) *Service { return &Service{repo:r, jwt:j} }

// 1. Логин
func (s *Service) LoginHandler(w http.ResponseWriter, r *http.Request) {
	var in struct{ Email, Password string }
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil || in.Email == "" || in.Password == "" {
		httpError(w, 400, "invalid_credentials")
		return
	}
	u, err := s.repo.CheckPassword(in.Email, in.Password)
	if err != nil {
		httpError(w, 401, "unauthorized")
		return
	}

	// Генерируем ОБА токена
	accessTok, err := s.jwt.Sign(u.ID, u.Email, u.Role)
	if err != nil { httpError(w, 500, "token_error"); return }
	
	refreshTok, err := s.jwt.SignRefresh(u.ID, u.Email, u.Role)
	if err != nil { httpError(w, 500, "token_error"); return }

	jsonOK(w, map[string]any{
		"access_token": accessTok, 
		"refresh_token": refreshTok,
	})
}

// 2. Рефреш
func (s *Service) RefreshHandler(w http.ResponseWriter, r *http.Request) {
	var in struct {
		RefreshToken string `json:"refresh_token"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil || in.RefreshToken == "" {
		httpError(w, 400, "invalid_request")
		return
	}

	// Проверяем токен
	claims, err := s.jwt.Parse(in.RefreshToken)
	if err != nil {
		httpError(w, 401, "invalid_refresh_token")
		return
	}

	// Проверяем, что это действительно refresh токен
	if claims["typ"] != "refresh" {
		httpError(w, 401, "not_a_refresh_token")
		return
	}

	// Достаем данные 
	userID := int64(claims["sub"].(float64))
	email := claims["email"].(string)
	role := claims["role"].(string)

	// Выдаем новую пару
	newAccess, _ := s.jwt.Sign(userID, email, role)
	newRefresh, _ := s.jwt.SignRefresh(userID, email, role)

	jsonOK(w, map[string]any{
		"access_token": newAccess, 
		"refresh_token": newRefresh,
	})
}

// 3. Профиль
func (s *Service) MeHandler(w http.ResponseWriter, r *http.Request) {
	claims, ok := r.Context().Value(ClaimsKey).(map[string]any)
	if !ok {
		httpError(w, 500, "claims_not_found")
		return
	}
	
	jsonOK(w, map[string]any{
		"id": claims["sub"], "email": claims["email"], "role": claims["role"],
	})
}

func (s *Service) AdminStats(w http.ResponseWriter, r *http.Request) {
	jsonOK(w, map[string]any{"users": 2, "version": "1.0"})
}

// Утилиты
func jsonOK(w http.ResponseWriter, v any){ w.Header().Set("Content-Type","application/json"); json.NewEncoder(w).Encode(v) }
func httpError(w http.ResponseWriter, code int, msg string){ w.Header().Set("Content-Type","application/json"); w.WriteHeader(code); _=json.NewEncoder(w).Encode(map[string]string{"error": msg}) }