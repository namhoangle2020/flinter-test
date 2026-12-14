package domain

import (
	"sort"
	"strings"
)

// TopByCTR returns up to n campaigns with the highest CTR. Campaigns without
// impressions are excluded; ties are broken by campaign ID ascending.
func TopByCTR(campaigns []CampaignStats, n int) []CampaignStats {
	return topN(campaigns, n, CampaignStats.HasCTR, func(a, b CampaignStats) int {
		return -CompareCTR(a, b)
	})
}

// TopByLowestCPA returns up to n campaigns with the lowest CPA. Campaigns
// without conversions are excluded; ties are broken by campaign ID ascending.
func TopByLowestCPA(campaigns []CampaignStats, n int) []CampaignStats {
	return topN(campaigns, n, CampaignStats.HasCPA, CompareCPA)
}

func topN(
	campaigns []CampaignStats,
	n int,
	eligible func(CampaignStats) bool,
	compare func(a, b CampaignStats) int,
) []CampaignStats {
	selected := make([]CampaignStats, 0, len(campaigns))
	for _, c := range campaigns {
		if eligible(c) {
			selected = append(selected, c)
		}
	}
	sort.Slice(selected, func(i, j int) bool {
		if cmp := compare(selected[i], selected[j]); cmp != 0 {
			return cmp < 0
		}
		return strings.Compare(selected[i].CampaignID, selected[j].CampaignID) < 0
	})
	if n >= 0 && len(selected) > n {
		selected = selected[:n]
	}
	return selected
}
