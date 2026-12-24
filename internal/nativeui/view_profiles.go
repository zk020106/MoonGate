package nativeui

import (
	"fmt"
	"strconv"
	"time"

	"bastion-ui/internal/bastion"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	stOnlinePill = s.Of(
		s.Height(20),
		s.Padding(0, 7),
		s.Gap(5),
		s.Align(s.Center),
		s.Radius(999),
		s.Background(colSuccessSoft),
		s.TextColor(colSuccess),
		s.FontSize(11),
		s.FontWeight(s.Semibold),
		s.NoShrink(true),
	)

	stWarnPill = s.Of(
		s.Height(20),
		s.Padding(0, 7),
		s.Gap(5),
		s.Align(s.Center),
		s.Radius(999),
		s.Background(colDBBg),
		s.TextColor(colDB),
		s.FontSize(11),
		s.FontWeight(s.Semibold),
		s.NoShrink(true),
	)

	stMetaChip = s.Of(
		s.Height(24),
		s.Padding(0, 8),
		s.Gap(5),
		s.Align(s.Center),
		s.Radius(6),
		s.Background(colSurfaceSub),
		s.BorderWidth(1),
		s.BorderColor(colBorder),
		s.Font(fontMono),
		s.FontSize(11.5),
		s.TextColor(colTextMuted),
	)

	stAddSlotCard = s.Of(
		s.Width(s.Fill),
		s.MinHeight(156),
		s.Direction(s.Vertical),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Gap(8),
		s.Radius(12),
		s.Background(s.Transparent),
		s.BorderWidth(1.5),
		s.BorderStyle(s.Dashed),
		s.BorderColor(colBorderStrong),
		s.TextColor(colTextMuted),
		s.Cursor(s.CursorPointer),
		s.Hover(s.BorderColor(colAccent), s.Background(colAccentSoft), s.TextColor(colAccent)),
	)

	stSessionBanner = s.Of(
		stCard,
		s.Width(s.Fill),
		s.Padding(15, 18),
		s.Gap(14),
		s.Align(s.Center),
		s.Justify(s.SpaceBetween),
		s.BorderColor(s.LightDark(s.RGBA(22, 163, 74, 0.34), s.RGBA(34, 197, 94, 0.34))),
		s.Shadow(
			s.BoxShadow{Y: 2, Blur: 10, Color: s.LightDark(s.RGBA(22, 163, 74, 0.08), s.RGBA(0, 0, 0, 0.36))},
			s.BoxShadow{Y: 1, Color: colInnerHL, Inset: true},
		),
	)
)

