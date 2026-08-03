package httpserver

import (
	"net/http"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/your-org/ranked-dating-api/internal/config"
	"github.com/your-org/ranked-dating-api/internal/database/sqlc"
	"github.com/your-org/ranked-dating-api/internal/domain/profile"
	"github.com/your-org/ranked-dating-api/internal/http/handler"
	appmiddleware "github.com/your-org/ranked-dating-api/internal/http/middleware"
	"github.com/your-org/ranked-dating-api/internal/repository/postgres"
)

func NewRouter(cfg config.Config, pool *pgxpool.Pool) http.Handler {
	if cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery(), appmiddleware.RequestID())
	router.Use(cors.New(cors.Config{
		AllowOrigins:     cfg.CORSAllowedOrigins,
		AllowMethods:     []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete, http.MethodOptions},
		AllowHeaders:     []string{"Authorization", "Content-Type", "X-Request-ID"},
		ExposeHeaders:    []string{"X-Request-ID"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	health := handler.NewHealthHandler(pool)
	router.GET("/healthz", health.Live)
	router.GET("/readyz", health.Ready)

	queries := sqlc.New(pool)
	profileRepo := postgres.NewProfileRepository(queries)
	profileService := profile.NewService(profileRepo)
	profileHandler := handler.NewProfileHandler(profileService)

	auth := appmiddleware.NewAuthenticator(appmiddleware.AuthConfig{
		Issuer:   cfg.SupabaseURL + "/auth/v1",
		Audience: cfg.JWTAudience,
		JWKSURL:  cfg.SupabaseURL + "/auth/v1/.well-known/jwks.json",
		CacheTTL: cfg.JWKSCacheTTL,
	})

	v1 := router.Group("/v1")
	v1.Use(auth.Middleware())
	{
		me := v1.Group("/me")
		me.GET("/profile", profileHandler.Get)
		me.PUT("/profile", profileHandler.Upsert)
		me.POST("/photos", profileHandler.AddPhoto)
		me.DELETE("/photos/:photoID", profileHandler.DeletePhoto)
		me.GET("/preferences", profileHandler.GetPreferences)
		me.PUT("/preferences", profileHandler.UpsertPreferences)
	}

	return router
}
