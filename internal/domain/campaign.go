package domain

import "math/bits"

// AdRecord is a single row of advertising performance data.
type AdRecord struct {
	CampaignID  string
	Impressions int64
	Clicks      int64
	Spend       Money
	Conversions int64
}

// CampaignStats holds the aggregated performance of one campaign.
type CampaignStats struct {
	CampaignID  string
	Impressions int64
	Clicks      int64
	Spend       Money
	Conversions int64
}

// Add accumulates a record into the stats.
func (c *CampaignStats) Add(r AdRecord) {
	c.Impressions += r.Impressions
	c.Clicks += r.Clicks
	c.Spend += r.Spend
	c.Conversions += r.Conversions
}

// Merge accumulates another partial aggregate of the same campaign.
func (c *CampaignStats) Merge(o CampaignStats) {
	c.Impressions += o.Impressions
	c.Clicks += o.Clicks
	c.Spend += o.Spend
	c.Conversions += o.Conversions
}

// HasCTR reports whether CTR is defined (impressions > 0).
func (c CampaignStats) HasCTR() bool { return c.Impressions > 0 }

// HasCPA reports whether CPA is defined (conversions > 0).
func (c CampaignStats) HasCPA() bool { return c.Conversions > 0 }

// FormatCTR renders CTR with four decimals, or "" when undefined.
func (c CampaignStats) FormatCTR() string {
	if !c.HasCTR() {
		return ""
	}
	return formatFixed(c.Clicks, c.Impressions, 4)
}

// FormatCPA renders CPA with two decimals, or "" when undefined.
func (c CampaignStats) FormatCPA() string {
	if !c.HasCPA() {
		return ""
	}
	return formatFixed(int64(c.Spend), c.Conversions*MicrosPerUnit, 2)
}

// CompareCTR compares the CTR of a and b exactly (-1, 0, 1).
// Both campaigns must have a defined CTR.
func CompareCTR(a, b CampaignStats) int {
	return compareRatios(a.Clicks, a.Impressions, b.Clicks, b.Impressions)
}

// CompareCPA compares the CPA of a and b exactly (-1, 0, 1).
// Both campaigns must have a defined CPA.
func CompareCPA(a, b CampaignStats) int {
	return compareRatios(int64(a.Spend), a.Conversions, int64(b.Spend), b.Conversions)
}

// compareRatios compares n1/d1 with n2/d2 for non-negative operands using
// 128-bit cross multiplication, avoiding both overflow and float rounding.
func compareRatios(n1, d1, n2, d2 int64) int {
	hi1, lo1 := bits.Mul64(uint64(n1), uint64(d2))
	hi2, lo2 := bits.Mul64(uint64(n2), uint64(d1))
	switch {
	case hi1 < hi2 || (hi1 == hi2 && lo1 < lo2):
		return -1
	case hi1 > hi2 || (hi1 == hi2 && lo1 > lo2):
		return 1
	default:
		return 0
	}
}
