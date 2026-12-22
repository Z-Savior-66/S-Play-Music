//go:build windows

package main

import (
	"log"
	"os"
	"path/filepath"

	"github.com/Z-Savior-66/S-Play-Music/mygo/internal/platform"
	"github.com/Z-Savior-66/S-Play-Music/mygo/internal/ui/assets"
	"github.com/Z-Savior-66/S-Play-Music/mygo/internal/ui/l10n"
)

func init() {
	registerAppID = func(dataDir string) {
		icon := filepath.Join(dataDir, "app_icon.png")
		if os.WriteFile(icon, assets.AppIconPNG(), 0o644) != nil {
			icon = ""
		}
		if err := platform.UseWindowsAppID(l10n.AppName, icon); err != nil {
			log.Printf("app ID: %v", err)
		}
	}
}
