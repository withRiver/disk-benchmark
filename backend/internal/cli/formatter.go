package cli

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"disk-benchmark/internal/models"

	"github.com/olekukonko/tablewriter"
)

// OutputFormat represents the output format type.
type OutputFormat string

const (
	OutputFormatTable OutputFormat = "table"
	OutputFormatJSON  OutputFormat = "json"
	OutputFormatCSV   OutputFormat = "csv"
)

// ParseOutputFormat parses a string to OutputFormat.
func ParseOutputFormat(s string) (OutputFormat, error) {
	switch strings.ToLower(s) {
	case "table":
		return OutputFormatTable, nil
	case "json":
		return OutputFormatJSON, nil
	case "csv":
		return OutputFormatCSV, nil
	default:
		return "", fmt.Errorf("unknown output format: %s (valid: table, json, csv)", s)
	}
}

// Formatter formats benchmark results for output.
type Formatter interface {
	Format(result *models.BenchmarkResult) (string, error)
}

// NewFormatter creates a formatter for the given output format.
func NewFormatter(format OutputFormat, noColor bool) Formatter {
	switch format {
	case OutputFormatJSON:
		return &JSONFormatter{}
	case OutputFormatCSV:
		return &CSVFormatter{}
	default:
		return &TableFormatter{NoColor: noColor}
	}
}

// TableFormatter formats results as a human-readable table.
type TableFormatter struct {
	NoColor bool
}

// Format formats the result as a table.
func (f *TableFormatter) Format(result *models.BenchmarkResult) (string, error) {
	var buf bytes.Buffer

	// Header
	buf.WriteString("\n")
	buf.WriteString("╔══════════════════════════════════════════════════════════════════════╗\n")
	buf.WriteString("║                      Disk Benchmark Results                          ║\n")
	if result.SystemInfo != nil {
		header := fmt.Sprintf("║  Target: %-20s | Date: %-24s  ║\n",
			truncate(result.SystemInfo.Hostname, 20),
			result.GeneratedAt.Format("2006-01-02 15:04:05"))
		buf.WriteString(header)
	}
	buf.WriteString("╚══════════════════════════════════════════════════════════════════════╝\n\n")

	// Bandwidth results
	if result.Bandwidth != nil {
		f.formatBandwidthTable(&buf, result.Bandwidth)
	}

	// Block size results
	if result.BlockSize != nil {
		f.formatBlockSizeTable(&buf, result.BlockSize)
	}

	// IOPS results
	if result.IOPS != nil {
		f.formatIOPSTable(&buf, result.IOPS)
	}

	// Latency results
	if result.Latency != nil {
		f.formatLatencyTable(&buf, result.Latency)
	}

	// Memory results
	if result.Memory != nil {
		f.formatMemoryTable(&buf, result.Memory)
	}

	// Warnings
	if len(result.Warnings) > 0 {
		buf.WriteString("\nWarnings:\n")
		for _, w := range result.Warnings {
			buf.WriteString(fmt.Sprintf("  ⚠ %s\n", w))
		}
	}

	return buf.String(), nil
}

func (f *TableFormatter) formatBandwidthTable(w io.Writer, b *models.BandwidthResult) {
	fmt.Fprintln(w, "Bandwidth Test Results:")
	table := tablewriter.NewWriter(w)
	table.SetHeader([]string{"Type", "Read (MB/s)", "Write (MB/s)", "Block Size"})
	table.SetBorder(true)

	table.Append([]string{
		"Sequential",
		fmt.Sprintf("%.2f", b.SequentialRead.BandwidthMBps),
		fmt.Sprintf("%.2f", b.SequentialWrite.BandwidthMBps),
		formatBlockSize(b.SequentialRead.BlockSize),
	})

	table.Render()
	fmt.Fprintln(w)
}

func (f *TableFormatter) formatBlockSizeTable(w io.Writer, b *models.BlockSizeResult) {
	fmt.Fprintln(w, "Block Size Test Results:")
	table := tablewriter.NewWriter(w)
	table.SetHeader([]string{"Block Size", "Read (MB/s)", "Write (MB/s)", "Read IOPS", "Write IOPS"})
	table.SetBorder(true)

	for _, entry := range b.Results {
		table.Append([]string{
			formatBlockSize(entry.BlockSize),
			fmt.Sprintf("%.2f", entry.ReadMBps),
			fmt.Sprintf("%.2f", entry.WriteMBps),
			fmt.Sprintf("%.0f", entry.ReadIOPS),
			fmt.Sprintf("%.0f", entry.WriteIOPS),
		})
	}

	table.Render()
	fmt.Fprintf(w, "Optimal Read Block: %s (%.2f MB/s)\n", formatBlockSize(b.OptimalReadBlock), b.OptimalReadBandwidth)
	fmt.Fprintf(w, "Optimal Write Block: %s (%.2f MB/s)\n\n", formatBlockSize(b.OptimalWriteBlock), b.OptimalWriteBandwidth)
}

func (f *TableFormatter) formatIOPSTable(w io.Writer, iops *models.IOPSResult) {
	fmt.Fprintln(w, "IOPS Test Results:")
	table := tablewriter.NewWriter(w)
	table.SetHeader([]string{"Type", "IOPS", "Block Size", "Duration (s)"})
	table.SetBorder(true)

	table.Append([]string{
		"Random Read",
		fmt.Sprintf("%.0f", iops.RandomRead.IOPS),
		formatBlockSize(iops.RandomRead.BlockSize),
		fmt.Sprintf("%.2f", iops.RandomRead.Duration),
	})
	table.Append([]string{
		"Random Write",
		fmt.Sprintf("%.0f", iops.RandomWrite.IOPS),
		formatBlockSize(iops.RandomWrite.BlockSize),
		fmt.Sprintf("%.2f", iops.RandomWrite.Duration),
	})

	table.Render()
	fmt.Fprintln(w)
}

