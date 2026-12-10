# ZZJ GitHub Speedup

Windows 托盘小工具：一键加速 GitHub 访问（修改系统 hosts）。

## 特性

- **高效**：直连公共 DNS 解析，对候选 IP 做 TCP 443 测速，写入延迟最低的地址
- **简洁**：仅系统托盘，菜单三项——立即加速 / 恢复 hosts / 退出
- **稳定**：hosts 用标记块管理，不污染其他条目；写入前自动备份；失败时回退到公开 hosts 源
- **权限**：自动 UAC 提权（修改 hosts 需要管理员）
- **自动刷新**：启动后立即加速，之后每 6 小时静默刷新

## 使用

1. 运行 `dist\GitHubSpeedup.exe`（首次会弹出 UAC）
2. 托盘出现图标后自动开始加速
3. 右键托盘：
   - **立即加速** — 重新测速并写入 hosts
   - **恢复 hosts** — 删除本工具写入的条目
   - **退出**

## 从源码构建

```powershell
# 需要已安装 Go 1.21+
.\build.ps1
```

产物：`dist\GitHubSpeedup.exe`（单文件，无控制台窗口）。

## 原理

1. 向阿里 / DNSPod / 114 / Google / Cloudflare DNS 直接查询 A 记录（绕过本地污染 DNS）
2. 对每个候选 IP 探测 `443` 连通性与延迟
3. 将最优结果写入 `C:\Windows\System32\drivers\etc\hosts` 中由本工具管理的标记块
4. 执行 `ipconfig /flushdns` 立即生效

标记块示例：

```
# === ZZJ GitHub Speedup Start ===
# Updated: 2026-12-10 14:00:00
20.205.243.166   github.com  # 42ms
...
# === ZZJ GitHub Speedup End ===
```

备份文件：`hosts.zzj-bak-YYYYMMDD-HHMMSS`（同目录，最多保留 5 份）。

## 注意

- 仅影响本机 DNS 静态映射，不是代理/VPN
- 若公司策略锁定 hosts，需管理员或 IT 授权
- 杀软可能提示修改 hosts，选择允许即可
