# vmcli Design Document

**Date:** 2025-01-20
**Author:** OpenCode

## Overview

vmcli is a cross-platform command-line tool written in Go that wraps virt-manager/virsh functionality with a multipass-style interface. The tool provides complete VM lifecycle management with cloud-init support, flexible networking, and multipass-compatible command syntax.

## Architecture

### Layered Design

- **CLI Layer**: Parses commands and maintains multipass syntax compatibility
- **Core Layer**: Handles business logic (VM operations, image management, networking)
- **Execution Layer**: Interacts with libvirt via virsh command execution

### Directory Structure

```
vmcli/
├── cmd/
│   └── vmcli/
│       └── main.go              # CLI entry point
├── pkg/
│   ├── vm/                      # VM core logic
│   │   ├── vm.go
│   │   ├── vm_test.go
│   │   └── types.go
│   ├── image/                   # Image management
│   │   ├── image.go
│   │   ├── image_test.go
│   │   └── types.go
│   ├── network/                 # Network management
│   │   ├── network.go
│   │   └── network_test.go
│   ├── cloudinit/               # Cloud-init processing
│   │   ├── cloudinit.go
│   │   └── cloudinit_test.go
│   └── virsh/                   # Virsh command wrapper
│       ├── virsh.go
│       └── virsh_test.go
├── internal/
│   ├── config/                  # Configuration management
│   └── logger/                  # Logging utilities
├── tests/
│   └── integration/             # Integration tests
├── docs/
│   └── plans/                   # Design documents
├── go.mod
├── go.sum
├── Makefile
└── README.md
```

## Instance Management

### Hybrid Storage Strategy

**JSON files** store static metadata at `~/.local/share/vmcli/instances/<name>.json`:
- Creation time
- Base image
- Cloud-init configuration
- Custom tags/notes
- User-specified configuration

**Virsh commands** provide real-time state:
- Status: `virsh list --all`
- IP address: `virsh net-dhcp-leases <network>`
- CPU/Memory: `virsh dominfo <name>`
- XML configuration: `virsh dumpxml <name>`

### Instance Naming

Follows multipass rules: letters, numbers, hyphens only.

## Image Management

### Storage

Centralized caching at `~/.local/share/vmcli/images/`:
- Metadata: `metadata.json` (name, size, checksum, download URL)
- Images in qcow2 format
- Supports snapshots for instance disks

### Supported Distributions

Ubuntu, Fedora, CentOS, and other major Linux distributions.

### Download Process

- Automatic integrity verification
- Resume support for interrupted downloads
- Multi-source fallback

## Networking

### Network Types

1. **NAT Network** (default): Uses libvirt's default network, automatic DHCP
   - Flag: `--network type=nat`
   - Automatic IP assignment

2. **Bridge Network**: Direct LAN access, requires root
   - Flag: `--network type=bridge,br=br0`
   - IP via `virsh net-dhcp-leases` or network scan

3. **Macvtap Network**: Direct physical interface attachment
   - Flag: `--network type=direct,source=eth0,mode=bridge`
   - Best performance, requires specific driver support

### Network Management

All network operations via `virsh net-*` commands. Network configuration persisted in instance JSON, but real-time state from virsh.

## CLI Interface

### Framework

Built with `github.com/spf13/cobra`, fully multipass-compatible.

### Core Commands

- `launch <image> [name]` - Create and start instance with optional parameters (--cpus, --memory, --disk, --network, --cloud-init)
- `start <name>` - Start stopped instance
- `stop <name>` - Stop running instance
- `restart <name>` - Restart instance
- `delete <name>` - Delete instance (with --purge for disk cleanup)
- `list` - List all instances and status (--format=json for JSON output)
- `info <name>` - Display detailed instance information
- `shell <name>` - SSH into instance
- `exec <name> <command>` - Execute command in instance
- `find` - Search available images
- `mount <local> <remote>` - Mount local directory (via 9pfs or sshfs)

### Command Parameters

All parameters match multipass naming convention:
- `--name`
- `--cpus`
- `--memory`
- `--disk`
- `--network`
- `--cloud-init`
- `--verbose`

## Cloud-init

### Standard YAML Format Only

