package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/tikimcrzx723/crzx-eccomerce/internal/config"
	"github.com/tikimcrzx723/crzx-eccomerce/internal/database"
	"github.com/tikimcrzx723/crzx-eccomerce/internal/interfaces"
	"github.com/tikimcrzx723/crzx-eccomerce/internal/logger"
	"github.com/tikimcrzx723/crzx-eccomerce/internal/providers"
	"github.com/tikimcrzx723/crzx-eccomerce/internal/server"
	"github.com/tikimcrzx723/crzx-eccomerce/internal/services"

	"github.com/gin-gonic/gin"
)

func main() {
	log := logger.New()
	cfg, err := config.Load()
	if err != nil {
		log.Fatal().Err(err).Msg("failed to load config")
	}

	db, err := database.New(&cfg.Database)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to connect to database")
	}

	mainDB, err := db.DB()
	if err != nil {
		log.Fatal().Err(err).Msg("failed to get database instance")
	}
	defer func() {
		if err := mainDB.Close(); err != nil {
			log.Error().Err(err).Msg("failed to close database connection")
		}
	}()
	gin.SetMode(cfg.Server.GinMode)

	authService := services.NewAuthService(db, cfg)
	productServie := services.NewProductService(db)
	userService := services.NewUserService(db)
	cartService := services.NewCartService(db)
	orderService := services.NewOrderService(db)

	var uploaderProvider interfaces.UploadProvider
	if cfg.Upload.UploadProvider == "s3" {
		uploaderProvider = providers.NewS3Provider(cfg)
	} else {
		uploaderProvider = providers.NewLocalUploadProvider(cfg.Upload.Path)
	}
	uploadService := services.NewUploadService(uploaderProvider)

	srv := server.New(
		cfg,
		db,
		&log,
		authService,
		productServie,
		userService,
		uploadService,
		cartService,
		orderService,
	)
	routes := srv.SetupRoutes()

	httpServer := &http.Server{
		Addr:         fmt.Sprintf(":%s", cfg.Server.Port),
		Handler:      routes,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	go func() {
		log.Info().Str("port", cfg.Server.Port).Msg("starting http server")
		if err := httpServer.ListenAndServe(); err != nil && errors.Is(err, http.ErrServerClosed) {
			log.Fatal().Err(err).Msg("failed to start http server")
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info().Msg("shutting down server")
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	if err := httpServer.Shutdown(ctx); err != nil {
		log.Fatal().Err(err).Msg("server forced to shutdown")
		return
	}

	log.Info().Msg("shutting dow database")
}
