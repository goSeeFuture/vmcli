# vmcli - Multipass-Style VM Management for Virt-Manager

A Go-based CLI tool that provides a multipass-compatible interface for managing virtual machines with virt-manager/libvirt as the backend. Features advanced disk resize operations with safety mechanisms, batch processing, recovery capabilities, and seamless integration with existing libvirt VMs.

## Features

- **Multipass-Compatible Interface**: Familiar commands like `launch`, `start`, `stop`, `delete`, `get`, and `set`
- **Safe Disk Resize**: Automatic backups, validation, and rollback on failure
- **Batch Operations**: Resize multiple VMs concurrently with configurable concurrency
- **Recovery System**: Detect and recover from interrupted operations
- **Operation History**: Track all resize operations with detailed metadata
- **Progress Tracking**: Real-time progress display with time estimation
- **Import Existing VMs**: Bring virt-manager/libvirt VMs under vmcli management
- **IP Address Detection**: Automatically detect and display VM IP addresses
- **Detailed Instance Views**: Show CPU, memory, disk, and source information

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
vmcli list                       # Compact view
vmcli list -a                    # Detailed view with CPU, memory, disk, source
```

**Compact View:**
```
NAME            STATE      IMAGE           IP ADDRESS
my-vm           running    ubuntu:20.04    192.168.122.100
test-vm         stopped    ubuntu:22.04
```

**Detailed View (`-a` flag):**
```
NAME            STATE      SOURCE    CREATED      CPU   MEMORY   DISK     IP ADDRESS
my-vm           running    self      2026-01-21   2     4G       20G      192.168.122.100
master          stopped    libvirt   2026-01-20   4     8G       50GB     192.168.122.50
```

**Columns in Detailed View:**
- `SOURCE`: `self` (vmcli-created) or `libvirt` (imported from virt-manager)
- `CREATED`: Instance creation date
- `CPU`: Number of CPUs
- `MEMORY`: Memory allocation
- `DISK`: Disk size
- `IP ADDRESS`: Current or last known IP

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

### import - Import Existing libvirt VMs

Bring existing virt-manager/libvirt VMs under vmcli management without duplicating disk files.

```bash
vmcli import <name>              # Import a single VM
vmcli import --all               # Import all VMs from libvirt
vmcli import --dry-run           # Preview without executing
vmcli import --force             # Re-import already imported VMs
```

**Examples:**
```bash
# Import a specific VM
vmcli import master

# Preview all imports
vmcli import --all --dry-run

# Import all VMs
vmcli import --all
```

### unimport - Remove VM from Management

Remove a VM from vmcli management without deleting the actual VM in libvirt.

```bash
vmcli unimport <name>            # Remove a single VM
vmcli unimport --all             # Remove all imported VMs
vmcli unimport --force           # Skip confirmation
```

**Examples:**
```bash
# Remove from management (with confirmation)
vmcli unimport master

# Remove without confirmation
vmcli unimport master -f

# Remove all imported VMs
vmcli unimport --all -f
```

### exec - Execute Command in VM

Execute a command in a running VM instance via SSH.

```bash
vmcli exec <name> <command> [args...]
```

**Methods of Authentication:**

1. **Public Key (Recommended)**: SSH keys are set up automatically by cloud-init for VMs created by vmcli. For imported VMs, you need to manually add your SSH key:
   ```bash
   # First time setup for imported VM (requires password or console access)
   cat ~/.ssh/id_ed25519.pub | vmcli exec master -u root -p 123123 'mkdir -p ~/.ssh && cat >> ~/.ssh/authorized_keys'

   # After SSH key is set up, use without password
   vmcli exec master hostname
   ```

2. **Password (requires sshpass)**:
   ```bash
   vmcli exec my-vm -u root -p 123123 whoami
   ```

**For master VM (imported from virt-manager):**

The master VM has root password `123123`. To set up SSH key access:

```bash
# Add your SSH public key to master
cat ~/.ssh/id_ed25519.pub | vmcli exec master -u root -p 123123 'mkdir -p ~/.ssh && cat >> ~/.ssh/authorized_keys'

# Now you can execute commands without password
vmcli exec master hostname
vmcli exec master uname -a
vmcli exec master df -h
```

**Examples:**
```bash
# Get VM hostname (after SSH key setup)
vmcli exec master hostname

# List files in /var/log
vmcli exec master ls -la /var/log

# Run apt update with password
vmcli exec master -u root -p 123123 apt update

# Execute shell command with arguments
vmcli exec master bash -c "echo \$HOME && pwd"

# Check disk usage
vmcli exec master df -h
```

**Requirements:**
- VM must be running and have an IP address
- For password auth: `sshpass` package (`sudo apt install sshpass`)
- SSH port (22) must be accessible from the host

**Troubleshooting:**
If you see "Permission denied":
1. Make sure VM is running: `vmcli list`
2. For imported VMs, set up SSH key first (see above)
3. Or use password authentication: `vmcli exec <name> -u root -p <password> <command>`

### libvirt - Libvirt Management Commands

**Prerequisites:**
- VM must be running and have an IP address
- SSH must be configured with public key authentication
- Your SSH public key (~/.ssh/id_ed25519.pub) must be in the VM's authorized_keys

**For VMs created by vmcli:** SSH keys are set up automatically by cloud-init.

**For imported VMs:** You need to manually add your SSH key:
```bash
cat ~/.ssh/id_ed25519.pub | vmcli exec <name> -- 'mkdir -p ~/.ssh && cat >> ~/.ssh/authorized_keys'
```

**Examples:**
```bash
# Get VM hostname
vmcli exec my-vm -- hostname

# List files in /var/log
vmcli exec my-vm -- -- ls -la /var/log

# Run apt update
vmcli exec my-vm -- sudo apt update

# Execute shell command
vmcli exec my-vm -- bash -c "echo \$HOME && pwd"

# Use different user
vmcli exec my-vm -u root -- whoami
```

### libvirt - Libvirt Management Commands

Manage libvirt integration and view libvirt resources.

```bash
vmcli libvirt list               # List all libvirt VMs with import status
vmcli libvirt networks           # List libvirt networks
```

**Examples:**
```bash
# List all VMs in libvirt
$ vmcli libvirt list
NAME      STATE      IP ADDRESS   IMPORTED   NETWORK
master    shut off   -            Yes        default
worker1   running   10.164.52.127 Yes        default

# List networks
$ vmcli libvirt networks
 Name      State    Autostart   Persistent
--------------------------------------------
 default   active   yes         yes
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
│   └── <name>.json     # Contains: name, state, image, IP, CPU, memory, disk, etc.
├── backups/            # Disk backups (QCOW2)
├── history/            # Operation history
└── temp/               # Temporary files
```

### Instance Metadata (JSON)

```json
{
  "name": "my-vm",
  "state": "running",
  "image": "ubuntu:20.04",
  "cpus": 2,
  "memory": "4G",
  "disk": "20G",
  "ip_address": "192.168.122.100",
  "network_type": "default",
  "imported": false,
  "imported_from": "",
  "original_uuid": "",
  "created": "2026-01-21T10:00:00Z"
}
```

**Imported VMs from libvirt:**
```json
{
  "name": "master",
  "state": "running",
  "imported": true,
  "imported_from": "libvirt",
  "original_uuid": "47e062b2-9e3c-4551-8024-54fe025d7e03",
  ...
}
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
- libvirt with virsh (libvirtd daemon running)
- qemu-img (from qemu-utils)
- User with libvirt management permissions

### Required Packages (Debian/Ubuntu)

```bash
sudo apt install libvirt-daemon-system qemu-utils
```

## License

MIT
