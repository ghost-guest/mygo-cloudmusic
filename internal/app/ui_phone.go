package app

import (
	"time"

	"github.com/egoist/mygo/ui"

	"netease-music-mygo/internal/netease"
)

// The phone's layout: the page fills the window, with a bar of what plays
// over a row of tabs. The sidebar, which a desktop has room for, is the
// third tab's page.

const (
	phoneTop       = 46 // the band the back and forward buttons sit in
	phoneBarHeight = 62 // what plays, over the tabs
	phoneTabHeight = 58 // the tabs
)

// phoneTab is which of the phone's tabs shows: the page of its route, the
// search, or the sidebar's own lists.
type phoneTab int

const (
	phoneHome phoneTab = iota
	phoneSearch
	phoneMine
)

// phoneSearchLanding is 搜索 before a word: the field a phone has no
// sidebar for, and the kinds of thing to look for.
func (a *app) phoneSearchLanding(c *ui.Context) {
	top, bottom := a.insets(c)
	ui.Scroll(c.Key("search-landing")).Fill().Padding(top, pagePad-12, bottom+24, pagePad-12).Children(func() {
		a.searchField(c)
		a.searchSourceSelect(c)
		ui.Text(c, "搜歌曲、歌手、专辑、歌单、播客").FontSize(13).TextColor(a.pal.muted).Margin(10, 0, 0, 0)
	})
}

// phoneBody is the window's content on a phone: the page, or the sidebar
// as a page of its own, what plays, and the tabs.
func (a *app) phoneBody(c *ui.Context) {
	p := a.pal
	ui.Column(c).Fill().Children(func() {
		ui.Box(c.Key("main")).Grow(1).Background(p.bg).Children(func() {
			if a.phone == phoneMine {
				a.phoneMinePage(c)
			} else {
				a.content(c)
			}
			a.pageTop(c)
		})
		a.phonePlayerBar(c)
		a.phoneTabs(c)
	})
}

// phoneMinePage shows the sidebar's lists at the width of the window: the
// search field, the app's pages, and the listener's playlists.
func (a *app) phoneMinePage(c *ui.Context) {
	ui.Scroll(c.Key("mine")).TrackScroll(&a.navScroll).Fill().Padding(phoneTop, 12, 12, 14).Gap(4).Children(func() {
		a.searchField(c)
		a.searchSourceSelect(c)
		a.navItem(c, iconHome, "为你推荐", route{page: pageHome})
		a.navItem(c, iconDaily, "每日推荐", route{page: pageDaily})
		a.navItem(c, iconRadio, "私人 FM", route{page: pageFM})
		a.navItem(c, iconCharts, "排行榜", route{page: pageCharts})
		a.navItem(c, iconPodcast, "播客", route{page: pagePodcasts})
		a.myPlaylists(c, "我的歌单", a.mine, true, &a.mineCollapsed)
		a.myPlaylists(c, "收藏的歌单", a.saved, false, &a.savedCollapsed)
		a.accountRow(c)
		a.phoneSettingsRow(c)
		ui.Box(c).Height(8)
	})
}

// phoneSettingsRow opens the settings, which a phone has no menu bar to
// open them from and no account popover before signing in.
func (a *app) phoneSettingsRow(c *ui.Context) {
	p := a.pal
	b := ui.ButtonBase(c.Key("phone-settings")).Height(34).PaddingX(10).Gap(10).Radius(8).
		AlignItems(ui.Center).Justify(ui.Start).FocusRing(false).Label("设置")
	bg := ui.Transparent
	if b.Hovered() {
		bg = p.hover
	}
	b.Background(b.AnimateColor("bg", bg, ui.Animation{Duration: 120 * time.Millisecond}))
	b.Children(func() {
		ui.Icon(c, iconSettings).Size(17, 17).TextColor(p.text)
		ui.Text(c, "设置").FontSize(13.5).FontWeight(500).TextColor(p.text)
	})
	if b.Clicked() {
		a.openSettings()
	}
}

