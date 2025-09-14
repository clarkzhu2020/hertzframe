# HertzFrame TPS Benchmark Tool

This directory contains a comprehensive TPS (Transactions Per Second) benchmark tool for testing the performance of your HertzFrame application.

## Features

- **Multiple Concurrent Connections**: Test with configurable concurrency levels
- **Real-time Progress Reporting**: Monitor progress during long-running tests
- **Comprehensive Metrics**: Get detailed statistics including:
  - TPS (Transactions Per Second)
  - Average, Min, Max response times
  - Error rate
  - Throughput (MB/s)
  - Total data transferred
- **Configurable Test Scenarios**: Easy to customize test parameters
- **Thread-safe Implementation**: Uses atomic operations for accurate metrics

## Usage

### 1. Start Your HertzFrame Server

First, make sure your HertzFrame server is running:

```bash
# In the root directory
go run main.go
# or
go build -o hertzframe .
./hertzframe
```

Your server should be accessible at `http://localhost:8080`

### 2. Run the Benchmark Tool

#### Method 1: Run as Executable
```bash
# Build and run the benchmark tool
cd benchmark
go build -o tps_benchmark tps_benchmark.go
./tps_benchmark
```

#### Method 2: Run Directly
```bash
cd benchmark
go run tps_benchmark.go
```

### 3. Benchmark Scenarios

The tool includes three predefined benchmark scenarios:

1. **Simple GET Benchmark**
   - Duration: 30 seconds
   - Concurrency: 10 connections
   - Target: `http://localhost:8080/`

2. **High Concurrency Benchmark**
   - Duration: 60 seconds
   - Concurrency: 100 connections
   - Target: `http://localhost:8080/`

3. **API Endpoint Benchmark**
   - Duration: 45 seconds
   - Concurrency: 50 connections
   - Target: `http://localhost:8080/api/users`

## Custom Configuration

You can modify the benchmark configuration by editing the `BenchmarkConfig` structures in the `main()` function:

```go
config := &BenchmarkConfig{
    Duration:      30 * time.Second,    // Test duration
    Concurrency:   50,                  // Number of concurrent connections
    TargetURL:     "http://localhost:8080/your-endpoint",
    Method:        "GET",               // HTTP method
    RequestDelay:  0,                   // Delay between requests (optional)
    Headers: map[string]string{
        "User-Agent": "TPS-Benchmark/1.0",
        "Accept":     "application/json",
    },
}
```

## Output Example

```
=== Running Simple GET Benchmark ===
Starting TPS benchmark test...
Duration: 30s, Concurrency: 10, Target: http://localhost:8080/
Progress: 5s elapsed, 2341 requests, 468.20 TPS
Progress: 10s elapsed, 4782 requests, 478.20 TPS
Progress: 15s elapsed, 7123 requests, 474.87 TPS
Progress: 20s elapsed, 9464 requests, 473.20 TPS
Progress: 25s elapsed, 11805 requests, 472.20 TPS

=== TPS Benchmark Results ===
Total Requests: 14146
Successful Requests: 14146
Failed Requests: 0
Test Duration: 30.001s
TPS (Transactions Per Second): 471.53
Error Rate: 0.00%
Throughput: 1.25 MB/s
Average Response Time: 21.2ms
Min Response Time: 12.1ms
Max Response Time: 89.7ms
Total Data Transferred: 37.50 MB
```

## Performance Tips

1. **Server Optimization**: Ensure your HertzFrame server is optimized for the endpoints you're testing
2. **System Resources**: Monitor CPU and memory usage during tests
3. **Network**: Test on the same machine for consistent results
4. **Database**: If testing database-backed endpoints, ensure your database can handle the load
5. **Warmup**: Consider running a short warmup test before main benchmarks

## Troubleshooting

- **Connection Refused**: Make sure your HertzFrame server is running on the specified port
- **High Error Rates**: Check server logs for errors, may indicate server overload
- **Low TPS**: Consider server optimization, database performance, or network latency
- **Memory Issues**: Reduce concurrency level if you encounter memory problems

## Advanced Usage

For more advanced scenarios, you can modify the `tps_benchmark.go` file to:
- Add custom HTTP headers
- Include request bodies for POST/PUT requests
- Test multiple endpoints in sequence
- Add custom request delays
- Implement custom result processing

## Integration with CI/CD

You can integrate this benchmark tool into your CI/CD pipeline to monitor performance regressions:

```bash
# Run benchmark and capture results
cd benchmark
go run tps_benchmark.go > benchmark_results.txt
```