func (f *TableFormatter) formatLatencyTable(w io.Writer, l *models.LatencyResult) {
	fmt.Fprintln(w, "Latency Test Results:")
	table := tablewriter.NewWriter(w)
	table.SetHeader([]string{"Type", "Min (µs)", "Avg (µs)", "P50 (µs)", "P99 (µs)", "Max (µs)"})
	table.SetBorder(true)

	table.Append([]string{
		"Read",
		fmt.Sprintf("%.0f", l.ReadLatency.MinUs),
		fmt.Sprintf("%.0f", l.ReadLatency.AvgUs),
		fmt.Sprintf("%.0f", l.ReadLatency.P50Us),
		fmt.Sprintf("%.0f", l.ReadLatency.P99Us),
		fmt.Sprintf("%.0f", l.ReadLatency.MaxUs),
	})
	table.Append([]string{
		"Write",
		fmt.Sprintf("%.0f", l.WriteLatency.MinUs),
		fmt.Sprintf("%.0f", l.WriteLatency.AvgUs),
		fmt.Sprintf("%.0f", l.WriteLatency.P50Us),
		fmt.Sprintf("%.0f", l.WriteLatency.P99Us),
		fmt.Sprintf("%.0f", l.WriteLatency.MaxUs),
	})

	table.Render()
	fmt.Fprintln(w)
}

func (f *TableFormatter) formatMemoryTable(w io.Writer, m *models.MemoryResult) {
	fmt.Fprintln(w, "Memory Comparison Results:")
	table := tablewriter.NewWriter(w)
	table.SetHeader([]string{"Metric", "Value"})
	table.SetBorder(true)

	table.Append([]string{"Memory Read", fmt.Sprintf("%.2f MB/s", m.ReadMBps)})
	table.Append([]string{"Memory Write", fmt.Sprintf("%.2f MB/s", m.WriteMBps)})
	table.Append([]string{"Memory Copy", fmt.Sprintf("%.2f MB/s", m.CopyMBps)})
	table.Append([]string{"Disk/Memory Read Ratio", fmt.Sprintf("%.2f%%", m.DiskReadRatio*100)})
	table.Append([]string{"Disk/Memory Write Ratio", fmt.Sprintf("%.2f%%", m.DiskWriteRatio*100)})

	table.Render()
	fmt.Fprintln(w)
}

// JSONFormatter formats results as JSON.
type JSONFormatter struct{}

// Format formats the result as JSON.
func (f *JSONFormatter) Format(result *models.BenchmarkResult) (string, error) {
	data, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return "", fmt.Errorf("failed to marshal JSON: %w", err)
	}
	return string(data), nil
}

// CSVFormatter formats results as CSV.
type CSVFormatter struct{}

// Format formats the result as CSV.
func (f *CSVFormatter) Format(result *models.BenchmarkResult) (string, error) {
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)

	// Header
	if err := w.Write([]string{"test_type", "metric", "read_value", "write_value", "unit"}); err != nil {
		return "", err
	}

	// Bandwidth
	if result.Bandwidth != nil {
		if err := w.Write([]string{
			"bandwidth", "sequential",
			fmt.Sprintf("%.2f", result.Bandwidth.SequentialRead.BandwidthMBps),
			fmt.Sprintf("%.2f", result.Bandwidth.SequentialWrite.BandwidthMBps),
			"MB/s",
		}); err != nil {
			return "", err
		}
	}

	// IOPS
	if result.IOPS != nil {
		if err := w.Write([]string{
			"iops", "random",
			fmt.Sprintf("%.0f", result.IOPS.RandomRead.IOPS),
			fmt.Sprintf("%.0f", result.IOPS.RandomWrite.IOPS),
			"IOPS",
		}); err != nil {
			return "", err
		}
	}

	// Latency
	if result.Latency != nil {
		if err := w.Write([]string{
			"latency", "average",
			fmt.Sprintf("%.2f", result.Latency.ReadLatency.AvgUs/1000),
			fmt.Sprintf("%.2f", result.Latency.WriteLatency.AvgUs/1000),
			"ms",
		}); err != nil {
			return "", err
		}
		if err := w.Write([]string{
			"latency", "p99",
			fmt.Sprintf("%.2f", result.Latency.ReadLatency.P99Us/1000),
			fmt.Sprintf("%.2f", result.Latency.WriteLatency.P99Us/1000),
			"ms",
		}); err != nil {
			return "", err
		}
	}

	w.Flush()
	return buf.String(), w.Error()
}

// WriteOutput writes formatted output to the specified destination.
func WriteOutput(output string, outputPath string) error {
	if outputPath == "" {
		fmt.Print(output)
		return nil
	}

	return os.WriteFile(outputPath, []byte(output), 0644)
}

// Helper functions

func formatBlockSize(bytes int) string {
	if bytes >= 1024*1024 {
		return fmt.Sprintf("%dMB", bytes/(1024*1024))
	}
	if bytes >= 1024 {
		return fmt.Sprintf("%dKB", bytes/1024)
	}
	return fmt.Sprintf("%dB", bytes)
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}

// ColorSupported checks if the terminal supports colors.
func ColorSupported() bool {
	// Check NO_COLOR environment variable
	if os.Getenv("NO_COLOR") != "" {
		return false
	}
	if os.Getenv("DISK_BENCHMARK_NO_COLOR") != "" {
		return false
	}

	// Check if stdout is a terminal
	fi, err := os.Stdout.Stat()
	if err != nil {
		return false
	}
	return (fi.Mode() & os.ModeCharDevice) != 0
}
