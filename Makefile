.PHONY: all build clean run test deploy ingest

# Output directory
OUT_DIR ?= dist

all: build

ingest:
	go run ./cmd/ingest-vitality -days 10

build:
	go run ./cmd/site-builder -out-dir $(OUT_DIR)

clean:
	rm -rf $(OUT_DIR)

run: build
	python3 -m http.server 8000 --directory $(OUT_DIR)
