# easee-report

A CLI tool for downloading charging session reports from the [Easee](https://easee.com/) EV charger cloud API. Supports both interactive and non-interactive usage.

![Downloading a report](demo.gif)

## Features

- Download charging reports in CSV, XLSX, and PDF formats
- Interactive terminal UI with pickers for site, report type, and date range
- Non-interactive mode with CLI flags for scripting and automation
- Secure credential storage using the OS keychain (macOS Keychain, Linux secret-service, Windows Credential Manager)
- Preset date ranges: last week, last month, last quarter, last year

## Available Report Types

Reports can be downloaded as CSV, XLSX or PDF.

| Category | Formats |
| --- | --- |
| User Summary | CSV, XLSX, PDF |
| User Detailed | CSV, XLSX, PDF |
| Charger Summary | CSV, XLSX, PDF |
| Charger Detailed | CSV, XLSX, PDF |
| Easee Key Summary | CSV, XLSX, PDF |
| Easee Key Detailed | CSV, XLSX, PDF |
| Energy Summary | CSV, XLSX, PDF |

Use the id of your report below with the `-report-id` flag.

```golang
var ReportTypes = []ReportType{
 {0, "User Summary", "csv"},
 {1, "User Detailed", "csv"},
 {2, "Charger Summary", "csv"},
 {3, "Charger Detailed", "csv"},
 {4, "User Summary", "xlsx"},
 {5, "User Detailed", "xlsx"},
 {6, "Charger Summary", "xlsx"},
 {7, "Charger Detailed", "xlsx"},
 {8, "User Summary", "pdf"},
 {9, "User Detailed", "pdf"},
 {10, "Charger Summary", "pdf"},
 {11, "Charger Detailed", "pdf"},
 {12, "Easee Key Summary", "pdf"},
 {13, "Easee Key Detailed", "pdf"},
 {14, "Easee Key Summary", "csv"},
 {15, "Easee Key Detailed", "csv"},
 {16, "Easee Key Summary", "xlsx"},
 {17, "Easee Key Detailed", "xlsx"},
 {18, "Energy Summary", "csv"},
 {19, "Energy Summary", "pdf"},
 {20, "Energy Summary", "xlsx"},
}
```

## Installation

### Download Release

1. Download a binary for your system from [releases](https://github.com/joostvanwollingen/easee-report/releases)
2. On Mac you may have to remove the quarantine attribute: `xattr -d com.apple.quarantine ./easee-report-darwin-arm64`
3. Make executable: `chmod +x easee-report-darwin-arm64`

### Prerequisites

- [Go](https://golang.org/) 1.25.6 or later

### Build from source

```bash
go build -o easee-report .
```

## Usage

### Authentication

Before downloading reports, store your Easee account credentials:

```bash
./easee-report auth login
```

Check if credentials are stored and valid:

```bash
./easee-report auth status
```

Credentials are stored securely in your operating system's keychain.

### Interactive mode

Run without any flags to use the interactive terminal UI. It will guide you through selecting a site, report type, and date range:

```bash
./easee-report
```

### Non-interactive mode

Specify all options via flags:

```bash
./easee-report --site-id 123 --report-id 4 --from 2024-01-01 --to 2024-01-31
```

Use date range presets:

```bash
./easee-report --site-id 123 --report-id 4 --last-month
./easee-report --site-id 123 --report-id 4 --last-week
./easee-report --site-id 123 --report-id 4 --last-quarter
./easee-report --site-id 123 --report-id 4 --last-year
```

Specify a custom output filename:

```bash
./easee-report --site-id 123 --report-id 4 --last-month --output report.xlsx
```

If `--output` is not specified, the file is named automatically using the pattern:
`easee-report-{siteID}-{reportName}-{from}-{to}.{ext}`

### Flags

| Flag | Description |
| --- | --- |
| `--site-id` | Easee site ID |
| `--report-id` | Report type ID (0-20) |
| `--from` | Start date (`YYYY-MM-DD`) |
| `--to` | End date (`YYYY-MM-DD`) |
| `--output` | Output filename (auto-generated if omitted) |
| `--last-week` | Use last week as date range |
| `--last-month` | Use last month as date range |
| `--last-quarter` | Use last quarter as date range |
| `--last-year` | Use last year as date range |

## Project Structure

```bash
├── main.go                  # Entry point, CLI flag parsing
├── cmd/
│   ├── auth.go              # Auth subcommands (login, status)
│   └── download.go          # Download orchestration
└── internal/
    ├── api/
    │   └── client.go        # HTTP client for the Easee REST API
    ├── auth/
    │   └── keyring.go       # OS keychain credential storage
    ├── models/
    │   └── models.go        # Data structures and report type definitions
    └── ui/
        ├── date_picker.go   # Interactive date range picker
        ├── report_picker.go # Interactive report type picker
        └── site_picker.go   # Interactive site picker
```

## License

MIT
