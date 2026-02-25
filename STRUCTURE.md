# Project Structure

```
branch-select/
├── .github/
│   └── workflows/
│       ├── release.yml          # Builds Go binaries for all platforms on tag push
│       └── npm-publish.yml      # Publishes to NPM after GitHub release
├── bin/
│   └── branch-select.js         # Bun wrapper script to execute the binary
├── scripts/
│   └── postinstall.js           # Downloads correct binary for platform after npm install
├── main.go                      # Main Go application with Bubbletea TUI
├── go.mod                       # Go dependencies
├── go.sum                       # Go dependency checksums
├── package.json                 # NPM package configuration (uses Bun)
├── mise.toml                    # Tool version management (Go + Bun)
├── .mise.toml.example           # Example mise configuration
├── Makefile                     # Build automation (make build, make install, etc)
├── install.sh                   # Local installation script
├── verify-setup.sh              # Setup verification script
├── .gitignore                   # Git ignore patterns
├── .npmignore                   # NPM ignore patterns
├── README.md                    # Main documentation
├── PUBLISHING.md                # Release and publishing guide
└── LICENSE                      # MIT License
```

## Key Components

### Go Application (main.go)
- Interactive TUI using Bubbletea
- Git branch fetching with metadata
- Fuzzy search with sahilm/fuzzy
- Git log preview
- Branch checkout functionality

### NPM Distribution
- **postinstall.js**: Downloads platform-specific binary from GitHub releases
- **branch-select.js**: Wrapper that executes the downloaded binary
- Supports: macOS (Intel/ARM64), Linux (x64/ARM64)

### Build System
- **Makefile**: Build commands (build, install, clean, etc)
- **GitHub Actions**: 
  - Automatic binary builds on tag push
  - Automatic NPM publish after release

### Tool Management
- **mise**: Manages Go and Bun versions
- **mise.toml**: Specifies tool versions

## Installation Methods

### For Users

1. **NPM/Bun (Recommended)**:
   ```bash
   bun install -g branch-select
   ```

2. **Direct Binary Download**:
   Download from GitHub releases

3. **Build from Source**:
   ```bash
   make build
   make install
   ```

### For Developers

```bash
# Setup
git clone https://github.com/Bhacaz/branch-select.git
cd branch-select
mise install          # Install Go + Bun
./verify-setup.sh     # Verify setup

# Build
make build

# Test locally
./branch-select

# Test NPM package
bun pack
bun install -g ./branch-select-1.0.0.tgz
```

## Release Workflow

1. Update `package.json` version
2. Commit and push changes
3. Create and push git tag: `git tag v1.0.0 && git push origin v1.0.0`
4. GitHub Actions automatically:
   - Builds binaries for all platforms
   - Creates GitHub release
   - Publishes to NPM
5. Users can install: `bun install -g branch-select`

## Features

- ✅ Zero dependencies (single binary)
- ✅ Fuzzy search
- ✅ Git log preview
- ✅ Keyboard navigation (arrow keys)
- ✅ Branch sorting by commit date
- ✅ Current branch highlighting
- ✅ Cross-platform (Linux, macOS)
- ✅ Easy NPM distribution
- ✅ Version management with mise
