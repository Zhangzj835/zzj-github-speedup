package main

import (
	"fmt"
	"os"

	"github.com/zzj/github-speedup/assets"
	"github.com/zzj/github-speedup/internal/admin"
	"github.com/zzj/github-speedup/internal/app"
	"github.com/zzj/github-speedup/internal/config"
)

func main() {
	elevated, err := admin.EnsureElevated()
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s: 需要管理员权限修改 hosts: %v\n", config.AppName, err)
		os.Exit(1)
	}
	if !elevated {
		// Elevated instance started; exit this non-admin process.
		return
	}
	app.Run(assets.IconICO)
}
