package main

import (
	"hrbust-nekohub/internal/config"
	"hrbust-nekohub/internal/model"
	"hrbust-nekohub/internal/pkg/mailer"
	"hrbust-nekohub/internal/pkg/s3util"
	"hrbust-nekohub/internal/router"
	"hrbust-nekohub/internal/seed"
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config failed: %v", err)
	}

	db, err := gorm.Open(postgres.Open(cfg.DatabaseURL), &gorm.Config{})
	if err != nil {
		log.Fatalf("connect database failed: %v", err)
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
	); err != nil {
		log.Fatalf("auto migrate failed: %v", err)
	}
	if db.Dialector.Name() == "postgres" {
		_ = db.Exec("ALTER TABLE materials ALTER COLUMN major_id DROP NOT NULL").Error
	}

	if err := seed.Run(db, cfg); err != nil {
		log.Fatalf("seed database failed: %v", err)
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

	r := router.New(db, cfg, m, pool)
	addr := ":" + cfg.AppPort
	log.Printf("HRBUSTNekoHub backend listening on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("server exited: %v", err)
	}
}
