package repository

import (
	"chalo/internal/domain/auth"
	"chalo/internal/domain/profile"
	"chalo/pkg/appconfig"
	"chalo/pkg/applog"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"path/filepath"
	"time"

	"github.com/go-jet/jet/v2/qrm"
	"github.com/golang-migrate/migrate/v4"

	"github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	_ "github.com/jackc/pgx/v5/stdlib"
)

type Repository struct {
	app *appconfig.App

	// db is to be used with the standard library queries.
	// Do NOT use it with the go-jet library queries.
	// Use dbTx instead which can use both sql.db and sql.Tx interchangeably.
	db *sql.DB

	// dbTx can use both sql.DB and sql.Tx interchangeably.
	// It is to be used with the go-jet library queries.
	dbTx qrm.DB

	// Repositories
	Auth    auth.Repository
	Profile profile.Repository
}

func NewRepository(ctx context.Context, app *appconfig.App) *Repository {
	logger := app.Logger.With().Str("where", "NewRepository").Str("dsn", redactDSN(app.Config.DB.DSN)).Logger()

	db := connectDatabase(logger, app.Config.DB.DSN)

	// Use provided context for startup health check
	pingCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if err := db.PingContext(pingCtx); err != nil {
		logger.Fatal().Err(err).Msg("failed to ping the db")
	}

	logger.Info().Msg("connected to the db")

	repo := &Repository{app: app, db: db, dbTx: db}

	// Run migrations during startup using the provided context
	repo.migrateUp(ctx)

	repo.initRepositories()

	return repo
}

func (r *Repository) initRepositories() {
	r.Auth = NewAuthRepository(r)
	r.Profile = NewProfileRepository(r)
}

func connectDatabase(logger applog.Logger, dsn string) *sql.DB {
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		logger.Fatal().Err(err).Msg("failed to open the db")
	}
	return db
}

func redactDSN(dsn string) string {
	u, err := url.Parse(dsn)
	if err != nil {
		return "[invalid-dsn]"
	}
	if u.User != nil {
		username := u.User.Username()
		// Drop password entirely in logs
		u.User = url.User(username)
	}
	return u.String()
}

func (r *Repository) Cleanup() error {
	return r.close()
}

func (r *Repository) Health(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	return r.db.PingContext(ctx)
}

func (r *Repository) close() error {
	if err := r.db.Close(); err != nil {
		return fmt.Errorf("failed to close the db: %w", err)
	}
	return nil
}

func (r *Repository) withTx(_ context.Context, tx *sql.Tx) *Repository {
	return &Repository{app: r.app, db: r.db, dbTx: tx}
}

func (r *Repository) migrateUp(parentCtx context.Context) {
	migrationPath := filepath.Join(r.app.Config.Server.Path, "internal/infrastructure/internal/repository/internal/migrations")
	migrationDirURL := fmt.Sprintf("file://%s", migrationPath)
	logger := r.app.Logger.With().Str("where", "migrateUp").Str("migration_path", migrationDirURL).Logger()

	ctx, cancel := context.WithTimeout(parentCtx, 30*time.Second)
	defer cancel()
	conn, err := r.db.Conn(ctx)
	if err != nil {
		logger.Fatal().Err(err).Msg("failed to get the connection")
	}
	p, err := postgres.WithConnection(ctx, conn, &postgres.Config{})
	if err != nil {
		logger.Fatal().Err(err).Msg("failed to create the new postgres instance")
	}
	defer func() {
		if err := p.Close(); err != nil {
			logger.Fatal().Err(err).Msg("failed to close the postgres instance")
		}
	}()
	migrateObj, err := migrate.NewWithDatabaseInstance(migrationDirURL, "postgres", p)
	if err != nil {
		logger.Fatal().Err(err).Msg("failed to create the new migrate instance")
	}

	err = migrateObj.Up()
	if err != nil {
		if errors.Is(err, migrate.ErrNoChange) {
			logger.Info().Msg("no new migration needed")
		} else {
			logger.Fatal().Err(err).Msg("failed to migrate up")
		}

		return
	}

	logger.Info().Msg("migrated db up")
}
