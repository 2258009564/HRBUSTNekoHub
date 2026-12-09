package audit

import (
	"context"
	"log/slog"
	"time"

	"hrbust-nekohub/internal/model"

	"gorm.io/gorm"
)

// StartPruner deletes expired audit rows at startup and then once a day. The
// delete is batched by id to avoid a long table lock.
func StartPruner(ctx context.Context, db *gorm.DB, retentionDays int, logger *slog.Logger) {
	if db == nil || retentionDays <= 0 {
		return
	}
	go func() {
		pruneOnce(ctx, db, retentionDays, logger)
		ticker := time.NewTicker(24 * time.Hour)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				pruneOnce(ctx, db, retentionDays, logger)
			}
		}
	}()
}

func pruneOnce(ctx context.Context, db *gorm.DB, retentionDays int, logger *slog.Logger) {
	if !db.Migrator().HasTable(&model.AuditLog{}) {
		return
	}
	cutoff := time.Now().AddDate(0, 0, -retentionDays)
	for {
		if ctx.Err() != nil {
			return
		}
		res := db.WithContext(ctx).Exec(
			"DELETE FROM audit_logs WHERE id IN (SELECT id FROM audit_logs WHERE created_at < ? LIMIT 1000)",
			cutoff,
		)
		if res.Error != nil {
			if logger != nil {
				logger.Warn("audit prune failed", "error", res.Error)
			}
			return
		}
		if res.RowsAffected < 1000 {
			if res.RowsAffected > 0 && logger != nil {
				logger.Info("audit prune finished", "deleted", res.RowsAffected, "cutoff", cutoff)
			}
			return
		}
	}
}
