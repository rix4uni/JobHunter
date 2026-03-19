package main

import (
	"bufio"
	"context"
	"fmt"
	"log"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"

	"github.com/spf13/pflag"
	"github.com/rix4uni/JobHunter/banner"
)

type Logger struct {
	file *os.File
}

func NewLogger(filename string) (*Logger, error) {
	file, err := os.Create(filename)
	if err != nil {
		return nil, err
	}
	return &Logger{file: file}, nil
}

func (l *Logger) Printf(format string, args ...interface{}) {
	fmt.Printf(format, args...)
	if l.file != nil {
		fmt.Fprintf(l.file, format, args...)
	}
}

func (l *Logger) Println(args ...interface{}) {
	fmt.Println(args...)
	if l.file != nil {
		fmt.Fprintln(l.file, args...)
	}
}

func (l *Logger) Close() {
	if l.file != nil {
		l.file.Close()
	}
}

func main() {
	// Parse flags
	maxPages := pflag.Int("page", 0, "Limit scraping to specific number of pages (0 = all pages)")
	rateLimit := pflag.Int("rate-limit", 0, "Seconds to wait between pages (0 = no rate limit)")
	silent := pflag.Bool("silent", false, "Silent mode.")
	version := pflag.Bool("version", false, "Print the version of the tool and exit.")
	outputDir := pflag.String("output-dir", "", "Custom output directory (default: search term name)")
	headless := pflag.Bool("headless", false, "Run browser in headless mode")
	timeout := pflag.Int("timeout", 3000, "Page load timeout in seconds")
	retry := pflag.Int("retry", 0, "Retry failed pages N times")
	keywords := pflag.StringSlice("keywords", nil, "Only save jobs with titles matching these keywords (comma-separated)")
	resume := pflag.Int("resume", 1, "Resume from page N")
	pflag.Parse()

	// Print version and exit if -version flag is provided
	if *version {
		banner.PrintBanner()
		banner.PrintVersion()
		return
	}

	// Don't Print banner if -silnet flag is provided
	if !*silent {
		banner.PrintBanner()
	}

	baseURL := "https://www.naukri.com/"
	
	// Read search term from stdin if piped, otherwise use default
	var searchTerm string
	stat, _ := os.Stdin.Stat()
	if (stat.Mode() & os.ModeCharDevice) == 0 {
		// Data is being piped to stdin
		reader := bufio.NewReader(os.Stdin)
		searchTerm, _ = reader.ReadString('\n')
		searchTerm = strings.TrimSpace(searchTerm)
	}
	
	// If no stdin input or empty, use default
	if searchTerm == "" {
		searchTerm = "Penetration Tester"
	}

	jobsPerPage := 20
	totalJobs := 0
	totalPages := 0
	jobCounter := 0 // Global counter for all jobs across pages

	// Create logger
	logFileName := sanitizeDirName(searchTerm) + ".txt"
	logger, err := NewLogger(logFileName)
	if err != nil {
		log.Fatalf("Failed to create log file: %v", err)
	}
	defer logger.Close()

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(*timeout)*time.Second)
	defer cancel()

	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.Flag("headless", *headless),
		chromedp.Flag("disable-gpu", false),
		chromedp.Flag("no-sandbox", true),
		chromedp.Flag("disable-dev-shm-usage", true),
		chromedp.Flag("disable-setuid-sandbox", true),
		chromedp.Flag("start-maximized", true),
		chromedp.Flag("disable-blink-features", "AutomationControlled"),
		chromedp.Flag("disable-infobars", true),
		chromedp.Flag("user-agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/134.0.0.0 Safari/537.36"),
	)

	allocCtx, cancel := chromedp.NewExecAllocator(ctx, opts...)
	defer cancel()

	ctx, cancel = chromedp.NewContext(allocCtx)
	defer cancel()

	// Create directory for search term
	safeDirName := sanitizeDirName(searchTerm)
	if *outputDir != "" {
		safeDirName = sanitizeDirName(*outputDir)
	}
	if err := os.MkdirAll(safeDirName, 0755); err != nil {
		log.Printf("Failed to create directory %s: %v", safeDirName, err)
	}

	// Step 1: Navigate and search to get the initial results page
	logger.Println("Navigating to naukri.com...")
	err = chromedp.Run(ctx,
		chromedp.Navigate(baseURL),
		chromedp.WaitReady("body"),
		chromedp.Sleep(4*time.Second),

		chromedp.Evaluate(`Object.defineProperty(navigator, 'webdriver', {get: () => undefined})`, nil),

		chromedp.Click(`input.suggestor-input`, chromedp.ByQuery),
		chromedp.Sleep(1*time.Second),
		chromedp.SendKeys(`input.suggestor-input`, searchTerm, chromedp.ByQuery),
		chromedp.Sleep(2*time.Second),
		chromedp.Click(`div.qsbSubmit`, chromedp.ByQuery),
	)

	if err != nil {
		log.Fatalf("Search error: %v", err)
	}

	logger.Println("Waiting for search results to load...")
	time.Sleep(10 * time.Second)

	// Extract total job count from page
	var countText string
	err = chromedp.Run(ctx,
		chromedp.Text(`[class*="count-string"]`, &countText, chromedp.ByQuery),
	)
	if err != nil {
		log.Printf("Failed to extract count: %v", err)
	}

	// Parse total jobs from text like "1 - 20 of 3420"
	re := regexp.MustCompile(`of\s+(\d+)`)
	match := re.FindStringSubmatch(countText)
	if len(match) >= 2 {
		fmt.Sscanf(match[1], "%d", &totalJobs)
	}

	if totalJobs == 0 {
		totalJobs = 3420 // Fallback
	}

	totalPages = (totalJobs + jobsPerPage - 1) / jobsPerPage

	logger.Printf("Found %d jobs across %d pages\n\n", totalJobs, totalPages)

	// Apply page limit if specified
	pagesToScrape := totalPages
	if *maxPages > 0 && *maxPages < totalPages {
		pagesToScrape = *maxPages
		logger.Printf("Page limit set: Will scrape %d pages out of %d total pages\n\n", pagesToScrape, totalPages)
	}

	// Get the current URL to extract the search parameters
	var currentURL string
	err = chromedp.Run(ctx, chromedp.Location(&currentURL))
	if err != nil {
		log.Fatalf("Failed to get current URL: %v", err)
	}

	logger.Printf("Search results URL: %s\n", currentURL)

	// Step 2: Process each page one by one - scrape jobs and save PDFs immediately
	for pageNum := *resume; pageNum <= pagesToScrape; pageNum++ {
		logger.Println()
		logger.Println("========================================")
		logger.Printf("=== Processing Page %d/%d ===\n", pageNum, pagesToScrape)
		logger.Println("========================================")

		// Build page URL
		pageURL := buildPageURL(currentURL, pageNum)
		logger.Printf("Navigating to: %s\n", pageURL)

		// Retry logic for page navigation
		var pageJobs []JobInfo
		maxRetries := *retry + 1
		for attempt := 1; attempt <= maxRetries; attempt++ {
			if attempt > 1 {
				logger.Printf("Retry attempt %d/%d for page %d...\n", attempt-1, *retry, pageNum)
			}

			// Navigate to page
			var nodes []*cdp.Node
			err := chromedp.Run(ctx,
				chromedp.Navigate(pageURL),
				chromedp.WaitReady("body"),
				chromedp.Sleep(3*time.Second),
				chromedp.Evaluate(`Object.defineProperty(navigator, 'webdriver', {get: () => undefined})`, nil),
				chromedp.Sleep(2*time.Second),
			)

			if err != nil {
				logger.Printf("Error navigating to page %d (attempt %d): %v\n", pageNum, attempt, err)
				if attempt == maxRetries {
					logger.Printf("Failed to load page %d after %d attempts, continuing to next page...\n", pageNum, maxRetries)
				}
				continue
			}

			// Extract jobs from this page
			pageJobs = extractJobsFromPage(ctx, &nodes)
			if len(pageJobs) > 0 {
				break // Success
			}

			if attempt == maxRetries {
				logger.Printf("No jobs found on page %d after %d attempts, continuing to next page...\n", pageNum, maxRetries)
			}
		}

		logger.Printf("Found %d jobs on page %d\n", len(pageJobs), pageNum)

		// Filter jobs by keywords if specified
		if len(*keywords) > 0 {
			var filteredJobs []JobInfo
			for _, job := range pageJobs {
				if matchesKeywords(job.Title, *keywords) {
					filteredJobs = append(filteredJobs, job)
				}
			}
			pageJobs = filteredJobs
			logger.Printf("Filtered to %d jobs matching keywords: %v\n", len(pageJobs), *keywords)
		}

		if len(pageJobs) == 0 {
			logger.Printf("No jobs found on page %d, continuing to next page...\n", pageNum)
			time.Sleep(2 * time.Second)
			continue
		}

		// Print jobs found on this page
		logger.Println()
		logger.Println("Jobs on this page:")
		for i, job := range pageJobs {
			if job.Title != "" {
				logger.Printf("  %d. %s\n", i+1, job.Title)
			} else {
				logger.Printf("  %d. %s\n", i+1, job.URL)
			}
		}

		// Step 3: Save PDFs for jobs on this page immediately
		logger.Println()
		logger.Printf("--- Saving %d PDFs from page %d ---\n", len(pageJobs), pageNum)
		for _, job := range pageJobs {
			jobCounter++
			jobTitle := job.Title
			if jobTitle == "" {
				jobTitle = fmt.Sprintf("Job_%d", jobCounter)
			}
			logger.Println()
			logger.Printf("[%d] Processing: %s\n", jobCounter, jobTitle)
			logger.Printf("Job link: %s\n", job.URL)

			var pdfBuf []byte
			err := chromedp.Run(ctx,
				chromedp.Navigate(job.URL),
				chromedp.WaitReady("body"),
				chromedp.Sleep(3*time.Second),
				chromedp.Evaluate(`Object.defineProperty(navigator, 'webdriver', {get: () => undefined})`, nil),
				chromedp.Sleep(2*time.Second),

				chromedp.ActionFunc(func(ctx context.Context) error {
					var err error
					pdfBuf, _, err = page.PrintToPDF().
						WithPrintBackground(true).
						WithPreferCSSPageSize(true).
						WithPaperWidth(8.27).
						WithPaperHeight(11.69).
						WithMarginTop(0.4).
						WithMarginBottom(0.4).
						WithMarginLeft(0.4).
						WithMarginRight(0.4).
						Do(ctx)
					return err
				}),
			)

			if err != nil {
				log.Printf("Failed to generate PDF for job %d: %v", jobCounter, err)
				continue
			}

			outputFile := fmt.Sprintf("%s/naukri_job_%d_%s.pdf", safeDirName, jobCounter, time.Now().Format("20060102_150405"))
			outputFile = strings.ReplaceAll(outputFile, ":", "_")

			if err := os.WriteFile(outputFile, pdfBuf, 0644); err != nil {
				log.Printf("Failed to write PDF: %v", err)
				continue
			}

			logger.Printf("PDF saved: %s (%d bytes)\n", outputFile, len(pdfBuf))
			time.Sleep(2 * time.Second)
		}

		logger.Println()
		logger.Printf("--- Completed page %d, saved %d PDFs ---\n", pageNum, len(pageJobs))

		// Rate limit delay between pages
		if *rateLimit > 0 {
			logger.Printf("Rate limit: Waiting %d seconds between pages\n", *rateLimit)
			time.Sleep(time.Duration(*rateLimit) * time.Second)
		}
	}

	logger.Println()
	logger.Println("========================================")
	logger.Println("=== COMPLETED ===")
	logger.Printf("Saved %d jobs to '%s/' directory.\n", jobCounter, safeDirName)
	logger.Println("========================================")
}

