package main

import (
	"fmt"
	"os"

	"github.com/zzj/github-speedup/assets"
	"github.com/zzj/github-speedup/internal/admin"
	"github.com/zzj/github-speedup/internal/app"
	"github.com/zzj/github-speedup/internal/config"
	"github.com/zzj/github-speedup/internal/hosts"
)

func main() {
	elevated, err := admin.EnsureElevated()
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s: 需要管理员权限修改 hosts: %v\n", config.AppName, err)
		os.Exit(1)
	}
	if !elevated {
		return
	}

	if len(os.Args) > 1 && (os.Args[1] == "-once" || os.Args[1] == "--once") {
		runOnce()
		return
	}
	app.Run(assets.IconICO)
}

func runOnce() {
	fmt.Println(config.AppName, "- 正在测速并写入 hosts...")
	mappings, err := hosts.Accelerate()
	if err != nil {
		fmt.Fprintf(os.Stderr, "加速失败: %v\n", err)
		os.Exit(1)
	}
	for _, m := range mappings {
		fmt.Printf("%-16s %s (%dms)\n", m.IP, m.Domain, m.Latency.Milliseconds())
	}
	fmt.Printf("完成，共 %d 条（均已 HTTPS 验证）\n", len(mappings))
}
