package repository

import (
	"os"
	"path/filepath"
	"testing"

	"flinter-test/internal/domain"
)

func TestSaveRanking(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "nested", "results")
	campaigns := []domain.CampaignStats{
		{CampaignID: "CMP001", Impressions: 26000, Clicks: 640, Spend: 93_700_000, Conversions: 27},
		{CampaignID: "CMP004", Impressions: 1000, Clicks: 90, Spend: 5_000_000, Conversions: 0},
	}
	if err := NewReportCSVRepository().SaveRanking(dir, "top10_ctr", campaigns); err != nil {
		t.Fatal(err)
	}

	got, err := os.ReadFile(filepath.Join(dir, "top10_ctr.csv"))
	if err != nil {
		t.Fatal(err)
	}
	want := "campaign_id,total_impressions,total_clicks,total_spend,total_conversions,CTR,CPA\n" +
		"CMP001,26000,640,93.70,27,0.0246,3.47\n" +
		"CMP004,1000,90,5.00,0,0.0900,\n"
	if string(got) != want {
		t.Errorf("file content:\n%s\nwant:\n%s", got, want)
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Errorf("output directory has %d entries, want only the result file", len(entries))
	}
}
