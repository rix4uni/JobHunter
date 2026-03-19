## JobHunter

JobHunter is an automated web scraping tool that extracts job listings from Naukri.com and saves them as PDF files. It uses headless Chrome to navigate, search, and capture job details with anti-detection measures.

## Features

- **Automated Job Search**: Searches for jobs on Naukri.com with custom search terms
- **Multi-Page Scraping**: Automatically navigates through all result pages (up to 171 pages)
- **PDF Generation**: Saves each job listing as a PDF with A4 format
- **Anti-Detection**: Uses browser anti-fingerprinting techniques to avoid bot detection
- **Visible Browser Mode**: Opens Chrome window so you can monitor the scraping progress
- **Structured Output**: Creates directory named after search term and saves all PDFs there
- **Logging**: Saves complete terminal output to a text file for reference
- **Page Limit**: Use `--page N` flag to scrape only specific number of pages
- **Rate Limiting**: Use `--rate-limit N` to add N seconds delay between pages
- **Custom Output Directory**: Use `--output-dir DIR` to specify custom output folder
- **Headless Mode**: Use `--headless` to run browser without visible window
- **Timeout Control**: Use `--timeout N` to set page load timeout (default: 3000s)
- **Retry Failed Pages**: Use `--retry N` to retry failed pages N times
- **Keyword Filtering**: Use `--keywords "word1,word2"` to filter jobs by title
- **Resume Scraping**: Use `--resume N` to start from page N (useful if interrupted)
- **Silent Mode**: Use `--silent` flag to suppress banner output
- **Stdin Support**: Accepts search terms via pipe input

## Installation

**Prerequisites:**
- Google Chrome must be installed on your system
- Go 1.21 or higher

**Using Go:**
```
go install github.com/rix4uni/JobHunter@latest
```

**Pre-built Binaries:**
```
wget https://github.com/rix4uni/JobHunter/releases/download/v0.0.1/JobHunter-linux-amd64-0.0.1.tgz
tar -xvzf JobHunter-linux-amd64-0.0.1.tgz
mv JobHunter ~/go/bin/
```

**From Source:**
```
git clone --depth 1 https://github.com/rix4uni/JobHunter.git
cd JobHunter; go install
```

## Usage

```console
Usage of JobHunter:
  --page N                        Limit scraping to N pages (default: all pages)
  --rate-limit N                  Seconds to wait between pages (default: 0, no limit)
  --silent                        Silent mode (no banner)
  --version                       Print version and exit
  --output-dir DIR                Custom output directory (default: search term name)
  --headless                      Run browser in headless mode
  --timeout N                     Page load timeout in seconds (default: 3000)
  --retry N                       Retry failed pages N times (default: 0)
  --keywords "word1,word2"        Only save jobs with titles matching keywords
  --resume N                      Resume from page N (default: 1)
  
  Pipe search term via stdin or use default "Penetration Tester"
  
  Output:
    - Creates directory: <search_term>/
    - Saves PDFs: <search_term>/naukri_job_<number>_<timestamp>.pdf
    - Creates log: <search_term>.txt
```

## Examples

```console
# Default search (Penetration Tester)
JobHunter

# Custom search term via pipe
echo "Penetration Tester" | JobHunter

# Search for different job role
echo "Security Analyst" | JobHunter

# Search from file
cat search_term.txt | JobHunter

# Limit to specific number of pages
JobHunter --page 10
echo "Penetration Tester" | JobHunter --page 5

# Scrape only first page (quick test)
JobHunter --page 1

# Add delay between pages (rate limiting)
JobHunter --rate-limit 5
echo "Penetration Tester" | JobHunter --page 10 --rate-limit 3

# Custom output directory
JobHunter --output-dir "My Jobs"

# Run in headless mode (no visible browser)
JobHunter --headless

# Custom timeout (shorter for testing)
JobHunter --timeout 300

# Retry failed pages
JobHunter --retry 3

# Resume from page 50 (if interrupted)
JobHunter --resume 50

# Filter by keywords in job title
echo "Penetration Tester" | JobHunter --keywords "Senior,Lead,Manager"

# Silent mode (no banner)
JobHunter --silent

# Print version
JobHunter --version
```

## Output Structure

```console
JobHunter/
├── JobHunter
├── go.mod
├── go.sum
├── Penetration Tester.txt          # Terminal log
└── Penetration Tester/               # PDF directory
    ├── naukri_job_1_20260319_045122.pdf
    ├── naukri_job_2_20260319_045130.pdf
    ├── naukri_job_3_20260319_045137.pdf
    └── ... (3420+ PDFs)
```

## Terminal Output Format

```console
========================================
=== Processing Page 1/172 ===
========================================
Navigating to: https://www.naukri.com/penetration-tester-jobs?k=penetration%20tester
Found 20 jobs on page 1

Jobs on this page:
  1. Penetration Tester
  2. Penetration Tester
  3. Penetration Tester / Security Tester
  ...

--- Saving 20 PDFs from page 1 ---

[1] Processing: Penetration Tester
Job link: https://www.naukri.com/job-listings-...
PDF saved: Penetration Tester/naukri_job_1_20260319_045122.pdf (365527 bytes)

[2] Processing: Penetration Tester
Job link: https://www.naukri.com/job-listings-...
PDF saved: Penetration Tester/naukri_job_2_20260319_045130.pdf (1021788 bytes)
```

## How It Works

1. **Navigation**: Opens Chrome and navigates to Naukri.com
2. **Search**: Enters search term and submits the form
3. **Pagination**: Extracts total job count and calculates pages needed
4. **Extraction**: For each page, extracts job titles and URLs
5. **PDF Generation**: Visits each job URL and saves as PDF
6. **Logging**: All output saved to terminal and log file

## Technical Details

- Uses `chromedp` for Chrome DevTools Protocol control
- Anti-detection via `disable-blink-features=AutomationControlled`
- User agent spoofing with latest Chrome version
- Window maximization for full page rendering
- A4 paper size with 0.4 inch margins
- Background graphics enabled in PDFs

## Notes

- Scraping ~3420 jobs across 172 pages takes significant time (hours)
- Each PDF is ~300KB-1MB, total disk space needed: ~2-3GB
- Browser remains visible during execution for monitoring
- Press Ctrl+C to interrupt at any time
