# Getting Started with Kenno

## What is Kenno?

Kenno is a smart project discovery and management tool that automatically finds your Git repositories and provides fast access to them through a unified command-line interface.

## Quick Start

### Installation

#### Prerequisites
```bash
# Install SQLite3 (required dependency)
sudo apt-get install sqlite3
# or on macOS: brew install sqlite3
```

#### Quick Install
```bash
# Clone and install kenno
git clone <repository>
cd kenno
make install
```

This will automatically:
- Build kenno from source
- Install to `~/.local/bin/kenno` (user location)
- Set proper permissions
- Provide PATH configuration guidance

#### Alternative Installation Methods

**User Installation (Recommended)**
```bash
make install-user
# Creates ~/.local/bin if needed
# Installs to user directory (no sudo required)
```

**System Installation**
```bash
make install
# Tries user location first, falls back to system
# May require sudo for system-wide installation
```

**Manual Installation**
```bash
make build
cp kenno ~/.local/bin/
chmod +x ~/.local/bin/kenno
```

#### PATH Configuration

If `~/.local/bin` is not in your PATH, add this to your shell profile:

**Bash** (`~/.bashrc` or `~/.bash_profile`)
```bash
export PATH="$HOME/.local/bin:$PATH"
```

**Zsh** (`~/.zshrc`)
```bash
export PATH="$HOME/.local/bin:$PATH"
```

**Fish** (`~/.config/fish/config.fish`)
```fish
set -gx PATH $HOME/.local/bin $PATH
```

### First Run

```bash
# Discover your projects automatically
kenno projects

# This will:
# 1. Scan common directories for Git repositories
# 2. Generate a config stub if needed
# 3. Show all your projects
# 4. Provide helpful feedback about discovery
```

#### Verification

```bash
# Check installation
kenno version

# See available commands
kenno help

# Test project discovery
kenno projects --format simple
```

### Example Output

```
~/code/project1
~/code/project2
~/projects/my-app
~/projects/website

kenno: Auto-discovered 2 project directories
kenno: Generated config stub at ~/.config/kenno/config.yaml
kenno: Edit the config to customize directory scanning
```

## Basic Commands

### List Projects
```bash
kenno projects                    # List all projects
kenno projects --format simple   # Simple format (one per line)
kenno projects --format json     # JSON output
```

### List Directories
```bash
kenno dirs                        # List frequently accessed directories
kenno dirs --verbose             # Show frecency scores
kenno dirs --demo                # Demonstrate frecency algorithm
kenno dirs --refresh             # Force refresh with current processes
```

### Search Projects
kenno leaves searching to your picker:
```bash
cd "$(kenno projects --format simple | fzf --query api)"
```

### Refresh Cache
```bash
kenno projects --refresh         # Force refresh of project discovery
kenno dirs --refresh             # Force refresh of directory tracking
```

### Crontab Automation
```bash
kenno --crontab                  # Generate ideal crontab configuration
# Copy the output to your crontab: crontab -e
```

### Version Information
```bash
kenno version                     # Show basic version info
kenno version --verbose           # Show detailed build information
```

### GitHub Repository Sync
```bash
kenno sync --dry-run             # Test what would be synced
kenno sync --type full           # Sync all repositories (initial setup)
kenno sync --type incremental    # Sync only stale repositories (daily)
```

## Troubleshooting

### Installation Issues

**Command not found**
```bash
# Check if kenno is installed
which kenno

# If not found, check PATH
echo $PATH | grep -q ".local/bin" || echo "~/.local/bin not in PATH"

# Add to PATH if needed
export PATH="$HOME/.local/bin:$PATH"
```

**Permission denied**
```bash
# Check permissions
ls -la ~/.local/bin/kenno

# Fix permissions if needed
chmod +x ~/.local/bin/kenno
```

**SQLite not found**
```bash
# Install SQLite3
sudo apt-get install sqlite3  # Ubuntu/Debian
brew install sqlite3          # macOS
```

### First Run Issues

**No projects found**
```bash
# Check if directories exist
ls -la ~/projects ~/code ~/dev

# Force refresh discovery
kenno projects --refresh
```

**Config generation issues**
```bash
# Check config directory
ls -la ~/.config/kenno/

# Manually create if needed
mkdir -p ~/.config/kenno
```

## Next Steps

- [Learn about configuration](../how-to-guides/configuration.md)
- [Command reference](../reference/commands.md)
- [Understand the architecture](../architecture.md)