package nativeui

import (
	"slices"
	"strconv"
	"strings"

	"moongate/internal/bastion"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	stSbItem = s.Of(
		s.Width(s.Fill),
		s.Height(31),
		s.Padding(0, 9),
		s.Gap(8),
		s.Align(s.Center),
		s.Justify(s.Start),
		s.Radius(8),
		s.TextColor(colTextMuted),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(colSurfaceHover), s.TextColor(colText)),
	)

	stSbItemActive = s.Of(
		s.Background(colSurface),
		s.TextColor(colText),
		s.FontWeight(s.Semibold),
		s.Shadow(
			s.BoxShadow{Y: 1, Blur: 2, Color: colShadowSm},
			s.BoxShadow{Y: 1, Color: colInnerHL, Inset: true},
		),
	)

	stSbCount = s.Of(
		s.Font(fontMono),
		s.FontSize(10.5),
		s.Padding(1, 6),
		s.Radius(999),
		s.Background(s.RGBA(128, 138, 156, 0.12)),
		s.TextColor(colTextMuted),
		s.NoShrink(true),
	)

	stSbCountActive = s.Of(
		s.Background(colAccentSoft),
		s.TextColor(colAccent),
	)

	stSbFootBtn = s.Of(
		s.Grow(1),
		s.Height(31),
		s.Padding(0, 8),
		s.Gap(5),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Radius(8),
		s.FontSize(12),
		s.FontWeight(s.Medium),
		s.TextColor(colTextMuted),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(colSurfaceHover), s.TextColor(colText)),
	)

	stSbFootActive = s.Of(
		s.Background(colSurface),
		s.TextColor(colAccent),
		s.FontWeight(s.Semibold),
		s.Shadow(s.BoxShadow{Y: 1, Blur: 2, Color: colShadowSm}),
	)

	stSbRowHoverActs = s.Of(
		s.Gap(2),
		s.Align(s.Center),
		s.Opacity(0),
		s.GroupHover(s.Opacity(1)),
	)
)

