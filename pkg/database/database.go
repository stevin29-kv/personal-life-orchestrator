package database

import (
	"fmt"

	"go.uber.org/zap"
	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"

	"github.com/stevin29-kv/personal-life-orchestrator/pkg/config"
)

// InitDB initializes a GORM database connection
func InitDB(cfg *config.DBConfig, logr *zap.Logger, models ...interface{}) (*gorm.DB, error) {
	var dialector gorm.Dialector
	var dsn string

	// Determine database type based on DSN or use SQLite for local development
	if cfg.Host == "" || cfg.Host == "localhost" && cfg.Name != "" {
		// Use SQLite for local development
		dsn = fmt.Sprintf("%s.db", cfg.Name)
		dialector = sqlite.Open(dsn)
		logr.Info("using SQLite database", zap.String("dsn", dsn))
	} else {
		// Use PostgreSQL
		dsn = fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
			cfg.Host, cfg.Port, cfg.User, cfg.Pass, cfg.Name)
		dialector = postgres.Open(dsn)
		logr.Info("using PostgreSQL database", zap.String("host", cfg.Host), zap.String("dbname", cfg.Name))
	}

	// Configure GORM logger
	gormLogger := gormlogger.Default
	if logr != nil {
		gormLogger = gormlogger.New(
			&zapWriter{logger: logr},
			gormlogger.Config{
				SlowThreshold:             0,
				LogLevel:                  gormlogger.Info,
				IgnoreRecordNotFoundError: true,
				Colorful:                  false,
			},
		)
	}

	db, err := gorm.Open(dialector, &gorm.Config{
		Logger: gormLogger,
	})
	if err != nil {
		logr.Error("failed to connect to database", zap.Error(err))
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	// Auto-migrate models if provided
	if len(models) > 0 {
		if err := db.AutoMigrate(models...); err != nil {
			logr.Error("failed to auto-migrate", zap.Error(err))
			return nil, fmt.Errorf("failed to auto-migrate: %w", err)
		}
		logr.Info("database migration completed")
	}

	logr.Info("database connection established")
	return db, nil
}

// zapWriter adapts zap.Logger to logger.Writer for GORM
type zapWriter struct {
	logger *zap.Logger
}

func (w *zapWriter) Printf(format string, v ...interface{}) {
	w.logger.Info("gorm", zap.String("message", fmt.Sprintf(format, v...)))
}