Supports standard cloud-init YAML exclusively for simplicity.

### Implementation

1. Read YAML cloud-init configuration
2. Call `cloud-localds` to create ISO image
3. Mount ISO via `--cdrom` parameter during VM creation
4. Cloud-init executes on first boot

### Example Configuration

```yaml
#cloud-config
users:
  - name: ubuntu
    shell: /bin/bash
    sudo: ALL=(ALL) NOPASSWD:ALL
    ssh_authorized_keys:
      - ssh-rsa ...

packages:
  - nginx
  - git
```

### Error Handling

- Detect `cloud-localds` installation
- Validate YAML format
- Provide clear installation instructions if missing

## Third-Party Libraries

### CLI Framework
- `github.com/spf13/cobra` - Command-line framework
- `github.com/spf13/pflag` - Parameter parsing

### User Interface
- `github.com/fatih/color` - Colored output
- `github.com/olekukonko/tablewriter` - Table formatting
- `github.com/schollz/progressbar/v3` - Progress bars

### Configuration and Data
- `github.com/tailscale/hujson` - Parse JSON with comments
- `gopkg.in/yaml.v3` - YAML parsing for cloud-init
- `github.com/go-playground/validator/v10` - Input validation

### SSH and Remote Operations
- `golang.org/x/crypto/ssh` - SSH client
- `github.com/pkg/sftp` - SFTP client

### Logging
- `log/slog` (Go 1.21+) - Official structured logging

### Error and Testing
- `github.com/pkg/errors` - Error wrapping
- `github.com/stretchr/testify` - Assertions and mocking

## Data Flow

### Launch Command Flow

1. CLI layer parses parameters and validates input
2. Image package checks/downloads base image
3. Cloudinit package generates ISO
4. Virsh package executes virt-install to create VM
5. Network package configures network
6. Create instance JSON configuration file
7. Return instance information

### List Command Flow

1. CLI layer parses parameters
2. Virsh package retrieves all domain list
3. For each instance, read JSON metadata
4. Merge static data with dynamic virsh state
5. Format output (table or JSON)

### Error Flow

1. Execution layer captures virsh errors, wraps as structured errors
2. Core layer handles business logic errors, adds context
3. CLI layer converts to user-friendly messages
4. Log complete error stack trace

All operations are synchronous for simplicity.

## Error Handling

### Three-Layer Approach

- **CLI Layer**: User-friendly error messages
- **Core Layer**: Business logic error handling with context
- **Execution Layer**: Virsh command error capture and wrapping

All errors include:
- Error code
- Detailed description
- Suggested actions

## Logging

### Structured Logging with slog

Log levels and file storage:
- DEBUG: `~/.local/share/vmcli/logs/debug.log` (includes virsh command details)
- INFO: `~/.local/share/vmcli/logs/info.log` (normal operation records)
- ERROR: `~/.local/share/vmcli/logs/error.log` (error stack traces)

### Log Rotation

- Single log file max 10MB
- Keep 5 historical files

## Testing Strategy

### Unit Tests

- Same directory as source code: `<module>_test.go`
- Mock virsh command execution
- Table-driven tests pattern
- Use `testing` package and `testify/assert`
- Target: 80%+ coverage

### Integration Tests

- Location: `tests/integration/`
- Use libvirt test driver for end-to-end testing
- Test complete VM lifecycle, network config, cloud-init

### Functional Tests

- Use `testify/suite` for test suites
- Automated functional testing with temporary libvirt environments
- Manual testing scripts for edge cases

### Test Commands

- `go test ./...` - Run all tests
- `-cover` - View coverage
- `-race` - Detect race conditions

## Configuration

### JSON with Comments

Configuration files use standard JSON but support comments via `hujson` for easier maintenance.

### Default Location

`~/.local/share/vmcli/` for all user data:
- `images/` - Image cache and metadata
- `instances/` - Instance metadata JSON files
- `logs/` - Log files
- `tmp/` - Temporary files (ISO images, etc.)

## Success Criteria

- Complete multipass command parity
- Cross-platform compatibility (Linux, macOS, Windows via WSL)
- Reliable virsh command interaction
- Clean error messages
- 80%+ test coverage
- Clear documentation
