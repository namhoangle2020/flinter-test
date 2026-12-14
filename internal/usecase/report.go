package usecase

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"flinter-test/internal/domain"
)

// Report names used for the generated rankings.
const (
	TopCTRReport = "top10_ctr"
	TopCPAReport = "top10_cpa"
)

// GenerateReportInput describes a report request.
type GenerateReportInput struct {
	Source      string
	Destination string
	Workers     int
	TopN        int
}

// Summary describes the outcome of a report run.
type Summary struct {
	Rows      int64
	Malformed int64
	Campaigns int
	TopCTR    []domain.CampaignStats
	TopCPA    []domain.CampaignStats
}

// ReportUsecase aggregates ad records and saves the top campaign rankings.
type ReportUsecase struct {
	adRecords AdRecordRepository
	reports   ReportRepository
}

// NewReportUsecase creates a ReportUsecase backed by the given repositories.
func NewReportUsecase(adRecords AdRecordRepository, reports ReportRepository) *ReportUsecase {
	return &ReportUsecase{adRecords: adRecords, reports: reports}
}

// Generate aggregates all records and saves the CTR and CPA rankings.
func (u *ReportUsecase) Generate(ctx context.Context, in GenerateReportInput) (Summary, error) {
	if in.Workers < 1 {
		return Summary{}, errors.New("workers must be at least 1")
	}
	if in.TopN < 1 {
		return Summary{}, errors.New("top must be at least 1")
	}

	agg, stats, err := u.aggregate(ctx, in.Source, in.Workers)
	if err != nil {
		return Summary{}, err
	}

	campaigns := agg.Campaigns()
	summary := Summary{
		Rows:      stats.Rows,
		Malformed: stats.Malformed,
		Campaigns: len(campaigns),
		TopCTR:    domain.TopByCTR(campaigns, in.TopN),
		TopCPA:    domain.TopByLowestCPA(campaigns, in.TopN),
	}

	if err := u.reports.SaveRanking(in.Destination, TopCTRReport, summary.TopCTR); err != nil {
		return Summary{}, fmt.Errorf("save %s: %w", TopCTRReport, err)
	}
	if err := u.reports.SaveRanking(in.Destination, TopCPAReport, summary.TopCPA); err != nil {
		return Summary{}, fmt.Errorf("save %s: %w", TopCPAReport, err)
	}
	return summary, nil
}

type partialResult struct {
	agg   *domain.Aggregator
	stats StreamStats
	err   error
}

// aggregate consumes every partition in its own goroutine with a private
// Aggregator, so the hot path needs no locking, then merges the results.
func (u *ReportUsecase) aggregate(ctx context.Context, source string, workers int) (*domain.Aggregator, StreamStats, error) {
	streams, err := u.adRecords.Partitions(source, workers)
	if err != nil {
		return nil, StreamStats{}, fmt.Errorf("partition input: %w", err)
	}

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	results := make([]partialResult, len(streams))
	var wg sync.WaitGroup
	for i, stream := range streams {
		wg.Add(1)
		go func(i int, stream RecordStream) {
			defer wg.Done()
			agg := domain.NewAggregator()
			stats, err := stream.Stream(ctx, agg.Add)
			if err != nil {
				cancel()
			}
			results[i] = partialResult{agg: agg, stats: stats, err: err}
		}(i, stream)
	}
	wg.Wait()

	if err := firstRootError(results); err != nil {
		return nil, StreamStats{}, fmt.Errorf("read input: %w", err)
	}

	total := domain.NewAggregator()
	var totalStats StreamStats
	for _, r := range results {
		total.Merge(r.agg)
		totalStats.Rows += r.stats.Rows
		totalStats.Malformed += r.stats.Malformed
	}
	return total, totalStats, nil
}

// firstRootError prefers the error that triggered cancellation over the
// context.Canceled errors it caused in sibling partitions.
func firstRootError(results []partialResult) error {
	var canceled error
	for _, r := range results {
		switch {
		case r.err == nil:
		case errors.Is(r.err, context.Canceled):
			if canceled == nil {
				canceled = r.err
			}
		default:
			return r.err
		}
	}
	return canceled
}
