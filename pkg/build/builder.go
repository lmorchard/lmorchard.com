package build

import (
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"os"
	"path/filepath"
	"strings"

	design "github.com/lmorchard/outpost-design"
	"lmorchard.com/pkg/feed"
	"lmorchard.com/pkg/models"
)

type Config struct {
	BaseURL     string
	StaticPath  string
	DataPath    string
	BuildPath   string
	TmplPath    string
}

type TemplateData struct {
	BaseURL  string
	Bench    models.BenchStatus
	Vitality models.VitalityStore

	// DesignCSS and DesignJS are the shared outpost design language, inlined
	// into the page rather than fetched. Typed template.CSS / template.JS so
	// html/template does not run them through its contextual escapers.
	DesignCSS template.CSS
	DesignJS  template.JS
}

func BuildSite(cfg Config) error {
	// 1. Ensure build dir exists and clean it
	if err := os.RemoveAll(cfg.BuildPath); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("failed to clean build dir: %w", err)
	}
	if err := os.MkdirAll(cfg.BuildPath, 0755); err != nil {
		return fmt.Errorf("failed to create build dir: %w", err)
	}

	// 2. Copy static files/dirs into build output
	if fi, err := os.Stat(cfg.StaticPath); err == nil && fi.IsDir() {
		if err := copyDirRecursive(cfg.StaticPath, cfg.BuildPath); err != nil {
			return fmt.Errorf("failed to copy static assets: %w", err)
		}
	}

	// 3. Load bench.json
	var bench models.BenchStatus
	benchRaw, err := os.ReadFile(filepath.Join(cfg.DataPath, "bench.json"))
	if err == nil {
		_ = json.Unmarshal(benchRaw, &bench)
	}

	// 4. Load vitality.json
	var vitality models.VitalityStore
	vitalityRaw, err := os.ReadFile(filepath.Join(cfg.DataPath, "vitality.json"))
	if err == nil {
		_ = json.Unmarshal(vitalityRaw, &vitality)
	}

	// 5. Update plan.txt with latest Bench Status
	updatePlanFile(cfg.BuildPath, bench)

	// 6. Write index.json (API artifact)
	apiPayload := map[string]interface{}{
		"base_url":   cfg.BaseURL,
		"bench":      bench,
		"vitality":   vitality,
		"updated_at": bench.UpdatedAt,
	}
	if apiBytes, err := json.MarshalIndent(apiPayload, "", "  "); err == nil {
		_ = os.WriteFile(filepath.Join(cfg.BuildPath, "index.json"), apiBytes, 0644)
	}

	// 7. Generate feed.xml (Vitality RSS)
	rssBytes, err := feed.GenerateVitalityRSS(cfg.BaseURL, vitality, bench)
	if err == nil {
		_ = os.WriteFile(filepath.Join(cfg.BuildPath, "feed.xml"), rssBytes, 0644)
	}

	// 8. Render index.html template
	funcMap := template.FuncMap{
		"safeHTML": func(s string) template.HTML {
			return template.HTML(s)
		},
		"joinTags": func(tags []string) string {
			var sb strings.Builder
			for _, t := range tags {
				sb.WriteString(fmt.Sprintf("<span class=\"item-tag\">#%s</span> ", t))
			}
			return sb.String()
		},
		"outpostNav": func() template.HTML {
			return design.OutpostNav("apex")
		},
		"favicon": func() template.HTML {
			return design.FaviconHTML()
		},
	}

	tmpl, err := template.New("index.html").Funcs(funcMap).ParseFiles(filepath.Join(cfg.TmplPath, "index.html"))
	if err != nil {
		return fmt.Errorf("failed to parse index template: %w", err)
	}

	outFile, err := os.Create(filepath.Join(cfg.BuildPath, "index.html"))
	if err != nil {
		return fmt.Errorf("failed to create index.html: %w", err)
	}
	defer outFile.Close()

	data := TemplateData{
		BaseURL:   cfg.BaseURL,
		Bench:     bench,
		Vitality:  vitality,
		DesignCSS: design.CSS(),
		DesignJS:  design.MazeJS(),
	}

	if err := tmpl.Execute(outFile, data); err != nil {
		return fmt.Errorf("failed to execute template: %w", err)
	}

	return nil
}

func updatePlanFile(buildPath string, bench models.BenchStatus) {
	planPath := filepath.Join(buildPath, "plan.txt")
	planBytes, err := os.ReadFile(planPath)
	if err != nil {
		return
	}

	content := string(planBytes)
	lines := strings.Split(content, "\n")
	var newLines []string
	foundPlanHeader := false

	for _, line := range lines {
		if strings.HasPrefix(line, "On the bench:") {
			continue // skip existing bench line if already in source
		}
		newLines = append(newLines, line)
		if strings.HasPrefix(line, "Plan:") {
			foundPlanHeader = true
			if bench.Status != "" {
				plainStatus := stripHTMLTags(bench.Status)
				newLines = append(newLines, fmt.Sprintf("On the bench: %s", plainStatus))
				newLines = append(newLines, "")
			}
		}
	}

	if foundPlanHeader {
		_ = os.WriteFile(planPath, []byte(strings.Join(newLines, "\n")), 0644)
	}
}

func stripHTMLTags(s string) string {
	var b strings.Builder
	inTag := false
	for _, r := range s {
		if r == '<' {
			inTag = true
			continue
		}
		if r == '>' {
			inTag = false
			continue
		}
		if !inTag {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func copyFile(src, dest string) error {
	_ = os.MkdirAll(filepath.Dir(dest), 0755)
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.Create(dest)
	if err != nil {
		return err
	}
	defer out.Close()

	_, err = io.Copy(out, in)
	return err
}

func copyDirRecursive(srcDir, destDir string) error {
	return filepath.Walk(srcDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(srcDir, path)
		if err != nil {
			return err
		}
		if rel == "." {
			return nil
		}
		target := filepath.Join(destDir, rel)
		if info.IsDir() {
			return os.MkdirAll(target, 0755)
		}
		return copyFile(path, target)
	})
}
