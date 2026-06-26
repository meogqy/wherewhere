package server

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/wherewhere/backend/internal/config"
	"github.com/wherewhere/backend/internal/handler"
	"github.com/wherewhere/backend/internal/middleware"
	"github.com/wherewhere/backend/internal/store"
)

func Run(cfg *config.Config) error {
	if cfg.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	db, err := store.OpenPostgres(cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("postgres: %w", err)
	}

	redisClient, err := store.OpenRedis(cfg.RedisURL)
	if err != nil {
		return fmt.Errorf("redis: %w", err)
	}

	if err := store.AutoMigrate(db); err != nil {
		return fmt.Errorf("migrate: %w", err)
	}

	h := handler.New(cfg, db, redisClient)

	r := gin.New()
	r.Use(gin.Recovery(), middleware.RequestLogger(), middleware.CORS(cfg.CORSAllowedOrigins, cfg.Env))

	r.GET("/health", h.Health)
	r.Static("/legal", "./web/legal")

	v1 := r.Group("/v1")
	{
		auth := v1.Group("/auth")
		{
			auth.POST("/register", h.Register)
			auth.POST("/login", h.Login)
		}

		poc := v1.Group("/poc")
		poc.Use(middleware.POCToken(cfg.POCToken))
		{
			poc.POST("/locations/batch", h.POCUploadLocations)
			poc.GET("/snapshot", h.POCSnapshot)
		}

		authorized := v1.Group("")
		authorized.Use(middleware.JWT(cfg.JWTSecret))
		{
			authorized.GET("/me", h.GetMe)
			authorized.POST("/devices/register", h.RegisterDevice)
			authorized.GET("/subscription", h.GetSubscription)
			authorized.POST("/subscription/verify", h.VerifySubscription)
			authorized.DELETE("/account", h.DeleteAccount)

			authorized.POST("/locations/batch", h.UploadLocations)
			authorized.GET("/friends/:id/location", h.GetFriendLocation)

			authorized.POST("/friends/invites", h.CreateInvite)
			authorized.POST("/friends/invites/accept", h.AcceptInvite)
			authorized.GET("/friends/invites/:code", h.PreviewInvite)
			authorized.GET("/friends", h.ListFriends)
			authorized.POST("/friends/pause", h.PauseSharing)
			authorized.POST("/friends/resume", h.ResumeSharing)
			authorized.DELETE("/friends/:id", h.RemoveFriend)

			authorized.GET("/geofences", h.ListGeofences)
			authorized.POST("/geofences", h.CreateGeofence)
			authorized.PATCH("/geofences/:id", h.UpdateGeofence)
			authorized.DELETE("/geofences/:id", h.DeleteGeofence)

			authorized.GET("/notifications", h.ListNotifications)
			authorized.POST("/notifications/:id/read", h.MarkNotificationRead)

			authorized.POST("/sos", h.TriggerSOS)
			authorized.POST("/sos/:id/resolve", h.ResolveSOS)
		}
	}

	addr := fmt.Sprintf(":%d", cfg.HTTPPort)
	srv := &http.Server{Addr: addr, Handler: r}

	go func() {
		log.Printf("api listening on %s (env=%s)", addr, cfg.Env)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Printf("listen: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return srv.Shutdown(ctx)
}