// phonePlayerBar shows what plays, over the tabs: the cover, its name and
// its artists, and the buttons that play it or the next song. A tap
// anywhere else opens Now Playing.
func (a *app) phonePlayerBar(c *ui.Context) {
	p := a.pal
	tr := a.pl.Current()
	a.tickTimes(c)
	if tr == nil {
		ui.Box(c).Height(0)
		return
	}
	ui.Row(c).Key("phone-bar").Height(phoneBarHeight).PaddingX(12).Gap(10).
		AlignItems(ui.Center).Background(p.sidebar).BorderWidth(1, 0, 0, 0).BorderColor(p.hairline).Children(func() {
		info := ui.ButtonBase(c.Key("phone-info")).Grow(1).AlignItems(ui.Center).Gap(12).FocusRing(false).Label("打开正在播放")
		info.Children(func() {
			a.cover(c, tr.Album.PicURL, 96, 44, 6)
			ui.Column(c).Grow(1).Shrink(1).MinWidth(0).Gap(2).Children(func() {
				ui.Text(c, tr.Name).FontSize(13.5).FontWeight(600).SingleLine()
				var sub string
				color := p.muted
				switch {
				case a.picked.id == tr.ID:
					sub = a.picked.heard
				case a.pl.Loading():
					sub = "正在缓冲…"
				case a.pl.Err() != "":
					sub, color = a.pl.Err(), p.accent
				}
				if sub == "" {
					// Plain text, not a link: on a phone the whole bar opens Now
					// Playing, and an artist's page was taking the tap.
					ui.Text(c, tr.ArtistNames()).FontSize(11.5).TextColor(p.muted).SingleLine()
				} else {
					ui.Text(c, sub).FontSize(11.5).TextColor(color).SingleLine()
				}
			})
		})
		if info.Clicked() {
			a.nowPlaying = true
		}
		if playButton(c, a.pl.Playing(), 30, p.text).Clicked() {
			a.pl.TogglePlay()
		}
		if iconButton(c, iconNext, 20, p.text.Alpha(0.8), "下一首").Clicked() {
			a.pl.Next()
		}
	})
}

// phoneTabs are the tabs at the foot of the window: the page, the search,
// and the sidebar's lists. The bar of what plays sits over them.
func (a *app) phoneTabs(c *ui.Context) {
	p := a.pal
	ui.Row(c).Key("phone-tabs").Height(phoneTabHeight).Background(p.sidebar).
		BorderWidth(1, 0, 0, 0).BorderColor(p.hairline).PaddingX(8).Children(func() {
		a.phoneTab(c, "推荐", iconHome, a.phone == phoneHome, func() {
			a.phone = phoneHome
			if a.route.page == pageSearch {
				a.show(route{page: pageHome})
			}
		})
		a.phoneTab(c, "搜索", iconSearch, a.phone == phoneSearch, func() {
			a.phone = phoneSearch
			a.nowPlaying = false
			a.show(route{page: pageSearch, kind: netease.SearchSongs})
		})
		a.phoneTab(c, "我的", iconUser, a.phone == phoneMine, func() {
			a.phone = phoneMine
			a.nowPlaying = false
			if a.profile != nil {
				a.loadMine(a.profile.UserID)
			}
		})
	})
}

// phoneTab is one of the tabs: its icon over its name, in the accent when
// it shows.
func (a *app) phoneTab(c *ui.Context, label string, icon *ui.SVG, selected bool, tap func()) {
	p := a.pal
	color := p.muted
	if selected {
		color = p.accent
	}
	b := ui.ButtonBase(c.Key("tab-" + label)).Grow(1).AlignItems(ui.Center).Justify(ui.Center).Gap(3).
		FocusRing(false).Radius(10).Label(label)
	b.Children(func() {
		ui.Icon(c, icon).Size(20, 20).TextColor(color)
		ui.Text(c, label).FontSize(10.5).FontWeight(500).TextColor(color)
	})
	if b.Clicked() {
		tap()
	}
}

