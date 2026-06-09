package main

import (
	"context"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/joho/godotenv"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/redis/go-redis/v9"

	"mailflow/internal/auth"
	"mailflow/internal/config"
	"mailflow/internal/db"
	"mailflow/internal/handlers"
	internalsync "mailflow/internal/sync"
	"mailflow/internal/ws"
)

// customValidator wraps go-playground/validator for Echo.
type customValidator struct {
	validate *validator.Validate
}

func (cv *customValidator) Validate(i interface{}) error {
	return cv.validate.Struct(i)
}

func main() {
	migrateOnly := flag.Bool("migrate", false, "run migrations and exit")
	flag.Parse()

	_ = godotenv.Load()
	cfg := config.Load()

	ctx := context.Background()

	pool, err := db.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("db connect: %v", err)
	}
	defer pool.Close()

	if err := db.Migrate(ctx, pool); err != nil {
		log.Fatalf("migrate: %v", err)
	}
	if *migrateOnly {
		log.Println("migrations complete")
		return
	}

	opt, err := redis.ParseURL(cfg.RedisURL)
	if err != nil {
		log.Fatalf("redis url: %v", err)
	}
	rdb := redis.NewClient(opt)
	defer rdb.Close()

	hub := ws.NewHub(rdb)

	// Handlers
	authH := handlers.NewAuthHandler(pool, rdb, cfg)
	accountsH := handlers.NewAccountsHandler(pool, cfg)
	emailsH := handlers.NewEmailsHandler(pool, cfg)
	wsH := handlers.NewWSHandler(hub, cfg.JWTSecret)

	e := echo.New()
	e.Validator = &customValidator{validate: validator.New()}
	e.HideBanner = true
	e.Use(middleware.Recover())
	e.Use(middleware.BodyLimit("10M"))
	e.Use(middleware.LoggerWithConfig(middleware.LoggerConfig{
		Format: "${method} ${uri} ${status} ${latency_human}\n",
	}))
	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins:     []string{cfg.FrontendURL},
		AllowMethods:     []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodOptions},
		AllowHeaders:     []string{echo.HeaderAuthorization, echo.HeaderContentType},
		AllowCredentials: true,
	}))

	// Rate limiter for auth endpoints: 5 requests/minute per IP.
	authRateLimiter := middleware.RateLimiter(middleware.NewRateLimiterMemoryStore(5))

	// Public routes
	api := e.Group("/api")
	api.POST("/auth/register", authH.Register, authRateLimiter)
	api.POST("/auth/login", authH.Login, authRateLimiter)
	api.POST("/auth/logout", authH.Logout)
	api.POST("/auth/refresh", authH.Refresh)
	api.GET("/auth/google/url", authH.GoogleURL)
	api.GET("/auth/google/callback", authH.GoogleCallback)
	api.GET("/auth/outlook/url", authH.OutlookURL)
	api.GET("/auth/zoho/url", authH.ZohoURL)

	// Protected routes
	protected := api.Group("", auth.Middleware(cfg.JWTSecret))
	protected.GET("/auth/me", authH.Me)
	protected.GET("/accounts", accountsH.List)
	protected.POST("/accounts/smtp", accountsH.AddSMTP)
	protected.DELETE("/accounts/:id", accountsH.Delete)
	protected.POST("/accounts/:id/sync", accountsH.Sync)
	protected.GET("/emails", emailsH.List)
	protected.GET("/emails/:id", emailsH.Get)
	protected.POST("/emails/send", emailsH.Send)
	protected.PUT("/emails/:id/read", emailsH.MarkRead)
	protected.PUT("/emails/:id/star", emailsH.Star)
	protected.DELETE("/emails/:id", emailsH.Delete)
	protected.GET("/search", emailsH.Search)

	// WebSocket
	e.GET("/ws", wsH.Handle, auth.Middleware(cfg.JWTSecret))

	// Health
	e.GET("/health", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
	})

	syncer := internalsync.NewSyncer(pool, cfg)
	go func() {
		// Wait briefly for DB connections and services to settle before first sync.
		time.Sleep(5 * time.Second)
		if err := syncer.SyncAll(ctx); err != nil {
			log.Printf("initial sync: %v", err)
		}
		ticker := time.NewTicker(5 * time.Minute)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				if err := syncer.SyncAll(ctx); err != nil {
					log.Printf("periodic sync: %v", err)
				}
			case <-ctx.Done():
				return
			}
		}
	}()

	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Printf("MailFlow backend listening on :%s", cfg.Port)
		if err := e.StartServer(srv); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	ctx2, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := e.Shutdown(ctx2); err != nil {
		log.Printf("shutdown: %v", err)
	}
}