func (a *App) renderSidebar() {
	ui.Column().Style(stSidebar, s.Background(a.sidebarBg)).Children(func() {
		// Top brand + bastion switcher card
		ui.Column().Style(
			s.Width(s.Fill),
			s.Padding(13, 11, 11, 11),
			s.Gap(10),
			s.BorderWidth(0, 0, 1, 0),
			s.BorderColor(colBorder),
		).Children(func() {
			// Brand row
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(9), s.Padding(0, 2)).Children(func() {
				ui.Image(svgAppLogo).Style(s.Width(26), s.Height(26), s.NoShrink(true))
				ui.Text("运维客户端").Style(s.FontSize(14), s.FontWeight(s.Bold), s.Grow(1))
				ui.ButtonBase().Label("快速连接").Tooltip("快速连接 (Ctrl+K)").Style(stGhostIconBtn).OnClick(func() {
					if !a.status.Peek().Connected {
						a.toast("info", "请先连接堡垒机")
						return
					}
					a.cmdQuery.Set("")
					a.cmdActiveIdx.Set(0)
					a.cmdOpen.Set(true)
				}).Children(func() {
					renderIcon(icSearch, 13, s.Color{})
				})
			})

			// Profile switcher card
			ui.Row().Style(
				s.Width(s.Fill),
				s.Padding(6, 8),
				s.Gap(8),
				s.Align(s.Center),
				s.Radius(9),
				s.Background(colSurface),
				s.BorderWidth(1),
				s.BorderColor(colBorder),
				s.Shadow(s.BoxShadow{Y: 1, Blur: 2, Color: colShadowSm}),
			).Tooltip(func() string {
				st := a.status.Get()
				if st.Connected {
					if a.privacy.Get().Enabled {
						return "心跳 " + formatClock(st.LastHeartbeatAt)
					}
					return st.BaseURL + " · " + st.Username + " · 心跳 " + formatClock(st.LastHeartbeatAt)
				}
				if st.LastError != "" {
					return st.LastError
				}
				return "未连接"
			}).Children(func() {
				// Live status dot
				ui.Box().Style(
					s.Width(8),
					s.Height(8),
					s.NoShrink(true),
					s.Radius(999),
					s.Background(func() s.Color {
						st := a.status.Get()
						if st.Connecting {
							return colWarning
						}
						if st.Connected {
							return colSuccess
						}
						return colDanger
					}),
				)

				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(1)).Children(func() {
					profIDs := ui.NewMemoFunc(func() []string {
						ps := a.profiles.Get()
						out := make([]string, len(ps))
						for i, p := range ps {
							out[i] = p.ID
						}
						return out
					}, slices.Equal)

					profWatchReady := false
					ui.Watch(a.selectedProfID.Get, func(nextID, prevID string) {
						if !profWatchReady {
							profWatchReady = true
							return
						}
						if nextID != "" && nextID != prevID && nextID != a.status.Peek().ProfileID {
							a.page.Set(pageAssets)
							a.drawerOpen.Set(false)
							a.connectProfile(nextID, "")
						}
					})

					a.renderPrivacySelect(
						a.selectedProfID,
						func() []string { return profIDs.Peek() },
						func(id string) string {
							for _, p := range a.profiles.Peek() {
								if p.ID == id {
									return p.Name
								}
							}
							return "未配置账号"
						},
						a.hideHostName,
						"切换堡垒机",
						s.Of(s.Width(s.Fill), s.Height(22), s.Padding(0, 4), s.Background(s.Transparent), s.BorderWidth(0), s.Hover(s.Background(colSurface2))),
						s.Of(s.FontSize(12.5), s.FontWeight(s.Semibold)),
						"",
					)

					ui.Show(func() bool { return a.status.Get().Username != "" }, func() {
						uTxt := ui.Text(func() string { return a.status.Get().Username }).Style(
							s.Font(a.monoFont),
							s.FontSize(10.5),
							s.TextColor(colTextSubtle),
							s.Padding(0, 4),
							s.SingleLine(true),
						)
						a.bindPrivacyMask(uTxt, a.hideUsername)
					})
				})
			})
		})

		// Scrollable group & favorites tree
		ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill), s.Padding(10, 9), s.Gap(14)).Children(func() {
			// Quick views
			ui.Column().Style(s.Width(s.Fill), s.Gap(2)).Children(func() {
				a.sidebarNavItem(
					icLayers, colAccent, "全部资产",
					func() string { return strconv.Itoa(len(a.allResources.Get())) },
					func() bool {
						return a.page.Get() == pageAssets && a.filter.Get().Kind == "all" && strings.TrimSpace(a.searchQuery.Get()) == ""
					},
					func() { a.selectFilter(filterState{Kind: "all"}) },
				)
				a.sidebarNavItem(
					icClock, colDB, "最近访问",
					func() string { return strconv.Itoa(len(a.history.Get())) },
					func() bool {
						return a.page.Get() == pageAssets && a.filter.Get().Kind == "history" && strings.TrimSpace(a.searchQuery.Get()) == ""
					},
					func() { a.selectFilter(filterState{Kind: "history"}) },
				)
				a.sidebarNavItem(
					icPlug, colSSH, "SSH 桥接",
					func() string { return strconv.Itoa(len(a.bridgeCfg.Get().Mappings)) },
					func() bool { return a.page.Get() == pageBridge },
					func() {
						a.drawerOpen.Set(false)
						a.page.Set(pageBridge)
					},
				)
			})

			// System resource groups
			ui.Show(func() bool { return len(a.groups.Get()) > 0 }, func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
					ui.Text("资源组").Style(s.FontSize(11), s.FontWeight(s.Semibold), s.TextColor(colTextSubtle), s.Padding(0, 8))
					ui.Column().Style(s.Width(s.Fill), s.Gap(2)).Children(func() {
						ui.For(a.groups, func(g bastion.ResourceGroup) int { return g.ID }, func(g bastion.ResourceGroup) {
							a.sidebarNavItemMasked(
								icFolder, s.Hex("#60a5fa"),
								g.Name,
								a.hideGroup,
								func() string { return strconv.Itoa(g.Total) },
								func() bool {
									f := a.filter.Get()
									return a.page.Get() == pageAssets && f.Kind == "group" && f.ID == g.ID && strings.TrimSpace(a.searchQuery.Get()) == ""
								},
								func() { a.selectFilter(filterState{Kind: "group", ID: g.ID, Name: g.Name}) },
							)
						})
					})
				})
			})

			// Custom favorite groups
			ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Padding(0, 8)).Children(func() {
					ui.Text("收藏夹").Style(s.FontSize(11), s.FontWeight(s.Semibold), s.TextColor(colTextSubtle))
					ui.ButtonBase().Label("新建收藏分组").Tooltip("新建收藏分组").Style(
						s.Width(20), s.Height(20), s.Align(s.Center), s.Justify(s.Center),
						s.Radius(5), s.TextColor(colTextMuted), s.Cursor(s.CursorPointer),
						s.Hover(s.Background(colSurfaceHover), s.TextColor(colText)),
					).OnClick(func() {
						a.cgModal.Set(&cgModalDraft{Mode: "add", Name: ui.NewSignal("")})
					}).Children(func() {
						renderIcon(icPlus, 13, s.Color{})
					})
				})

				ui.Show(func() bool { return len(a.customGroups.Get()) == 0 }, func() {
					ui.Text("暂无分组").Style(s.FontSize(11.5), s.TextColor(colTextSubtle), s.Padding(4, 9))
				}, func() {
					ui.Column().Style(s.Width(s.Fill), s.Gap(2)).Children(func() {
						ui.For(a.customGroups, func(g bastion.ResourceGroup) int { return g.ID }, func(g bastion.ResourceGroup) {
							isAct := func() bool {
								f := a.filter.Get()
								return a.page.Get() == pageAssets && f.Kind == "custom" && f.ID == g.ID && strings.TrimSpace(a.searchQuery.Get()) == ""
							}
							ui.Row().Group().Style(stSbItem, s.When(isAct, stSbItemActive)).Tooltip(a.safeTooltip(g.Name, a.hideGroup)).OnClick(func() {
								a.selectFilter(filterState{Kind: "custom", ID: g.ID, Name: g.Name})
							}).Children(func() {
								renderIcon(icStarFill, 12, colStar)
								gTxt := ui.Text(g.Name).Style(s.FontSize(12.5), s.SingleLine(true), s.Grow(1), s.MinWidth(0))
								a.bindPrivacyMask(gTxt, a.hideGroup)
								ui.Row().Style(stSbRowHoverActs).Children(func() {
									ui.ButtonBase().Label("重命名").Tooltip("重命名").Style(
										s.Width(20), s.Height(20), s.Align(s.Center), s.Justify(s.Center),
										s.Radius(5), s.TextColor(colTextMuted), s.Cursor(s.CursorPointer),
										s.Hover(s.Background(colSurface), s.TextColor(colText)),
									).OnClick(func() {
										a.cgModal.Set(&cgModalDraft{Mode: "rename", ID: g.ID, Name: ui.NewSignal(g.Name)})
									}).Children(func() {
										renderIcon(icEdit, 11, s.Color{})
									})
									ui.ButtonBase().Label("删除").Tooltip("删除").Style(
										s.Width(20), s.Height(20), s.Align(s.Center), s.Justify(s.Center),
										s.Radius(5), s.TextColor(colTextMuted), s.Cursor(s.CursorPointer),
										s.Hover(s.Background(colDangerSoft), s.TextColor(colDanger)),
									).OnClick(func() {
										a.deleteCustomGroup(g)
									}).Children(func() {
										renderIcon(icTrash, 11, s.Color{})
									})
								})
								ui.Text(strconv.Itoa(g.Total)).Style(stSbCount, s.When(isAct, stSbCountActive))
							})
						})
					})
				})
			})
		})

		// Bottom fixed controls: Local Apps, Bastion Profiles, Settings, Theme Toggle
		ui.Column().Style(
			s.Width(s.Fill),
			s.Padding(8, 9),
			s.Gap(5),
			s.BorderWidth(1, 0, 0, 0),
			s.BorderColor(colBorder),
		).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Gap(5), s.Align(s.Center)).Children(func() {
				ui.ButtonBase().Style(stSbFootBtn, s.When(func() bool { return a.page.Get() == pageTools }, stSbFootActive)).OnClick(func() {
					a.drawerOpen.Set(false)
					a.page.Set(pageTools)
				}).Children(func() {
					renderIcon(icWrench, 13, s.Color{})
					ui.Text("本地应用").Style(s.NoWrap(true))
				})

				ui.ButtonBase().Style(stSbFootBtn, s.When(func() bool { return a.page.Get() == pageProfiles }, stSbFootActive)).OnClick(func() {
					a.drawerOpen.Set(false)
					a.page.Set(pageProfiles)
				}).Children(func() {
					renderIcon(icServer, 13, s.Color{})
					ui.Text("堡垒机").Style(s.NoWrap(true))
				})
			})

			ui.Row().Style(s.Width(s.Fill), s.Gap(5), s.Align(s.Center)).Children(func() {
				ui.ButtonBase().Tooltip("设置 (Ctrl+,)").Style(stSbFootBtn, s.When(func() bool { return a.page.Get() == pageSettings }, stSbFootActive)).OnClick(func() {
					a.drawerOpen.Set(false)
					a.page.Set(pageSettings)
				}).Children(func() {
					renderIcon(icSettings, 13, s.Color{})
					ui.Text("设置").Style(s.NoWrap(true))
					ui.Show(func() bool { return a.updateAvailable.Get() != nil }, func() {
						ui.Box().Style(s.Width(6), s.Height(6), s.Radius(999), s.Background(colSuccess), s.NoShrink(true))
					})
				})

				ui.ButtonBase().Label("切换主题").Tooltip(func() string {
					switch a.themeMode.Get() {
					case "dark":
						return "深色主题"
					case "light":
						return "浅色主题"
					default:
						return "跟随系统"
					}
				}).Style(
					s.Width(31), s.Height(31), s.NoShrink(true),
					s.Align(s.Center), s.Justify(s.Center), s.Radius(8),
					s.TextColor(colTextMuted), s.Cursor(s.CursorPointer),
					s.Hover(s.Background(colSurfaceHover), s.TextColor(colText)),
				).OnClick(a.cycleTheme).Children(func() {
					ui.DynamicOn(a.themeMode.Get, func(mode string) {
						switch mode {
						case "dark":
							renderIcon(icMoon, 14, s.Color{})
						case "light":
							renderIcon(icSun, 14, s.Color{})
						default:
							renderIcon(icMonitor, 14, s.Color{})
						}
					})
				})
			})
		})
	})
}

func (a *App) sidebarNavItem(
	ic *ui.SVG,
	icColor s.Color,
	label string,
	count func() string,
	active func() bool,
	onClick func(),
) {
	a.sidebarNavItemMasked(ic, icColor, label, nil, count, active, onClick)
}

func (a *App) sidebarNavItemMasked(
	ic *ui.SVG,
	icColor s.Color,
	label string,
	hidden func() bool,
	count func() string,
	active func() bool,
	onClick func(),
) {
	btn := ui.ButtonBase().Style(stSbItem, s.When(active, stSbItemActive)).OnClick(onClick)
	if hidden != nil {
		btn.Tooltip(a.safeTooltip(label, hidden))
	} else {
		btn.Tooltip(label)
	}
	btn.Children(func() {
		renderIcon(ic, 14, icColor)
		txt := ui.Text(label).Style(s.FontSize(12.5), s.SingleLine(true), s.Grow(1), s.MinWidth(0))
		if hidden != nil {
			a.bindPrivacyMask(txt, hidden)
		}
		ui.Text(count).Style(stSbCount, s.When(active, stSbCountActive))
	})
}
