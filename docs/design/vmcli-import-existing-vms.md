# vmcli 导入现有 VM 设计需求分析

用户

## 可能有通过 virt-manager 或其他工具创建的 VM，现在想用 vmcli 统一管理。

```
virt-manager 中已有的 VM:
├── master          (CPU: 2, Memory: 4G, Disk: 50G)
├── worker1         (CPU: 4, Memory: 8G, Disk: 100G)
└── worker2         (CPU: 4, Memory: 8G, Disk: 100G)
```

## 实现方案

### 方案一：导入现有 VM

```bash
# 导入单个 VM
vmcli import master

# 导入所有 VM
vmcli import --all

# 预览导入（不实际执行）
vmcli import --all --dry-run
```

### 方案二：同步命令扩展

现有的 `vmcli sync` 已经可以将 vmcli VM 注册到 libvirt，需要扩展为双向同步。

```bash
# 导入 libvirt 中未在 vmcli 中注册的 VM
vmcli sync --import
```

## 实现设计

### 1. 导入流程

```
1. 发现 libvirt 中的 VM
   └── virsh list --all --name --uuid

2. 获取每个 VM 的详细信息
   ├── virsh dominfo <name>        # CPU、内存、状态
   ├── virsh domxml-to-native      # 获取 XML
   └── 解析 XML 获取磁盘路径、网络等信息

3. 创建 vmcli 元数据
   └── ~/.local/share/vmcli/instances/<name>.json

4. 完成导入
   └── VM 现在可以被 vmcli 管理
```

### 2. 元数据创建

```json
{
  "name": "master",
  "state": "shut off",
  "image": "unknown",
  "created": "2024-01-01T00:00:00Z",
  "cpus": 2,
  "memory": "4G",
  "disk": "50G",
  "network_type": "default",
  "imported": true,
  "imported_from": "libvirt",
  "original_uuid": "550e8400-e29b-41d4-a716-446655440000"
}
```

### 3. 关键问题处理

| 问题 | 解决方案 |
|------|----------|
| 磁盘文件位置 | 从 XML 中解析 disk source 路径 |
| 镜像名称 | 标记为 "unknown"，用户可手动更新 |
| 网络配置 | 从 XML 解析网络类型 |
| 重复导入 | 检查是否已存在同名元数据 |
| 磁盘格式 | 支持 qcow2、raw、img 等格式 |

### 4. 命令设计

#### `vmcli import`

```bash
# 导入单个 VM
vmcli import <name> [--force]

# 导入所有
vmcli import --all [--force]

# 预览
vmcli import --all --dry-run
```

Flags:
- `--all`: 导入所有 libvirt VM
- `--force`: 覆盖已存在的元数据
- `--dry-run`: 预览不执行

### 5. 扩展现有 sync 命令

```bash
# 同步 vmcli VM 到 libvirt（已有）
vmcli sync

# 导入 libvirt VM 到 vmcli（新增）
vmcli sync --import

# 双向同步（新增）
vmcli sync --all

# 预览同步
vmcli sync --all --dry-run
```

## 代码实现

### 1. 新增 `cmd/vmcli/import.go`

```go
var importCmd = &cobra.Command{
    Use:   "import <name>",
    Short: "Import an existing libvirt VM into vmcli",
    Long: `Import an existing libvirt VM into vmcli management.
    
This command creates vmcli metadata for VMs that exist in libvirt
but are not yet managed by vmcli.`,
    Args: cobra.ExactArgs(1),
    Run:  importRun,
}

func importRun(cmd *cobra.Command, args []string) {
    name := args[0]
    if err := importVM(name, force); err != nil {
        log.Fatal(err)
    }
    fmt.Printf("Imported: %s\n", name)
}
```

### 2. 新增 `pkg/vm/import.go`

