package domain

import "sort"

// Aggregator accumulates records into per-campaign statistics.
// It is not safe for concurrent use; use one per goroutine and Merge them.
type Aggregator struct {
	byID map[string]*CampaignStats
}

// NewAggregator creates an empty Aggregator.
func NewAggregator() *Aggregator {
	return &Aggregator{byID: make(map[string]*CampaignStats)}
}

// Add accumulates a single record.
func (a *Aggregator) Add(r AdRecord) {
	stats, ok := a.byID[r.CampaignID]
	if !ok {
		stats = &CampaignStats{CampaignID: r.CampaignID}
		a.byID[r.CampaignID] = stats
	}
	stats.Add(r)
}

// Merge folds all statistics from other into a.
func (a *Aggregator) Merge(other *Aggregator) {
	for id, o := range other.byID {
		stats, ok := a.byID[id]
		if !ok {
			stats = &CampaignStats{CampaignID: id}
			a.byID[id] = stats
		}
		stats.Merge(*o)
	}
}

// Campaigns returns the aggregated statistics sorted by campaign ID.
func (a *Aggregator) Campaigns() []CampaignStats {
	out := make([]CampaignStats, 0, len(a.byID))
	for _, s := range a.byID {
		out = append(out, *s)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CampaignID < out[j].CampaignID })
	return out
}
