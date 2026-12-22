package main

import (
	"log"
	"slices"

	"github.com/Z-Savior-66/S-Play-Music/mygo/internal/app/settings"
	"github.com/Z-Savior-66/S-Play-Music/mygo/internal/platform"
	"github.com/Z-Savior-66/S-Play-Music/mygo/internal/plugin"
)

// seedBundledPlugins 在首次启动时释放仓库内置的默认扩展，
// 并为尚未选定音乐源的新配置默认启用内置音源。
func seedBundledPlugins(pluginsDir string, prefs *settings.Settings) {
	current := prefs.Prefs()
	installed, newlySeeded, err := plugin.SeedBundled(pluginsDir, current.BundledSeeded)
	if err != nil {
		log.Printf("plugins: seed bundled: %v", err)
	}
	if len(newlySeeded) == 0 && len(installed) == 0 {
		return
	}
	prefs.EditPlugins(func(p *platform.PluginPrefs) {
		for _, id := range newlySeeded {
			if !slices.Contains(p.BundledSeeded, id) {
				p.BundledSeeded = append(p.BundledSeeded, id)
			}
		}
		if len(installed) == 0 {
			return
		}
		if p.PluginOrigins == nil {
			p.PluginOrigins = map[string]string{}
		}
		for _, bp := range installed {
			if bp.Origin != "" && p.PluginOrigins[bp.ID] == "" {
				p.PluginOrigins[bp.ID] = bp.Origin
			}
		}
	})
	// 仅在用户尚未显式选择过任何音源时，自动切换为默认内置扩展。
	if current.Source == "" {
		disabled := prefs.Plugins().DisabledPlugins
		for _, bp := range installed {
			if bp.DefaultSource && !slices.Contains(disabled, bp.ID) {
				prefs.SetSource(bp.ID)
				break
			}
		}
	}
}
