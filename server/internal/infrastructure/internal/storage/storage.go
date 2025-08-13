package storage

import (
	"chalo/internal/domain/interfaces"
	"chalo/pkg/appconfig"
	"chalo/pkg/apperror"
	"chalo/pkg/utils"
	"context"
	"errors"
	"os"
	"path/filepath"
)

type Storage struct {
	app          *appconfig.App
	LocalStorage interfaces.Storage
}

func NewStorage(app *appconfig.App) *Storage {
	return &Storage{
		app:          app,
		LocalStorage: NewLocalStorage(app),
	}
}

func (s *Storage) Cleanup() error {
	return nil
}

// Health checks the health of the file storage
func (s *Storage) Health(ctx context.Context) error {
	// Check context before each operation
	select {
	case <-ctx.Done():
		return apperror.NewAppError(ctx.Err(), "s.Health:ContextCancelled")
	default:
	}

	// Create a random owner directory
	baseDir := filepath.Join(s.app.Config.Server.DataDir, localStorageBaseDir)

	randomOwnerID := utils.RandomString(20)
	ownerDir := getOwnerDirPath(baseDir, randomOwnerID)
	err := os.MkdirAll(ownerDir, os.ModePerm)
	if err != nil {
		return apperror.NewAppError(err, "s.Health:MkdirAll").WithMetadata("owner_dir", ownerDir)
	}

	// Create a random file in the owner directory
	randomFile := utils.RandomName()
	randomFilePath := getFilePath(ownerDir, randomFile)
	err = os.WriteFile(randomFilePath, []byte("test"), os.ModePerm)
	if err != nil {
		return apperror.NewAppError(err, "s.Health:WriteFile")
	}
	randomFileContent, err := os.ReadFile(randomFilePath)
	if err != nil {
		return apperror.NewAppError(err, "s.Health:ReadFile")
	}
	if string(randomFileContent) != "test" {
		return apperror.NewAppError(errors.New("health check failed: file content is not correct"), "s.Health:ReadFile")
	}

	// Cleanup
	err = os.Remove(randomFilePath)
	if err != nil {
		return apperror.NewAppError(err, "s.Health:Remove")
	}
	err = os.RemoveAll(ownerDir)
	if err != nil {
		return apperror.NewAppError(err, "s.Health:RemoveAll")
	}

	return nil
}
