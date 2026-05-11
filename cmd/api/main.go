package main

import (
	"database/sql"
	"net/http"
	"time"

	_ "github.com/lib/pq"
	"github.com/sirupsen/logrus"

	"bankapi/internal/config"
	"bankapi/internal/handler"
	"bankapi/internal/integration"
	"bankapi/internal/repository"
	"bankapi/internal/router"
	"bankapi/internal/scheduler"
	"bankapi/internal/service"
)

func main() {
	cfg := config.Load()

	logger := logrus.New()
	level, err := logrus.ParseLevel(cfg.LogLevel)
	if err == nil {
		logger.SetLevel(level)
	}
	logger.SetFormatter(&logrus.JSONFormatter{})

	db, err := sql.Open("postgres", cfg.DatabaseURL)
	if err != nil {
		logger.Fatalf("open db: %v", err)
	}
	defer db.Close()
	db.SetMaxOpenConns(20)
	db.SetMaxIdleConns(10)
	db.SetConnMaxLifetime(30 * time.Minute)

	repos := repository.NewPostgresRepositories(db)
	cbr := integration.NewCBRClient(cfg.CBREndpoint)
	mailer := integration.NewMailer(cfg.SMTPHost, cfg.SMTPPort, cfg.SMTPUser, cfg.SMTPPass, cfg.MailFrom)
	svcs := service.NewServices(cfg, repos, cbr, mailer, logger)
	h := handler.New(svcs, logger)
	r := router.New(h, cfg.JWTSecret)

	go scheduler.StartCreditScheduler(svcs.Credits, logger, 12*time.Hour)

	addr := cfg.HTTPAddr
	if addr == "" {
		addr = ":8080"
	}
	logger.Infof("listening on %s", addr)
	if err := http.ListenAndServe(addr, r); err != nil && err != http.ErrServerClosed {
		logger.Fatalf("serve: %v", err)
	}
}
