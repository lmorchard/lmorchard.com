.PHONY: all build clean run test deploy ingest

# Output directory
OUT_DIR ?= dist
DEPLOY_HOST ?= aerostat02.lmorchard.com
DEPLOY_USER ?= webdeploy
SSH_KEY ?= $(HOME)/.ssh/about-me-deploy

all: build

ingest:
	go run ./cmd/ingest-vitality -days 10

build:
	go run ./cmd/site-builder -out-dir $(OUT_DIR)

# Single atomic rsync of dist/ directly to aerostat02
deploy: build
	rsync -rltvz --omit-dir-times --delete \
		-e "ssh -i $(SSH_KEY) -o StrictHostKeyChecking=no" \
		./$(OUT_DIR)/ $(DEPLOY_USER)@$(DEPLOY_HOST):

clean:
	rm -rf $(OUT_DIR)

run: build
	python3 -m http.server 8000 --directory $(OUT_DIR)
