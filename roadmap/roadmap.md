---
feature: "vmcli 项目路线图"
spec: |
  构建一个功能完整的 multipass 风格 CLI 工具，用于管理 libvirt/kvm 虚拟机。主要功能包括 VM 的创建、启动、停止、删除、shell 访问、执行命令、信息查看等。目标是提供简单易用的命令行界面，同时支持从 multipass 或 libvirt 导入现有 VM。
---

## Task List

### Feature 1: exec 命令改进
Description: 改进 exec 命令的用户体验
- [ ] 1.01 分析 exec 命令是否需要改进
- [ ] 1.02 为 exec 命令添加超时控制

### Feature 2: SSH 密钥管理
Description: 简化 SSH 访问配置流程
- [ ] 2.01 添加 SSH 密钥管理命令
- [ ] 2.02 支持公钥自动分发到 VM

### Feature 3: 网络配置
Description: 支持自定义网络配置
- [ ] 3.01 设计多网络支持架构
- [ ] 3.02 添加网络配置命令

### Feature 4: 快照管理
Description: 添加 VM 快照管理
- [ ] 4.01 设计快照命令结构
- [ ] 4.02 实现快照创建/恢复功能

### Feature 5: 文档完善
Description: 提升文档质量
- [ ] 5.01 完善错误消息和帮助文档
- [ ] 5.02 添加命令示例
