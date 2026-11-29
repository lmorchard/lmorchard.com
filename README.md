# lmorchard.com

The apex outpost and personal directory for Les Orchard.

Contains:
- Static roots: `site/` (`resume.*`, `images/`, `plan.txt`, `.well-known/`, etc.)
- Ingestion tool: `cmd/ingest-vitality` (harvests `me-to-markdown` exhaust cache + blog RSS)
- Site builder: `cmd/site-builder` (Go static site generator compiling `dist/` with 10 PRINT maze & vitality log)

## Building & Publishing

Builds locally or from homelab cron without Docker:

```bash
make ingest     # optional: pull latest exhaust into data/vitality.json
make build      # compiles static assets + templates into dist/
make run        # preview locally on port 8000
make deploy     # rsyncs dist/ to aerostat02 via SSH key
```

## Architecture

1. `data/vitality.json`: Rolling 7–10 day digest of Linkding bookmarks, Mastodon posts, blog writeups, podcasts, and GitHub events.
2. `data/bench.json`: Current maker status ("On the bench") synthesized from explicit Obsidian `# on the bench` notes and public exhaust.
3. `dist/`: Single source of truth rsynced with `--delete` to `/srv/www/lmorchard.com`.
