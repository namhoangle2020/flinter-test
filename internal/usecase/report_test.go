package usecase

import (
	"context"
	"errors"
	"testing"

	"flinter-test/internal/domain"
)

type fakeStream struct {
	records   []domain.AdRecord
	malformed int64
	err       error
}

func (s fakeStream) Stream(ctx context.Context, emit func(domain.AdRecord)) (StreamStats, error) {
	if s.err != nil {
		return StreamStats{}, s.err
	}
	for _, r := range s.records {
		emit(r)
	}
	return StreamStats{Rows: int64(len(s.records)) + s.malformed, Malformed: s.malformed}, nil
}

type fakeAdRecordRepo struct {
	streams   []RecordStream
	err       error
	gotSource string
}

func (r *fakeAdRecordRepo) Partitions(source string, _ int) ([]RecordStream, error) {
	r.gotSource = source
	return r.streams, r.err
}

type fakeReportRepo struct {
	saved          map[string][]domain.CampaignStats
	err            error
	gotDestination string
}

func (r *fakeReportRepo) SaveRanking(destination, name string, campaigns []domain.CampaignStats) error {
	if r.err != nil {
		return r.err
	}
	if r.saved == nil {
		r.saved = make(map[string][]domain.CampaignStats)
	}
	r.gotDestination = destination
	r.saved[name] = campaigns
	return nil
}

func TestGenerateAggregatesAcrossPartitionsAndSavesRankings(t *testing.T) {
	source := &fakeAdRecordRepo{streams: []RecordStream{
		fakeStream{records: []domain.AdRecord{
			{CampaignID: "CMP001", Impressions: 12000, Clicks: 300, Spend: 45_500_000, Conversions: 12},
			{CampaignID: "CMP002", Impressions: 8000, Clicks: 120, Spend: 28_000_000, Conversions: 4},
			{CampaignID: "CMP003", Impressions: 5000, Clicks: 60, Spend: 15_000_000, Conversions: 3},
		}},
		fakeStream{records: []domain.AdRecord{
			{CampaignID: "CMP001", Impressions: 14000, Clicks: 340, Spend: 48_200_000, Conversions: 15},
			{CampaignID: "CMP002", Impressions: 8500, Clicks: 150, Spend: 31_000_000, Conversions: 5},
			{CampaignID: "CMP004", Impressions: 1000, Clicks: 90, Spend: 5_000_000, Conversions: 0},
		}, malformed: 2},
	}}
	reports := &fakeReportRepo{}

	in := GenerateReportInput{Source: "in.csv", Destination: "results", Workers: 2, TopN: 2}
	summary, err := NewReportUsecase(source, reports).Generate(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}

	if summary.Rows != 8 || summary.Malformed != 2 || summary.Campaigns != 4 {
		t.Errorf("summary = %+v, want 8 rows, 2 malformed, 4 campaigns", summary)
	}
	if source.gotSource != "in.csv" || reports.gotDestination != "results" {
		t.Errorf("repositories received source=%q destination=%q", source.gotSource, reports.gotDestination)
	}
	assertRanking(t, reports.saved[TopCTRReport], "CMP004", "CMP001")
	assertRanking(t, reports.saved[TopCPAReport], "CMP001", "CMP003")

	if got := reports.saved[TopCTRReport][1]; got.Impressions != 26000 || got.Clicks != 640 || got.Spend != 93_700_000 || got.Conversions != 27 {
		t.Errorf("CMP001 totals = %+v", got)
	}
}

func TestGeneratePropagatesErrors(t *testing.T) {
	boom := errors.New("boom")
	in := GenerateReportInput{Workers: 1, TopN: 10}
	ok := &fakeAdRecordRepo{streams: []RecordStream{fakeStream{}}}

	tests := []struct {
		name      string
		adRecords AdRecordRepository
		reports   *fakeReportRepo
		in        GenerateReportInput
	}{
		{"partition error", &fakeAdRecordRepo{err: boom}, &fakeReportRepo{}, in},
		{"stream error", &fakeAdRecordRepo{streams: []RecordStream{fakeStream{}, fakeStream{err: boom}}}, &fakeReportRepo{}, in},
		{"save error", ok, &fakeReportRepo{err: boom}, in},
		{"invalid workers", ok, &fakeReportRepo{}, GenerateReportInput{Workers: 0, TopN: 10}},
		{"invalid top", ok, &fakeReportRepo{}, GenerateReportInput{Workers: 1, TopN: 0}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := NewReportUsecase(tt.adRecords, tt.reports).Generate(context.Background(), tt.in); err == nil {
				t.Error("expected error")
			}
		})
	}
}

func assertRanking(t *testing.T, got []domain.CampaignStats, want ...string) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("ranking has %d entries, want %d", len(got), len(want))
	}
	for i, id := range want {
		if got[i].CampaignID != id {
			t.Errorf("position %d = %s, want %s", i, got[i].CampaignID, id)
		}
	}
}
