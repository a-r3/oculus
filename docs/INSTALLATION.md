# Oculus Installation Guide

## Installation from Release Tarball

### Prerequisites

- Linux OS (amd64 or arm64)
- No dependencies required (statically compiled Go binary)

### Download

Download the latest release tarball from the releases page:

```bash
# Example for version v0.1.0
wget https://github.com/$ORG/oculus/releases/download/v0.1.0/oculus_v0.1.0_linux_amd64.tar.gz
wget https://github.com/$ORG/oculus/releases/download/v0.1.0/oculus_v0.1.0_linux_amd64.tar.gz.sha256
```

### Verify Checksum

```bash
sha256sum -c oculus_v0.1.0_linux_amd64.tar.gz.sha256
```

Expected output:
```
oculus_v0.1.0_linux_amd64.tar.gz: OK
```

### Extract

```bash
tar -xzf oculus_v0.1.0_linux_amd64.tar.gz
```

### Install

#### Option 1: Local User Install

```bash
mkdir -p ~/.local/bin
mv oculus_v0.1.0_linux_amd64 ~/.local/bin/oculus
chmod +x ~/.local/bin/oculus

# Add to PATH if not already (add to ~/.bashrc or ~/.zshrc)
export PATH="$HOME/.local/bin:$PATH"
```

#### Option 2: System-Wide Install (requires sudo)

```bash
sudo mv oculus_v0.1.0_linux_amd64 /usr/local/bin/oculus
sudo chmod +x /usr/local/bin/oculus
```

### Verify Installation

```bash
oculus --version
```

Expected output:
```
oculus version v0.1.0
```

---

## Quick Start

### Initialize Workspace

```bash
oculus init
```

This creates `.oculus/` directory and `oculus.yml` config file.

### Index Repository

```bash
oculus index
```

This builds the Knowledge Graph for the current repository.

### Query Dependencies

```bash
# Show dependencies of a symbol
oculus query deps <symbol>

# Show reverse dependencies (who depends on this symbol)
oculus query rdeps <symbol>
```

### View TUI

```bash
oculus view
```

Launches the Terminal User Interface for interactive Knowledge Graph exploration.

---

## Configuration

Edit `oculus.yml` to configure:

- Indexing paths and exclusions
- KG storage location
- Language parsers
- Policy profiles

See [OPERATING_RULES.md](file:///home/oem/Documents/Projects/Docs/Oculus/docs/OPERATING_RULES.md) for detailed configuration options.

---

## Uninstallation

### Remove Binary

```bash
# Local install
rm ~/.local/bin/oculus

# System-wide install
sudo rm /usr/local/bin/oculus
```

### Remove Workspace Data (optional)

```bash
rm -rf .oculus/
```

---

## Troubleshooting

### Permission Denied

If you get "permission denied" when running `oculus`:

```bash
chmod +x /path/to/oculus
```

### Command Not Found

Ensure the installation directory is in your `PATH`:

```bash
echo $PATH
```

If `~/.local/bin` is not in PATH, add to `~/.bashrc` or `~/.zshrc`:

```bash
export PATH="$HOME/.local/bin:$PATH"
source ~/.bashrc  # or source ~/.zshrc
```

---

## Support

For issues and questions:
- GitHub Issues: https://github.com/$ORG/oculus/issues
- Documentation: https://github.com/$ORG/oculus/tree/main/docs