// buildPageURL constructs the URL for a specific page number
func buildPageURL(baseSearchURL string, pageNum int) string {
	// Extract the search term from the URL
	re := regexp.MustCompile(`[?&]k=([^&]+)`)
	match := re.FindStringSubmatch(baseSearchURL)
	if len(match) < 2 {
		return baseSearchURL
	}

	searchTerm := match[1]

	if pageNum == 1 {
		return fmt.Sprintf("https://www.naukri.com/penetration-tester-jobs?k=%s", searchTerm)
	}

	// For page 2+, URL format: ...-jobs-N?k=...
	return fmt.Sprintf("https://www.naukri.com/penetration-tester-jobs-%d?k=%s", pageNum, searchTerm)
}

// extractJobsFromPage extracts job URLs and titles from the current page
func extractJobsFromPage(ctx context.Context, nodes *[]*cdp.Node) []JobInfo {
	var jobs []JobInfo

	// Try multiple selectors
	selectors := []string{
		`a.title`,
		`[data-job-id] a`,
		`a[href*="job-listings"]`,
	}

	for _, selector := range selectors {
		err := chromedp.Run(ctx, chromedp.Nodes(selector, nodes, chromedp.ByQueryAll))
		if err != nil || len(*nodes) == 0 {
			continue
		}

		for _, node := range *nodes {
			var title string
			var url string

			for i := 0; i < len(node.Attributes); i += 2 {
				if i+1 < len(node.Attributes) {
					if node.Attributes[i] == "title" {
						title = node.Attributes[i+1]
					}
					if node.Attributes[i] == "href" && strings.Contains(node.Attributes[i+1], "job-listings") {
						url = node.Attributes[i+1]
					}
				}
			}

			if title == "" && len(node.Children) > 0 {
				title = node.Children[0].NodeValue
			}

			if url != "" && !containsJob(jobs, url) {
				jobs = append(jobs, JobInfo{Title: title, URL: url})
			}
		}

		if len(jobs) > 0 {
			break
		}
	}

	return jobs
}

type JobInfo struct {
	Title string
	URL   string
}

func containsJob(jobs []JobInfo, url string) bool {
	for _, job := range jobs {
		if job.URL == url {
			return true
		}
	}
	return false
}

func sanitizeDirName(name string) string {
	invalid := []string{"<", ">", ":", "\"", "/", "\\", "|", "?", "*"}
	result := name
	for _, char := range invalid {
		result = strings.ReplaceAll(result, char, "_")
	}
	return result
}

// matchesKeywords checks if job title matches any of the provided keywords (case-insensitive)
func matchesKeywords(title string, keywords []string) bool {
	titleLower := strings.ToLower(title)
	for _, keyword := range keywords {
		if strings.Contains(titleLower, strings.ToLower(keyword)) {
			return true
		}
	}
	return false
}
