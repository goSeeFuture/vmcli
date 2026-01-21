# vmcli 与 libvirt/virt-manager 集成设计

## 概述

vmcli 目前使用独立的 JSON 元数据管理虚拟机实例，不被 libvirt/virt-manager 发现。要实现集成，需要将 vmcli 管理的虚拟机注册到 libvirt。

## libvirt 工作原理

### 1. 虚拟机发现机制

libvirt 通过以下位置发现虚拟机：

```
/etc/libvirt/qemu/           # Domain XML 定义文件
/var/lib/libvirt/images/     # 默认磁盘存储位置
/etc/libvirt/networks/       # 网络定义
```

每个虚拟机有一个 XML 配置文件，示例：

```xml
<domain type='kvm'>
  <name>test-vm</name>
  <uuid>550e8400-e29b-41d4-a716-446655440000</uuid>
  <memory unit='MiB'>1024</memory>
  <vcpu placement='static'>1</vcpu>
  <os>
    <type arch='x86_64' machine='pc-i440fx-2.1'>hvm</type>
  </os>
  <devices>
    <disk type='file' device='disk'>
      <source file='/home/aba/.local/share/vmcli/instances/test-vm.qcow2'/>
      <target dev='vda' bus='virtio'/>
    </disk>
    <interface type='network'>
      <source network='default'/>
    </interface>
    <graphics type='spice'/>
  </devices>
</domain>
```

### 2. virsh 命令

```bash
# 列出所有虚拟机
virsh list --all

# 定义虚拟机（从 XML 文件）
virsh define /etc/libvirt/qemu/test-vm.xml

# 启动虚拟机
virsh start test-vm

# 停止虚拟机
virsh shutdown test-vm

# 删除虚拟机（不删除磁盘）
virsh undefine test-vm

# 删除虚拟机（同时删除磁盘）
virsh undefine test-vm --remove-all-storage
```

## 集成方案

### 方案一：被动注册（推荐）

vmcli 创建虚拟机时，自动生成 libvirt XML 并注册：

```
vmcli 流程:
1. 创建实例 JSON 元数据
2. 创建磁盘镜像
3. 生成 libvirt domain XML
4. 执行 virsh define 注册到 libvirt
5. 现在 virt-manager 可以发现此 VM
```

**优点**：
- virt-manager 可以管理这些 VM
- 统一的资源管理
- 更好的集成体验

**考虑事项**：
- 需要处理 XML 同步更新
- 需要处理删除时的 libvirt 清理

### 方案二：双向同步

定期同步 vmcli 和 libvirt 状态：

```
- vmcli list → 读取 JSON → 显示实例
- libvirt list → virsh list → 识别外部 VM
```

**优点**：
- 可以管理外部创建的 VM
- 避免冲突

**缺点**：
- 复杂的状态同步
- 潜在的冲突处理

## 实现设计

### 1. 添加 libvirt 包

```
pkg/libvirt/
├── libvirt.go           # 核心功能
├── domain.go            # Domain XML 生成
├── sync.go              # 同步功能
└── test.go              # 测试
```

### 2. Domain XML 生成

```go
// GenerateDomainXML 从实例生成 libvirt domain XML
func GenerateDomainXML(inst *vm.Instance, diskPath string) (string, error) {
    template := `
<domain type='kvm'>
  <name>{{.Name}}</name>
  <uuid>{{.UUID}}</uuid>
  <memory unit='MiB'>{{.MemoryMB}}</memory>
  <vcpu placement='static'>{{.CPUs}}</vcpu>
  <os>
    <type arch='x86_64' machine='pc-i440fx-2.1'>hvm</type>
    <boot dev='hd'/>
  </os>
  <features>
    <acpi/>
    <apic/>
  </features>
  <cpu mode='host-passthrough'/>
  <clock offset='utc'/>
  <on_poweroff>destroy</on_poweroff>
  <on_reboot>restart</on_reboot>
  <on_crash>restart</on_crash>
  <devices>
    <disk type='file' device='disk'>
      <source file='{{.DiskPath}}'/>
      <driver name='qemu' type='qcow2'/>
      <target dev='vda' bus='virtio'/>
    </disk>
    <interface type='network'>
      <source network='default'/>
      <model type='virtio'/>
    </interface>
    <graphics type='spice' autoport='yes'/>
    <video>
      <model type='qxl'/>
    </video>
    <console type='pty'/>
  </devices>
