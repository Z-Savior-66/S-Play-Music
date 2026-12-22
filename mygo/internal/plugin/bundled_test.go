package plugin

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestSeedBundledExtractsAndStartsInSandbox(t *testing.T) {
	root := filepath.Join(t.TempDir(), "plugins")
	dataRoot := filepath.Join(t.TempDir(), "plugin-data")

	installed, newlySeeded, err := SeedBundled(root, nil)
	if err != nil {
		t.Fatalf("SeedBundled failed: %v", err)
	}
	if len(installed) != 1 || installed[0].ID != "multisource" || !installed[0].DefaultSource {
		t.Fatalf("unexpected installed: %+v", installed)
	}
	if !slices.Equal(newlySeeded, []string{"multisource"}) {
		t.Fatalf("unexpected newlySeeded: %v", newlySeeded)
	}

	dir := filepath.Join(root, "multisource")
	for _, rel := range []string{
		"plugin.json",
		"index.js",
		"icon.png",
		"LICENSE",
		filepath.Join("console", "启动管理控制台.bat"),
		filepath.Join("locales", "zh-CN.json"),
		filepath.Join("providers", "netease", "api.js"),
		filepath.Join("providers", "qq", "api.js"),
	} {
		if !exists(filepath.Join(dir, rel)) {
			t.Errorf("missing bundled file: %s", rel)
		}
	}

	// 在 QuickJS 沙箱中真实启动内置扩展，验证零错误加载并暴露核心音源能力。
	started, failed, skipped := StartAll(root, SourceOptions{
		DataRoot:   dataRoot,
		Language:   "zh-CN",
		AppVersion: "3.2.0",
	}, nil, nil)
	for _, s := range started {
		defer s.Close()
	}
	if len(failed) != 0 || len(skipped) != 0 || len(started) != 1 {
		t.Fatalf("StartAll got started=%d failed=%+v skipped=%+v", len(started), failed, skipped)
	}
	src := started[0]
	if src.ID() != "multisource" || src.Info().Name != "默认插件" {
		t.Fatalf("unexpected plugin info: id=%q name=%q", src.ID(), src.Info().Name)
	}
	for _, op := range []Op{OpSearch, OpStream, OpHome, OpLyrics} {
		if !src.Can(op) {
			t.Errorf("bundled plugin does not support %s", op)
		}
	}
}

func TestSeedBundledRespectsUninstallAndExistingDir(t *testing.T) {
	root := filepath.Join(t.TempDir(), "plugins")

	// 已记录在 seeded 中时，即使目录被用户删除也不应重新释放。
	installed, newlySeeded, err := SeedBundled(root, []string{"multisource"})
	if err != nil {
		t.Fatal(err)
	}
	if len(installed) != 0 || len(newlySeeded) != 0 || exists(filepath.Join(root, "multisource")) {
		t.Fatalf("re-seeded uninstalled plugin: installed=%+v newly=%v", installed, newlySeeded)
	}

	// 若用户已手动安装同 ID 目录，保留现有内容不覆盖，但标记为已初始化。
	existing := filepath.Join(root, "multisource")
	write(t, filepath.Join(existing, "marker.txt"), "user-version")
	installed, newlySeeded, err = SeedBundled(root, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(installed) != 0 || !slices.Equal(newlySeeded, []string{"multisource"}) {
		t.Fatalf("unexpected result for existing dir: installed=%+v newly=%v", installed, newlySeeded)
	}
	b, err := os.ReadFile(filepath.Join(existing, "marker.txt"))
	if err != nil || string(b) != "user-version" {
		t.Fatalf("existing plugin overwritten: %q %v", string(b), err)
	}
}
