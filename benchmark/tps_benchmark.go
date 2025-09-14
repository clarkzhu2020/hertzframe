package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"sync"
	"sync/atomic"
	"time"
)

// BenchmarkConfig holds configuration for TPS testing
type BenchmarkConfig struct {
	Duration     time.Duration // Test duration
	Concurrency  int           // Number of concurrent connections
	RequestDelay time.Duration // Delay between requests
	TargetURL    string        // URL to test
	Method       string        // HTTP method
	Headers      map[string]string
	Body         string
}

// TPSResult holds the results of TPS testing
type TPSResult struct {
	TotalRequests   int64
	SuccessfulReqs  int64
	FailedReqs      int64
	TotalBytes      int64
	Duration        time.Duration
	TPS             float64
	AvgResponseTime time.Duration
	MinResponseTime time.Duration
	MaxResponseTime time.Duration
	ErrorRate       float64
	Throughput      float64 // MB/s
}

// TPSBenchmark manages TPS testing
type TPSBenchmark struct {
	config         *BenchmarkConfig
	client         *http.Client
	totalRequests  int64
	successfulReqs int64
	failedReqs     int64
	totalBytes     int64
	totalRespTime  int64 // nanoseconds
	minRespTime    int64 // nanoseconds
	maxRespTime    int64 // nanoseconds
	mu             sync.Mutex
}

// NewTPSBenchmark creates a new TPS benchmark instance
func NewTPSBenchmark(config *BenchmarkConfig) *TPSBenchmark {
	client := &http.Client{
		Timeout: 30 * time.Second,
		Transport: &http.Transport{
			MaxIdleConns:        100,
			MaxIdleConnsPerHost: 100,
			IdleConnTimeout:     90 * time.Second,
		},
	}

	return &TPSBenchmark{
		config:      config,
		client:      client,
		minRespTime: int64(time.Hour), // Initialize with high value
	}
}

// Run executes the TPS benchmark test
func (b *TPSBenchmark) Run() *TPSResult {
	fmt.Printf("Starting TPS benchmark test...\n")
	fmt.Printf("Duration: %v, Concurrency: %d, Target: %s\n",
		b.config.Duration, b.config.Concurrency, b.config.TargetURL)

	startTime := time.Now()
	endTime := startTime.Add(b.config.Duration)

	var wg sync.WaitGroup
	ctx, cancel := context.WithDeadline(context.Background(), endTime)
	defer cancel()

	// Start concurrent workers
	for i := 0; i < b.config.Concurrency; i++ {
		wg.Add(1)
		go b.worker(ctx, &wg)
	}

	// Progress reporter
	go b.progressReporter(ctx, startTime)

	wg.Wait()

	// Calculate final results
	actualDuration := time.Since(startTime)
	return b.calculateStats(actualDuration)
}

// worker performs HTTP requests in a loop until context is done
func (b *TPSBenchmark) worker(ctx context.Context, wg *sync.WaitGroup) {
	defer wg.Done()

	for {
		select {
		case <-ctx.Done():
			return
		default:
			b.makeRequest()
			if b.config.RequestDelay > 0 {
				time.Sleep(b.config.RequestDelay)
			}
		}
	}
}

// makeRequest performs a single HTTP request and records metrics
func (b *TPSBenchmark) makeRequest() {
	req, err := http.NewRequest(b.config.Method, b.config.TargetURL, nil)
	if err != nil {
		atomic.AddInt64(&b.failedReqs, 1)
		atomic.AddInt64(&b.totalRequests, 1)
		return
	}

	// Add headers
	for key, value := range b.config.Headers {
		req.Header.Set(key, value)
	}

	// Measure response time
	startTime := time.Now()
	resp, err := b.client.Do(req)
	responseTime := time.Since(startTime)
	respTimeNanos := responseTime.Nanoseconds()

	atomic.AddInt64(&b.totalRequests, 1)

	if err != nil {
		atomic.AddInt64(&b.failedReqs, 1)
		return
	}
	defer resp.Body.Close()

	// Read response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		atomic.AddInt64(&b.failedReqs, 1)
		return
	}

	atomic.AddInt64(&b.successfulReqs, 1)
	atomic.AddInt64(&b.totalBytes, int64(len(body)))
	atomic.AddInt64(&b.totalRespTime, respTimeNanos)

	// Update min/max response times (with mutex for atomic operations)
	b.updateMinMax(respTimeNanos)
}

// updateMinMax safely updates min and max response times
func (b *TPSBenchmark) updateMinMax(respTime int64) {
	b.mu.Lock()
	defer b.mu.Unlock()

	if respTime < b.minRespTime {
		b.minRespTime = respTime
	}
	if respTime > b.maxRespTime {
		b.maxRespTime = respTime
	}
}

// progressReporter shows progress during the test
func (b *TPSBenchmark) progressReporter(ctx context.Context, startTime time.Time) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			elapsed := time.Since(startTime)
			totalReqs := atomic.LoadInt64(&b.totalRequests)
			currentTPS := float64(totalReqs) / elapsed.Seconds()
			fmt.Printf("Progress: %v elapsed, %d requests, %.2f TPS\n",
				elapsed.Round(time.Second), totalReqs, currentTPS)
		}
	}
}

