package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/mikhailshtv/notification-service/config"
	"github.com/mikhailshtv/notification-service/internal/consumer"
	"github.com/mikhailshtv/notification-service/internal/mailer"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

func main() {
	var configPath string
	flag.StringVar(&configPath, "c", "config/config.yaml", "path to config")
	flag.Parse()

	cfg, err := config.Read(configPath)
	if err != nil {
		log.Fatalf("failed to read config: %s", err)
	}

	logger, err := initLogger(cfg.Logging.Level)
	if err != nil {
		log.Fatalf("failed to initialize logger: %s", err)
	}
	defer logger.Sync() //nolint:errcheck

	smtpUser := os.Getenv(cfg.SMTP.UserEnvKey)
	smtpFrom := os.Getenv(cfg.SMTP.FromEnvKey)
	smtpPass := os.Getenv(cfg.SMTP.PassEnvKey)

	if smtpUser == "" {
		smtpUser = smtpFrom
	}

	m := mailer.New(cfg.SMTP.Host, cfg.SMTP.Port, smtpUser, smtpFrom, smtpPass)
	c := consumer.New(cfg.Kafka.Brokers, cfg.Kafka.Topic, cfg.Kafka.GroupID, m, logger)

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	logger.Info("notification service started",
		zap.Strings("brokers", cfg.Kafka.Brokers),
		zap.String("topic", cfg.Kafka.Topic),
	)

	c.Run(ctx)

	if err := c.Close(); err != nil {
		logger.Error("failed to close consumer", zap.Error(err))
	}

	logger.Info("notification service stopped")
}

func initLogger(level string) (*zap.Logger, error) {
	lvl := zap.InfoLevel
	if err := lvl.UnmarshalText([]byte(level)); err != nil {
		lvl = zap.InfoLevel
	}

	cfg := zap.NewProductionConfig()
	cfg.Level = zap.NewAtomicLevelAt(lvl)
	cfg.EncoderConfig.TimeKey = "timestamp"
	cfg.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder

	return cfg.Build()
}
