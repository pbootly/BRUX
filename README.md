# BRUX
**B**uilds, **R**esolves, **U**npacks, and e**X**ecutes SlackBuild package dependencies

## Overview

BRUX is a modern command-line package management tool designed specifically for SlackBuilds.org. Built with Go and following Service-Oriented Architecture (SOA) principles, BRUX automates the complete package lifecycle: dependency resolution, source retrieval, compilation, and installation of SlackBuild packages.

## Features

- **🔍 Smart Dependency Resolution** – Automatically resolves complex dependency chains with cycle detection
- **🏗️ SlackBuild Integration**
    - Seamlessly fetch and process SlackBuild scripts from configured repositories
    - Validate package metadata and source URLs for integrity
    - Support for multiple SlackBuild repositories
- **⚡ Automated Build Pipeline** – One-command package compilation and installation
- **🔄 Recursive Processing** – Intelligently handles nested dependencies with parallel builds
- **🛡️ Safe Operations** – Isolated build environments prevent system contamination
- **📦 Repository Management** – Add, sync, and manage multiple SlackBuild repositories
- **🔧 Configurable** – Extensive configuration options for build environments and dependencies

## Architecture

BRUX follows Service-Oriented Architecture (SOA) principles with clean separation of concerns:

```
├── cmd/brux/              # Application entry point
├── internal/
│   ├── config/            # Configuration management
│   ├── domain/            # Business entities and models
│   ├── repository/        # Data access layer
│   └── service/           # Business logic layer
└── pkg/                   # Public API packages
    ├── slackbuild/        # SlackBuild processing utilities
    ├── dependency/        # Dependency resolution algorithms
    └── builder/           # Build execution engine
```

## Installation

### Prerequisites
- Go 1.21 or later
- Git (for repository management)
- Standard SlackBuild build tools (make, gcc, etc.)

### Build from Source

```bash
git clone https://github.com/pbootly/brux.git
cd brux
go build -o brux cmd/brux/main.go
sudo mv brux /usr/local/bin/
```

## Usage

### Basic Commands

```bash
# Install a package and its dependencies
brux install vim

# Build a package from SlackBuild
brux build firefox

# Resolve and display dependencies
brux resolve gcc

# Search for packages
brux search editor
```

### Advanced Usage

```bash
# Use verbose output
brux -verbose install package-name

# Use custom configuration
brux -config /path/to/config.json install package-name
```

### Configuration

BRUX can be configured using a JSON configuration file. Default locations:
- `$HOME/.config/brux/config.json`

Example configuration:

```json
{
  "verbose": false,
  "work_dir": "$HOME/.local/share/brux",
  "cache_dir": "$HOME/.cache/brux",
  "max_parallel": 4,
  "repositories": [
    {
      "name": "slackbuilds",
      "url": "https://github.com/SlackBuildsOrg/slackbuilds.git",
      "branch": "master",
      "enabled": true
    }
  ],
  "build": {
    "architecture": "x86_64",
    "jobs": 4,
    "clean_after_build": true,
    "timeout_minutes": 60
  },
  "dependency": {
    "auto_install": true,
    "skip_optional": false,
    "max_depth": 10
  }
}
```

## Development

### Project Structure

The project follows SOA principles with clear separation of concerns:

- **`cmd/brux/`** - Main application entry point and CLI interface
- **`internal/config/`** - Configuration management and validation
- **`internal/domain/`** - Core business entities (Package, BuildInfo, Repository)
- **`internal/service/`** - Business logic layer with service interfaces
- **`internal/repository/`** - Data access layer and storage abstractions
- **`pkg/`** - Public API packages for external use

### Building and Testing

```bash
# Build the application
go build -o brux cmd/brux/main.go

# Run tests
go test ./...

# Run with race detection
go run -race cmd/brux/main.go

# Build for multiple platforms
GOOS=linux GOARCH=amd64 go build -o brux-linux-amd64 cmd/brux/main.go
```

## Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## License

This project is licensed under the GNU General Public License v2.0 - see the [LICENSE](LICENSE) file for details.

## Acknowledgments

- [SlackBuilds.org](https://slackbuilds.org/) for providing the SlackBuild repository
- The Slackware community for their continued support and contributions
sudo mv brux /usr/local/bin/
