package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"shortify/backend/internal/analytics"
	"shortify/backend/internal/cache"
	"shortify/backend/internal/config"
	"shortify/backend/internal/database"
	"shortify/backend/internal/handlers"
	"shortify/backend/internal/middleware"
	"shortify/backend/internal/repository"
	"shortify/backend/internal/services"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	cfg := config.Load()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := database.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	if err := database.Migrate(ctx, pool); err != nil {
		return err
	}

	linkRepo := repository.NewLinkRepository(pool)
	clickRepo := repository.NewClickRepository(pool)

	recorder := analytics.NewRecorder(clickRepo, cfg.IPHashSalt, 1000, 2)
	recorder.Start()

	memCache := cache.New(cfg.CacheMaxEntries)
	linkService := services.NewLinkService(linkRepo, clickRepo, memCache, cfg.BaseURL, cfg.CacheTTL)
	linkHandler := handlers.NewLinkHandler(linkService)
	redirectHandler := handlers.NewRedirectHandler(linkService, recorder)

	limiter := middleware.NewLimiter()
	go limiter.Cleanup(ctx, time.Minute)

	router := gin.New()
	_ = router.SetTrustedProxies(nil)
	router.Use(gin.Logger(), gin.Recovery())

	router.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"service":  "Shortify API",
			"frontend": "http://localhost:5173",
		})
	})
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "message": "Shortify API is running"})
	})

	api := router.Group("/api/v1")
	api.POST("/links", limiter.Limit("create", cfg.CreateLimit, cfg.RateWindow), linkHandler.Create)

	read := api.Group("", limiter.Limit("api", cfg.APILimit, cfg.RateWindow))
	read.GET("/links/:code", linkHandler.Get)
	read.GET("/links/:code/analytics", linkHandler.Analytics)

	router.GET("/:code", limiter.Limit("redirect", cfg.RedirectLimit, cfg.RateWindow), redirectHandler.Redirect)

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		log.Printf("Shortify API running on %s", cfg.BaseURL)
		errCh <- srv.ListenAndServe()
	}()

	var serveErr error
	select {
	case serveErr = <-errCh:
	case <-ctx.Done():
		log.Println("shutting down...")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Printf("server shutdown: %v", err)
		}
	}

	recorder.Stop() // flush queued clicks before the DB pool closes
	if errors.Is(serveErr, http.ErrServerClosed) {
		return nil
	}
	return serveErr
}
