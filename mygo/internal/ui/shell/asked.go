package shell

import (
	"time"

	"github.com/Z-Savior-66/S-Play-Music/mygo/internal/app/lyrics"
	"github.com/Z-Savior-66/S-Play-Music/mygo/internal/app/playback"
	"github.com/Z-Savior-66/S-Play-Music/mygo/internal/plugin"
)

// PlayerAnswer is what a plugin is told of the song playing, for the op of
// host.player it asked; on the main thread.
func PlayerAnswer(op string, p *playback.Playback, words *lyrics.Lyrics) any {
	if op == "player.current" {
		return plugin.PlayerState(p.Current().Peek(), p.Playing().Peek(), p.Position().Peek(), p.Duration().Peek(), time.Now())
	}
	return lyricsAnswer(p, words)
}

func lyricsAnswer(p *playback.Playback, words *lyrics.Lyrics) map[string]any {
	t, shown := p.Current().Peek(), words.Song()
	if t == nil || shown == nil || shown.Key() != t.Key() {
		return plugin.PlayerLyrics(t, t != nil, nil)
	}
	return plugin.PlayerLyrics(t, words.Loading().Peek(), words.Words())
}
