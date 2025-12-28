#!/bin/bash
set -e

echo "=== Testing Mock Provider Workflow ==="
echo ""

echo "1. Apply infrastructure..."
./multicloud apply infrastructure-test.yaml
echo ""

echo "2. Apply again (should create same resources)..."
./multicloud apply infrastructure-test.yaml
echo ""

echo "3. Destroy infrastructure..."
./multicloud destroy
echo ""

echo "✓ All tests passed!"
