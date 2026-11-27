package router

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"example.com/practice-10/internal/core"
	"example.com/practice-10/internal/http/middleware"
	"example.com/practice-10/internal/platform/config"
	"example.com/practice-10/internal/platform/jwt"
	"example.com/practice-10/internal/repo"
)

func Build(cfg config.Config) http.Handler {
	r := chi.NewRouter()

	// DI
	userRepo := repo.NewUserMem()
	jwtv := jwt.NewHS256(cfg.JWTSecret, cfg.JWTTTL, cfg.JWTRefreshTTL) // <-- Тут всё верно
	svc := core.NewService(userRepo, jwtv)

	// Публичные маршруты
	r.Post("/api/v1/login", svc.LoginHandler)       // выдаёт пару токенов
	r.Post("/api/v1/refresh", svc.RefreshHandler)   // обновляет пару токенов

	// Защищённые маршруты
	r.Group(func(priv chi.Router) {
		priv.Use(middleware.AuthN(jwtv))                // аутентификация JWT
		priv.Use(middleware.AuthZRoles("admin", "user")) // базовая RBAC
		priv.Get("/api/v1/me", svc.MeHandler)           // вернёт профиль из токена
	})

	// Пример только для админов
	r.Group(func(admin chi.Router) {
		admin.Use(middleware.AuthN(jwtv))
		admin.Use(middleware.AuthZRoles("admin"))
		admin.Get("/api/v1/admin/stats", svc.AdminStats)
	})

	return r
}