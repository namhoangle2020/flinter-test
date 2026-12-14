package repository

import (
	"testing"

	"flinter-test/internal/domain"
)

func defaultLayout(t *testing.T) columnLayout {
	t.Helper()
	layout, err := parseHeader([]byte("campaign_id,date,impressions,clicks,spend,conversions"))
	if err != nil {
		t.Fatal(err)
	}
	return layout
}

func TestParseHeader(t *testing.T) {
	layout, err := parseHeader([]byte("\xef\xbb\xbf Spend ,clicks,\"campaign_id\",date,conversions,impressions"))
	if err != nil {
		t.Fatal(err)
	}
	want := columnLayout{campaignID: 2, date: 3, impressions: 5, clicks: 1, spend: 0, conversions: 4, fieldCount: 6}
	if layout != want {
		t.Errorf("layout = %+v, want %+v", layout, want)
	}

	if _, err := parseHeader([]byte("campaign_id,date,impressions,clicks,spend")); err == nil {
		t.Error("expected error for missing conversions column")
	}
}

func TestLineParserValidRows(t *testing.T) {
	p := newLineParser(defaultLayout(t))
	tests := []struct {
		line string
		want domain.AdRecord
	}{
		{"CMP001,2025-01-01,12000,300,45.50,12", domain.AdRecord{CampaignID: "CMP001", Impressions: 12000, Clicks: 300, Spend: 45_500_000, Conversions: 12}},
		{"CMP002,2025-01-01,8000,120,28,4", domain.AdRecord{CampaignID: "CMP002", Impressions: 8000, Clicks: 120, Spend: 28_000_000, Conversions: 4}},
		{" \"CMP003\" , 2025-01-01 , 5000 , 60 , .5 , 0 ", domain.AdRecord{CampaignID: "CMP003", Impressions: 5000, Clicks: 60, Spend: 500_000, Conversions: 0}},
		{"CMP004,2025-01-01,1,1,0.0000005,1", domain.AdRecord{CampaignID: "CMP004", Impressions: 1, Clicks: 1, Spend: 1, Conversions: 1}},
	}
	for _, tt := range tests {
		got, ok := p.parse([]byte(tt.line))
		if !ok {
			t.Errorf("parse(%q) rejected a valid row", tt.line)
			continue
		}
		if got != tt.want {
			t.Errorf("parse(%q) = %+v, want %+v", tt.line, got, tt.want)
		}
	}
}

func TestLineParserRejectsMalformedRows(t *testing.T) {
	p := newLineParser(defaultLayout(t))
	lines := []string{
		"CMP001,2025-01-01,12000,300,45.50",
		"CMP001,2025-01-01,12000,300,45.50,12,extra",
		",2025-01-01,12000,300,45.50,12",
		"CMP001,2025-13-01,12000,300,45.50,12",
		"CMP001,01/01/2025,12000,300,45.50,12",
		"CMP001,2025-01-01,-5,300,45.50,12",
		"CMP001,2025-01-01,12000,abc,45.50,12",
		"CMP001,2025-01-01,12000,300,4a.50,12",
		"CMP001,2025-01-01,12000,300,.,12",
		"CMP001,2025-01-01,12000,300,45.50,",
		"CMP001,2025-01-01,1234567890123456789,300,45.50,12",
	}
	for _, line := range lines {
		if rec, ok := p.parse([]byte(line)); ok {
			t.Errorf("parse(%q) accepted malformed row as %+v", line, rec)
		}
	}
}

func TestLineParserInternsCampaignIDs(t *testing.T) {
	p := newLineParser(defaultLayout(t))
	line := []byte("CMP001,2025-01-01,12000,300,45.50,12")
	allocs := testing.AllocsPerRun(1000, func() {
		p.parse(line)
	})
	if allocs != 0 {
		t.Errorf("parse allocated %.1f times per row, want 0", allocs)
	}
}
