package repository

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"flinter-test/internal/domain"
	"flinter-test/internal/usecase"
)

func writeFile(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "input.csv")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func consumeAll(t *testing.T, streams []usecase.RecordStream) ([]domain.CampaignStats, usecase.StreamStats) {
	t.Helper()
	agg := domain.NewAggregator()
	var total usecase.StreamStats
	for _, s := range streams {
		stats, err := s.Stream(context.Background(), agg.Add)
		if err != nil {
			t.Fatal(err)
		}
		total.Rows += stats.Rows
		total.Malformed += stats.Malformed
	}
	return agg.Campaigns(), total
}

func TestPartitionsProduceSameResultForAnyWorkerCount(t *testing.T) {
	var b strings.Builder
	b.WriteString("campaign_id,date,impressions,clicks,spend,conversions\r\n")
	for i := 0; i < 997; i++ {
		fmt.Fprintf(&b, "CMP%03d,2025-01-%02d,%d,%d,%d.%02d,%d\r\n", i%7, i%28+1, 1000+i, i%50, i, i%100, i%5)
	}
	b.WriteString("CMP999,2025-01-01,10,1,1.00,1")
	path := writeFile(t, b.String())

	reference, refStats := consumeAll(t, mustPartitions(t, path, 1))
	if refStats.Rows != 998 || refStats.Malformed != 0 {
		t.Fatalf("stats = %+v, want 998 rows and 0 malformed", refStats)
	}

	for _, workers := range []int{2, 3, 8, 64, 5000} {
		got, stats := consumeAll(t, mustPartitions(t, path, workers))
		if stats != refStats {
			t.Errorf("workers=%d: stats = %+v, want %+v", workers, stats, refStats)
		}
		if fmt.Sprint(got) != fmt.Sprint(reference) {
			t.Errorf("workers=%d: aggregates differ from single-partition result", workers)
		}
	}
}

func TestStreamCountsMalformedRowsAndSkipsBlankLines(t *testing.T) {
	path := writeFile(t, strings.Join([]string{
		"campaign_id,date,impressions,clicks,spend,conversions",
		"CMP001,2025-01-01,100,10,5.00,1",
		"",
		"CMP001,not-a-date,100,10,5.00,1",
		"garbage",
		"CMP001,2025-01-02,100,10,5.00,1",
		"CMP002,2025-01-02,100,10,5.00,1," + strings.Repeat("x", 2*readBufferSize),
		"CMP002,2025-01-02,50,5,2.50,0",
		"",
	}, "\n"))

	got, stats := consumeAll(t, mustPartitions(t, path, 1))
	if stats.Rows != 6 || stats.Malformed != 3 {
		t.Errorf("stats = %+v, want 6 rows and 3 malformed", stats)
	}
	want := []domain.CampaignStats{
		{CampaignID: "CMP001", Impressions: 200, Clicks: 20, Spend: 10_000_000, Conversions: 2},
		{CampaignID: "CMP002", Impressions: 50, Clicks: 5, Spend: 2_500_000, Conversions: 0},
	}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("campaigns = %+v, want %+v", got, want)
	}
}

func TestPartitionsErrors(t *testing.T) {
	repo := NewAdRecordCSVRepository()
	missing := filepath.Join(t.TempDir(), "missing.csv")
	if _, err := repo.Partitions(missing, 1); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("missing file: err = %v, want ErrNotExist", err)
	}
	if _, err := repo.Partitions(writeFile(t, ""), 1); !errors.Is(err, ErrEmptyInput) {
		t.Errorf("empty file: err = %v, want ErrEmptyInput", err)
	}
	if _, err := repo.Partitions(writeFile(t, "campaign_id,date\nCMP001,2025-01-01\n"), 1); err == nil {
		t.Error("missing columns: expected error")
	}
	if _, err := repo.Partitions(t.TempDir(), 1); err == nil {
		t.Error("directory input: expected error")
	}
}

func TestHeaderOnlyFileHasNoRows(t *testing.T) {
	path := writeFile(t, "campaign_id,date,impressions,clicks,spend,conversions\n")
	got, stats := consumeAll(t, mustPartitions(t, path, 4))
	if len(got) != 0 || stats.Rows != 0 {
		t.Errorf("got %d campaigns and %d rows, want none", len(got), stats.Rows)
	}
}

func TestStreamStopsOnCancelledContext(t *testing.T) {
	var b strings.Builder
	b.WriteString("campaign_id,date,impressions,clicks,spend,conversions\n")
	for i := 0; i < 2*ctxCheckInterval; i++ {
		b.WriteString("CMP001,2025-01-01,1,1,1.00,1\n")
	}
	streams := mustPartitions(t, writeFile(t, b.String()), 1)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := streams[0].Stream(ctx, func(domain.AdRecord) {}); !errors.Is(err, context.Canceled) {
		t.Errorf("err = %v, want context.Canceled", err)
	}
}

func mustPartitions(t *testing.T, path string, n int) []usecase.RecordStream {
	t.Helper()
	streams, err := NewAdRecordCSVRepository().Partitions(path, n)
	if err != nil {
		t.Fatal(err)
	}
	return streams
}
