# AGENTS.md - vmcli Development Guidelines

This document provides essential guidelines for AI agents working on the vmcli codebase.

## 📋 Build, Lint, and Test Commands

### Build
```bash
go build -o bin/vmcli ./cmd/vmcli
```

### Test
```bash
# Run all tests
go test ./...

# Run tests with verbose output and race detection
go test -v -race ./...

# Run tests for a specific package
go test ./pkg/vm

# Run a single test function
go test -run TestCreateInstance ./pkg/vm
go test -run TestLaunchCommand ./cmd/vmcli

# Run tests with coverage
go test -cover ./...
```

### Lint
```bash
# Format code
gofmt -w .

# Check formatting
gofmt -l .

# Static analysis
go vet ./...

# Security check
gosec ./...
```

### Dependencies
```bash
go mod download
go mod tidy
go mod verify
```

## 🎨 Code Style Guidelines

### Import Organization
```go
import (
    // Standard library (alphabetical)
    "encoding/json"
    "fmt"
    "os"

    // Third-party (alphabetical)
    "github.com/spf13/cobra"
    "github.com/stretchr/testify/assert"

    // Local imports (full module path)
    "github.com/user/vmcli/internal/config"
    "github.com/user/vmcli/pkg/vm"
)
```

### Naming Conventions
- Exported functions/types: `PascalCase` (e.g., `CreateInstance`, `LaunchOptions`)
- Private functions/variables: `camelCase` (e.g., `saveInstance`, `instanceName`)
- Test functions: `TestPascalCase` (e.g., `TestCreateInstance`)
- Constants: `PascalCase` with descriptive prefix (e.g., `StateCreating`, `ResizeStateInProgress`)
- JSON tags: `snake_case` (e.g., `json:"instance_name"`)

### Error Handling
```go
// ✅ Return errors with wrapping
func CreateInstance(opts LaunchOptions) (*Instance, error) {
    if err := validateOptions(opts); err != nil {
        return nil, fmt.Errorf("invalid options: %w", err)
    }
    return inst, nil
}

// CLI commands can use log.Fatal for user-facing errors
func runLaunch(cmd *cobra.Command, args []string) {
    if err := validateArgs(args); err != nil {
        log.Fatal(err)
    }
}
```

### Testing
```go
func TestCreateInstance(t *testing.T) {
    // Setup isolated environment
    tempDir := t.TempDir()
    defer os.Setenv("HOME", tempDir)

    // Test data
    opts := LaunchOptions{Name: "test-vm"}

    // Execute and assert
    inst, err := CreateInstance(opts)
    assert.NoError(t, err)
    assert.Equal(t, "test-vm", inst.Name)
}

// Use t.Skip for missing dependencies
func TestSomething(t *testing.T) {
    if !hasRequiredDependency() {
        t.Skip("libvirt not available")
    }
}
```

### File Permissions
- Metadata files: `0600` (owner read/write only)
- Config directories: `0755` (owner rwx, others rx)
- Use `url.PathEscape()` for safe filenames

### JSON Handling
```go
// Standard JSON output
json.MarshalIndent(data, "", "  ")

// Config files with comments (hujson)
ast, _ := hujson.Parse(data)
ast.Standardize()
json.Unmarshal(ast.Pack(), &inst)
```

### Logging
```go
import "log/slog"

slog.Info("operation completed", "instance", name)
slog.Error("operation failed", "error", err, "instance", name)
```

### CLI Patterns
```go
var startCmd = &cobra.Command{
    Use:   "start <name>",
    Short: "Start a VM instance",
    Args:  cobra.ExactArgs(1),
    Run: func(cmd *cobra.Command, args []string) {
        name := args[0]
        // Implementation
    },
}
```

## 🚀 Development Workflow

1. Write failing tests first
2. Implement minimal code to pass tests
3. Run full test suite: `go test ./...`
4. Run quality checks: `go fmt ./... && go vet ./...`

## 🛠️ Quality Gate

After every code modification:
```bash
go build -o bin/vmcli ./cmd/vmcli
go test ./...
go vet ./...
gofmt -l .
```
