//go:build linux && !e2e

package main

import (
	"log"
	"os"
	"path/filepath"
	"strconv"

	"github.com/Z-Savior-66/S-Play-Music/mygo/internal/platform"
	"github.com/Z-Savior-66/S-Play-Music/mygo/internal/ui/shell"
)

// Linux 发送桌面通知时使用应用显示名，不依赖是否已安装 desktop 文件。
func init() { notifier = &linuxNotifier{} }

type linuxNotifier struct{ n platform.Notifications }

func (l *linuxNotifier) Notify(n shell.TrackNotice) {
	go func() {
		icon := ""
		if len(n.Art) > 0 {
			dir := filepath.Join(os.TempDir(), "splaymusic-notify-"+strconv.Itoa(os.Getuid()))
			path := filepath.Join(dir, "art.jpg")
			if os.MkdirAll(dir, 0o700) == nil && os.WriteFile(path, n.Art, 0o600) == nil {
				icon = path
			}
		}
		if err := l.n.Show(icon, n.Title, n.Body); err != nil {
			log.Printf("notification: %v", err)
		}
	}()
}
