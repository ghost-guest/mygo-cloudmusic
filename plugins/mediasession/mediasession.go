// Package mediasession keeps the music playing while the app is off screen:
// Android's foreground service, its notification with the transport buttons,
// its lock screen, and the audio focus that stops when another app plays.
// Elsewhere, and without the plugin, every call reports
// errors.ErrUnsupported.
//
//	mediasession.OnCommand(func(c mediasession.Command) {
//		switch c.Action {
//		case "play": player.Play()
//		case "pause": player.Pause()
//		case "next": player.Next()
//		case "prev": player.Prev()
//		case "seek": player.Seek(time.Duration(c.Position) * time.Millisecond)
//		}
//	})
//	mediasession.Update(mediasession.State{Title: "春", Artist: "维瓦尔第", Playing: true})
package mediasession

import (
	"context"
	"encoding/json"
	"errors"
	"sync"

	"github.com/egoist/mygo"
)

const pluginID = "mediasession"

// State is what the notification shows, and what its buttons act on.
type State struct {
	Title    string
	Artist   string
	Album    string
	Playing  bool
	Position int64 // milliseconds
	Duration int64 // milliseconds
}

// Command is a press of one of the notification's buttons, or of the
// system's: the key of a headset, a lock screen, a car.
type Command struct {
	Action   string `json:"action"`   // play, pause, next, prev, seek
	Position int64  `json:"position"` // milliseconds, for seek
}

var handlers struct {
	sync.Mutex
	fn func(Command)
}

// init hears the session's buttons, whether or not the app handles them.
func init() {
	mygo.Native(pluginID).On("command", func(data []byte) {
		var c Command
		if json.Unmarshal(data, &c) != nil {
			return
		}
		handlers.Lock()
		fn := handlers.fn
		handlers.Unlock()
		if fn != nil {
			fn(c)
		}
	})
}

// Available reports whether the app has the plugin: Android.
func Available() bool { return mygo.Native(pluginID).Available() }

// OnCommand says what the notification's buttons do, for the length of the
// app.
func OnCommand(fn func(Command)) {
	handlers.Lock()
	handlers.fn = fn
	handlers.Unlock()
}

// Start shows the notification and starts the foreground service, which
// keeps the app's audio playing while it is in the background.
func Start(ctx context.Context, s State) error {
	return call(ctx, "start", s)
}

// Update tells the notification what plays, where it is, and whether it
// plays: call it as those change, not each frame.
func Update(ctx context.Context, s State) error {
	return call(ctx, "update", s)
}

// Stop hides the notification and ends the foreground service.
func Stop(ctx context.Context) error {
	return mygo.Native(pluginID).Call(ctx, "stop", nil, nil)
}

func call(ctx context.Context, method string, s State) error {
	if !Available() {
		return errors.ErrUnsupported
	}
	return mygo.Native(pluginID).Call(ctx, method, map[string]any{
		"title":    s.Title,
		"artist":   s.Artist,
		"album":    s.Album,
		"playing":  s.Playing,
		"position": float64(s.Position) / 1000,
		"duration": float64(s.Duration) / 1000,
	}, nil)
}