func (a *App) renderProfilesPage() {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		// Toolbar
		ui.Row().Style(stToolbar).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(9)).Children(func() {
				ui.Text("堡垒机").Style(s.FontSize(14.5), s.FontWeight(s.Bold))
				ui.Text(func() string { return strconv.Itoa(len(a.profiles.Get())) }).Style(stSbCount)
			})
			ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
				a.renderPrivacyMenuButton()
				ui.Show(func() bool { return a.status.Get().Connected }, func() {
					ui.ButtonBase().Style(stSecondaryBtn).Tooltip("刷新资产").OnClick(func() {
						a.refreshAllData(true)
					}).Children(func() {
						renderIcon(icRefresh, 13, s.Color{})
						ui.Text("刷新").Style(s.NoWrap(true))
					})
				})
				ui.ButtonBase().Style(stPrimaryBtn).OnClick(a.openAddProfileModal).Children(func() {
					renderIcon(icPlus, 13, colAccentText)
					ui.Text("添加").Style(s.NoWrap(true))
				})
			})
		})

		// Body
		c := ui.Current()
		gridCols := func() s.TrackList {
			w := c.Size().Get().Width - 222 - 44
			if w < 720 {
				return s.Repeat(1, s.Fr(1))
			}
			return s.Repeat(2, s.Fr(1))
		}

		ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(18, 22, 32, 22), s.Gap(20)).Children(func() {
				// Active session summary banner
				ui.Show(func() bool { return a.status.Get().Connected }, func() {
					a.renderActiveSessionBanner()
				})

				// Saved environments grid or empty view
				ui.Show(func() bool { return len(a.profiles.Get()) == 0 }, func() {
					ui.Column().Style(s.Width(s.Fill), s.Padding(72, 24), s.Align(s.Center), s.Gap(12)).Children(func() {
						ui.Image(svgAppLogo).Style(s.Width(48), s.Height(48))
						ui.Text("暂无堡垒机配置").Style(s.FontSize(14), s.FontWeight(s.Semibold), s.TextColor(colTextMuted))
						ui.PrimaryButton("添加堡垒机").OnClick(a.openAddProfileModal)
					})
				}, func() {
					ui.Column().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
						ui.Row().Style(s.Align(s.Center), s.Gap(7)).Children(func() {
							ui.Text("已保存环境").Style(s.FontSize(12.5), s.FontWeight(s.Semibold), s.TextColor(colTextMuted))
							ui.Text(func() string { return strconv.Itoa(len(a.profiles.Get())) }).Style(stSbCount)
						})

						ui.Box().Style(s.Width(s.Fill), s.Columns(gridCols), s.Gap(12)).Children(func() {
							ui.For(a.profiles, func(p bastion.Profile) string { return p.ID }, func(p bastion.Profile) {
								a.renderProfileCard(p)
							})

							// Inline dashed "+ Add" card slot
							ui.ButtonBase().Label("添加堡垒机").Style(stAddSlotCard).OnClick(a.openAddProfileModal).Children(func() {
								ui.Box().Style(
									s.Width(36), s.Height(36), s.Radius(999),
									s.Background(colSurface2), s.Align(s.Center), s.Justify(s.Center),
								).Children(func() {
									renderIcon(icPlus, 18, s.Color{})
								})
								ui.Text("添加堡垒机").Style(s.FontSize(13), s.FontWeight(s.Medium))
							})
						})
					})
				})
			})
		})
	})
}

func (a *App) renderActiveSessionBanner() {
	ui.Row().Style(stSessionBanner).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(14), s.Grow(1), s.MinWidth(0)).Children(func() {
			ui.Box().Style(s.Width(40), s.Height(40), s.NoShrink(true)).Children(func() {
				ui.Image(svgAppLogo).Style(s.Width(38), s.Height(38))
				ui.Box().Style(
					s.Position(s.Absolute), s.Right(0), s.Bottom(0),
					s.Width(11), s.Height(11), s.Radius(999),
					s.Background(colSuccess), s.BorderWidth(2), s.BorderColor(colSurface),
				)
			})

			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(6)).Children(func() {
				ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
					pTxt := ui.Text(func() string { return a.status.Get().ProfileName }).Style(
						s.FontSize(14.5), s.FontWeight(s.Bold), s.SingleLine(true),
					)
					a.bindPrivacyMask(pTxt, a.hideHostName)
					ui.Row().Style(stOnlinePill).Children(func() {
						ui.Box().Style(s.Width(6), s.Height(6), s.Radius(999), s.Background(colSuccess))
						ui.Text("在线")
					})
				})

				ui.Row().Style(s.Wrap(true), s.Gap(6), s.Align(s.Center)).Children(func() {
					ui.ButtonBase().Tooltip("点击复制地址").Style(
						stMetaChip, s.Cursor(s.CursorPointer),
						s.Hover(s.Background(colSurface2), s.TextColor(colText)),
					).OnClick(func() {
						u := a.status.Peek().BaseURL
						a.copyText(u, u)
					}).Children(func() {
						renderIcon(icGlobe, 12, s.Color{})
						uTxt := ui.Text(func() string { return a.status.Get().BaseURL })
						a.bindPrivacyMask(uTxt, a.hideAddress)
					})

					ui.Row().Style(stMetaChip).Children(func() {
						renderIcon(icUser, 12, s.Color{})
						usrTxt := ui.Text(func() string { return a.status.Get().Username })
						a.bindPrivacyMask(usrTxt, a.hideUsername)
					})

					ui.Row().Style(stMetaChip).Children(func() {
						renderIcon(icLayers, 12, s.Color{})
						ui.Text(func() string { return fmt.Sprintf("%d 台", len(a.allResources.Get())) })
					})

					ui.Row().Style(stMetaChip).Children(func() {
						renderIcon(icActivity, 12, colSuccess)
						ui.Text(func() string { return formatClock(a.status.Get().LastHeartbeatAt) })
					})
				})
			})
		})

		ui.Row().Style(s.Align(s.Center), s.Gap(8), s.NoShrink(true)).Children(func() {
			ui.ButtonBase().Style(stSecondaryBtn).OnClick(func() { a.page.Set(pageAssets) }).Children(func() {
				ui.Text("资产")
				renderIcon(icArrowRight, 13, s.Color{})
			})
			ui.ButtonBase().Style(stSecondaryBtn).OnClick(a.disconnect).Children(func() {
				ui.Text("断开")
			})
		})
	})
}

