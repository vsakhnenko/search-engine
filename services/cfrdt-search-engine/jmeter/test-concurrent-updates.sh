#!/bin/bash

echo "======================================"
echo "CONCURRENT UPDATE TEST"
echo "======================================"
echo ""

DOC_ID="concurrent-test-$(date +%s)"

echo "Step 1: Create initial document on Node 1 (port 8081)"
echo "Content: Testing concurrent updates from multiple node"
grpcurl -plaintext -d "{
  \"id\": \"${DOC_ID}\",
  \"name\": \"Concurrent Test Document\",
  \"content\": \"Testing concurrent updates from multiple nodes\",
  \"url\": \"http://test.com/concurrent\",
  \"tags\": [\"initial\", \"test\"]
}" localhost:8081 search.SearchService/Index

echo ""
echo "Waiting 2 seconds for replication..."
sleep 2

echo ""
echo "Step 2: Verify document replicated to Node 2 (port 8082)"
grpcurl -plaintext -d "{
  \"query\": \"${DOC_ID}\",
  \"limit\": 1,
  \"offset\": 0
}" localhost:8082 search.SearchService/Search

echo ""
echo "======================================"
echo "CONCURRENT UPDATES (Conflict Test)"
echo "======================================"
echo ""

echo "Step 3a: Update from Node 1 - Content: 'IMPORTANT UPDATE FROM NODE 1'"
grpcurl -plaintext -d "{
  \"id\": \"${DOC_ID}\",
  \"name\": \"Concurrent Test Document\",
  \"content\": \"IMPORTANT UPDATE FROM NODE 1: This document was modified on node 1 at the same time as node 2\",
  \"url\": \"http://test.com/concurrent\",
  \"tags\": [\"initial\", \"test\", \"node1-update\"]
}" localhost:8081 search.SearchService/Index &

# Give it a tiny delay to start, then fire the second one
sleep 0.1

echo "Step 3b: Update from Node 2 - Content: 'CRITICAL UPDATE FROM NODE 2' (CONCURRENT!)"
grpcurl -plaintext -d "{
  \"id\": \"${DOC_ID}\",
  \"name\": \"Concurrent Test Document\",
  \"content\": \"CRITICAL UPDATE FROM NODE 2: This document was modified on node 2 at the same time as node 1\",
  \"url\": \"http://test.com/concurrent\",
  \"tags\": [\"initial\", \"test\", \"node2-update\"]
}" localhost:8082 search.SearchService/Index &

# Wait for both updates to complete
wait

echo ""
echo "Waiting 3 seconds for replication and convergence..."
sleep 3

echo ""
echo "======================================"
echo "FINAL STATE CHECK"
echo "======================================"
echo ""

echo "Step 4a: Check final state on Node 1"
grpcurl -plaintext -d "{
  \"query\": \"${DOC_ID}\",
  \"limit\": 1,
  \"offset\": 0
}" localhost:8081 search.SearchService/Search

echo ""
echo "Step 4b: Check final state on Node 2"
grpcurl -plaintext -d "{
  \"query\": \"${DOC_ID}\",
  \"limit\": 1,
  \"offset\": 0
}" localhost:8082 search.SearchService/Search

echo ""
echo "Step 4c: Check final state on Node 3 (port 8083)"
grpcurl -plaintext -d "{
  \"query\": \"${DOC_ID}\",
  \"limit\": 1,
  \"offset\": 0
}" localhost:8083 search.SearchService/Search

echo ""
echo "======================================"
echo "TEST COMPLETE"
echo "======================================"