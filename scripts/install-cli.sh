#!/bin/bash

set -e

# WRDL CLI Installation Script
# This script installs the WRDL CLI from a subdirectory of the GitHub repo

REPO="matheus/wrdl"
CLI_DIR="cli"
BINARY_NAME="wrdl"
INSTALL_DIR="/usr/local/bin"

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Function to print colored output
print_status() {
    echo -e "${GREEN}[INFO]${NC} $1"
}

print_warning() {
    echo -e "${YELLOW}[WARN]${NC} $1"
}

print_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# Detect OS and architecture
OS=$(uname -s | tr '[:upper:]' '[:lower:]')
ARCH=$(uname -m)

case $ARCH in
    x86_64)
        ARCH="amd64"
        ;;
    arm64|aarch64)
        ARCH="arm64"
        ;;
    armv7l)
        ARCH="arm"
        ;;
    *)
        print_error "Unsupported architecture: $ARCH"
        exit 1
        ;;
esac

print_status "Detected OS: $OS, Architecture: $ARCH"

# Check if Go is installed (for building from source)
if command -v go >/dev/null 2>&1; then
    print_status "Go is installed, building from source..."

    # Create temporary directory
    TEMP_DIR=$(mktemp -d)
    cd "$TEMP_DIR"

    # Clone the repository
    print_status "Cloning repository..."
    git clone "https://github.com/$REPO.git" .

    # Navigate to CLI directory
    cd "$CLI_DIR"

    # Build the binary
    print_status "Building CLI binary..."
    go build -ldflags="-w -s" -o "$BINARY_NAME" ./main.go

    # Install the binary
    print_status "Installing binary to $INSTALL_DIR..."

    # Check if we have permission to write to install directory
    if [ -w "$INSTALL_DIR" ]; then
        mv "$BINARY_NAME" "$INSTALL_DIR/"
    else
        print_status "Need sudo privileges to install to $INSTALL_DIR"
        sudo mv "$BINARY_NAME" "$INSTALL_DIR/"
    fi

    # Make it executable
    sudo chmod +x "$INSTALL_DIR/$BINARY_NAME"

    # Clean up
    cd /
    rm -rf "$TEMP_DIR"

    print_status "WRDL CLI installed successfully!"
    print_status "Run 'wrdl --help' to get started."

else
    print_error "Go is not installed. Please install Go first or download a pre-built binary."
    print_status "Go installation instructions: https://golang.org/doc/install"
    exit 1
fi

# Verify installation
if command -v "$BINARY_NAME" >/dev/null 2>&1; then
    print_status "Installation verified successfully!"
    "$BINARY_NAME" --version 2>/dev/null || echo "Version information not available"
else
    print_error "Installation failed. Binary not found in PATH."
    print_warning "You may need to add $INSTALL_DIR to your PATH"
    exit 1
fi
