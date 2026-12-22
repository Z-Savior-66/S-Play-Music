package plugin

import (
	"embed"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

//go:embed all:bundled/multisource
var bundledFiles embed.FS

// BundledPlugin 描述随应用内置打包的默认扩展。
type BundledPlugin struct {
	ID            string
	Origin        string
	DefaultSource bool
	root          string
}

var bundledPlugins = []BundledPlugin{
	{
		ID:            "multisource",
		Origin:        "https://github.com/Linmord/ypm-plugin-lingaiyuelx",
		DefaultSource: true,
		root:          "bundled/multisource",
	},
}

// BundledPlugins 返回所有随应用内置打包的默认扩展元信息。
func BundledPlugins() []BundledPlugin {
	return slices.Clone(bundledPlugins)
}

// SeedBundled 将尚未初始化过的内置扩展释放到 plugins 根目录。
// 已记录在 seeded 中的扩展不会再次释放，避免用户手动卸载后被强行恢复；
// 若目标目录已存在，则保留用户现有版本不覆盖。
func SeedBundled(root string, seeded []string) (installed []BundledPlugin, newlySeeded []string, err error) {
	if err := os.MkdirAll(root, 0o755); err != nil {
		return nil, nil, err
	}
	for _, bp := range bundledPlugins {
		if slices.Contains(seeded, bp.ID) {
			continue
		}
		target := filepath.Join(root, bp.ID)
		if _, statErr := os.Lstat(target); statErr == nil {
			newlySeeded = append(newlySeeded, bp.ID)
			continue
		}
		if err := extractBundled(bp, root, target); err != nil {
			return installed, newlySeeded, err
		}
		installed = append(installed, bp)
		newlySeeded = append(newlySeeded, bp.ID)
	}
	return installed, newlySeeded, nil
}

func extractBundled(bp BundledPlugin, root, target string) error {
	stage := filepath.Join(root, fmt.Sprintf(".staging-bundled-%s-%d", bp.ID, time.Now().UnixMicro()))
	if err := os.MkdirAll(stage, 0o755); err != nil {
		return err
	}
	ok := false
	defer func() {
		if !ok {
			_ = os.RemoveAll(stage)
		}
	}()
	sub, err := fs.Sub(bundledFiles, bp.root)
	if err != nil {
		return err
	}
	err = fs.WalkDir(sub, ".", func(rel string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if rel == "." {
			return nil
		}
		dst := inside(stage, rel)
		if dst == "" {
			return nil
		}
		if d.IsDir() {
			return os.MkdirAll(dst, 0o755)
		}
		data, err := fs.ReadFile(sub, rel)
		if err != nil {
			return err
		}
		var mode os.FileMode
		if strings.EqualFold(path.Ext(rel), ".sh") {
			mode = 0o755
		}
		return writeFile(dst, data, mode)
	})
	if err != nil {
		return err
	}
	if err := os.Rename(stage, target); err != nil {
		if err := copyDir(stage, target); err != nil {
			return err
		}
		_ = os.RemoveAll(stage)
	}
	ok = true
	return nil
}
