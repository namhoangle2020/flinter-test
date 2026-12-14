package handler

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"flinter-test/internal/repository"
	"flinter-test/internal/usecase"
)

const sampleCSV = `campaign_id,date,impressions,clicks,spend,conversions
CMP001,2025-01-01,12000,300,45.50,12
CMP002,2025-01-01,8000,120,28.00,4
CMP001,2025-01-02,14000,340,48.20,15
CMP003,2025-01-01,5000,60,15.00,3
CMP002,2025-01-02,8500,150,31.00,5
`

func TestRunEndToEnd(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join(dir, "ad_data.csv")
	if err := os.WriteFile(input, []byte(sampleCSV), 0o644); err != nil {
		t.Fatal(err)
	}
	output := filepath.Join(dir, "results")

	var stdout, stderr bytes.Buffer
	code := Run(context.Background(), newReports(), []string{"--input", input, "--output", output, "--workers", "3"}, &stdout, &stderr)
	if code != ExitOK {
		t.Fatalf("exit code = %d, stderr = %s", code, stderr.String())
	}

	assertFile(t, filepath.Join(output, "top10_ctr.csv"),
		"campaign_id,total_impressions,total_clicks,total_spend,total_conversions,CTR,CPA\n"+
			"CMP001,26000,640,93.70,27,0.0246,3.47\n"+
			"CMP002,16500,270,59.00,9,0.0164,6.56\n"+
			"CMP003,5000,60,15.00,3,0.0120,5.00\n")
	assertFile(t, filepath.Join(output, "top10_cpa.csv"),
		"campaign_id,total_impressions,total_clicks,total_spend,total_conversions,CTR,CPA\n"+
			"CMP001,26000,640,93.70,27,0.0246,3.47\n"+
			"CMP003,5000,60,15.00,3,0.0120,5.00\n"+
			"CMP002,16500,270,59.00,9,0.0164,6.56\n")

	if !strings.Contains(stdout.String(), "Processed 5 rows (0 malformed") {
		t.Errorf("unexpected summary: %s", stdout.String())
	}
}

func TestRunErrors(t *testing.T) {
	tests := []struct {
		name string
		args []string
		code int
	}{
		{"missing input flag", []string{}, ExitUsage},
		{"invalid workers", []string{"--input", "x.csv", "--workers", "0"}, ExitUsage},
		{"unknown flag", []string{"--nope"}, ExitUsage},
		{"missing input file", []string{"--input", filepath.Join(t.TempDir(), "missing.csv"), "--output", t.TempDir()}, ExitError},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			if code := Run(context.Background(), newReports(), tt.args, &stdout, &stderr); code != tt.code {
				t.Errorf("exit code = %d, want %d (stderr: %s)", code, tt.code, stderr.String())
			}
		})
	}
}

func newReports() *usecase.ReportUsecase {
	return usecase.NewReportUsecase(
		repository.NewAdRecordCSVRepository(),
		repository.NewReportCSVRepository(),
	)
}

func assertFile(t *testing.T, path, want string) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != want {
		t.Errorf("%s:\n%s\nwant:\n%s", filepath.Base(path), got, want)
	}
}
