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

## 自动发布

推送形如 `v*` 的 tag 后，GitHub Actions 会自动：

1. 在 `windows-latest` 上编译带图标/清单的 `GitHubSpeedup.exe`
2. 打包 zip
3. 创建 GitHub Release 并挂上 `GitHubSpeedup.exe` 与 zip

```powershell
git tag -a v1.0.3 -m "v1.0.3"
git push github v1.0.3
```

## 原理

1. 汇总候选 IP：内置亚洲节点 + GitHub520 公开 hosts（jsDelivr）+ 公共 DNS A 记录
2. 对每个候选做 **TLS+SNI+HTTP** 实测（不是只测 TCP），淘汰“能连 443 但打不开网页”的假活 IP
3. 关键域名（github.com / api / codeload）必须探测成功，否则拒绝写入；raw/assets 等 CDN 为尽力写入（国内 Fastly 常不稳定）
4. 写入 `C:\Windows\System32\drivers\etc\hosts` 标记块后执行 `ipconfig /flushdns`

## 浏览器仍打不开？

1. 关闭浏览器的 **安全 DNS / DNS over HTTPS**（Chrome/Edge：设置 → 隐私和安全 → 安全 → 使用安全 DNS → 关闭），否则会绕过系统 hosts  
2. 托盘右键 **立即加速** 重新测速（只写入 HTTPS 实测通过的 IP）  
3. 仍异常时可 **恢复 hosts** 后重试，或命令行运行：`GitHubSpeedup.exe -once`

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
