package cleanup

import (
	"context"
	"log/slog"
	"time"

	"github.com/octarq-org/octarq/server/internal/models"
	"gorm.io/gorm"
)

func PruneAuditLogs(db *gorm.DB, days int) (int64, error) {
	if db == nil || days <= 0 {
		return 0, nil
	}
	cutoff := time.Now().AddDate(0, 0, -days)
	totalPurged := int64(0)
	for {
		var ids []uint
		if err := db.Model(&models.AuditLog{}).Where("created_at < ?", cutoff).Limit(2000).Pluck("id", &ids).Error; err != nil {
			slog.Error("cleanup: prune audit logs", "err", err)
			return totalPurged, err
		}
		if len(ids) == 0 {
			break
		}
		res := db.Delete(&models.AuditLog{}, ids)
		if res.Error != nil {
			slog.Error("cleanup: prune audit logs", "err", res.Error)
			return totalPurged, res.Error
		}
		totalPurged += res.RowsAffected
		time.Sleep(50 * time.Millisecond)
	}
	if totalPurged > 0 {
		slog.Info("cleanup: purged audit log rows", "rows", totalPurged, "days", days)
	}
	return totalPurged, nil
}

func pruneAuditLogs(db *gorm.DB, days int) {
	if _, err := PruneAuditLogs(db, days); err != nil {
		slog.Error("cleanup: background prune audit logs failed", "err", err)
	}
}

func Start(ctx context.Context, retentionDays func() int, cleanups ...func(ctx context.Context, retentionDays int)) {
	purge := func() {
		days := retentionDays()
		if days <= 0 {
			return
		}
		for _, c := range cleanups {
			c(ctx, days)
		}
	}

	purge()
	t := time.NewTicker(24 * time.Hour)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			purge()
		}
	}
}

func StartSessionCleanup(ctx context.Context, db *gorm.DB, retentionDays func() int) {
	purge := func() {
		now := time.Now()
		res := db.Where("expires_at < ?", now).Delete(&models.Session{})
		if res.Error != nil {
			slog.Error("cleanup: purge expired sessions", "err", res.Error)
		} else if res.RowsAffected > 0 {
			slog.Info("cleanup: purged expired sessions", "rows", res.RowsAffected)
		}
		pruneAuditLogs(db, retentionDays())
	}

	purge()
	t := time.NewTicker(1 * time.Hour)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			purge()
		}
	}
}
