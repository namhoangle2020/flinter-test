# Ad Performance Aggregator

A Go CLI that aggregates a large advertising CSV (~1 GB, 26.8M rows) by `campaign_id`
and writes the top 10 campaigns by highest CTR and by lowest CPA.
The original challenge statement is in [`docs/CHALLENGE.md`](docs/CHALLENGE.md).

## Results

| File | Description |
|------|-------------|
| [`results/top10_ctr.csv`](results/top10_ctr.csv) | Top 10 campaigns by highest CTR |
| [`results/top10_cpa.csv`](results/top10_cpa.csv) | Top 10 campaigns by lowest CPA (zero-conversion campaigns excluded) |

Both files were cross-checked against an independent `awk` aggregation of the full dataset.

## Setup

Requirements: Go 1.21+ (no third-party libraries). Docker is optional.

```bash
go build -o bin/aggregator ./cmd/aggregator   # or: make build
```

## Usage

```bash
./bin/aggregator --input ad_data.csv --output results/
```

| Flag | Default | Description |
|------|---------|-------------|
| `--input` | (required) | Path to the input CSV |
| `--output` | `results` | Output directory (created if missing) |
| `--workers` | number of CPUs | Parallel parsing workers |
| `--top` | `10` | Campaigns per ranking |

With Docker:

```bash
make docker-run INPUT=ad_data.csv OUTPUT=results
```

Run the tests:

```bash
go test -race -cover ./...   # or: make test
```

## Performance

Measured on an Apple M1 (8 cores), Go 1.21, 1,043,304,870-byte input, with `/usr/bin/time -l`.
Full log: [`docs/benchmark.log`](docs/benchmark.log).

| Workers | Wall time | Peak RSS |
|---------|-----------|----------|
| 8 (default) | ~1.2–1.9 s | ~15 MB |
| 1 | ~5.7 s | ~6 MB |

Memory stays constant regardless of file size: it only depends on the number of workers
(one 1 MiB read buffer each) and the number of distinct campaigns.

## Architecture

The code follows a handler → usecase → repository layout. Dependencies point inward:
the handler calls the use case, and the use case only knows the repository interfaces.
`cmd/aggregator` is the composition root that supplies the CSV implementations.

```
cmd/aggregator/            composition root: wires repositories into the use case
internal/
  domain/                  entities and business rules (no I/O)
    campaign.go            AdRecord, CampaignStats, CTR/CPA formatting and exact comparison
    aggregator.go          per-campaign accumulation and merging
    ranking.go             TopByCTR, TopByLowestCPA
    money.go               fixed-point Money type
  usecase/                 application logic
    repository.go          AdRecordRepository and ReportRepository interfaces
    report.go              ReportUsecase: parallel aggregation, ranking, saving
  repository/              persistence (CSV)
    ad_record_csv.go       reads and partitions the input file
    ad_record_csv_parser.go  zero-allocation row parser
    report_csv.go          writes ranking CSV files atomically
  handler/cli.go           flag parsing, calls the use case, prints the summary
```

## Design decisions

- **Parallel, newline-aligned partitions.** The file is split into `--workers` byte ranges,
  each boundary moved forward to the next line start. Every worker reads its range with
  its own buffered reader and aggregates into a private map, so there is no locking on the
  hot path; partial results are merged at the end (only ~50 campaigns).
- **No per-row allocations.** Lines are read with `bufio.Reader.ReadSlice` and parsed directly
  from the byte buffer with hand-written integer/decimal parsers. Campaign IDs are interned,
  so map lookups on `string(bytes)` do not allocate. A test asserts zero allocations per row.
- **Exact arithmetic.** Spend is summed as integer micro-dollars (`domain.Money`) instead of
  `float64`, so totals are exact over millions of rows. CTR/CPA rankings compare ratios by
  128-bit cross multiplication, and output values are rounded half up with integer math.
  This avoids floating-point drift deciding ties or the last printed digit.
- **Deterministic ties.** Equal CTR/CPA values are ordered by `campaign_id` ascending.
- **Undefined metrics.** CPA is written as an empty field when conversions are 0, and those
  campaigns are excluded from the CPA ranking. CTR is likewise empty (and excluded from
  the CTR ranking) when impressions are 0.
- **Error handling.** Missing/empty files, directories and headers missing a required column
  fail with a clear message and a non-zero exit code. The header is matched by name, so
  column order does not matter. Malformed rows (wrong field count, empty campaign ID,
  invalid `YYYY-MM-DD` date, negative or non-numeric values, lines over 1 MiB) are skipped
  and counted in the run summary. Blank lines, CRLF endings, a UTF-8 BOM and simple
  quoted fields are tolerated; quoted fields containing commas are not supported, since
  the schema has no free-text columns.
- **Atomic output.** Result files are written to a temp file and renamed, so an interrupted
  run never leaves a half-written CSV. `Ctrl+C` cancels workers via `context`.
