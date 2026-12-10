package app

import (
	"fmt"
	"sync"
	"time"

	"fyne.io/systray"

	"github.com/zzj/github-speedup/internal/config"
	"github.com/zzj/github-speedup/internal/hosts"
)

// Run starts the system tray UI. Blocks until quit.
func Run(icon []byte) {
	systray.Run(func() { onReady(icon) }, onExit)
}

func onReady(icon []byte) {
	systray.SetIcon(icon)
	systray.SetTitle(config.AppName)
	systray.SetTooltip(config.AppName + " — 右键操作")

	mStatus := systray.AddMenuItem("状态: 检测中...", "当前加速状态")
	mStatus.Disable()
	systray.AddSeparator()
	mAccel := systray.AddMenuItem("立即加速", "解析并写入最优 GitHub hosts")
	mRestore := systray.AddMenuItem("恢复 hosts", "移除本工具写入的 hosts 条目")
	systray.AddSeparator()
	mQuit := systray.AddMenuItem("退出", "退出程序")

	var mu sync.Mutex
	var busy bool

	setBusy := func(v bool) {
		mu.Lock()
		busy = v
		mu.Unlock()
		if v {
			mAccel.Disable()
			mRestore.Disable()
		} else {
			mAccel.Enable()
			mRestore.Enable()
		}
	}

	refreshStatus := func() {
		st := hosts.GetStatus()
		mStatus.SetTitle("状态: " + st.Message)
		if st.Active {
			systray.SetTooltip(fmt.Sprintf("%s — %s", config.AppName, st.Message))
		} else {
			systray.SetTooltip(config.AppName + " — 未加速")
		}
	}
	refreshStatus()

	doAccel := func(silent bool) {
		mu.Lock()
		if busy {
			mu.Unlock()
			return
		}
		mu.Unlock()
		setBusy(true)
		mStatus.SetTitle("状态: 加速中...")
		if !silent {
			systray.SetTooltip(config.AppName + " — 加速中...")
		}

		go func() {
			defer setBusy(false)
			mappings, err := hosts.Accelerate()
			if err != nil {
				mStatus.SetTitle("状态: 加速失败")
				systray.SetTooltip(config.AppName + " — 加速失败: " + err.Error())
				return
			}
			githubIP := ""
			for _, m := range mappings {
				if m.Domain == "github.com" {
					githubIP = m.IP
					break
				}
			}
			msg := fmt.Sprintf("已加速 %d 条", len(mappings))
			if githubIP != "" {
				msg = fmt.Sprintf("已加速 %d 条 | github=%s", len(mappings), githubIP)
			}
			mStatus.SetTitle("状态: " + msg)
			systray.SetTooltip(fmt.Sprintf("%s — %s", config.AppName, msg))
		}()
	}

	doRestore := func() {
		mu.Lock()
		if busy {
			mu.Unlock()
			return
		}
		mu.Unlock()
		setBusy(true)
		mStatus.SetTitle("状态: 恢复中...")
		go func() {
			defer setBusy(false)
			if err := hosts.Restore(); err != nil {
				mStatus.SetTitle("状态: 恢复失败")
				systray.SetTooltip(config.AppName + " — 恢复失败: " + err.Error())
				return
			}
			mStatus.SetTitle("状态: 未加速")
			systray.SetTooltip(config.AppName + " — 未加速")
		}()
	}

	go func() {
		for {
			select {
			case <-mAccel.ClickedCh:
				doAccel(false)
			case <-mRestore.ClickedCh:
				doRestore()
			case <-mQuit.ClickedCh:
				systray.Quit()
				return
			}
		}
	}()

	// Auto accelerate on startup, then periodically.
	go func() {
		time.Sleep(800 * time.Millisecond)
		doAccel(true)
		ticker := time.NewTicker(config.AutoRefresh)
		defer ticker.Stop()
		for range ticker.C {
			doAccel(true)
		}
	}()
}

func onExit() {}
