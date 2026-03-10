package cmd

import (
	"fmt"
	"io"
	"os"
	"strings"

	"easee-report/internal/api"
	"easee-report/internal/models"
	"easee-report/internal/ui"
)

// DownloadOptions holds the parameters for a report download.
type DownloadOptions struct {
	SiteID   int
	ReportID int
	From     string // ISO 8601
	To       string // ISO 8601
	Output   string // output file path (optional)
}

// Download orchestrates the report download flow.
func Download(opts DownloadOptions) error {
	// 1. Ensure we have credentials
	username, password, err := EnsureCredentials()
	if err != nil {
		return err
	}

	// 2. Login and get token
	client := api.NewClient()
	fmt.Println("Logging in...")
	if err := client.Login(username, password); err != nil {
		return fmt.Errorf("login failed: %w", err)
	}

	// 3. Resolve site ID
	siteID := opts.SiteID
	if siteID == 0 {
		fmt.Println("Fetching sites...")
		sites, err := client.GetSites()
		if err != nil {
			return fmt.Errorf("fetching sites: %w", err)
		}
		if len(sites) == 0 {
			return fmt.Errorf("no sites found for this account")
		}
		if len(sites) == 1 {
			siteID = sites[0].ID
			fmt.Printf("Using site: %s (ID: %d)\n", sites[0].Name, sites[0].ID)
		} else {
			site, err := ui.PickSite(sites)
			if err != nil {
				return err
			}
			siteID = site.ID
		}
	}

	// 4. Resolve report type
	reportID := opts.ReportID
	var reportType models.ReportType
	if reportID < 0 {
		rt, err := ui.PickReportType()
		if err != nil {
			return err
		}
		reportID = rt.ID
		reportType = *rt
	} else {
		rt, ok := models.ReportTypeByID(reportID)
		if !ok {
			return fmt.Errorf("invalid report ID: %d", reportID)
		}
		reportType = rt
	}

	// 5. Resolve date range
	fromStr := opts.From
	toStr := opts.To
	if fromStr == "" || toStr == "" {
		dateRange, err := ui.PickDateRange()
		if err != nil {
			return err
		}
		fromStr = dateRange.From.Format("2006-01-02T15:04:05")
		toStr = dateRange.To.Format("2006-01-02T15:04:05")
	}

	// 6. Determine output path
	outputPath := opts.Output
	if outputPath == "" {
		// Sanitize the report name for filename use
		safeName := strings.ReplaceAll(strings.ToLower(reportType.Name), " ", "-")
		// Use just the date portion for the filename
		fromDate := fromStr
		toDate := toStr
		if len(fromDate) > 10 {
			fromDate = fromDate[:10]
		}
		if len(toDate) > 10 {
			toDate = toDate[:10]
		}
		outputPath = fmt.Sprintf("easee-report-%d-%s-%s-%s.%s",
			siteID, safeName, fromDate, toDate, reportType.Extension())
	}

	// 7. Download
	fmt.Printf("Downloading %s for site %d (%s to %s)...\n",
		reportType.Label(), siteID, fromStr, toStr)

	body, err := client.DownloadReport(siteID, reportID, fromStr, toStr)
	if err != nil {
		return fmt.Errorf("downloading report: %w", err)
	}
	defer body.Close()

	file, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("creating output file: %w", err)
	}
	defer file.Close()

	written, err := io.Copy(file, body)
	if err != nil {
		return fmt.Errorf("writing output file: %w", err)
	}

	fmt.Printf("Saved %s (%d bytes)\n", outputPath, written)
	return nil
}
