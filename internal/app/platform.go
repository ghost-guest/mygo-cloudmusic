package app

import (
	"runtime"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// mobile is whether the app runs on a phone or a tablet: Android or iOS,
// where a window fills the screen, and the bars, the tray, the menu bar and
// the updater have no say.
const mobile = runtime.GOOS == "android" || runtime.GOOS == "ios"

// phoneWidth is the width below which the window shows the phone's layout:
// the sidebar becomes a tab, and the player a bar over the tabs.
const phoneWidth = 760

// phoneScreen tells whether the window shows the phone's layout: a phone,
// or a window narrower than a desktop's least.
func (a *app) phoneScreen(c *ui.Context) bool {
	if mobile {
		return true
	}
	w, _ := c.Size()
	return w < phoneWidth
}

// windowOptions are the main window's: a desktop's title bar, sidebar
// vibrancy and least size, which a phone, whose window fills the screen,
// has none of.
func (a *app) windowOptions(content *ui.Content) mygo.WindowOptions {
	if mobile {
		return mygo.WindowOptions{
			Title:           mygo.App.Name(),
			StateKey:        "main",
			BackgroundColor: "light-dark(#ffffff, #141416)",
			Content:         content,
		}
	}
	return mygo.WindowOptions{
		Title:         mygo.App.Name(),
		Width:         1180,
		Height:        780,
		MinWidth:      880,
		MinHeight:     580,
		StateKey:      "main",
		TitleBarStyle: mygo.TitleBarHidden,
		// As tall as the edge over a page (Linux, Windows).
		TitleBarHeight: buttonsHeight,
		// Inset from the corner, within the sidebar, as macOS 26's apps
		// with a sidebar place them.
		TrafficLightPosition: &mygo.Point{X: 20, Y: 20},
		Vibrancy:             mygo.VibrancySidebar,
		BackgroundColor:      "light-dark(#ffffff, #141416)",
		Content:              content,
	}
}
