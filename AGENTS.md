# AGENTS.md - vmcli Development Guidelines

This document provides guidelines for AI agents (like yourself) working on the vmcli codebase. It covers build/test commands, code style, conventions, and development workflows.

## 📋 Build, Lint, and Test Commands

### Building
```bash
# Build the main binary
go build -o bin/vmcli ./cmd/vmcli

# Build for specific platforms
GOOS=linux GOARCH=amd64 go build -o bin/vmcli-linux ./cmd/vmcli
GOOS=darwin GOARCH=amd64 go build -o bin/vmcli-mac ./cmd/vmcli

# Clean build artifacts
go clean
rm -rf bin/
```

### Testing
```bash
# Run all tests
go test ./...

# Run tests with verbose output and race detection
go test -v -race ./...

# Run tests for a specific package
go test ./pkg/vm
go test ./cmd/vmcli
go test ./internal/config

# Run a single test function
go test -run TestCreateInstance ./pkg/vm
go test -run TestLaunchCommand ./cmd/vmcli

# Run tests with coverage
go test -cover ./...
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out

# Run tests with benchmark
go test -bench=. ./pkg/vm
```

### Linting and Code Quality
```bash
# Format code (gofmt)
gofmt -w .

# Check formatting (gofmt)
gofmt -l .

# Vet code (static analysis)
go vet ./...

# Check for security issues
gosec ./...

# Run all checks together
go fmt ./... && go vet ./... && go test ./...
```

### Dependencies
```bash
# Download dependencies
go mod download

# Tidy dependencies
go mod tidy

# Update dependencies
go get -u ./...
go mod tidy

# Verify dependencies
go mod verify
```

## 🎨 Code Style Guidelines

### Project Structure
```
vmcli/
├── cmd/vmcli/           # CLI commands (main package)
├── pkg/                 # Public packages
│   ├── vm/             # Core VM management
│   ├── virsh/          # Virsh command wrapper
│   └── cloudinit/      # Cloud-init functionality
├── internal/            # Private application code
│   ├── config/         # Configuration management
│   └── logger/         # Logging setup
├── tests/               # Integration tests
└── docs/                # Documentation
```

### Import Organization
```go
import (
    // Standard library imports (alphabetical)
    "encoding/json"
    "fmt"
    "os"
    "path/filepath"
    "strings"

    // Third-party imports (alphabetical)
    "github.com/spf13/cobra"
    "github.com/stretchr/testify/assert"
    "github.com/tailscale/hujson"

    // Local imports (grouped by path)
    "github.com/user/vmcli/internal/config"
    "github.com/user/vmcli/pkg/vm"
)
```

### Naming Conventions

#### Functions and Methods
- **Exported functions**: `PascalCase` (e.g., `CreateInstance`, `GetDiskInfo`)
- **Private functions**: `camelCase` (e.g., `saveInstance`, `loadInstance`)
- **Test functions**: `TestPascalCase` (e.g., `TestCreateInstance`)
- **Helper functions in tests**: `testHelperName` (e.g., `withMockVirsh`)

#### Variables and Constants
- **Exported constants**: `PascalCase` (e.g., `StateRunning`, `StateStopped`)
- **Private constants**: `camelCase` with `const` prefix if needed
- **Variables**: `camelCase` (e.g., `instanceName`, `diskPath`)
- **Struct fields**: `PascalCase` for exported, `camelCase` for private
- **JSON tags**: `snake_case` (e.g., `json:"instance_name"`)

#### Types
- **Structs**: `PascalCase` (e.g., `Instance`, `LaunchOptions`)
- **Interfaces**: `PascalCase` ending with `er` (e.g., `Validator`)
- **Type aliases**: `PascalCase`

### Error Handling

#### Return Errors
```go
// ✅ Good: Return errors for caller to handle
func CreateInstance(opts LaunchOptions) (*Instance, error) {
    if err := validateOptions(opts); err != nil {
        return nil, fmt.Errorf("invalid options: %w", err)
    }

    inst := &Instance{Name: opts.Name}
    if err := saveInstance(inst); err != nil {
        return nil, fmt.Errorf("failed to save instance %s: %w", opts.Name, err)
    }

    return inst, nil
}

// ❌ Bad: Log and exit in library functions
func CreateInstance(opts LaunchOptions) *Instance {
    if err := validateOptions(opts); err != nil {
        log.Fatal(err) // Don't do this in libraries
    }
    return &Instance{Name: opts.Name}
}
```

#### Error Wrapping
```go
// Use fmt.Errorf with %w for error wrapping
return fmt.Errorf("failed to create backup: %w", err)

// Use errors.Is/As for error checking
if errors.Is(err, os.ErrNotExist) {
    // Handle not found
}
```

