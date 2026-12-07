package notify

import (
	"github.com/gen2brain/beeep"
	"github.com/Arnel-rah/tunepipe/internal/ytdlp"
)

func NotifyTrack(t ytdlp.Track) error {
	title := t.Title
	msg := t.Uploader
	return beeep.Notify(title, msg, "")
}