```go
// ImportVM imports a libvirt VM into vmcli management
func ImportVM(name string) (*Instance, error) {
    // 1. 获取 libvirt VM 信息
    info, err := libvirt.GetDomainInfo(name)
    if err != nil {
        return nil, fmt.Errorf("VM not found in libvirt: %w", err)
    }
    
    // 2. 获取磁盘路径
    diskPath, err := getDiskPathFromLibvirt(name)
    if err != nil {
        return nil, fmt.Errorf("failed to get disk path: %w", err)
    }
    
    // 3. 获取磁盘大小
    diskSize, err := getDiskSize(diskPath)
    if err != nil {
        return nil, fmt.Errorf("failed to get disk size: %w", err)
    }
    
    // 4. 创建 vmcli 元数据
    inst := &Instance{
        Name:        name,
        State:       info.State,
        Image:       "unknown",
        Created:     time.Now(),
        CPUs:        info.VCPU,
        Memory:      fmt.Sprintf("%dM", info.Memory),
        Disk:        diskSize,
        NetworkType: "default",
        Imported:    true,
    }
    
    // 5. 保存元数据
    if err := saveInstance(inst); err != nil {
        return nil, fmt.Errorf("failed to save instance: %w", err)
    }
    
    return inst, nil
}
```

### 3. 扩展 `pkg/libvirt/libvirt.go`

```go
// GetDomainInfo returns detailed information about a domain
func GetDomainInfo(name string) (*DomainInfo, error) {
    // 使用 virsh dominfo 获取信息
}

// GetDiskPath returns the disk path from domain XML
func GetDiskPath(name string) (string, error) {
    // 解析 domxml-to-native 输出获取磁盘路径
}
```

### 4. 修改 Instance 结构

```go
type Instance struct {
    // ... 现有字段 ...
    
    // 新增导入相关字段
    Imported         bool   `json:"imported,omitempty"`
    ImportedFrom     string `json:"imported_from,omitempty"` // "libvirt"
    OriginalUUID     string `json:"original_uuid,omitempty"`
}
```

## 使用示例

### 场景 1：查看所有 libvirt VM

```bash
$ vmcli libvirt list
NAME      STATE    CPUs    MEMORY    DISK     ORIGIN
master    stopped  2       4G        50G      libvirt
worker1   running  4       8G        100G     libvirt
worker2   stopped  4       8G        100G     libvirt
```

### 场景 2：导入单个 VM

```bash
$ vmcli import master
Imported: master

$ vmcli list
NAME      STATE      IMAGE           IP ADDRESS
master    stopped    unknown         
test-vm   stopped    ubuntu:20.04    
```

### 场景 3：导入所有

```bash
$ vmcli import --all
Imported: master
Imported: worker1
Imported: worker2

$ vmcli list
NAME      STATE      IMAGE           IP ADDRESS
master    stopped    unknown         
worker1   running    unknown         
worker2   stopped    unknown         
test-vm   stopped    ubuntu:20.04    
```

### 场景 4：使用 vmcli 管理导入的 VM

```bash
# 调整磁盘（vmcli 的核心功能）
vmcli set master.disk=100G

# 查看历史
vmcli get master history

# 批量操作
vmcli batch-resize resize.json
```

## 与现有命令的关系

| 命令 | 作用 |
|------|------|
| `vmcli sync` | 将 vmcli VM 注册到 libvirt |
| `vmcli import` | 将 libvirt VM 导入到 vmcli |
| `vmcli sync --import` | 双向同步 |

## 注意事项

1. **磁盘文件**：导入不复制磁盘，只创建元数据引用
2. **镜像名称**：无法从 libvirt 获取，标记为 "unknown"
3. **UUID 保留**：保留原始 libvirt UUID 以便识别
4. **重复导入**：使用 `--force` 覆盖已存在的元数据
5. **不可逆**：导入后元数据与 libvirt 解耦

## 实现优先级

1. **Phase 1**: 基础导入功能
   - `vmcli import <name>`
   - 基本信息获取

2. **Phase 2**: 增强功能
   - `vmcli import --all`
   - `--dry-run` 预览

3. **Phase 3**: 高级功能
   - `vmcli libvirt list`
   - 双向 sync
   - 批量导入

需要我开始实现这个功能吗？