func (a *App) renderProfileCard(p bastion.Profile) {
	isOnline := func() bool {
		st := a.status.Get()
		return st.ProfileID == p.ID && st.Connected
	}
	isConnecting := func() bool {
		st := a.status.Get()
		return st.ProfileID == p.ID && st.Connecting
	}

	ui.Column().Style(stCardHover, s.When(isOnline, stCardSelected)).Children(func() {
		// Top row
		ui.Row().Style(s.Width(s.Fill), s.Padding(14, 14, 10, 14), s.Gap(11), s.Align(s.Start)).Children(func() {
			ui.Box().Style(
				s.Width(38), s.Height(38), s.NoShrink(true),
				s.Radius(10), s.Background(colSurfaceSub),
				s.BorderWidth(1), s.BorderColor(colBorder),
				s.Align(s.Center), s.Justify(s.Center),
				s.When(isOnline, s.Background(colAccentSoft), s.BorderColor(colAccent)),
			).Children(func() {
				ui.Show(isOnline, func() {
					ui.Image(svgAppLogo).Style(s.Width(24), s.Height(24))
				}, func() {
					renderIcon(icServer, 18, colTextMuted)
				})
			})

			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(4)).Children(func() {
				ui.Row().Style(s.Align(s.Center), s.Gap(7), s.MinWidth(0)).Children(func() {
					nTxt := ui.Text(p.Name).Style(s.FontSize(13.5), s.FontWeight(s.Bold), s.SingleLine(true), s.MinWidth(0)).Tooltip(a.safeTooltip(p.Name, a.hideHostName))
					a.bindPrivacyMask(nTxt, a.hideHostName)
					ui.Show(isOnline, func() {
						ui.Row().Style(stOnlinePill).Children(func() {
							ui.Box().Style(s.Width(5), s.Height(5), s.Radius(999), s.Background(colSuccess))
							ui.Text("在线")
						})
					})
					ui.Show(isConnecting, func() {
						ui.Row().Style(stWarnPill).Children(func() {
							ui.Text("连接中")
						})
					})
				})

				ui.ButtonBase().Tooltip("点击复制地址").Style(
					s.Padding(1, 5), s.Gap(5), s.Align(s.Center), s.Justify(s.Start), s.AlignSelf(s.Start), s.Radius(5),
					s.Font(a.monoFont), s.FontSize(11.5), s.TextColor(colTextMuted), s.Cursor(s.CursorPointer),
					s.Hover(s.Background(colSurface2), s.TextColor(colText)),
				).OnClick(func() { a.copyText(p.BaseURL, p.BaseURL) }).Children(func() {
					renderIcon(icGlobe, 11, s.Color{})
					urlTxt := ui.Text(p.BaseURL).Style(s.SingleLine(true))
					a.bindPrivacyMask(urlTxt, a.hideAddress)
				})
			})

			ui.Row().Style(s.Gap(3), s.NoShrink(true)).Children(func() {
				ui.ButtonBase().Label("编辑配置").Tooltip("编辑").Style(stGhostIconBtn).OnClick(func() {
					a.openEditProfileModal(p)
				}).Children(func() {
					renderIcon(icEdit, 13, s.Color{})
				})
				ui.ButtonBase().Label("删除配置").Tooltip("删除").Style(stGhostDangerBtn).OnClick(func() {
					a.deleteProfile(p)
				}).Children(func() {
					renderIcon(icTrash, 13, s.Color{})
				})
			})
		})

		// Mid badges: username + saved password
		ui.Row().Style(s.Width(s.Fill), s.Padding(0, 14, 12, 14), s.Gap(7), s.Wrap(true)).Children(func() {
			ui.Row().Style(stMetaChip).Children(func() {
				renderIcon(icUser, 11, s.Color{})
				uTxt := ui.Text(p.Username)
				a.bindPrivacyMask(uTxt, a.hideUsername)
			})
			if p.Password != "" {
				ui.Row().Style(stMetaChip, s.Background(colSuccessSoft), s.BorderColor(s.Transparent), s.TextColor(colSuccess)).Children(func() {
					renderIcon(icLock, 11, colSuccess)
					ui.Text("已存密码").Style(s.FontSize(11))
				})
			} else {
				ui.Row().Style(stMetaChip, s.Background(colDBBg), s.BorderColor(s.Transparent), s.TextColor(colDB)).Children(func() {
					renderIcon(icLock, 11, colDB)
					ui.Text("未填密码").Style(s.FontSize(11))
				})
			}
		})

		// Footer: last used / heartbeat + connect/enter buttons
		ui.Row().Style(
			s.Width(s.Fill),
			s.Padding(9, 14),
			s.Align(s.Center),
			s.Justify(s.SpaceBetween),
			s.Background(colSurfaceSub),
			s.BorderWidth(1, 0, 0, 0),
			s.BorderColor(colBorder),
			s.Radius(0, 0, 12, 12),
		).Children(func() {
			ui.Text(func() string {
				if isOnline() {
					return "心跳 " + formatClock(a.status.Get().LastHeartbeatAt)
				}
				return formatRelativeUsed(p.LastUsedAt)
			}).Style(s.Font(a.monoFont), s.FontSize(11), s.TextColor(colTextSubtle))

			ui.Row().Style(s.Align(s.Center), s.Gap(7)).Children(func() {
				ui.Show(isOnline, func() {
					ui.Row().Style(s.Gap(7)).Children(func() {
						ui.ButtonBase().Style(stSecondaryBtn, s.Height(28), s.Padding(0, 10)).OnClick(func() {
							a.connectProfile(p.ID, "")
						}).Children(func() {
							ui.Text("重连")
						})
						ui.ButtonBase().Style(stPrimaryBtn, s.Height(28), s.Padding(0, 11)).OnClick(func() {
							a.page.Set(pageAssets)
						}).Children(func() {
							ui.Text("进入")
							renderIcon(icArrowRight, 12, colAccentText)
						})
					})
				}, func() {
					ui.ButtonBase().
						Disabled(isConnecting).
						Style(stPrimaryBtn, s.Height(28), s.Padding(0, 12)).
						OnClick(func() {
							a.page.Set(pageAssets)
							a.connectProfile(p.ID, "")
						}).
						Children(func() {
							ui.Text(func() string {
								if isConnecting() {
									return "连接中..."
								}
								return "连接"
							})
						})
				})
			})
		})
	})
}

func formatRelativeUsed(ts int64) string {
	if ts <= 0 {
		return "未连接"
	}
	diff := time.Now().Unix() - ts
	if diff < 0 {
		diff = 0
	}
	if diff < 60 {
		return "刚刚"
	}
	if diff < 3600 {
		return fmt.Sprintf("%d 分钟前", diff/60)
	}
	if diff < 86400 {
		return fmt.Sprintf("%d 小时前", diff/3600)
	}
	t := time.Unix(ts, 0)
	return fmt.Sprintf("%d/%d", int(t.Month()), t.Day())
}
