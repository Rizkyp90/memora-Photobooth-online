package services

import (
	"context"
	"log/slog"
	"time"

	"memora/backend/internal/models"
	"memora/backend/internal/repositories"
	"memora/backend/internal/rooms"
	"memora/backend/internal/storage"
)

const (
	cleanupSessionBatch = 200
	cleanupMaxBatches   = 50
	cleanupShareBatch   = 5000
	cleanupRoomBatch    = 500
	cleanupRoomGrace    = 10 // minutes after a room's own expiry before the row is removed
)

// CleanupService enforces the retention policy. Every step is idempotent: a
// second pass over the same data deletes nothing more and removes no live row.
type CleanupService struct {
	admin    *repositories.AdminRepository
	files    storage.Store
	settings *SettingsService
	rooms    *rooms.Manager
}

func NewCleanupService(admin *repositories.AdminRepository, files storage.Store, settings *SettingsService, manager *rooms.Manager) *CleanupService {
	return &CleanupService{admin: admin, files: files, settings: settings, rooms: manager}
}

// Run removes expired sessions with their photos, exports and files, then
// revoked or expired share links and long expired rooms.
func (s *CleanupService) Run(ctx context.Context) (models.CleanupReport, error) {
	report := models.CleanupReport{StartedAt: time.Now().UTC()}

	for batch := 0; batch < cleanupMaxBatches; batch++ {
		ids, err := s.admin.ExpiredSessionIDs(ctx, cleanupSessionBatch)
		if err != nil {
			report.Errors++
			break
		}
		if len(ids) == 0 {
			break
		}
		keys, err := s.admin.FileKeysFor(ctx, ids)
		if err != nil {
			report.Errors++
			break
		}
		deleted, err := s.admin.DeleteSessions(ctx, ids)
		if err != nil {
			report.Errors++
			break
		}
		report.Sessions += int(deleted)
		for _, key := range keys {
			if err := s.files.Delete(ctx, key); err != nil {
				slog.Warn("stored file not removed", "key", key, "error", err)
				report.Errors++
				continue
			}
			report.Files++
		}
		if len(ids) < cleanupSessionBatch {
			break
		}
	}

	// Links can outlive their session only if the session was deleted early, so
	// this also sweeps links that were revoked when a new one replaced them.
	for batch := 0; batch < cleanupMaxBatches; batch++ {
		n, err := s.admin.PurgeShares(ctx, cleanupShareBatch)
		if err != nil {
			report.Errors++
			break
		}
		report.Shares += int(n)
		if n < cleanupShareBatch {
			break
		}
	}

	liveCodes := []string{}
	if s.rooms != nil {
		liveCodes = s.rooms.Codes()
	}
	for batch := 0; batch < cleanupMaxBatches; batch++ {
		n, err := s.admin.PurgeRooms(ctx, liveCodes, cleanupRoomGrace, cleanupRoomBatch)
		if err != nil {
			report.Errors++
			break
		}
		report.Rooms += int(n)
		if n < cleanupRoomBatch {
			break
		}
	}

	report.FinishedAt = time.Now().UTC()
	if err := s.settings.RecordCleanup(ctx, report); err != nil {
		slog.Warn("cleanup report not stored", "error", err)
	}
	slog.Info("retention cleanup finished", "sessions", report.Sessions, "files", report.Files,
		"rooms", report.Rooms, "shares", report.Shares, "errors", report.Errors)
	return report, nil
}

// Status shows what the next pass would remove.
func (s *CleanupService) Status(ctx context.Context) (models.CleanupStatus, error) {
	pendingSessions, pendingRooms, pendingShares, err := s.admin.PendingCounts(ctx)
	if err != nil {
		return models.CleanupStatus{}, err
	}
	lastRun, lastReport, err := s.settings.LastCleanup(ctx)
	if err != nil {
		return models.CleanupStatus{}, err
	}
	cfg, err := s.settings.Public(ctx)
	if err != nil {
		return models.CleanupStatus{}, err
	}
	return models.CleanupStatus{
		LastRun:            lastRun,
		LastReport:         lastReport,
		PendingSessions:    pendingSessions,
		PendingRooms:       pendingRooms,
		PendingShares:      pendingShares,
		IntervalMinutes:    s.settings.cleanupIntervalMinutes(),
		RetentionHours:     cfg.PhotoRetentionHours,
		ShareRetentionDays: cfg.ShareRetentionDays,
	}, nil
}

// Start runs the cleanup once soon after boot and then on the configured interval.
func (s *CleanupService) Start(ctx context.Context, every time.Duration) {
	if every < time.Minute {
		every = time.Minute
	}
	timer := time.NewTimer(15 * time.Second)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
		}
		runCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Minute)
		if _, err := s.Run(runCtx); err != nil {
			slog.Error("retention cleanup failed", "error", err)
		}
		cancel()
		timer.Reset(every)
	}
}
