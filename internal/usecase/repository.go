package usecase

import (
	"context"

	"flinter-test/internal/domain"
)

// AdRecordRepository provides read access to stored ad records.
type AdRecordRepository interface {
	// Partitions splits the records stored at source into at most n
	// independent streams that can be consumed concurrently.
	Partitions(source string, n int) ([]RecordStream, error)
}

// RecordStream yields the records of one partition.
type RecordStream interface {
	// Stream calls emit for every valid record and reports how many rows
	// were read and how many were rejected as malformed.
	Stream(ctx context.Context, emit func(domain.AdRecord)) (StreamStats, error)
}

// StreamStats describes the rows consumed from a stream.
type StreamStats struct {
	Rows      int64
	Malformed int64
}

// ReportRepository persists campaign rankings.
type ReportRepository interface {
	SaveRanking(destination, name string, campaigns []domain.CampaignStats) error
}