// calculateStats computes final statistics
func (b *TPSBenchmark) calculateStats(duration time.Duration) *TPSResult {
	totalReqs := atomic.LoadInt64(&b.totalRequests)
	successReqs := atomic.LoadInt64(&b.successfulReqs)
	failedReqs := atomic.LoadInt64(&b.failedReqs)
	totalBytes := atomic.LoadInt64(&b.totalBytes)
	totalRespTime := atomic.LoadInt64(&b.totalRespTime)

	result := &TPSResult{
		TotalRequests:  totalReqs,
		SuccessfulReqs: successReqs,
		FailedReqs:     failedReqs,
		TotalBytes:     totalBytes,
		Duration:       duration,
	}

	if totalReqs == 0 {
		return result
	}

	// Calculate TPS
	seconds := duration.Seconds()
	result.TPS = float64(totalReqs) / seconds

	// Calculate error rate
	result.ErrorRate = float64(failedReqs) / float64(totalReqs) * 100

	// Calculate throughput (MB/s)
	result.Throughput = float64(totalBytes) / seconds / (1024 * 1024)

	// Calculate average response time
	if successReqs > 0 {
		result.AvgResponseTime = time.Duration(totalRespTime / successReqs)
	}

	// Set min/max response times
	if b.minRespTime < int64(time.Hour) {
		result.MinResponseTime = time.Duration(b.minRespTime)
	}
	result.MaxResponseTime = time.Duration(b.maxRespTime)

	return result
}

// PrintResults outputs the benchmark results
func (r *TPSResult) PrintResults() {
	fmt.Println("\n=== TPS Benchmark Results ===")
	fmt.Printf("Total Requests: %d\n", r.TotalRequests)
	fmt.Printf("Successful Requests: %d\n", r.SuccessfulReqs)
	fmt.Printf("Failed Requests: %d\n", r.FailedReqs)
	fmt.Printf("Test Duration: %v\n", r.Duration)
	fmt.Printf("TPS (Transactions Per Second): %.2f\n", r.TPS)
	fmt.Printf("Error Rate: %.2f%%\n", r.ErrorRate)
	fmt.Printf("Throughput: %.2f MB/s\n", r.Throughput)
	fmt.Printf("Average Response Time: %v\n", r.AvgResponseTime)
	fmt.Printf("Min Response Time: %v\n", r.MinResponseTime)
	fmt.Printf("Max Response Time: %v\n", r.MaxResponseTime)
	fmt.Printf("Total Data Transferred: %.2f MB\n", float64(r.TotalBytes)/(1024*1024))
}

// Predefined benchmark scenarios
func runSimpleBenchmark() {
	fmt.Println("=== Running Simple GET Benchmark ===")
	config := &BenchmarkConfig{
		Duration:    30 * time.Second,
		Concurrency: 10,
		TargetURL:   "http://localhost:8080/",
		Method:      "GET",
		Headers:     map[string]string{"User-Agent": "TPS-Benchmark/1.0"},
	}

	benchmark := NewTPSBenchmark(config)
	result := benchmark.Run()
	result.PrintResults()
}

func runHighConcurrencyBenchmark() {
	fmt.Println("\n=== Running High Concurrency Benchmark ===")
	config := &BenchmarkConfig{
		Duration:    60 * time.Second,
		Concurrency: 100,
		TargetURL:   "http://localhost:8080/",
		Method:      "GET",
		Headers:     map[string]string{"User-Agent": "TPS-Benchmark/1.0"},
	}

	benchmark := NewTPSBenchmark(config)
	result := benchmark.Run()
	result.PrintResults()
}

func runAPIBenchmark() {
	fmt.Println("\n=== Running API Endpoint Benchmark ===")
	config := &BenchmarkConfig{
		Duration:    45 * time.Second,
		Concurrency: 50,
		TargetURL:   "http://localhost:8080/api/users",
		Method:      "GET",
		Headers: map[string]string{
			"Content-Type": "application/json",
			"User-Agent":   "TPS-Benchmark/1.0",
		},
	}

	benchmark := NewTPSBenchmark(config)
	result := benchmark.Run()
	result.PrintResults()
}

func main() {
	fmt.Println("HertzFrame TPS Benchmark Tool")
	fmt.Println("=============================")
	fmt.Println("Make sure your HertzFrame server is running on http://localhost:8080")
	fmt.Println("Press Enter to continue...")
	fmt.Scanln()

	// Run different benchmark scenarios
	runSimpleBenchmark()

	fmt.Println("\nPress Enter to continue to high concurrency test...")
	fmt.Scanln()
	runHighConcurrencyBenchmark()

	fmt.Println("\nPress Enter to continue to API endpoint test...")
	fmt.Scanln()
	runAPIBenchmark()

	fmt.Println("\nBenchmark tests completed!")
}
