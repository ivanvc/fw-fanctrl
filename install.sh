#!/bin/bash
set -euo pipefail

# fw-fanctrl installer
#
# Remote install (downloads latest release):
#   curl -fsSL https://raw.githubusercontent.com/ivanvc/fw-fanctrl/main/install.sh | sudo bash
#
# Local install (builds from source):
#   sudo ./install.sh --local
#
# Options:
#   --local        Build and install from the current directory (requires Go)
#   --uninstall    Remove fw-fanctrl and its services

REPO="ivanvc/fw-fanctrl"
BINARY_NAME="fw-fanctrl"
INSTALL_DIR="/usr/local/bin"
SYSTEMD_DIR="/etc/systemd/system"
CONFIG_DIR="/etc/fw-fanctrl"

RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m'

info()  { echo -e "${GREEN}[INFO]${NC} $*"; }
warn()  { echo -e "${YELLOW}[WARN]${NC} $*"; }
error() { echo -e "${RED}[ERROR]${NC} $*" >&2; exit 1; }

fetch() {
    if command -v curl &>/dev/null; then
        curl -fsSL "$1"
    elif command -v wget &>/dev/null; then
        wget -qO- "$1"
    else
        error "Neither curl nor wget found. Please install one."
    fi
}

download() {
    if command -v curl &>/dev/null; then
        curl -fsSL -o "$2" "$1"
    else
        wget -qO "$2" "$1"
    fi
}

uninstall() {
    info "Stopping services..."
    systemctl disable --now fw-fanctrl.service 2>/dev/null || true
    systemctl disable fw-fanctrl-suspend.service 2>/dev/null || true

    info "Restoring automatic fan control..."
    framework_tool --autofanctrl 2>/dev/null || true

    info "Removing files..."
    rm -f "${INSTALL_DIR}/${BINARY_NAME}"
    rm -f "${SYSTEMD_DIR}/fw-fanctrl.service"
    rm -f "${SYSTEMD_DIR}/fw-fanctrl-suspend.service"
    rm -rf /run/fw-fanctrl

    systemctl daemon-reload

    info "Uninstalled. Configuration preserved at ${CONFIG_DIR}/config.json"
}

install_local() {
    info "Building from source..."

    # Detect the script's directory (handles being called from anywhere)
    SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

    if [ ! -f "${SCRIPT_DIR}/go.mod" ]; then
        error "go.mod not found in ${SCRIPT_DIR}. Run this from the project root."
    fi

    if ! command -v go &>/dev/null; then
        error "Go is not installed. Install it from https://go.dev/dl/"
    fi

    # Build
    CGO_ENABLED=0 go build -o "${SCRIPT_DIR}/${BINARY_NAME}" "${SCRIPT_DIR}"

    # Install binary
    info "Installing binary..."
    install -Dm755 "${SCRIPT_DIR}/${BINARY_NAME}" "${INSTALL_DIR}/${BINARY_NAME}"
    rm -f "${SCRIPT_DIR}/${BINARY_NAME}"

    # Install systemd services
    info "Installing systemd services..."
    install -Dm644 "${SCRIPT_DIR}/services/fw-fanctrl.service" "${SYSTEMD_DIR}/fw-fanctrl.service"
    install -Dm644 "${SCRIPT_DIR}/services/fw-fanctrl-suspend.service" "${SYSTEMD_DIR}/fw-fanctrl-suspend.service"

    # Install default config (don't overwrite existing)
    mkdir -p "$CONFIG_DIR"
    if [ ! -f "${CONFIG_DIR}/config.json" ]; then
        info "Installing default configuration..."
        install -Dm644 "${SCRIPT_DIR}/internal/resources/config.json" "${CONFIG_DIR}/config.json"
    else
        warn "Configuration already exists at ${CONFIG_DIR}/config.json, keeping existing."
    fi

    enable_services
}

install_remote() {
    # Detect architecture
    ARCH=$(uname -m)
    case "$ARCH" in
        x86_64)  GOARCH="amd64" ;;
        aarch64) GOARCH="arm64" ;;
        *)       error "Unsupported architecture: $ARCH" ;;
    esac

    OS=$(uname -s | tr '[:upper:]' '[:lower:]')
    if [ "$OS" != "linux" ]; then
        error "Unsupported OS: $OS (only Linux is supported)"
    fi

    # Determine latest release tag
    info "Fetching latest release..."
    LATEST=$(fetch "https://api.github.com/repos/${REPO}/releases/latest" | grep '"tag_name"' | sed -E 's/.*"([^"]+)".*/\1/')

    if [ -z "$LATEST" ]; then
        error "Could not determine latest release. Check https://github.com/${REPO}/releases"
    fi

    info "Installing fw-fanctrl ${LATEST} (${OS}/${GOARCH})..."

    # Download and extract release tarball
    ARCHIVE_NAME="${BINARY_NAME}_${LATEST#v}_${OS}_${GOARCH}.tar.gz"
    DOWNLOAD_URL="https://github.com/${REPO}/releases/download/${LATEST}/${ARCHIVE_NAME}"

    TEMP_DIR=$(mktemp -d)
    trap 'rm -rf "$TEMP_DIR"' EXIT

    info "Downloading ${ARCHIVE_NAME}..."
    download "$DOWNLOAD_URL" "${TEMP_DIR}/release.tar.gz"
    tar -xzf "${TEMP_DIR}/release.tar.gz" -C "${TEMP_DIR}"

    # Install binary
    info "Installing binary..."
    install -Dm755 "${TEMP_DIR}/${BINARY_NAME}" "${INSTALL_DIR}/${BINARY_NAME}"

    # Install systemd services
    info "Installing systemd services..."
    install -Dm644 "${TEMP_DIR}/services/fw-fanctrl.service" "${SYSTEMD_DIR}/fw-fanctrl.service"
    install -Dm644 "${TEMP_DIR}/services/fw-fanctrl-suspend.service" "${SYSTEMD_DIR}/fw-fanctrl-suspend.service"

    # Install default config (don't overwrite existing)
    mkdir -p "$CONFIG_DIR"
    if [ ! -f "${CONFIG_DIR}/config.json" ]; then
        info "Installing default configuration..."
        install -Dm644 "${TEMP_DIR}/internal/resources/config.json" "${CONFIG_DIR}/config.json"
    else
        warn "Configuration already exists at ${CONFIG_DIR}/config.json, keeping existing."
    fi

    enable_services
}

enable_services() {
    # Check for framework_tool
    if ! command -v framework_tool &>/dev/null; then
        warn ""
        warn "framework_tool not found in PATH!"
        warn "Install it from: https://github.com/FrameworkComputer/framework-tool/releases"
        warn "The daemon will not start without it."
        warn ""
    fi

    # Enable and start services
    info "Enabling and starting services..."
    systemctl daemon-reload
    systemctl enable --now fw-fanctrl.service
    systemctl enable fw-fanctrl-suspend.service

    echo ""
    info "Done! fw-fanctrl is running."
    echo ""
    echo "  fw-fanctrl print          # show status"
    echo "  fw-fanctrl print list     # list strategies"
    echo "  fw-fanctrl use <strategy> # switch strategy"
    echo "  systemctl status fw-fanctrl"
    echo ""
}

# --- Main ---

if [ "$(id -u)" -ne 0 ]; then
    error "This script must be run as root. Try: sudo ./install.sh --local"
fi

case "${1:-}" in
    --uninstall)
        uninstall
        ;;
    --local)
        install_local
        ;;
    *)
        install_remote
        ;;
esac
