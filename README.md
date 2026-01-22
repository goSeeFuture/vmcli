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
- **Detailed Instance Views**: Show CPU, memory, disk, load, and usage information
- **QEMU Guest Agent Support**: Execute commands in VMs via libvirt (no SSH setup required)
- **SSH Shell Access**: Interactive shell with auto-start and timeout support
- **File Copy**: Copy files between host and VMs via SCP
- **State Refresh**: Sync VM state from libvirt on demand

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

# List all instances (refresh from libvirt)
vmcli list --refresh

# Get detailed information
vmcli info my-vm

# Shell access (SSH)
vmcli shell my-vm

# Execute a command
vmcli exec my-vm hostname

# Copy files
vmcli cp ./file.txt my-vm:/home/ubuntu/

# Resize disk (requires stopped VM)
vmcli stop my-vm
vmcli set my-vm.disk=20G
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
vmcli list --refresh             # Refresh state from libvirt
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

**Flags:**
- `-a, --all`: Show all details including CPU, memory, disk, creation date, and source
- `-r, --refresh`: Refresh instance states from libvirt

### start - Start a VM

```bash
vmcli start <name>
vmcli start <name> --wait         # Wait for IP address
vmcli start --all                 # Start all instances
vmcli start --all --wait          # Start all and wait for IPs
```

**Flags:**
- `-a, --all`: Start all instances
- `-w, --wait`: Wait for the instance to obtain an IP address
- `-t, --timeout int`: Timeout in seconds for --wait (default: 60)

**Examples:**
```bash
# Start a single instance
vmcli start my-vm

# Start and wait for IP (useful for scripts)
vmcli start my-vm --wait --timeout 30

# Start all stopped instances
vmcli start --all --wait
```

### stop - Stop a VM

```bash
vmcli stop <name>
vmcli stop <name> <name> <name>   # Stop multiple instances
vmcli stop --all                  # Stop all instances
```

### suspend - Suspend a VM

Suspend a running VM by saving its state to disk.

```bash
vmcli suspend <name>
vmcli suspend --all               # Suspend all running instances
```

**Examples:**
```bash
# Suspend a single VM
vmcli suspend my-vm

# Suspend all running VMs
vmcli suspend --all
```

**Note:** Suspended VMs use minimal resources but require disk space for the saved state.

### resume - Resume a Suspended VM

Resume a previously suspended VM.

```bash
vmcli resume <name>
vmcli resume --all                # Resume all suspended instances
```

**Examples:**
```bash
# Resume a single VM
vmcli resume my-vm

# Resume all suspended VMs
vmcli resume --all
```

### delete - Delete a VM

```bash
vmcli delete <name>
```

### info - Display Instance Information

Show detailed information about a VM instance including runtime stats.

```bash
vmcli info <name>
vmcli info --all                  # Show info for all instances
vmcli info <name> --refresh       # Refresh state before displaying
vmcli info <name> --json          # Output in JSON format
```

**Output Example:**
```
Name:          my-vm
State:         running
IPv4:          192.168.122.100
Release:       Ubuntu 22.04.5 LTS
Image hash:    abc12345
CPU(s):        2
Load:          0.05 0.02 0.01
Disk usage:    5.2G out of 20G (26.0%)
Memory usage:  512Mi out of 4Gi (12.5%)
Image:         ubuntu:22.04
Created:       2026-01-21 15:04:05
Source:        self
```

**Flags:**
- `-a, --all`: Show info for all instances
- `-j, --json`: Output in JSON format
- `-r, --refresh`: Refresh instance state from libvirt before displaying

### shell - Open Interactive Shell

Open an interactive shell session in a VM via SSH.

```bash
vmcli shell <name>
vmcli shell <name> -u root        # Connect as root user
vmcli shell <name> -t 30          # 30 second timeout for startup
```

**Examples:**
```bash
# Connect to VM via SSH
vmcli shell my-vm

# Connect as root user
vmcli shell my-vm -u root

# With custom timeout
vmcli shell my-vm -t 30

# Type 'exit' to disconnect
```

**Notes:**
- Uses SSH by default for reliable connections
- Automatically starts stopped VMs and waits for IP
- Default timeout is 30 seconds for connection attempts

### exec - Execute Command in VM

Execute a command in a running VM instance via QEMU Guest Agent (recommended) or SSH (fallback).

```bash
vmcli exec <name> <command> [args...]
vmcli exec <name> -u root -p 123123 <command>  # With password
```

**Execution Methods (in priority order):**

1. **QEMU Guest Agent (Recommended)**: Direct communication via libvirt, no SSH setup needed
2. **SSH Public Key**: Falls back to SSH if guest agent is unavailable
3. **SSH Password**: If sshpass is installed

**Requirements:**

- **For Guest Agent**:
  - Your user must be in the `libvirt` group: `sudo usermod -aG libvirt $USER && newgrp libvirt`
  - VM must have `qemu-guest-agent` installed and running
