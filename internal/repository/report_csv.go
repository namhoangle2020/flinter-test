package repository

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	"flinter-test/internal/domain"
)

var reportHeader = []string{
	"campaign_id",
	"total_impressions",
	"total_clicks",
	"total_spend",
	"total_conversions",
	"CTR",
	"CPA",
}

// ReportCSVRepository is a usecase.ReportRepository that writes rankings as
// CSV files.
type ReportCSVRepository struct{}

// NewReportCSVRepository creates a ReportCSVRepository.
func NewReportCSVRepository() *ReportCSVRepository {
	return &ReportCSVRepository{}
}

// SaveRanking writes the campaigns to <destination>/<name>.csv. The destination
// directory is created if needed. The file is written to a temporary path
// first and renamed, so readers never see partial output.
func (r *ReportCSVRepository) SaveRanking(destination, name string, campaigns []domain.CampaignStats) error {
	if err := os.MkdirAll(destination, 0o755); err != nil {
		return fmt.Errorf("create output directory: %w", err)
	}

	tmp, err := os.CreateTemp(destination, name+".*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())

	if err := writeReportCSV(tmp, campaigns); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), filepath.Join(destination, name+".csv"))
}

func writeReportCSV(f *os.File, campaigns []domain.CampaignStats) error {
	cw := csv.NewWriter(f)
	if err := cw.Write(reportHeader); err != nil {
		return err
	}
	for _, c := range campaigns {
		row := []string{
			c.CampaignID,
			strconv.FormatInt(c.Impressions, 10),
			strconv.FormatInt(c.Clicks, 10),
			c.Spend.String(),
			strconv.FormatInt(c.Conversions, 10),
			c.FormatCTR(),
			c.FormatCPA(),
		}
		if err := cw.Write(row); err != nil {
			return err
		}
	}
	cw.Flush()
	return cw.Error()
}
