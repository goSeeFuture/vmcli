---
feature: "vmcli Project Roadmap"
spec: |
  Build a fully-featured multipass-style CLI tool for managing libvirt/kvm virtual machines. Main features include VM creation, start, stop, delete, shell access, command execution, and information display. Goal is to provide an easy-to-use command-line interface while supporting import of existing VMs from multipass or libvirt.
---

## Task List

### Feature 1: exec Command Improvements
Description: Improve exec command user experience
- [ ] 1.01 Analyze exec command for improvements
- [ ] 1.02 Add timeout control to exec command

### Feature 2: SSH Key Management
Description: Simplify SSH access configuration
- [ ] 2.01 Add SSH key management command
- [ ] 2.02 Support automatic public key distribution to VMs

### Feature 3: Network Configuration
Description: Support custom network configuration
- [ ] 3.01 Design multi-network support architecture
- [ ] 3.02 Add network configuration commands

### Feature 4: Snapshot Management
Description: Add VM snapshot management
- [ ] 4.01 Design snapshot command structure
- [ ] 4.02 Implement snapshot create/restore functionality

### Feature 5: Documentation Enhancement
Description: Improve documentation quality
- [ ] 5.01 Improve error messages and help documentation
- [ ] 5.02 Add command examples