#### CLI Error Handling
```go
// In CLI commands, log.Fatal is acceptable for user-facing errors
func runLaunch(cmd *cobra.Command, args []string) {
    if err := validateArgs(args); err != nil {
        log.Fatal(err)
    }
    // ...
}
```

### Testing Patterns

#### Test Structure
```go
func TestCreateInstance(t *testing.T) {
    // Setup
    tempDir := t.TempDir()
    oldHome := os.Getenv("HOME")
    os.Setenv("HOME", tempDir)
    defer os.Setenv("HOME", oldHome)

    // Test data
    opts := LaunchOptions{
        Name:  "test-vm",
        Image: "ubuntu:20.04",
    }

    // Execute
    inst, err := CreateInstance(opts)

    // Assert
    assert.NoError(t, err)
    assert.Equal(t, "test-vm", inst.Name)
    assert.Equal(t, StateCreated, inst.State)
}
```

#### Test Helpers
```go
// Use table-driven tests for multiple scenarios
func TestParseSize(t *testing.T) {
    tests := []struct {
        input    string
        expected int64
        hasError bool
    }{
        {"10G", 10 * 1024 * 1024 * 1024, false},
        {"512M", 512 * 1024 * 1024, false},
        {"1KB", 1024, false},
        {"invalid", 0, true},
    }

    for _, tt := range tests {
        result, err := ParseSize(tt.input)
        if tt.hasError {
            assert.Error(t, err)
        } else {
            assert.NoError(t, err)
            assert.Equal(t, tt.expected, result)
        }
    }
}
```

#### Mocking
```go
// Use function variables for mocking
var virshCommand = virsh.ExecuteCommand

// In tests, override the function
func TestStartInstance(t *testing.T) {
    // Save original
    originalCommand := virshCommand
    defer func() { virshCommand = originalCommand }()

    // Mock implementation
    virshCommand = func(args ...string) (string, error) {
        if args[0] == "start" && args[1] == "test-vm" {
            return "", nil
        }
        return "", fmt.Errorf("mock error")
    }

    err := StartInstance("test-vm")
    assert.NoError(t, err)
}
```

### File and Path Handling

#### Configuration Paths
```go
// Use config package for all paths
configDir := config.GetConfigDir()
instancesDir := config.GetInstancesDir()
imagesDir := config.GetImagesDir()

// Ensure directories exist before use
if err := config.EnsureConfigDir(); err != nil {
    return err
}
```

#### File Permissions
```go
// Instance metadata files: 0600 (owner read/write only)
os.WriteFile(filename, data, 0600)

// Config directories: 0755 (owner rwx, others rx)
os.MkdirAll(dirPath, 0755)
```

#### Safe Filenames
```go
// Use URL encoding for filesystem-safe names
safeName := url.PathEscape(instanceName)
filename := filepath.Join(dir, safeName+".json")

// Decode when reading
name, err := url.PathUnescape(baseName)
```

### JSON Handling

#### Standard JSON
```go
// Use json.MarshalIndent for readable output
data, err := json.MarshalIndent(inst, "", "  ")
if err != nil {
    return fmt.Errorf("failed to marshal: %w", err)
}
```

#### JSON with Comments (hujson)
```go
// Use hujson for configuration files that may have comments
ast, err := hujson.Parse(data)
if err != nil {
    return err
}
ast.Standardize()

inst := &Instance{}
if err := json.Unmarshal(ast.Pack(), inst); err != nil {
    return err
}
```

### Logging

#### Structured Logging
```go
import "log/slog"

// Use slog for structured logging
slog.Info("operation completed", "instance", name, "duration", time.Since(start))
slog.Error("operation failed", "error", err, "instance", name)

// Debug level for detailed information
slog.Debug("checking instance state", "name", name, "state", state)
```

#### Log Levels
- **Debug**: Detailed internal operations, not shown to users
- **Info**: Normal operations, useful for monitoring
- **Warn**: Unusual but recoverable situations
- **Error**: Failures that require attention

### CLI Patterns

#### Command Structure
```go
var listCmd = &cobra.Command{
    Use:   "list",
    Short: "List all VM instances",
    Long: `List all VM instances with their current state.

Examples:
  vmcli list
  vmcli list --format=json`,
    Run: func(cmd *cobra.Command, args []string) {
        // Implementation
    },
}
```

#### Flag Handling
```go
// Define flags in init()
func init() {
    listCmd.Flags().String("format", "table", "Output format (table, json)")
    rootCmd.AddCommand(listCmd)
}

// Use flags in Run
format, _ := cmd.Flags().GetString("format")
```