// phoneBack is what a phone's back leaves first: Now Playing, then the
// sidebar's page, then a page the listener opened. It reports whether it
// had something to leave.
func (a *app) phoneBack() bool {
	if a.nowPlaying {
		a.nowPlaying = false
		return true
	}
	if a.phone == phoneMine {
		a.phone = phoneHome
		return true
	}
	if len(a.history) > 0 {
		a.back()
		return true
	}
	return false
}

// nowPlayingPhone is Now Playing on a phone, where the cover goes over the
// words rather than beside them: the cover, what plays, its controls, the
// tabs, and what they show filling what is left.
func (a *app) nowPlayingPhone(c *ui.Context, tr *netease.Track, art *artwork, accent ui.Color, w, h float32) {
	pl := a.pl
	// The stage and the wall are a wide window's: on a phone the words
	// show, and the queue with them.
	if a.npPane == paneWall || a.npPane == paneStage {
		a.npPane = a.lyricsPaneChosen()
	}
	ui.Column(c).Absolute().Top(0).Left(0).Right(0).Bottom(0).Children(func() {
		ui.Row(c).Height(phoneTop).Padding(0, 10).AlignItems(ui.Center).Children(func() {
			if iconButton(c.Key("np-close"), iconDown, 22, white.Alpha(0.8), "关闭").Clicked() {
				a.nowPlaying = false
			}
			ui.Spacer(c)
			ui.Text(c, "正在播放").FontSize(11.5).FontWeight(600).TextColor(white.Alpha(0.55))
			ui.Spacer(c)
			if iconButton(c.Key("np-queue"), iconQueue, 18, white.Alpha(0.8), "播放队列").Clicked() {
				a.choosePane(paneQueue)
			}
		})

		ui.Column(c).Padding(0, 18, 14, 18).Children(func() {
			size := min(w-84, h*0.32)
			ui.Row(c).Justify(ui.Center).Margin(0, 0, 12, 0).Children(func() { a.npCover(c, tr, art, size) })
			ui.Row(c).Gap(6).AlignItems(ui.Center).Margin(0, 0, 2, 0).Children(func() {
				ui.Column(c).Grow(1).Shrink(1).MinWidth(0).Gap(3).Children(func() {
					if r := pl.Radio(); r != "" {
						a.radioChip(c, r)
					}
					ui.Text(c, tr.Name).FontSize(18).FontWeight(700).SingleLine()
					a.artistLinks(c, tr, white.Alpha(0.6), white, true).FontSize(12.5).SingleLine()
				})
				a.likeButton(c.Key("like"), tr, 20, white.Alpha(0.7))
				a.songMenu(c.Key("more"), tr, 20, white.Alpha(0.7))
			})
			a.scrubber(c.Key("np-scrub"), &a.npScrub, white.Alpha(0.18), white.Alpha(0.9), 16, accent.Mix(white, 0.35))
			ui.Row(c).Height(14).AlignItems(ui.Center).Children(func() {
				ui.Text(c, clock(pl.Position())).FontSize(10).FontFeatures("tnum").TextColor(white.Alpha(0.5))
				ui.Spacer(c)
				qualityBadge(c, pl.Stream())
				ui.Spacer(c)
				status := "-" + clock(pl.Duration()-pl.Position())
				if pl.Loading() {
					status = "正在缓冲…"
				}
				ui.Text(c, status).FontSize(10).FontFeatures("tnum").TextColor(white.Alpha(0.5))
			})
			a.transport(c, white, white.Alpha(0.45), accent, 26)
		})

		ui.Row(c).Height(npTabsHeight).Gap(6).Padding(0, 14).AlignItems(ui.Center).Children(func() { a.paneTabs(c) })
		ui.Column(c).Grow(1).Padding(0, 8).Children(func() {
			switch a.npPane {
			case paneComments:
				a.commentsPane(c, tr)
			case paneProgram:
				a.programPane(c, tr)
			case paneCaptions:
				a.captionsPane(c, tr, h)
			case paneQueue:
				a.queuePane(c)
			default:
				a.lyricsPane(c, tr, h)
			}
		})
	})
}
