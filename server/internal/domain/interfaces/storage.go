package interfaces

import (
	"context"
	"io"
	"time"
)

type Storage interface {
	SaveFile(ctx context.Context, file io.ReadSeeker, name, ownerID string) error
	SaveChunk(ctx context.Context, chunk io.Reader, uploadID string, chunkIndex int64, ownerID string) error
	FinalizeChunkedUpload(ctx context.Context, uploadID string, fileName string, ownerID string) error
	CleanupChunks(ctx context.Context, uploadID string, ownerID string) error
	CleanupOrphanedChunks(ctx context.Context, maxAge time.Duration) error
}