</domain>`
    // ... 模板渲染
}
```

### 3. 集成到 CreateInstance

```go
func CreateInstance(opts vm.LaunchOptions) (*vm.Instance, error) {
    // ... 现有逻辑

    // 新增：注册到 libvirt
    if err := libvirt.RegisterDomain(inst, diskPath); err != nil {
        log.Printf("Warning: Failed to register with libvirt: %v", err)
        // 继续，不阻止创建
    }

    return inst, nil
}
```

### 4. 同步现有实例

提供命令同步现有 VM：

```bash
vmcli sync                    # 同步所有实例到 libvirt
vmcli sync test-vm            # 同步单个实例
```

## 磁盘存储位置

### 选项 A：使用默认位置

```
/var/lib/libvirt/images/test-vm.qcow2
```

**优点**：
- virt-manager 默认查找位置
- 更好的集成

**缺点**：
- 需要 root 权限或特殊配置
- 用户目录外的文件

### 选项 B：保持用户目录

```
~/.local/share/vmcli/instances/test-vm.qcow2
```

**优点**：
- 用户空间操作，无需 root
- 用户完全控制

**缺点**：
- virt-manager 需要配置搜索路径
- 可能需要额外配置

### 推荐：选项 B + 符号链接

```bash
# 创建到默认位置的符号链接
ln -s ~/.local/share/vmcli/instances/test-vm.qcow2 /var/lib/libvirt/images/
```

## 网络配置

### 默认网络

libvirt 提供默认 NAT 网络：

```bash
# 查看可用网络
virsh net-list --all

# 默认网络通常名为 "default"
```

### 访问模式

| 模式 | 配置 | 外部访问 |
|------|------|----------|
| NAT | network='default' | 否（出站可以） |
| 桥接 | network='br0' | 是 |
| 隔离 | network='isolated' | 否 |

## 实现优先级

### Phase 1：基础集成

1. 创建 `pkg/libvirt/` 包
2. 实现 Domain XML 生成
3. 实现 `virsh define` 调用
4. 在 `CreateInstance` 中自动注册

### Phase 2：高级功能

1. `vmcli sync` 命令
2. 外部 VM 识别
3. 磁盘路径配置
4. 网络配置选项

### Phase 3：完整集成

1. 状态同步
2. 迁移支持
3. 快照管理
4. 资源监控

## 配置选项

### 1. libvirt 注册开关

```bash
vmcli launch ubuntu:20.04 test --libvirt=true  # 注册到 libvirt
vmcli launch ubuntu:20.04 test --libvirt=false # 不注册
```

### 2. 磁盘位置

```bash
vmcli launch ubuntu:20.04 test --disk 20G --disk-path /custom/path
```

### 3. 网络模式

```bash
vmcli launch ubuntu:20.04 test --network default   # NAT
vmcli launch ubuntu:20.04 test --network bridge    # 桥接
```

## 风险和注意事项

### 1. 状态同步

问题：vmcli 和 libvirt 状态可能不一致
解决方案：定期同步，优先使用 libvirt 状态

### 2. 删除操作

问题：删除实例时需要清理 libvirt 注册
解决方案：在 `DeleteInstance` 中调用 `virsh undefine`

### 3. 权限问题

问题：libvirt 操作可能需要 root 或 libvirtd 组权限
解决方案：
- 添加用户到 libvirtd 组
- 配置 polkit 规则
- 使用 sudo（不推荐）

### 4. XML 冲突

问题：手动修改 XML 与 vmcli 冲突
解决方案：
- 警告用户不要手动修改
- 提供 `vmcli sync --force` 覆盖

## 测试验证

```bash
# 1. 创建 VM
vmcli launch ubuntu:20.04 test-vm --disk 10G

# 2. 验证 libvirt 注册
virsh list --all
# 应该显示 test-vm

# 3. 在 virt-manager 中查看
# 应该能看到 test-vm

# 4. 通过 virt-manager 启动
# 应该正常工作
```

## 总结

通过生成 libvirt domain XML 并使用 `virsh define` 注册，vmcli 管理的虚拟机可以被 virt-manager 发现和管理。推荐使用用户目录存储磁盘，通过符号链接或配置让 libvirt 访问。
