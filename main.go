package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"easee-report/cmd"
	"easee-report/internal/ui"
)

func main() {
	if len(os.Args) >= 2 {
		switch os.Args[1] {
		case "auth":
			handleAuth()
			return
		}
	}

	handleDownload()
}

func handleAuth() {
	if len(os.Args) < 3 {
		fmt.Println("Usage: easee-report auth <login|status>")
		os.Exit(1)
	}

	switch os.Args[2] {
	case "login":
		if err := cmd.AuthLogin(); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
	case "status":
		if err := cmd.AuthStatus(); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
	default:
		fmt.Printf("Unknown auth command: %s\n", os.Args[2])
		fmt.Println("Usage: easee-report auth <login|status>")
		os.Exit(1)
	}
}

func handleDownload() {
	fs := flag.NewFlagSet("download", flag.ExitOnError)
	siteID := fs.Int("site-id", 0, "Easee site ID")
	reportID := fs.Int("report-id", -1, "Report category ID (0-20)")
	from := fs.String("from", "", "Start date (ISO 8601, e.g. 2024-01-01T00:00:00)")
	to := fs.String("to", "", "End date (ISO 8601, e.g. 2024-01-31T23:59:59)")
	output := fs.String("output", "", "Output file path (default: auto-generated)")

	// Duration preset flags
	lastWeek := fs.Bool("last-week", false, "Use last week as date range")
	lastMonth := fs.Bool("last-month", false, "Use last month as date range")
	lastQuarter := fs.Bool("last-quarter", false, "Use last quarter as date range")
	lastYear := fs.Bool("last-year", false, "Use last year as date range")

	fs.Usage = func() {
		fmt.Println("Usage: easee-report [flags]")
		fmt.Println()
		fmt.Println("Download a report from the Easee charging API.")
		fmt.Println("If flags are omitted, interactive prompts will guide you.")
		fmt.Println()
		fmt.Println("Commands:")
		fmt.Println("  auth login    Store your Easee credentials")
		fmt.Println("  auth status   Check if credentials are stored and valid")
		fmt.Println()
		fmt.Println("Flags:")
		fs.PrintDefaults()
	}

	if err := fs.Parse(os.Args[1:]); err != nil {
		os.Exit(1)
	}

	// Resolve date range from duration flags or explicit from/to
	fromStr, toStr := resolveDateRange(*from, *to, *lastWeek, *lastMonth, *lastQuarter, *lastYear)

	opts := cmd.DownloadOptions{
		SiteID:   *siteID,
		ReportID: *reportID,
		From:     fromStr,
		To:       toStr,
		Output:   *output,
	}

	if err := cmd.Download(opts); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

// resolveDateRange determines the from/to strings based on either explicit
// values or duration preset flags. Duration flags take precedence if set.
func resolveDateRange(from, to string, lastWeek, lastMonth, lastQuarter, lastYear bool) (string, string) {
	// Check duration presets (only one should be set)
	var presetName string
	switch {
	case lastWeek:
		presetName = "last-week"
	case lastMonth:
		presetName = "last-month"
	case lastQuarter:
		presetName = "last-quarter"
	case lastYear:
		presetName = "last-year"
	}

	if presetName != "" {
		dr := ui.PresetDateRange(presetName)
		if dr != nil {
			return dr.From.Format("2006-01-02T15:04:05"), dr.To.Format("2006-01-02T15:04:05")
		}
	}

	// Fall back to explicit from/to, normalizing as needed
	return normalizeDateTime(from, "00:00:00"), normalizeDateTime(to, "23:59:59")
}

// normalizeDateTime parses the user-provided date/datetime string and returns
// a timezone-naive ISO 8601 string (YYYY-MM-DDTHH:MM:SS) suitable for the API.
//
// This preserves the calendar date the user intended. For example,
// "2026-02-01T00:00:00+01:00" becomes "2026-02-01T00:00:00" — the user means
// February 1st, not January 31st UTC.
//
// If only a date is given (YYYY-MM-DD), the defaultTime is appended
// (e.g. "00:00:00" for --from, "23:59:59" for --to).
func normalizeDateTime(s, defaultTime string) string {
	if s == "" {
		return ""
	}

	// Try parsing as date-only first (YYYY-MM-DD)
	if len(s) == 10 {
		if t, err := time.Parse("2006-01-02", s); err == nil {
			return t.Format("2006-01-02") + "T" + defaultTime
		}
	}

	// Try parsing as full ISO 8601 with timezone (RFC3339)
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		// Use the time in its original timezone (not UTC) to preserve
		// the calendar date the user intended, then strip the offset.
		_, offset := t.Zone()
		local := t.UTC().Add(time.Duration(offset) * time.Second)
		return local.Format("2006-01-02T15:04:05")
	}

	// Try parsing as naive datetime (no timezone)
	if _, err := time.Parse("2006-01-02T15:04:05", s); err == nil {
		return s
	}

	// Return as-is if we can't parse it; the API will reject it if invalid
	return s
}
