// Package platform holds what the app keeps on disk besides music, and where.
package platform

import (
	"os"
	"path/filepath"
)

// dirName 是应用在系统配置与缓存目录下的专属文件夹名。
var dirName = "SPlayMusic-dev"

// UseReleaseDirs 将目录切换为正式发布版路径。
func UseReleaseDirs() { dirName = "SPlayMusic" }

// Dirs are the folders of the app.
type Dirs struct {
	Home  string
	Data  string // the user's settings and library index
	Cache string // what can be made again
}

// UserDirs returns the folders of the app for the user running it.
func UserDirs() (Dirs, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return Dirs{}, err
	}
	config, err := os.UserConfigDir()
	if err != nil {
		return Dirs{}, err
	}
	cache, err := os.UserCacheDir()
	if err != nil {
		return Dirs{}, err
	}
	return Dirs{Home: home, Data: filepath.Join(config, dirName), Cache: filepath.Join(cache, dirName)}, nil
}