#### Argument Validation
```go
var startCmd = &cobra.Command{
    Use:   "start <name>",
    Short: "Start a VM instance",
    Args:  cobra.ExactArgs(1), // Validates exactly 1 argument
    Run: func(cmd *cobra.Command, args []string) {
        name := args[0]
        // Use name...
    },
}
```

### Security Considerations

#### Input Validation
```go
// Always validate user input
func validateInstanceName(name string) error {
    if name == "" {
        return fmt.Errorf("name cannot be empty")
    }
    if len(name) > 64 {
        return fmt.Errorf("name too long (max 64 chars)")
    }
    // Check for dangerous characters
    if strings.ContainsAny(name, "/\\:*?\"<>|") {
        return fmt.Errorf("name contains invalid characters")
    }
    return nil
}
```

#### File Operations
```go
// Use safe file operations
tempFile := filepath.Join(dir, "temp_"+randomString())
if err := os.WriteFile(tempFile, data, 0600); err != nil {
    return err
}
// Atomic rename
return os.Rename(tempFile, finalFile)
```

### Documentation

#### Package Comments
```go
// Package vm provides VM instance management functionality.
// It handles creation, listing, starting, stopping, and deletion of VM instances
// using virt-manager/libvirt as the backend.
package vm
```

#### Function Comments
```go
// CreateInstance creates a new VM instance with the specified options.
// It validates the options, saves the instance metadata, and prepares for launch.
// Returns the created instance or an error if creation fails.
func CreateInstance(opts LaunchOptions) (*Instance, error) {
    // Implementation...
}
```

#### Test Comments
```go
// TestCreateInstance tests VM instance creation with valid options.
// It verifies that the instance is created with correct metadata and state.
func TestCreateInstance(t *testing.T) {
    // Implementation...
}
```

## 🚀 Development Workflow

### Adding New Features
1. Write failing tests first (TDD)
2. Implement minimal code to pass tests
3. Add proper error handling and validation
4. Update documentation
5. Run full test suite: `go test ./...`

### Code Review Checklist
- [ ] Tests pass: `go test ./...`
- [ ] Code formatted: `gofmt -l .`
- [ ] No vet issues: `go vet ./...`
- [ ] Proper error handling
- [ ] Documentation updated
- [ ] Security considerations addressed

### Commit Messages
```
feat: add disk resize functionality
fix: handle interrupted resize operations
docs: update CLI usage examples
test: add integration tests for disk resize
```

## 📚 Additional Resources

- [Go Code Review Comments](https://github.com/golang/go/wiki/CodeReviewComments)
- [Effective Go](https://golang.org/doc/effective_go.html)
- [Cobra CLI Documentation](https://github.com/spf13/cobra)
- [Testify Documentation](https://github.com/stretchr/testify)

## 🛠️ Skills for AI Assistants

This project includes skills that help AI assistants work effectively on the vmcli codebase. Skills are stored in the `skills/` directory.

### Using Skills

When working on this project, AI assistants should load relevant skills based on the task:

```bash
# Load a specific skill
/skill problem-diagnosis
/skill incremental-code-improvement
/skill golang-quality-gate
/skill cli-design
/skill code-pattern-search
/skill effective-communication
```

### Skill Categories

**Process Skills** (handle approach and methodology):
- `problem-diagnosis` - Systematically diagnose and solve technical issues
- `incremental-code-improvement` - Improve code while maintaining compatibility
- `effective-communication` - Communicate clearly and adapt to user needs

**Implementation Skills** (guide technical execution):
- `golang-quality-gate` - Validate Go code with build, test, vet, format checks
- `cli-design` - Design user-friendly CLI commands
- `code-pattern-search` - Search codebase for patterns before modifying

### When to Use Each Skill

| Task | Load This Skill |
|------|-----------------|
| Commands hang or timeout | `problem-diagnosis` |
| Refactoring existing code | `incremental-code-improvement` |
| After every code change | `golang-quality-gate` |
| Adding new commands | `cli-design` |
| Need to understand code patterns | `code-pattern-search` |
| User gives unclear instructions | `effective-communication` |

### Quality Gate Checklist

After every code modification, always run:

```bash
# Build the binary
go build -o bin/vmcli ./cmd/vmcli

# Run all tests
go test ./...

# Static analysis
go vet ./...

# Check formatting
gofmt -l .
```

### Communication Pattern

- User says "continue" → Continue the previous task
- User switches language → Respond in user's language (e.g., Chinese)
- UX-affecting decisions → Explain and confirm before proceeding