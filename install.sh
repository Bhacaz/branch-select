#!/bin/bash
# Installation script for branch-select

set -e

echo "Installing branch-select..."
echo ""

# Build the binary
echo "Building binary..."
make build

# Install to ~/.local/bin
echo ""
echo "Installing to ~/.local/bin..."
mkdir -p ~/.local/bin
cp branch-select ~/.local/bin/
chmod +x ~/.local/bin/branch-select

echo ""
echo "✓ Installation complete!"
echo ""
echo "branch-select has been installed to ~/.local/bin/branch-select"
echo ""
echo "Next steps:"
echo "1. Make sure ~/.local/bin is in your PATH"
echo "   Add this to your ~/.bashrc or ~/.zshrc:"
echo "   export PATH=\"\$HOME/.local/bin:\$PATH\""
echo ""
echo "2. (Optional) Add a git alias to your ~/.gitconfig:"
echo "   [alias]"
echo "       bs = !branch-select"
echo ""
echo "3. Run 'branch-select' or 'git bs' from any git repository"
