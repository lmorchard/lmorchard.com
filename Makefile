.PHONY: all build clean run test deploy ingest resume

# Output directory
OUT_DIR ?= dist
DEPLOY_HOST ?= aerostat02.lmorchard.com
DEPLOY_USER ?= webdeploy
SSH_KEY ?= $(HOME)/.ssh/lmorchard-com-deploy

RESUME_JSON ?= data/resume.json
RESUME_PDF  := $(OUT_DIR)/resume.pdf

all: build

ingest:
	go run ./cmd/ingest-vitality -days 10

# Render the resume PDF straight into the built site. Deterministic output, so
# an unchanged resume.json leaves the deploy untouched.
resume:
	go run ./cmd/resume-builder -in $(RESUME_JSON) -out $(RESUME_PDF)

build:
	go run ./cmd/site-builder -out-dir $(OUT_DIR)
	@$(MAKE) resume

# Single atomic rsync of dist/ directly to aerostat02
deploy: build resume
	rsync -rltvz --omit-dir-times --delete \
		-e "ssh -i $(SSH_KEY) -o StrictHostKeyChecking=no" \
		./$(OUT_DIR)/ $(DEPLOY_USER)@$(DEPLOY_HOST):

clean:
	rm -rf $(OUT_DIR)

run: build
	python3 -m http.server 8000 --directory $(OUT_DIR)
