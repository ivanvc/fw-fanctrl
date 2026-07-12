# fw-fanctrl

A fan control daemon for Framework laptops. Reads CPU temperature and adjusts fan speed according to configurable strategies (speed curves with moving average smoothing).

This is a Go rewrite of [TamTamHero/fw-fanctrl](https://github.com/TamtamHero/fw-fanctrl), producing a single statically-linked binary with no runtime dependencies.

## Requirements

- A Framework laptop
- `framework_tool` binary installed (see [framework-tool releases](https://github.com/FrameworkComputer/framework-tool/releases))
- Linux with systemd

## Installation

### One-liner (recommended)

```bash
curl -fsSL https://raw.githubusercontent.com/ivanvc/fw-fanctrl/main/install.sh | sudo bash
```

This downloads the latest release, installs the binary, systemd services, and default config, then starts the daemon.

### From source

```bash
git clone https://github.com/ivanvc/fw-fanctrl.git
cd fw-fanctrl
sudo make install
sudo systemctl daemon-reload
sudo systemctl enable --now fw-fanctrl.service
sudo systemctl enable fw-fanctrl-suspend.service
```

## Uninstall

```bash
curl -fsSL https://raw.githubusercontent.com/ivanvc/fw-fanctrl/main/install.sh | sudo bash -s -- --uninstall
```

Or manually:
```bash
sudo systemctl disable --now fw-fanctrl.service fw-fanctrl-suspend.service
sudo make uninstall
```

## Usage

The daemon runs automatically via systemd. To interact with it:

```bash
# Show current status
fw-fanctrl print

# List available strategies
fw-fanctrl print list

# Switch strategy
fw-fanctrl use <strategy>

# Reset to default
fw-fanctrl reset

# Pause fan control (hardware takes over)
fw-fanctrl pause

# Resume
fw-fanctrl resume

# Reload configuration from disk
fw-fanctrl reload

# Replace configuration at runtime
fw-fanctrl set_config '<json>'
```

### Output format

Add `--output-format JSON` for machine-readable output:

```bash
fw-fanctrl --output-format JSON print
```

## Configuration

Configuration lives at `/etc/fw-fanctrl/config.json`. If no config file exists, the daemon creates one from the built-in default on first start.

### Presets

Two example configs are included in the `configs/` directory:

| File | Strategies | Description |
|------|-----------|-------------|
| `configs/default.json` | silent, quiet, balanced, performance, max-cooling | New self-descriptive names (installed by default) |
| `configs/legacy.json` | laziest, lazy, medium, agile, very-agile, deaf, aeolus | Original names from the Python version |

**Migrating from the Python version:** Your existing `/etc/fw-fanctrl/config.json` works as-is. The strategy names are user-defined and the schema is unchanged. If you removed it and want the original names back:

```bash
sudo cp configs/legacy.json /etc/fw-fanctrl/config.json
sudo systemctl restart fw-fanctrl
```

### Strategy parameters

Each strategy defines:
- `fanSpeedUpdateFrequency`: seconds between fan speed updates (default: 5)
- `movingAverageInterval`: window size for temperature smoothing (default: 20)
- `speedCurve`: list of `{temp, speed}` points for linear interpolation

## Building from source

Requires Go 1.26+:

```bash
make build
# or directly:
CGO_ENABLED=0 go build -o fw-fanctrl .
```

## License

MIT. See [LICENSE](LICENSE).

This project is based on [TamTamHero/fw-fanctrl](https://github.com/TamtamHero/fw-fanctrl) (BSD 3-Clause). Refer to [NOTICE](NOTICE).
