#!/bin/bash
# Verification script to check setup

echo "🔍 Verifying branch-select setup..."
echo ""

# Check mise
if ! command -v mise &> /dev/null; then
    echo "❌ mise is not installed"
    echo "   Install: curl https://mise.run | sh"
    exit 1
else
    echo "✓ mise is installed"
fi

# Check Go
if ! command -v go &> /dev/null; then
    echo "❌ Go is not available"
    echo "   Run: mise install go"
    exit 1
else
    echo "✓ Go is installed ($(go version))"
fi

# Check Bun
if ! command -v bun &> /dev/null; then
    echo "❌ Bun is not available"
    echo "   Run: mise install bun"
    exit 1
else
    echo "✓ Bun is installed ($(bun --version))"
fi

# Check if in git repo
if ! git rev-parse --git-dir > /dev/null 2>&1; then
    echo "❌ Not in a git repository"
    exit 1
else
    echo "✓ In a git repository"
fi

echo ""
echo "✅ All checks passed! You're ready to:"
echo "   - Build: make build"
echo "   - Test: ./branch-select"
echo "   - Pack NPM: bun pack"
