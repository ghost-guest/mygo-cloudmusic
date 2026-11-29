// Package display asks the window to draw at a pace. A phone's panel can
// refresh faster than this app's frames come, and a frame that misses a
// 120 Hz refresh looks worse than frames that keep to a 60 Hz one.
//
//	display.Pace(ctx, 60)
package display

import (
	"context"
	"errors"

	"github.com/egoist/mygo"
)

const pluginID = "display"

// Available reports whether the app has the plugin: Android.
func Available() bool { return mygo.Native(pluginID).Available() }

// Pace asks the window to draw at hz frames a second, and the display to
// refresh at that rate while it shows the app. A system that cannot change
// its refresh keeps its own, and frames come as they come.
func Pace(ctx context.Context, hz float64) error {
	if !Available() {
		return errors.ErrUnsupported
	}
	return mygo.Native(pluginID).Call(ctx, "pace", map[string]any{"hz": hz}, nil)
}
