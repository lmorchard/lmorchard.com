package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"lmorchard.com/pkg/build"
)

func main() {
	var (
		baseURL    = flag.String("base-url", "https://lmorchard.com", "Base canonical URL for site and feeds")
		staticDir  = flag.String("static-dir", "site", "Directory of static assets (resume, keys, etc.)")
		dataDir    = flag.String("data-dir", "data", "Directory holding bench.json and vitality.json")
		tmplDir    = flag.String("template-dir", "templates", "Directory holding HTML templates")
		outDir     = flag.String("out-dir", "dist", "Output directory for compiled site")
	)
	flag.Parse()

	cfg := build.Config{
		BaseURL:    *baseURL,
		StaticPath: *staticDir,
		DataPath:   *dataDir,
		TmplPath:   *tmplDir,
		BuildPath:  *outDir,
	}

	fmt.Printf("Building lmorchard.com into %s...\n", *outDir)
	if err := build.BuildSite(cfg); err != nil {
		fmt.Fprintf(os.Stderr, "Error building site: %v\n", err)
		os.Exit(1)
	}

	// Verify build outputs
	reqFiles := []string{"index.html", "feed.xml", "index.json", "plan.txt", "resume.html"}
	for _, req := range reqFiles {
		p := filepath.Join(*outDir, req)
		if _, err := os.Stat(p); err != nil {
			fmt.Fprintf(os.Stderr, "Warning: expected file missing in build output: %s\n", p)
		}
	}

	fmt.Println("Site build complete.")
}
