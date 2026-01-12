#!/bin/bash
# JMeter Test Runner with command-line parameters

set -e

# Auto-detect JMeter
if [ -z "$JMETER_HOME" ]; then
    JMETER_HOME=$(find ~/Downloads /opt -maxdepth 1 -name "apache-jmeter*" -type d 2>/dev/null | head -1)
fi

JMETER_BIN="${JMETER_HOME}/bin/jmeter"
RESULTS_DIR="jmeter/results"
TIMESTAMP=$(date +%Y%m%d-%H%M%S)

# Colors
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[0;33m'
NC='\033[0m'

# Show usage
show_usage() {
    echo "Usage: $0 <command> [options]"
    echo ""
    echo "Commands:"
    echo "  replication [iterations] [wait_ms] [threads]     Run replication test (with fixed wait)"
    echo "  latency [iterations] [max_wait] [poll] [threads] Run real latency test (polls until found)"
    echo "  clean                                             Clean node data"
    echo ""
    echo "Examples:"
    echo "  $0 replication                    # 10 iterations, 3000ms wait, 1 thread (default)"
    echo "  $0 replication 50 5000            # 50 iterations, 5000ms wait, 1 thread"
    echo "  $0 replication 50 5000 5          # 50 iterations, 5000ms wait, 5 concurrent threads"
    echo "  $0 latency                        # 50 iterations, 5000ms max, 50ms poll, 1 thread (default)"
    echo "  $0 latency 100 10000 25           # 100 iterations, 10s max, 25ms poll, 1 thread"
    echo "  $0 latency 100 10000 25 10        # 100 iterations, 10s max, 25ms poll, 10 concurrent threads"
    echo "  $0 clean                          # Remove all node data"
    echo ""
    echo "Threads simulate concurrent users indexing different documents in parallel."
}

# Check prerequisites
check_prerequisites() {
    if [ ! -f "$JMETER_BIN" ]; then
        echo -e "${RED}✗ JMeter not found${NC}"
        echo "Set JMETER_HOME or download from: https://jmeter.apache.org"
        exit 1
    fi

    if ! command -v grpcurl &> /dev/null; then
        echo -e "${RED}✗ grpcurl not found${NC}"
        echo "Install: go install github.com/fullstorydev/grpcurl/cmd/grpcurl@latest"
        exit 1
    fi
}

# Check cluster is running
check_cluster() {
    for port in 8081 8082 8083; do
        if ! nc -z localhost $port 2>/dev/null; then
            echo -e "${RED}✗ Node on port $port not running${NC}"
            echo "Start cluster: goreman start"
            exit 1
        fi
    done
}

# Parse command
COMMAND="${1:-}"
if [ -z "$COMMAND" ]; then
    show_usage
    exit 1
fi

mkdir -p "$RESULTS_DIR"

case "$COMMAND" in
    clean)
        echo -e "${GREEN}Cleaning node data...${NC}"
        rm -rf /tmp/crdt-node1 /tmp/crdt-node2 /tmp/crdt-node3
        echo "✓ Data cleaned: /tmp/crdt-node{1,2,3}"
        echo -e "${YELLOW}⚠️  Restart cluster: goreman start${NC}"
        ;;
        
    replication)
#     Loop N times:
#   1. Index NEW document on Node 1
#   2. Wait WAIT_MS (e.g., 3000ms) - sleep/pause
#   3. Search on Node 2 for THIS document
#   4. Search on Node 3 for THIS document
#   5. Report: Found or Not Found
#   Wait 1 second (inter-test delay)
#   → Next iteration with NEW document
#
#   With THREADS > 1: Each thread runs independently in parallel
#   - Thread 1 indexes doc with ID: timestamp-0-randomId
#   - Thread 2 indexes doc with ID: timestamp-1-randomId (at same time!)
#   - Document IDs are unique even if timestamps collide
        check_prerequisites
        check_cluster
        
        ITERATIONS="${2:-10}"
        WAIT_MS="${3:-3000}"
        THREADS="${4:-1}"
        
        TEST="jmeter/CRDT-Replication-Test-Simple.jmx"
        
        echo -e "${GREEN}Running Replication Test${NC}"
        echo "  Iterations: $ITERATIONS (per thread)"
        echo "  Threads: $THREADS concurrent users"
        echo "  Wait time: ${WAIT_MS}ms"
        echo "  Total tests: $(($ITERATIONS * $THREADS))"
        
        "$JMETER_BIN" -n -t "$TEST" \
            -JITERATIONS="$ITERATIONS" \
            -JWAIT_MS="$WAIT_MS" \
            -JTHREADS="$THREADS" \
            -l "$RESULTS_DIR/replication-${TIMESTAMP}.jtl" \
            -e -o "$RESULTS_DIR/replication-${TIMESTAMP}-report"
        
        echo ""
        echo -e "${GREEN}✓ Test completed${NC}"
        echo "Report: $RESULTS_DIR/replication-${TIMESTAMP}-report/index.html"
        
        # Quick stats
        jtl="$RESULTS_DIR/replication-${TIMESTAMP}.jtl"
        if [ -f "$jtl" ]; then
            echo ""
            echo "Quick Stats:"
            node2_success=$(awk -F',' '$3=="2. Search on Node 2" && $8=="true" {count++} END {print count+0}' "$jtl")
            node2_total=$(awk -F',' '$3=="2. Search on Node 2" {count++} END {print count+0}' "$jtl")
            node3_success=$(awk -F',' '$3=="3. Search on Node 3" && $8=="true" {count++} END {print count+0}' "$jtl")
            node3_total=$(awk -F',' '$3=="3. Search on Node 3" {count++} END {print count+0}' "$jtl")
            
            if [ "$node2_total" -gt 0 ]; then
                rate=$(awk "BEGIN {printf \"%.0f\", ($node2_success/$node2_total)*100}")
                color="${RED}"
                [ "$rate" -ge 90 ] && color="${GREEN}"
                [ "$rate" -ge 50 ] && [ "$rate" -lt 90 ] && color="${YELLOW}"
                echo -e "  Node 2 Replication: ${color}${rate}%${NC} ($node2_success/$node2_total)"
            fi
            
            if [ "$node3_total" -gt 0 ]; then
                rate=$(awk "BEGIN {printf \"%.0f\", ($node3_success/$node3_total)*100}")
                color="${RED}"
                [ "$rate" -ge 90 ] && color="${GREEN}"
                [ "$rate" -ge 50 ] && [ "$rate" -lt 90 ] && color="${YELLOW}"
                echo -e "  Node 3 Replication: ${color}${rate}%${NC} ($node3_success/$node3_total)"
            fi
        fi
        ;;
    
    latency)