- **For SSH Fallback**:
  - VM must be running and have an IP address
  - SSH port (22) must be accessible

**Install QEMU Guest Agent in VM:**
```bash
# Inside the VM:
sudo apt install qemu-guest-agent
sudo systemctl enable --now qemu-guest-agent
```

**Examples:**
```bash
# Simple command execution (uses guest agent automatically)
vmcli exec master hostname

# Commands with arguments
vmcli exec master cat /etc/os-release

# List files
vmcli exec master ls -la /var/log

# Force SSH mode (skip guest agent)
vmcli exec master -s whoami

# Use password authentication (requires sshpass)
vmcli exec master -u root -p 123123 whoami
```

**First Time Setup for Imported VMs:**

If guest agent is not available and you need SSH access:
```bash
# Add your SSH public key (requires password or console access)
cat ~/.ssh/id_ed25519.pub | vmcli exec master -u root -p 123123 'mkdir -p ~/.ssh && cat >> ~/.ssh/authorized_keys'

# Or use password each time
vmcli exec master -u root -p 123123 apt update
```

**Flags:**
- `-u, --user string`: SSH user (default: ubuntu)
- `-p, --password string`: SSH password (requires sshpass)
- `-s, --ssh`: Force SSH mode, skip guest agent

### cp - Copy Files

Copy files between the host machine and a VM instance using SCP.

```bash
# Copy from host to VM
vmcli cp ./file.txt my-vm:/home/ubuntu/

# Copy from VM to host
vmcli cp my-vm:/home/ubuntu/file.txt ./

# Copy directory recursively
vmcli cp ./dir my-vm:/home/ubuntu/ -r
```

**Format:** Use colon (`:`) to separate VM name from path (same as SCP).

**Examples:**
```bash
# Copy file to VM
vmcli cp ./config.json my-vm:/etc/myapp/

# Copy file from VM
vmcli cp my-vm:/var/log/syslog ./logs/

# Copy directory
vmcli cp ./project my-vm:/home/ubuntu/ -r
```

**Requirements:**
- VM must be running and have an IP address
- SSH access must be configured (public key or password)
- Use `-u` flag to specify a different user

**Flags:**
- `-u, --user string`: VM user (default: ubuntu)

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

### sync - Sync with libvirt

Sync VM instances with libvirt, updating IP addresses and states.

```bash
vmcli sync                       # Sync all instances
vmcli sync <name>                # Sync a specific instance
```

### suspend/resume - VM State Management

Suspend and resume VM instances.

```bash
# Suspend a VM (save state to disk)
vmcli suspend <name>
vmcli suspend --all              # Suspend all running VMs

# Resume a suspended VM
vmcli resume <name>
vmcli resume --all               # Resume all suspended VMs
```

**Examples:**
```bash
# Suspend for later
vmcli suspend my-vm

# Resume when needed
vmcli resume my-vm

# Manage all at once
vmcli suspend --all
vmcli resume --all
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

### AI Assistant Skills

This project includes skills for AI assistants working on the codebase:

```bash
# Load skills
/skill problem-diagnosis       # Systematically diagnose issues
/skill incremental-code-improvement  # Improve code safely
/skill golang-quality-gate     # Validate Go code changes
/skill cli-design              # Design user-friendly CLIs
/skill code-pattern-search     # Search codebase patterns
/skill effective-communication # Communicate clearly
```

See `AGENTS.md` for detailed guidelines.

## Requirements

- Go 1.21+
- libvirt with virsh (libvirtd daemon running)
- qemu-img (from qemu-utils)
- User with libvirt management permissions

### User Permissions

For QEMU Guest Agent support, your user must be in the `libvirt` group:

```bash
sudo usermod -aG libvirt $USER
newgrp libvirt
```

### Required Packages (Debian/Ubuntu)

```bash
sudo apt install libvirt-daemon-system qemu-utils
```

### Optional Packages

```bash
sudo apt install sshpass  # For password-based SSH in exec command
```

## Roadmap

See [Roadmap](#roadmap) section below for planned features.

---

## Roadmap

### Feature 1: exec Command Improvements
- [ ] 1.01 Analyze exec command for improvements
- [ ] 1.02 Add timeout control to exec command

### Feature 2: SSH Key Management
- [ ] 2.01 Add SSH key management command
- [ ] 2.02 Support automatic public key distribution to VMs

### Feature 3: Network Configuration
- [ ] 3.01 Design multi-network support architecture
- [ ] 3.02 Add network configuration commands

### Feature 4: Snapshot Management
- [ ] 4.01 Design snapshot command structure
- [ ] 4.02 Implement snapshot create/restore functionality

### Feature 5: Documentation Enhancement
- [ ] 5.01 Improve error messages and help documentation
- [ ] 5.02 Add command examples

---

## License

MIT
