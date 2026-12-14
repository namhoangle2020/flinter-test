package domain

import (
	"math"
	"testing"
)

func TestMoneyString(t *testing.T) {
	tests := []struct {
		in   Money
		want string
	}{
		{0, "0.00"},
		{45_500_000, "45.50"},
		{1_234_565_000, "1234.57"},
		{1_234_564_999, "1234.56"},
		{4_999, "0.00"},
		{5_000, "0.01"},
	}
	for _, tt := range tests {
		if got := tt.in.String(); got != tt.want {
			t.Errorf("Money(%d).String() = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestCampaignStatsFormatting(t *testing.T) {
	c := CampaignStats{Impressions: 26000, Clicks: 640, Spend: 93_700_000, Conversions: 27}
	if got := c.FormatCTR(); got != "0.0246" {
		t.Errorf("FormatCTR() = %q, want 0.0246", got)
	}
	if got := c.FormatCPA(); got != "3.47" {
		t.Errorf("FormatCPA() = %q, want 3.47", got)
	}

	empty := CampaignStats{}
	if empty.FormatCTR() != "" || empty.FormatCPA() != "" {
		t.Errorf("undefined metrics should format as empty, got CTR=%q CPA=%q", empty.FormatCTR(), empty.FormatCPA())
	}
}

func TestCompareRatiosLargeValuesDoNotOverflow(t *testing.T) {
	big := int64(math.MaxInt64 / 2)
	a := CampaignStats{Clicks: big, Impressions: big - 1}
	b := CampaignStats{Clicks: big - 1, Impressions: big - 2}
	if got := CompareCTR(a, b); got != -1 {
		t.Errorf("CompareCTR = %d, want -1", got)
	}
	if got := CompareCTR(a, a); got != 0 {
		t.Errorf("CompareCTR(a, a) = %d, want 0", got)
	}
}

func TestAggregatorAddAndMerge(t *testing.T) {
	first := NewAggregator()
	first.Add(AdRecord{CampaignID: "CMP001", Impressions: 12000, Clicks: 300, Spend: 45_500_000, Conversions: 12})
	first.Add(AdRecord{CampaignID: "CMP002", Impressions: 8000, Clicks: 120, Spend: 28_000_000, Conversions: 4})

	second := NewAggregator()
	second.Add(AdRecord{CampaignID: "CMP001", Impressions: 14000, Clicks: 340, Spend: 48_200_000, Conversions: 15})

	first.Merge(second)
	got := first.Campaigns()

	want := []CampaignStats{
		{CampaignID: "CMP001", Impressions: 26000, Clicks: 640, Spend: 93_700_000, Conversions: 27},
		{CampaignID: "CMP002", Impressions: 8000, Clicks: 120, Spend: 28_000_000, Conversions: 4},
	}
	if len(got) != len(want) {
		t.Fatalf("got %d campaigns, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("campaign %d = %+v, want %+v", i, got[i], want[i])
		}
	}
}

func TestTopByCTR(t *testing.T) {
	campaigns := []CampaignStats{
		{CampaignID: "LOW", Impressions: 1000, Clicks: 10},
		{CampaignID: "HIGH", Impressions: 1000, Clicks: 50},
		{CampaignID: "TIE_B", Impressions: 2000, Clicks: 40},
		{CampaignID: "TIE_A", Impressions: 1000, Clicks: 20},
		{CampaignID: "NO_IMPRESSIONS"},
	}
	assertIDs(t, TopByCTR(campaigns, 3), "HIGH", "TIE_A", "TIE_B")
	assertIDs(t, TopByCTR(campaigns, 10), "HIGH", "TIE_A", "TIE_B", "LOW")
}

func TestTopByLowestCPAExcludesZeroConversions(t *testing.T) {
	campaigns := []CampaignStats{
		{CampaignID: "EXPENSIVE", Spend: 100_000_000, Conversions: 2},
		{CampaignID: "CHEAP", Spend: 10_000_000, Conversions: 5},
		{CampaignID: "ZERO", Spend: 1_000_000, Conversions: 0},
		{CampaignID: "MID", Spend: 30_000_000, Conversions: 3},
	}
	assertIDs(t, TopByLowestCPA(campaigns, 10), "CHEAP", "MID", "EXPENSIVE")
}

func assertIDs(t *testing.T, got []CampaignStats, want ...string) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("got %d campaigns, want %d (%v)", len(got), len(want), want)
	}
	for i, id := range want {
		if got[i].CampaignID != id {
			t.Errorf("position %d = %s, want %s", i, got[i].CampaignID, id)
		}
	}
}