#     Loop N times:
#   1. Index NEW document on Node 1 - record time T0
#   2. Poll Node 2 (search immediately, no wait):
#      - Search at T0 + 0ms → Not found? 
#      - Wait 50ms
#      - Search at T0 + 50ms → Not found?
#      - Wait 50ms
#      - Search at T0 + 100ms → Not found?
#      - Wait 50ms
#      - Search at T0 + 150ms → FOUND! ✓
#      → Record actual latency: 150ms
#   3. Report: Found in 150ms (or timeout after MAX_WAIT_MS)
#   Wait 100ms (inter-test delay)
#   → Next iteration with NEW document
#
#   With THREADS > 1: Each thread runs independently in parallel
#   - Thread 1 indexes/polls for doc: timestamp-0-randomId
#   - Thread 2 indexes/polls for doc: timestamp-1-randomId (at same time!)
#   - Measures replication latency under concurrent load
        check_prerequisites
        check_cluster
        
        ITERATIONS="${2:-50}"
        MAX_WAIT_MS="${3:-5000}"
        POLL_INTERVAL_MS="${4:-50}"
        THREADS="${5:-1}"
        
        TEST="jmeter/CRDT-Real-Latency-Test.jmx"
        
        echo -e "${GREEN}Running Real Latency Test${NC}"
        echo "  Iterations: $ITERATIONS (per thread)"
        echo "  Threads: $THREADS concurrent users"
        echo "  Max wait: ${MAX_WAIT_MS}ms"
        echo "  Poll interval: ${POLL_INTERVAL_MS}ms"
        echo "  Total tests: $(($ITERATIONS * $THREADS))"
        echo ""
        echo "This test polls Node 2 until document appears - measures REAL replication time!"
        echo ""
        
        "$JMETER_BIN" -n -t "$TEST" \
            -JITERATIONS="$ITERATIONS" \
            -JMAX_WAIT_MS="$MAX_WAIT_MS" \
            -JPOLL_INTERVAL_MS="$POLL_INTERVAL_MS" \
            -JTHREADS="$THREADS" \
            -l "$RESULTS_DIR/latency-${TIMESTAMP}.jtl" \
            -e -o "$RESULTS_DIR/latency-${TIMESTAMP}-report"
        
        echo ""
        echo -e "${GREEN}✓ Test completed${NC}"
        echo "Report: $RESULTS_DIR/latency-${TIMESTAMP}-report/index.html"
        
        # Quick stats for latency test
        jtl="$RESULTS_DIR/latency-${TIMESTAMP}.jtl"
        if [ -f "$jtl" ]; then
            echo ""
            echo "Quick Stats:"
            
            # Count successful polls
            success=$(awk -F',' '$3=="Poll Node 2 Until Found" && $8=="true" {count++} END {print count+0}' "$jtl")
            total=$(awk -F',' '$3=="Poll Node 2 Until Found" {count++} END {print count+0}' "$jtl")
            
            if [ "$total" -gt 0 ]; then
                rate=$(awk "BEGIN {printf \"%.0f\", ($success/$total)*100}")
                color="${RED}"
                [ "$rate" -ge 90 ] && color="${GREEN}"
                [ "$rate" -ge 50 ] && [ "$rate" -lt 90 ] && color="${YELLOW}"
                echo -e "  Success Rate: ${color}${rate}%${NC} ($success/$total)"
                
                # Calculate latency statistics from successful tests
                if [ "$success" -gt 0 ]; then
                    # Extract latency values (column 2 is elapsed time in ms)
                    latencies=$(awk -F',' '$3=="Poll Node 2 Until Found" && $8=="true" {print $2}' "$jtl")
                    
                    min=$(echo "$latencies" | sort -n | head -1)
                    max=$(echo "$latencies" | sort -n | tail -1)
                    avg=$(echo "$latencies" | awk '{sum+=$1} END {print int(sum/NR)}')
                    
                    echo ""
                    echo "  Replication Latency:"
                    echo -e "    Min: ${min}ms"
                    echo -e "    Max: ${max}ms"
                    echo -e "    Avg: ${avg}ms"
                    
                    # Calculate median
                    count=$(echo "$latencies" | wc -l)
                    mid=$(( (count + 1) / 2 ))
                    median=$(echo "$latencies" | sort -n | sed -n "${mid}p")
                    echo -e "    Median: ${median}ms"
                fi
            fi
        fi
        ;;
        
    *)
        echo -e "${RED}Unknown command: $COMMAND${NC}"
        echo ""
        show_usage
        exit 1
        ;;
esac
