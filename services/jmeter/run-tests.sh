#!/bin/bash
set -e

if [ -z "$JMETER_HOME" ]; then
    JMETER_HOME=$(find ~/Downloads /opt /usr/local -maxdepth 1 -name "apache-jmeter*" -type d 2>/dev/null | head -1)
fi

JMETER_BIN="${JMETER_HOME}/bin/jmeter"
RESULTS_DIR="results"
TIMESTAMP=$(date +%Y%m%d-%H%M%S)

show_usage() {
    echo "Usage: $0 <duration_sec> <crawl_threads> <search_threads> <crawl_delay_ms> <search_delay_ms> [search_wait_ms]"
    echo ""
    echo "Parameters:"
    echo "  duration_sec     - How long the test runs (seconds)"
    echo "  crawl_threads    - Number of concurrent crawlers"
    echo "  search_threads   - Number of concurrent searchers"
    echo "  crawl_delay_ms   - Delay between crawl requests (ms) - controls crawl rate"
    echo "  search_delay_ms  - Delay between search requests (ms) - controls search rate"
    echo "  search_wait_ms   - Wait before starting searches (ms, default: 10000)"
    echo ""
    echo "Examples:"
    echo "  $0 300 1 3 1000 2000           # 5 min: 1 crawl/sec, 3 users searching"
    echo "  $0 600 2 10 500 1500 15000     # 10 min: 4 crawls/sec, 10 users, 15s wait"
    echo "  $0 60 1 2 2000 3000            # 1 min smoke test"
}

if [ $# -lt 5 ]; then
    show_usage
    exit 1
fi

if [ ! -f "$JMETER_BIN" ]; then
    echo "Error: JMeter not found. Set JMETER_HOME or download from https://jmeter.apache.org"
    exit 1
fi

if ! nc -z localhost 8080 2>/dev/null; then
    echo "Error: Coordinator not accessible on localhost:8080"
    echo "Run: kubectl port-forward -n distributed-search svc/coordinator-engine 8080:8080"
    exit 1
fi

DURATION=$1
CRAWL_THREADS=$2
SEARCH_THREADS=$3
CRAWL_DELAY=$4
SEARCH_DELAY=$5
SEARCH_WAIT=${6:-10000}

# Calculate expected requests
CRAWL_RATE_PER_THREAD=$((1000 / CRAWL_DELAY))
SEARCH_RATE_PER_THREAD=$((1000 / SEARCH_DELAY))
EXPECTED_CRAWLS=$((CRAWL_THREADS * CRAWL_RATE_PER_THREAD * DURATION))
EXPECTED_SEARCHES=$((SEARCH_THREADS * SEARCH_RATE_PER_THREAD * DURATION))

cd "$(dirname "$0")"
mkdir -p "$RESULTS_DIR"

RESULT_FILE="${RESULTS_DIR}/test-${TIMESTAMP}.jtl"
REPORT_DIR="${RESULTS_DIR}/test-${TIMESTAMP}-report"

echo "========================================="
echo "Load Test Configuration"
echo "========================================="
echo "Duration: ${DURATION}s ($((DURATION / 60)) minutes)"
echo ""
echo "Crawl:"
echo "  Threads: $CRAWL_THREADS"
echo "  Delay: ${CRAWL_DELAY}ms (${CRAWL_RATE_PER_THREAD} req/sec per thread)"
echo "  Total rate: ~$((CRAWL_THREADS * CRAWL_RATE_PER_THREAD)) req/sec"
echo "  Expected requests: ~$EXPECTED_CRAWLS"
echo ""
echo "Search:"
echo "  Threads: $SEARCH_THREADS"
echo "  Delay: ${SEARCH_DELAY}ms (${SEARCH_RATE_PER_THREAD} req/sec per thread)"
echo "  Total rate: ~$((SEARCH_THREADS * SEARCH_RATE_PER_THREAD)) req/sec"
echo "  Wait before start: ${SEARCH_WAIT}ms ($((SEARCH_WAIT / 1000))s)"
echo "  Expected requests: ~$EXPECTED_SEARCHES"
echo "========================================="
echo ""

"$JMETER_BIN" -n -t "Crawl-And-Search-Load-Test.jmx" \
    -JTEST_DURATION="$DURATION" \
    -JCRAWL_THREADS="$CRAWL_THREADS" \
    -JSEARCH_THREADS="$SEARCH_THREADS" \
    -JCRAWL_RATE="$CRAWL_DELAY" \
    -JSEARCH_RATE="$SEARCH_DELAY" \
    -JSEARCH_WAIT_TIME="$SEARCH_WAIT" \
    -l "$RESULT_FILE" \
    -e -o "$REPORT_DIR"

echo ""
echo "✓ Test completed"
echo "Results: $RESULT_FILE"
echo "Report: $REPORT_DIR/index.html"
