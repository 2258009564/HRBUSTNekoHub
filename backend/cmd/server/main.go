package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"hrbust-nekohub/internal/audit"
	"hrbust-nekohub/internal/config"
	"hrbust-nekohub/internal/logging"
	"hrbust-nekohub/internal/model"
	"hrbust-nekohub/internal/pkg/mailer"
	"hrbust-nekohub/internal/pkg/s3util"
	"hrbust-nekohub/internal/router"
	"hrbust-nekohub/internal/seed"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("load config failed", "error", err)
		os.Exit(1)
	}
	logger := logging.New(cfg.LogLevel, cfg.LogFormat)
	slog.SetDefault(logger)

	db, err := gorm.Open(postgres.Open(cfg.DatabaseURL), &gorm.Config{})
	if err != nil {
		logger.Error("connect database failed", "error", err)
		os.Exit(1)
	}
	if sqlDB, err := db.DB(); err == nil {
		sqlDB.SetMaxOpenConns(cfg.DBMaxOpenConns)
		sqlDB.SetMaxIdleConns(cfg.DBMaxIdleConns)
		sqlDB.SetConnMaxLifetime(cfg.DBConnMaxLifetime)
	}

	if err := db.AutoMigrate(
		&model.User{},
		&model.AgentUploadKey{},
		&model.EmailCode{},
		&model.Major{},
		&model.Course{},
		&model.CourseMajor{},
		&model.StorageBucket{},
		&model.Material{},
		&model.MaterialOutdatedFeedback{},
		&model.MaterialLike{},
		&model.MaterialFavorite{},
		&model.Comment{},
		&model.CommentLike{},
		&model.CommentFavorite{},
		&model.Report{},
		&model.AIUsageLog{},
		&model.AIPricingSetting{},
		&model.Collection{},
		&model.CollectionItem{},
		&model.UserFollow{},
		&model.DynamicPost{},
		&model.DynamicLike{},
		&model.DynamicComment{},
		&model.DynamicCommentLike{},
		&model.ModerationLog{},
		&model.AuditLog{},
		&model.Announcement{},
		&model.AnnouncementRead{},
		&model.Notification{},
	); err != nil {
		logger.Error("auto migrate failed", "error", err)
		os.Exit(1)
	}
	if db.Dialector.Name() == "postgres" {
		_ = db.Exec("ALTER TABLE materials ALTER COLUMN major_id DROP NOT NULL").Error
	}

	if err := seed.Run(db, cfg); err != nil {
		logger.Error("seed database failed", "error", err)
		os.Exit(1)
	}

	m := mailer.New(mailer.Config{
		Host:     cfg.SMTPHost,
		Port:     cfg.SMTPPort,
		Username: cfg.SMTPUsername,
		Password: cfg.SMTPPassword,
		From:     cfg.SMTPFrom,
		FromName: cfg.SMTPFromName,
		UseTLS:   cfg.SMTPUseTLS,
	})
	pool := s3util.NewPool(db)

	r := router.New(db, cfg, m, pool, logger)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	audit.StartPruner(ctx, db, cfg.AuditLogRetentionDays, logger)

	srv := &http.Server{
		Addr:              ":" + cfg.AppPort,
		Handler:           r,
		ReadHeaderTimeout: cfg.HTTPReadHeaderTimeout,
		ReadTimeout:       cfg.HTTPReadTimeout,
		WriteTimeout:      cfg.HTTPWriteTimeout,
		IdleTimeout:       cfg.HTTPIdleTimeout,
		MaxHeaderBytes:    1 << 20,
	}
	go func() {
		logger.Info("HRBUSTNekoHub backend listening",
			"addr", srv.Addr, "env", cfg.AppEnv, "version", cfg.AppVersion)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server exited", "error", err)
			stop()
		}
	}()

	<-ctx.Done()
	stop()
	logger.Info("shutting down", "timeout", cfg.ShutdownTimeout.String())
	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Warn("graceful shutdown incomplete", "error", err)
	}
	if sqlDB, err := db.DB(); err == nil {
		_ = sqlDB.Close()
	}
	logger.Info("server stopped")
}
