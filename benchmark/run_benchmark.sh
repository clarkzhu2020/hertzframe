#!/bin/bash

# HertzFrame TPS Benchmark Runner Script
# This script helps you run TPS benchmarks easily

echo "🚀 HertzFrame TPS Benchmark Runner"
echo "=================================="

# Check if Go is installed
if ! command -v go &> /dev/null; then
    echo "❌ Go is not installed. Please install Go first."
    exit 1
fi

# Check if we're in the benchmark directory
if [[ ! -f "tps_benchmark.go" ]]; then
    echo "❌ Please run this script from the benchmark directory"
    exit 1
fi

echo "📋 Available options:"
echo "1. Run interactive benchmark (recommended)"
echo "2. Run quick benchmark (10s each test)"
echo "3. Run stress test (high concurrency)"
echo "4. Build benchmark executable"
echo "5. Check server connectivity"

read -p "Choose an option (1-5): " choice

case $choice in
    1)
        echo "🔥 Running interactive benchmark..."
        go run tps_benchmark.go
        ;;
    2)
        echo "⚡ Running quick benchmark..."
        # Create a quick version by temporarily modifying durations
        sed 's/30 \* time\.Second/10 * time.Second/g; s/60 \* time\.Second/10 * time.Second/g; s/45 \* time\.Second/10 * time.Second/g' tps_benchmark.go > quick_benchmark.go
        go run quick_benchmark.go
        rm quick_benchmark.go
        ;;
    3)
        echo "💪 Running stress test..."
        # Create a stress test version
        sed 's/Concurrency: 10,/Concurrency: 200,/g; s/Concurrency: 100,/Concurrency: 500,/g; s/Concurrency: 50,/Concurrency: 300,/g' tps_benchmark.go > stress_benchmark.go
        go run stress_benchmark.go
        rm stress_benchmark.go
        ;;
    4)
        echo "🔨 Building benchmark executable..."
        go build -o tps_benchmark tps_benchmark.go
        echo "✅ Built successfully! Run with: ./tps_benchmark"
        ;;
    5)
        echo "🔍 Checking server connectivity..."
        if curl -s http://localhost:8080 > /dev/null; then
            echo "✅ Server is accessible at http://localhost:8080"
        else
            echo "❌ Cannot connect to server at http://localhost:8080"
            echo "   Make sure your HertzFrame server is running!"
        fi
        ;;
    *)
        echo "❌ Invalid option. Please choose 1-5."
        exit 1
        ;;
esac

echo "🎉 Done!"