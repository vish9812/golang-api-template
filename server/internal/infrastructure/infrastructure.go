package infrastructure

import (
	"chalo/internal/infrastructure/internal/authinfra"
	"chalo/internal/infrastructure/internal/repository"
	"chalo/internal/infrastructure/internal/storage"
	"chalo/pkg/appconfig"
	"chalo/pkg/apperror"
	"context"
	"fmt"
	"time"
)

type Infrastructure struct {
	app        *appconfig.App
	Repository *repository.Repository
	Storage    *storage.Storage
	Auth       *authinfra.AuthInfra
}

// NewInfrastructure initializes all infrastructure components
func NewInfrastructure(ctx context.Context, app *appconfig.App) *Infrastructure {
	instance := &Infrastructure{
		app: app,
	}

	instance.Repository = repository.NewRepository(ctx, app)
	instance.Storage = storage.NewStorage(app)
	instance.Auth = authinfra.NewAuthInfra(app)

	return instance
}

// Cleanup performs cleanup of all infrastructure components
func (infra *Infrastructure) Cleanup(ctx context.Context) error {
	// Create timeout context
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	var finalErr error

	// Run cleanup in parallel
	errChan := make(chan error, 2)
	go func() {
		if err := infra.Repository.Cleanup(); err != nil {
			errChan <- apperror.NewAppError(err, "i.Cleanup:repository.Cleanup")
			return
		}
		errChan <- nil
	}()

	go func() {
		if err := infra.Storage.Cleanup(); err != nil {
			errChan <- apperror.NewAppError(err, "i.Cleanup:storage.Cleanup")
			return
		}
		errChan <- nil
	}()

	// Collect exactly two results or timeout
	for received := 0; received < 2; received++ {
		select {
		case err := <-errChan:
			if err != nil {
				if finalErr == nil {
					finalErr = err
				} else {
					finalErr = fmt.Errorf("%w: %w", finalErr, err)
				}
			}
		case <-ctx.Done():
			return apperror.NewAppError(ctx.Err(), "i.Cleanup:Timeout")
		}
	}

	return finalErr
}

// Health checks the health of all infrastructure components
func (infra *Infrastructure) Health(ctx context.Context) error {
	var finalErr error

	// Run health checks in parallel
	errChan := make(chan error, 2)
	go func() {
		if err := infra.Repository.Health(ctx); err != nil {
			errChan <- apperror.NewAppError(err, "Infrastructure.Health:repository.Health")
			return
		}
		errChan <- nil
	}()

	go func() {
		if err := infra.Storage.Health(ctx); err != nil {
			errChan <- apperror.NewAppError(err, "Infrastructure.Health:storage.Health")
			return
		}
		errChan <- nil
	}()

	// Collect exactly two results or timeout
	for received := 0; received < 2; received++ {
		select {
		case err := <-errChan:
			if err != nil {
				if finalErr == nil {
					finalErr = err
				} else {
					finalErr = fmt.Errorf("%w: %w", finalErr, err)
				}
			}
		case <-ctx.Done():
			return apperror.NewAppError(ctx.Err(), "Infrastructure.Health:Timeout")
		}
	}

	return finalErr
}
