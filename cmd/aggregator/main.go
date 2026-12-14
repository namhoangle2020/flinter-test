// Command aggregator computes per-campaign ad performance from a CSV file and
// writes the top campaigns by CTR and by lowest CPA.
package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"flinter-test/internal/handler"
	"flinter-test/internal/repository"
	"flinter-test/internal/usecase"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	reports := usecase.NewReportUsecase(
		repository.NewAdRecordCSVRepository(),
		repository.NewReportCSVRepository(),
	)
	code := handler.Run(ctx, reports, os.Args[1:], os.Stdout, os.Stderr)
	stop()
	os.Exit(code)
}
