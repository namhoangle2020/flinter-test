INPUT ?= ad_data.csv
OUTPUT ?= results

.PHONY: build test run docker-build docker-run

build:
	go build -o bin/aggregator ./cmd/aggregator

test:
	go test -race -cover ./...

run: build
	./bin/aggregator --input $(INPUT) --output $(OUTPUT)

docker-build:
	docker build -t ad-aggregator .

docker-run: docker-build
	docker run --rm -v "$(CURDIR):/data" ad-aggregator --input /data/$(INPUT) --output /data/$(OUTPUT)
