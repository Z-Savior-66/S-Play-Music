package shell_test

import (
	"testing"
	"time"

	"github.com/Z-Savior-66/S-Play-Music/mygo/internal/app/navigation"
)

// 验证默认扩展（multisource / 默认插件）启用时，本地音乐的设置入口、音乐库与搜索均合并承载；
// 禁用该扩展后自动回退恢复独立的「本地音乐」卡片。
func TestLocalMusicMergedIntoDefaultExtension(t *testing.T) {
	w := openPlugins(t)

	// 安装并切换到默认扩展 ID（multisource）
	body := `
export function search({ kind }) {
  if (kind === "tracks") return { tracks: [{ id: "r1", name: "Online Song 1", duration: 180000, artists: [{ id: "ra1", name: "在线歌手" }], album: { id: "ral1", name: "在线专辑" } }] };
  return {};
}
export function home() { return { sections: [] }; }
`
	w.addSource("multisource", body, `,"name":"默认插件"`)
	w.plugins.SetSource("multisource")
	w.step(300 * time.Millisecond)

	// 1. 设置 → 插件：独立「本地音乐」卡片被合并隐藏，仅展示「默认插件」
	w.waitFor("默认插件")
	if w.HasText("播放电脑上的音乐文件") {
		t.Fatalf("local card still shown separately: %q", w.Texts())
	}

	// 2. 打开「默认插件」设置弹窗，应内嵌本地「音乐文件夹」管理区
	w.clickLast("设置")
	w.waitFor("音乐文件夹")
	if !w.HasText("添加文件夹") {
		t.Fatalf("local folder controls missing in default plugin settings: %q", w.Texts())
	}
	w.click("关闭")
	w.step(300 * time.Millisecond)

	// 3. 音乐库顶栏应提供「本地音乐」标签页，可直接浏览本地曲目
	w.app.Navigation.Go(navigation.Route{Page: navigation.Library, Tab: navigation.Albums})
	w.waitFor("本地音乐")
	w.click("本地音乐")
	w.waitFor("Song 1")

	// 4. 在「默认插件」下搜索，应同时展示本地与在线命中结果
	w.find("Song 1")
	w.waitFor("Online Song 1")
	if !w.HasText("Song 1") {
		t.Fatalf("local search hit missing under default plugin: %q", w.Texts())
	}

	// 5. 禁用「默认插件」后，应自动回退恢复独立的「本地音乐」卡片
	w.plugins.SetEnabled("multisource", false)
	w.app.Navigation.Go(navigation.Route{Page: navigation.Settings})
	w.click("插件")
	w.waitFor("播放电脑上的音乐文件")
}
