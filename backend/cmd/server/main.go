package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"memora/backend/internal/config"
	"memora/backend/internal/database"
	"memora/backend/internal/handlers"
	"memora/backend/internal/repositories"
	"memora/backend/internal/rooms"
	"memora/backend/internal/router"
	"memora/backend/internal/services"
	"memora/backend/internal/storage"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	if err := run(); err != nil {
		slog.Error("fatal", "error", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// User content and admin assets live in separate directories.
	for _, dir := range []string{
		filepath.Join(cfg.PhotoStoragePath, "photos"),
		filepath.Join(cfg.PhotoStoragePath, "compositions"),
		filepath.Join(cfg.PhotoStoragePath, "thumbnails"),
		cfg.AssetStoragePath,
	} {
		if err := os.MkdirAll(dir, 0o750); err != nil {
			return err
		}
	}

	if err := database.Migrate(ctx, cfg); err != nil {
		return err
	}
	db, err := database.Open(ctx, cfg)
	if err != nil {
		return err
	}
	defer db.Close()

	settingsRepo := repositories.NewSettingsRepository(db)
	settings := services.NewSettingsService(settingsRepo, cfg)
	if err := settings.Seed(ctx); err != nil {
		return err
	}
	auth, err := services.NewAdminAuth(cfg)
	if err != nil {
		return err
	}

	assetSvc := services.NewAssetService(repositories.NewAssetRepository(db), storage.NewLocal(cfg.AssetStoragePath))
	frames := repositories.NewFrameRepository(db)
	content := &services.ContentService{
		Categories: repositories.NewCategoryRepository(db),
		Backdrops:  repositories.NewBackdropRepository(db),
		Stickers:   repositories.NewStickerRepository(db),
		Fonts:      repositories.NewFontRepository(db),
		Filters:    repositories.NewFilterRepository(db),
		Frames:     frames,
		Templates:  repositories.NewTemplateRepository(db, frames),
		Audit:      repositories.NewAuditRepository(db),
		Assets:     assetSvc,
	}

	templates := repositories.NewTemplateRepository(db, frames)
	sessionRepo := repositories.NewSessionRepository(db)
	compositionRepo := repositories.NewCompositionRepository(db)
	sessionSvc := services.NewSessionService(sessionRepo, compositionRepo, templates, storage.NewLocal(cfg.PhotoStoragePath), settings)

	roomRepo := repositories.NewRoomRepository(db)
	if n, err := roomRepo.CloseActive(ctx); err != nil {
		return err
	} else if n > 0 {
		slog.Info("closed rooms left open by the previous run", "count", n)
	}
	roomMgr := rooms.NewManager(time.Duration(cfg.RoomExpirationMinutes)*time.Minute, func(rec rooms.Record) {
		saveCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := roomRepo.Sync(saveCtx, rec); err != nil {
			slog.Warn("room state not saved", "error", err)
		}
	})
	go func() {
		t := time.NewTicker(30 * time.Second)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				roomMgr.Sweep()
			}
		}
	}()
	shareRepo := repositories.NewShareRepository(db)
	guestbookRepo := repositories.NewGuestbookRepository(db)
	shareSvc := services.NewShareService(compositionRepo, sessionRepo, shareRepo, storage.NewLocal(cfg.PhotoStoragePath), settings)
	roomSvc := services.NewRoomService(roomMgr, roomRepo, sessionSvc, sessionRepo, compositionRepo, shareSvc, storage.NewLocal(cfg.PhotoStoragePath))

	adminRepo := repositories.NewAdminRepository(db)
	photoStore := storage.NewLocal(cfg.PhotoStoragePath)
	adminSvc := services.NewAdminService(adminRepo, photoStore, cfg.PhotoStoragePath, cfg.AssetStoragePath)
	cleanupSvc := services.NewCleanupService(adminRepo, photoStore, settings, roomMgr)
	go cleanupSvc.Start(ctx, time.Duration(settings.CleanupInterval())*time.Minute)

	engine, err := router.New(cfg, &handlers.Handlers{
		Auth:          auth,
		Settings:      settings,
		Catalog:       repositories.NewCatalogRepository(db),
		Content:       content,
		Assets:        assetSvc,
		Sessions:      sessionSvc,
		Compositions:  services.NewCompositionService(compositionRepo, sessionRepo),
		Shares:        shareSvc,
		Rooms:         roomSvc,
		Gallery:       services.NewGalleryService(compositionRepo, shareRepo),
		Guestbooks:    services.NewGuestbookService(guestbookRepo, compositionRepo, shareSvc),
		Moderation:    guestbookRepo,
		Admin:         adminSvc,
		Cleanup:       cleanupSvc,
		MaxUpload:     cfg.MaxUploadBytes,
		SecureCookies: strings.HasPrefix(cfg.AppURL, "https://"),
	})
	if err != nil {
		return err
	}

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           engine,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       90 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		slog.Info("backend listening", "port", cfg.Port, "env", cfg.AppEnv)
		errCh <- srv.ListenAndServe()
	}()

	select {
	case err := <-errCh:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		return srv.Shutdown(shutdownCtx)
	}
	return nil
}
