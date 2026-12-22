package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/Z-Savior-66/S-Play-Music/mygo/internal/app/settings"
	"github.com/Z-Savior-66/S-Play-Music/mygo/internal/platform"
)

func TestSeedBundledPluginsDefaultsAndRespectsUserChoice(t *testing.T) {
	dataDir := t.TempDir()
	pluginsDir := filepath.Join(dataDir, "plugins")
	prefs := settings.New(platform.NewPrefsFile(dataDir))

	// 首次启动：自动释放内置扩展、登记 GitHub 更新源并默认设为当前音源。
	seedBundledPlugins(pluginsDir, prefs)
	if got := prefs.Source(); got != "multisource" {
		t.Fatalf("default source = %q, want multisource", got)
	}
	pp := prefs.Plugins()
	if !slices.Contains(pp.BundledSeeded, "multisource") {
		t.Fatalf("BundledSeeded missing multisource: %v", pp.BundledSeeded)
	}
	if pp.PluginOrigins["multisource"] != "https://github.com/Linmord/ypm-plugin-lingaiyuelx" {
		t.Fatalf("unexpected origin: %q", pp.PluginOrigins["multisource"])
	}
	if _, err := os.Stat(filepath.Join(pluginsDir, "multisource", "plugin.json")); err != nil {
		t.Fatalf("bundled plugin not extracted: %v", err)
	}

	// 用户切换回本地音乐并卸载后再次启动：不再重装，也不覆盖用户的音源选择。
	prefs.SetSource("local")
	if err := os.RemoveAll(filepath.Join(pluginsDir, "multisource")); err != nil {
		t.Fatal(err)
	}
	seedBundledPlugins(pluginsDir, prefs)
	if got := prefs.Source(); got != "local" {
		t.Fatalf("source overwritten to %q", got)
	}
	if _, err := os.Stat(filepath.Join(pluginsDir, "multisource")); !os.IsNotExist(err) {
		t.Fatalf("uninstalled bundled plugin was recreated")
	}

	// 已选定其他音源的老配置：自动安装内置扩展，但保留原有音源选择。
	dataDir2 := t.TempDir()
	prefs2 := settings.New(platform.NewPrefsFile(dataDir2))
	prefs2.SetSource("custom.source")
	seedBundledPlugins(filepath.Join(dataDir2, "plugins"), prefs2)
	if got := prefs2.Source(); got != "custom.source" {
		t.Fatalf("existing source overwritten: %q", got)
	}
	if _, err := os.Stat(filepath.Join(dataDir2, "plugins", "multisource", "plugin.json")); err != nil {
		t.Fatalf("bundled plugin not installed for existing user: %v", err)
	}
}
