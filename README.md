# vmcli - Multipass-Style VM Management for Virt-Manager

A Go-based CLI tool that provides a multipass-compatible interface for managing virtual machines with virt-manager/libvirt as the backend. Features advanced disk resize operations with safety mechanisms, batch processing, and recovery capabilities.

## Features

- **Multipass-Compatible Interface**: Familiar commands like `launch`, `start`, `stop`, `delete`, `get`, and `set`
- **Safe Disk Resize**: Automatic backups, validation, and rollback on failure
- **Batch Operations**: Resize multiple VMs concurrently with configurable concurrency
- **Recovery System**: Detect and recover from interrupted operations
- **Operation History**: Track all resize operations with detailed metadata
- **Progress Tracking**: Real-time progress display with time estimation

## Installation

### From Source

```bash
git clone https://github.com/yourusername/vmcli.git
cd vmcli
go build -o bin/vmcli ./cmd/vmcli
sudo mv bin/vmcli /usr/local/bin/
```

### Quick Start

```bash
# Launch a VM instance
vmcli launch ubuntu:20.04 my-vm --disk 10G

# List all instances
vmcli list

# Get disk information
vmcli get my-vm.disk

# Resize disk (requires stopped VM)
vmcli stop my-vm
vmcli set my-vm.disk=20G
vmcli get my-vm.disk

# Start the VM
vmcli start my-vm
```

## Commands

### launch - Create a New VM

```bash
vmcli launch <image> <name> [flags]
```

**Flags:**
- `--cpus N`: Number of CPUs (default: 1)
- `--disk SIZE`: Disk size (e.g., 10G, 500M)
- `--memory SIZE`: Memory size

**Examples:**
```bash
vmcli launch ubuntu:20.04 test-vm
vmcli launch ubuntu:22.04 dev-vm --cpus 2 --disk 20G --memory 4G
```

### list - List All Instances

```bash
vmcli list
```

Displays all VM instances with their state, image, and IP address.

### start - Start a VM

```bash
vmcli start <name>
```

### stop - Stop a VM

```bash
vmcli stop <name>
```

### delete - Delete a VM

```bash
vmcli delete <name>
```

### get - Get Instance Property

```bash
vmcli get <name>.<property>
```

**Properties:**
- `disk`: Get current disk size and information

**Subcommands:**
- `vmcli get history [instance]`: Show disk resize operation history

**Examples:**
```bash
vmcli get my-vm.disk
vmcli get history
vmcli get history my-vm
vmcli get history --limit 10
```

### set - Set Instance Property

```bash
vmcli set <name>.<property>=<value>
```

**Examples:**
```bash
vmcli set my-vm.disk=20G
vmcli set my-vm.disk=50G
```

**Notes:**
- VM must be stopped before resizing disk
- Automatic backup is created before resize
- Disk size can only be increased, not decreased

### recover - Recover Interrupted Operations

Detects and helps recover from interrupted disk resize operations due to system crashes, power failures, or other unexpected events.

```bash
vmcli recover                    # List interrupted operations
vmcli recover --auto             # Auto-recover low-risk operations
vmcli recover --operation-id <id> --action <action>
```

**Actions:**
- `resume`: Continue the interrupted operation
- `rollback`: Restore from backup and cancel
- `inspect`: Mark for manual inspection
- `cancel`: Cancel the operation

**Examples:**
```bash
# List all interrupted operations
vmcli recover

# Automatically recover safe operations
vmcli recover --auto

# Resume a specific operation
vmcli recover --operation-id abc123 --action resume

# Rollback (restore from backup)
vmcli recover --operation-id abc123 --action rollback
```

### batch-resize - Batch Disk Resize

Resize multiple VM disks from a JSON configuration file.

```bash
vmcli batch-resize <instances-file> [flags]
```

**JSON Format:**
```json
{
  "instances": {
    "vm1": "20G",
    "vm2": "30G",
    "vm3": "50G"
  },
  "options": {
    "continue_on_error": true,
    "max_concurrency": 3,
    "dry_run": false
  }
}
```

**Flags:**
- `--dry-run`: Show what would be done without making changes

**Examples:**
```bash
# Dry run to preview changes
vmcli batch-resize resize.json --dry-run

# Execute batch resize
vmcli batch-resize resize.json
```

## Disk Size Format

Supported size formats:
- `K` / `KB` - Kilobytes
- `M` / `MB` - Megabytes
- `G` / `GB` - Gigabytes
- `T` / `TB` - Terabytes

Examples: `10G`, `500M`, `1.5TB`, `2K`

## How Disk Resize Works

1. **Validation**: Checks VM is stopped and size is valid
2. **Backup**: Creates timestamped backup of current disk
3. **Resize**: Uses `qemu-img resize` to enlarge disk
4. **Verification**: Validates the resized disk
5. **Update**: Updates instance metadata

If any step fails, automatic rollback restores from backup.

## Configuration

vmcli stores data in `~/.local/share/vmcli/`:

```
~/.local/share/vmcli/
├── instances/          # Instance metadata (JSON)
├── backups/            # Disk backups (QCOW2)
├── history/            # Operation history
└── temp/               # Temporary files
```

## Development

### Building

```bash
# Build binary
go build -o bin/vmcli ./cmd/vmcli

# Build for specific platform
GOOS=linux GOARCH=amd64 go build -o bin/vmcli-linux ./cmd/vmcli
```

### Testing

```bash
# Run all tests
go test ./...

# Run with race detection
go test -v -race ./...

# Run with coverage
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

### Linting

```bash
# Format code
gofmt -w .

# Static analysis
go vet ./...

# All checks
go fmt ./... && go vet ./... && go test ./...
```

## Requirements

- Go 1.21+
- libvirt with virsh
- qemu-img (from qemu-utils)
- User with libvirt management permissions

## License

MIT
