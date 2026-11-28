.PHONY: all build clean run test deploy

# Output directory
OUT_DIR ?= dist

all: build

build:
	go run ./cmd/site-builder -out-dir $(OUT_DIR)

clean:
	rm -rf $(OUT_DIR)

run: build
	python3 -m http.server 8000 --directory $(OUT_DIR)
