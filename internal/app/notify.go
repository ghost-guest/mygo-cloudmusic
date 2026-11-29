package app

import (
	"context"
	"strings"
	"time"

	"netease-music-mygo/internal/netease"
	"netease-music-mygo/plugins/mediasession"
)

// A phone shows what plays in its notification shade, on its lock screen and
// its headphones' buttons, and keeps the app's audio playing through a
// foreground service: the plugin's session. The app tells it what plays as
// that changes, and its buttons play, pause, skip and seek.

// useMediaSession hears the notification's buttons. It must run before
// App.Run, so that a press that starts the process finds its handler.
func (a *app) useMediaSession() {
	mediasession.OnCommand(func(c mediasession.Command) {
		a.post(func() {
			switch c.Action {
			case "play":
				if !a.pl.Playing() {
					a.pl.TogglePlay()
				}
			case "pause":
				if a.pl.Playing() {
					a.pl.TogglePlay()
				}
			case "next":
				a.pl.Next()
			case "prev":
				a.pl.Prev()
			case "seek":
				a.pl.Seek(time.Duration(c.Position) * time.Millisecond)
			}
			a.syncNotification()
		})
	})
}

// syncNotification tells the notification what plays, where it is and
// whether it plays, starting the session with the first song.
func (a *app) syncNotification() {
	if !mobile || !mediasession.Available() {
		return
	}
	tr := a.pl.Current()
	if tr == nil {
		return
	}
	st := mediasession.State{
		Title:    tr.Name,
		Artist:   artistNames(tr),
		Album:    tr.Album.Name,
		Playing:  a.pl.Playing(),
		Position: a.pl.Position().Milliseconds(),
		Duration: a.pl.Duration().Milliseconds(),
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if !a.notifyStarted {
		if err := mediasession.Start(ctx, st); err == nil {
			a.notifyStarted = true
		}
		return
	}
	_ = mediasession.Update(ctx, st)
}

// artistNames is a track's artists, as the notification shows them.
func artistNames(tr *netease.Track) string {
	names := make([]string, 0, len(tr.Artists))
	for _, ar := range tr.Artists {
		names = append(names, ar.Name)
	}
	return strings.Join(names, ", ")
}
