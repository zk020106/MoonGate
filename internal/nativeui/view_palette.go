package nativeui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	stCmdInputRow = s.Of(
		s.Width(s.Fill),
		s.Height(48),
		s.Padding(0, 14),
		s.Gap(10),
		s.Align(s.Center),
		s.BorderWidth(0, 0, 1, 0),
		s.BorderColor(colBorder),
		s.NoShrink(true),
	)

	stCmdKbd = s.Of(
		s.Padding(2, 6),
		s.Radius(5),
		s.Background(colSurface2),
		s.BorderWidth(1),
		s.BorderColor(colBorder),
		s.Font(fontMono),
		s.FontSize(10),
		s.FontWeight(s.Semibold),
		s.TextColor(colTextMuted),
		s.NoShrink(true),
	)

	stCmdItem = s.Of(
		s.Width(s.Fill),
		s.Height(40),
		s.Padding(0, 10),
		s.Gap(10),
		s.Align(s.Center),
		s.Justify(s.Start),
		s.Radius(8),
		s.Cursor(s.CursorPointer),
		s.TextColor(colText),
		s.Hover(s.Background(colSurface2)),
	)

	stCmdItemActive = s.Of(
		s.Background(colAccentSoft),
		s.Hover(s.Background(colAccentSoft)),
	)

	stCmdFoot = s.Of(
		s.Width(s.Fill),
		s.Padding(8, 14),
		s.Gap(14),
		s.Align(s.Center),
		s.Background(colSurfaceSub),
		s.BorderWidth(1, 0, 0, 0),
		s.BorderColor(colBorder),
		s.NoShrink(true),
	)
)

func (a *App) renderCommandPaletteOverlay() {
	ui.DialogBase(a.cmdOpen, func(backdrop, panel ui.Element) {
		backdrop.Style(stCmdBackdrop)
		panel.Label("快速连接").Style(stCmdPanel, s.Direction(s.Vertical), s.Align(s.Stretch), s.Overflow(s.Clip))

		// Reset highlight index when query changes
		qReady := false
		ui.Watch(a.cmdQuery.Get, func(next, prev string) {
			if !qReady {
				qReady = true
				return
			}
			if next != prev {
				a.cmdActiveIdx.Set(0)
			}
		})

		// Top search input bar
		ui.Row().Style(stCmdInputRow).Children(func() {
			renderIcon(icSearch, 16, colTextSubtle)
			ui.TextInputBase(a.cmdQuery).
				Placeholder("搜索主机、IP、分组或协议...").
				OnTextKey(func(k ui.TextKey) bool {
					entries := a.cmdEntries.Peek()
					n := len(entries)
					switch k.Key {
					case ui.KeyDown:
						if n > 0 {
							idx := a.cmdActiveIdx.Peek()
							a.cmdActiveIdx.Set((idx + 1) % n)
						}
						return true
					case ui.KeyUp:
						if n > 0 {
							idx := a.cmdActiveIdx.Peek()
							a.cmdActiveIdx.Set((idx - 1 + n) % n)
						}
						return true
					case ui.KeyEnter:
						if n > 0 {
							idx := max(0, min(a.cmdActiveIdx.Peek(), n-1))
							e := entries[idx]
							a.quickConnect(e.Resource, e.Service, "")
						}
						return true
					case ui.KeyTab:
						if n > 0 {
							idx := max(0, min(a.cmdActiveIdx.Peek(), n-1))
							e := entries[idx]
							a.openDrawer(e.Resource, e.Service)
						}
						return true
					}
					return false
				}).
				Label("快速连接搜索").
				AutoFocus().
				Style(s.Grow(1), s.MinWidth(0), s.FontSize(14), s.TextColor(colText))
			ui.Text("ESC").Style(stCmdKbd)
		})

		// Results list
		ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill), s.MaxHeight(350), s.Padding(6)).Children(func() {
			ui.Dynamic(func() {
				entries := a.cmdEntries.Get()
				if len(entries) == 0 {
					ui.Column().Style(s.Width(s.Fill), s.Padding(34, 12), s.Align(s.Center)).Children(func() {
						ui.Text("无匹配项").Style(s.FontSize(13), s.TextColor(colTextSubtle))
					})
					return
				}

				ui.Column().Style(s.Width(s.Fill), s.Gap(2)).Children(func() {
					for idx, entry := range entries {
						i := idx
						e := entry
						pv := getProtocolVisual(e.Service.ServiceType)
						lbl := compactServiceLabel(e.Service)
						defTool := a.defaultToolFor(e.Service.ServiceType)

						isActive := func() bool {
							n := len(entries)
							cur := max(0, min(a.cmdActiveIdx.Get(), n-1))
							return cur == i
						}

						ui.ButtonBase().
							Style(stCmdItem, s.When(isActive, stCmdItemActive)).
							OnHover(func(in bool) {
								if in {
									a.cmdActiveIdx.Set(i)
								}
							}).
							OnClick(func() {
								a.quickConnect(e.Resource, e.Service, "")
							}).
							Children(func() {
								renderHostRoleBadge(e.Resource, false)
								ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Align(s.Center), s.Gap(8)).Children(func() {
									hTxt := ui.Text(e.Resource.ResourceName).Style(
										s.FontSize(13), s.FontWeight(s.Semibold), s.SingleLine(true), s.MinWidth(0),
									)
									a.bindPrivacyMask(hTxt, a.hideHostName)
									ipTxt := ui.Text(e.IP).Style(s.Font(a.monoFont), s.FontSize(11.5), s.TextColor(colTextMuted), s.NoShrink(true))
									a.bindPrivacyMask(ipTxt, a.hideAddress)
									if e.Resource.GroupName != "" {
										ui.Box().Style(stGroupChip).Children(func() {
											gTxt := ui.Text(e.Resource.GroupName).Style(s.SingleLine(true))
											a.bindPrivacyMask(gTxt, a.hideGroup)
										})
									}
								})

								ui.Row().Style(s.Align(s.Center), s.Gap(6), s.NoShrink(true)).Children(func() {
									// Protocol pill
									ui.Row().Style(
										s.Height(22), s.Padding(0, 7), s.Gap(4), s.Align(s.Center),
										s.Radius(6), s.Background(pv.BG), s.TextColor(pv.FG),
										s.FontSize(11), s.FontWeight(s.Semibold),
									).Children(func() {
										renderIcon(pv.Icon, 11, pv.FG)
										ui.Text(lbl).Style(s.NoWrap(true))
									})

									// Default tool chip
									ui.Row().Style(
										s.Height(22), s.Padding(0, 7), s.Gap(5), s.Align(s.Center),
										s.Radius(6), s.Background(colSurface), s.BorderWidth(1), s.BorderColor(colBorder),
										s.FontSize(11), s.TextColor(colTextMuted),
									).Children(func() {
										if defTool != nil {
											renderToolIcon(defTool, 13)
											ui.Text(defTool.Name).Style(s.NoWrap(true))
										} else {
											renderIcon(icBolt, 11, colAccent)
											ui.Text("连接").Style(s.NoWrap(true))
										}
									})
								})
							})
					}
				})
			})
		})

		// Footer keyboard hints
		ui.Row().Style(stCmdFoot).Children(func() {
			cmdHint("↑↓", "选择")
			cmdHint("Enter", "直连")
			cmdHint("Tab", "选账号/工具")
		})
	})
}

func cmdHint(key, label string) {
	ui.Row().Style(s.Align(s.Center), s.Gap(5)).Children(func() {
		ui.Text(key).Style(stCmdKbd)
		ui.Text(label).Style(s.FontSize(11.5), s.TextColor(colTextMuted))
	})
}
