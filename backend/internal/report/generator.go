// Package report provides HTML report generation functionality.
package report

import (
	"bytes"
	"embed"
	"fmt"
	"html/template"
	"os"
	"path/filepath"
	"time"

	"disk-benchmark/internal/models"
)

//go:embed templates/*.html
var templateFS embed.FS

// Generator generates HTML reports from benchmark results.
type Generator struct {
	reportsDir string
	template   *template.Template
}

// NewGenerator creates a new report generator.
func NewGenerator(reportsDir string) (*Generator, error) {
	tmpl, err := template.New("report").Funcs(template.FuncMap{
		"formatBytes":    formatBytes,
		"formatDuration": formatDuration,
		"formatLatency":  formatLatency,
		"formatNumber":   formatNumber,
		"formatPercent":  formatPercent,
		"now":            func() time.Time { return time.Now() },
	}).ParseFS(templateFS, "templates/*.html")
	if err != nil {
		return nil, fmt.Errorf("failed to parse templates: %w", err)
	}

	return &Generator{
		reportsDir: reportsDir,
		template:   tmpl,
	}, nil
}

// ReportData contains all data needed for the report template.
type ReportData struct {
	TaskID      string
	GeneratedAt time.Time
	SystemInfo  *models.SystemInfo
	Result      *models.BenchmarkResult
	TestConfig  *models.TestConfig
}

// Generate creates an HTML report for a benchmark result.
func (g *Generator) Generate(task *models.BenchmarkTask) (string, error) {
	if task.Result == nil {
		return "", fmt.Errorf("task has no result")
	}

	data := ReportData{
		TaskID:      task.ID,
		GeneratedAt: time.Now(),
		SystemInfo:  task.Result.SystemInfo,
		Result:      task.Result,
		TestConfig:  task.Config,
	}

	var buf bytes.Buffer
	if err := g.template.ExecuteTemplate(&buf, "report.html", data); err != nil {
		return "", fmt.Errorf("failed to execute template: %w", err)
	}

	// Save to file
	reportPath := filepath.Join(g.reportsDir, fmt.Sprintf("%s.html", task.ID))
	if err := os.WriteFile(reportPath, buf.Bytes(), 0644); err != nil {
		return "", fmt.Errorf("failed to write report: %w", err)
	}

	return reportPath, nil
}

// GenerateHTML returns the HTML content without saving to file.
func (g *Generator) GenerateHTML(task *models.BenchmarkTask) (string, error) {
	if task.Result == nil {
		return "", fmt.Errorf("task has no result")
	}

	data := ReportData{
		TaskID:      task.ID,
		GeneratedAt: time.Now(),
		SystemInfo:  task.Result.SystemInfo,
		Result:      task.Result,
		TestConfig:  task.Config,
	}

	var buf bytes.Buffer
	if err := g.template.ExecuteTemplate(&buf, "report.html", data); err != nil {
		return "", fmt.Errorf("failed to execute template: %w", err)
	}

	return buf.String(), nil
}

// Template helper functions

func formatBytes(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}

func formatDuration(d time.Duration) string {
	if d < time.Second {
		return fmt.Sprintf("%d ms", d.Milliseconds())
	}
	if d < time.Minute {
		return fmt.Sprintf("%.1f s", d.Seconds())
	}
	return fmt.Sprintf("%.1f min", d.Minutes())
}

func formatLatency(us float64) string {
	if us >= 1000 {
		return fmt.Sprintf("%.2f ms", us/1000)
	}
	return fmt.Sprintf("%.2f μs", us)
}

func formatNumber(n float64) string {
	if n >= 1000000 {
		return fmt.Sprintf("%.2fM", n/1000000)
	}
	if n >= 1000 {
		return fmt.Sprintf("%.2fK", n/1000)
	}
	return fmt.Sprintf("%.2f", n)
}

func formatPercent(n float64) string {
	return fmt.Sprintf("%.1f%%", n)
}
