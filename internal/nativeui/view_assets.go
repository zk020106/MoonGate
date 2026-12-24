package nativeui

import (
	"strconv"

	"bastion-ui/internal/bastion"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	stTableCols = s.Of(
		s.Columns(s.Tracks(s.Fr(1.25).Min(190), s.Fr(0.85).Min(150), s.Fr(2).Min(240), s.Fixed(34))),
		s.GapX(12),
		s.Align(s.Center),
		s.Padding(0, 14),
		s.Width(s.Fill),
	)

	stTableHead = s.Of(
		stTableCols,
		s.Height(34),
		s.Background(colSurfaceSub),
		s.BorderWidth(0, 0, 1, 0),
		s.BorderColor(colBorder),
		s.Radius(12, 12, 0, 0),
		s.FontSize(11),
		s.FontWeight(s.Semibold),
		s.TextColor(colTextSubtle),
	)

	stTableRow = s.Of(
		stTableCols,
		s.MinHeight(46),
		s.Padding(7, 14),
		s.BorderWidth(0, 0, 1, 0),
		s.BorderColor(colBorder),
		s.Hover(s.Background(colRowHover)),
	)

	stTableRowCompact = s.Of(
		s.MinHeight(36),
		s.Padding(3, 14),
	)

	stGroupChip = s.Of(
		s.FontSize(10.5),
		s.FontWeight(s.Medium),
		s.Padding(2, 6),
		s.Radius(5),
		s.Background(colSurface2),
		s.TextColor(colTextMuted),
		s.SingleLine(true),
		s.MaxWidth(118),
		s.NoShrink(true),
	)

	stSvcSplit = s.Of(
		s.Height(28),
		s.Align(s.Stretch),
		s.Radius(8),
		s.Background(colSurface),
		s.BorderWidth(1),
		s.BorderColor(colBorder),
		s.Overflow(s.Clip),
		s.Shadow(s.BoxShadow{Y: 1, Blur: 2, Color: colShadowSm}),
		s.Hover(s.BorderColor(colBorderStrong)),
	)

	stSvcMainBtn = s.Of(
		s.Height(s.Fill),
		s.Padding(0, 9, 0, 7),
		s.Gap(5),
		s.Align(s.Center),
		s.Justify(s.Start),
		s.FontSize(11.5),
		s.FontWeight(s.Semibold),
		s.TextColor(colText),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(colSurface2)),
	)

	stSvcQuickBtn = s.Of(
		s.Width(28),
		s.Height(s.Fill),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Background(colSurfaceSub),
		s.BorderWidth(0, 0, 0, 1),
		s.BorderColor(colBorder),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(colAccentSoft)),
	)

	stSvcMenuBtn = s.Of(
		s.Width(21),
		s.Height(s.Fill),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Background(s.Transparent),
		s.BorderWidth(0, 0, 0, 1),
		s.BorderColor(colBorder),
		s.TextColor(colTextMuted),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(colSurface2), s.TextColor(colText)),
	)
)

func (a *App) renderAssetsPage() {
	ui.Show(func() bool {
		st := a.status.Get()
		return !st.Connected && !st.Connecting
	}, func() {
		// Disconnected empty view
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(12)).Children(func() {
			renderIcon(icPlug, 30, colTextSubtle)
			ui.Text(func() string {
				if msg := a.status.Get().LastError; msg != "" {
					return msg
				}
				return "未连接堡垒机"
			}).Style(s.FontSize(13.5), s.FontWeight(s.Semibold), s.TextColor(colTextMuted))
			ui.Row().Style(s.Gap(8)).Children(func() {
				ui.Show(func() bool { return len(a.profiles.Get()) > 0 }, func() {
					ui.PrimaryButton("连接").OnClick(func() {
						id := a.selectedProfID.Peek()
						if id == "" && len(a.profiles.Peek()) > 0 {
							id = a.profiles.Peek()[0].ID
						}
						a.connectProfile(id, "")
					})
				})
				ui.Button("配置账号").OnClick(func() { a.page.Set(pageProfiles) })
			})
		})
	}, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			a.renderAssetsToolbar()
			a.renderAssetsContent()
		})
	})
}

func (a *App) renderAssetsToolbar() {
	ui.Row().Style(stToolbar).Children(func() {
		// Left: heading + compact protocol stat chips
		ui.Row().Style(s.Align(s.Center), s.Gap(10), s.MinWidth(0), s.Grow(1)).Children(func() {
			heading := ui.Text(func() string {
				f := a.filter.Get()
				switch f.Kind {
				case "all":
					return "全部资产"
				case "history":
					return "最近访问"
				default:
					return f.Name
				}
			}).Style(s.FontSize(14.5), s.FontWeight(s.Bold), s.SingleLine(true))
			a.bindPrivacyMask(heading, func() bool {
				k := a.filter.Get().Kind
				return (k == "group" || k == "custom") && a.hideGroup()
			})

			ui.Dynamic(func() {
				list := a.displayedAssets.Get()
				var sshN, dbN, rdpN int
				for _, r := range list {
					var hSsh, hDb, hRdp bool
					for _, sv := range r.Services {
						switch getProtocolVisual(sv.ServiceType).Group {
						case "ssh":
							hSsh = true
						case "db":
							hDb = true
						case "rdp":
							hRdp = true
						}
					}
					if hSsh {
						sshN++
					}
					if hDb {
						dbN++
					}
					if hRdp {
						rdpN++
					}
				}

				ui.Row().Style(s.Align(s.Center), s.Gap(5), s.NoShrink(true)).Children(func() {
					statChip(strconv.Itoa(len(list)), colTextMuted, colSurface2, false)
					if sshN > 0 {
						statChip(strconv.Itoa(sshN), colSSH, colSSHBg, true)
					}
					if dbN > 0 {
						statChip(strconv.Itoa(dbN), colDB, colDBBg, true)
					}
					if rdpN > 0 {
						statChip(strconv.Itoa(rdpN), colRDP, colRDPBg, true)
					}
				})
			})
		})

		// Right: search filter + Ctrl K + protocol segmented + view switcher + refresh
		ui.Row().Style(s.Align(s.Center), s.Gap(8), s.NoShrink(true)).Children(func() {
			// Compact filter box with Ctrl K trigger
			ui.Row().Style(
				s.Width(215),
				s.Height(30),
				s.Padding(0, 5, 0, 8),
				s.Gap(5),
				s.Align(s.Center),
				s.Radius(8),
				s.Background(colSurfaceSub),
				s.BorderWidth(1),
				s.BorderColor(colBorder),
				s.FocusWithin(s.BorderColor(colAccent), s.Background(colSurface)),
			).Children(func() {
				renderIcon(icSearch, 13, colTextSubtle)
				ui.TextInputBase(a.searchQuery).Placeholder("过滤...").Label("过滤资产").Style(
					s.Grow(1),
					s.MinWidth(0),
					s.FontSize(12.5),
					s.TextColor(colText),
				)
				ui.ButtonBase().Label("快速连接").Tooltip("快速连接 (Ctrl+K)").Style(
					s.Padding(2, 5),
					s.Radius(5),
					s.Background(colSurface2),
					s.BorderWidth(1),
					s.BorderColor(colBorder),
					s.Font(a.monoFont),
					s.FontSize(10),
					s.FontWeight(s.Semibold),
					s.TextColor(colTextMuted),
					s.Cursor(s.CursorPointer),
					s.Hover(s.Background(colAccentSoft), s.TextColor(colAccent), s.BorderColor(s.Transparent)),
				).OnClick(func() {
					a.cmdQuery.Set("")
					a.cmdActiveIdx.Set(0)
					a.cmdOpen.Set(true)
				}).Children(func() {
					ui.Text("Ctrl K")
				})
			})

			// Protocol filter segmented bar
			ui.Row().Style(stSegWrap).Children(func() {
				labels := []string{"全部", "SSH", "DB", "RDP"}
				for idx, lbl := range labels {
					i := idx
					ui.ButtonBase().Style(stSegBtn, s.When(func() bool { return a.protoFilter.Get() == i }, stSegBtnActive)).OnClick(func() {
						a.protoFilter.Set(i)
					}).Children(func() {
						ui.Text(lbl)
					})
				}
			})

			// Table / Card view switcher
			ui.Row().Style(stSegWrap).Children(func() {
				ui.ButtonBase().Label("表格视图").Tooltip("表格视图").Style(
					stSegBtn, s.Width(28), s.Padding(0),
					s.When(func() bool { return a.viewMode.Get() == 0 }, stSegBtnActive),
				).OnClick(func() { a.setViewMode(0) }).Children(func() {
					renderIcon(icTable, 14, s.Color{})
				})
				ui.ButtonBase().Label("卡片视图").Tooltip("卡片视图").Style(
					stSegBtn, s.Width(28), s.Padding(0),
					s.When(func() bool { return a.viewMode.Get() == 1 }, stSegBtnActive),
				).OnClick(func() { a.setViewMode(1) }).Children(func() {
					renderIcon(icGrid, 14, s.Color{})
				})
			})

			// Privacy mode menu button
			a.renderPrivacyMenuButton()

			// Refresh button
			ui.ButtonBase().Label("刷新").Tooltip("刷新").Style(stIconBtn).OnClick(func() {
				a.refreshAllData(true)
			}).Children(func() {
				renderIcon(icRefresh, 14, s.Color{})
			})
		})
	})
}

func statChip(text string, fg, bg s.Color, withDot bool) {
	ui.Row().Style(
		s.Height(20),
		s.Padding(0, 7),
		s.Gap(4),
		s.Align(s.Center),
		s.Radius(999),
		s.Background(bg),
		s.TextColor(fg),
		s.Font(fontMono),
		s.FontSize(11),
		s.FontWeight(s.Semibold),
	).Children(func() {
		if withDot {
			ui.Box().Style(s.Width(5), s.Height(5), s.Radius(999), s.Background(fg))
		}
		ui.Text(text)
	})
}

func (a *App) renderAssetsContent() {
	ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
		ui.Show(a.loadingAssets, func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(80, 24), s.Align(s.Center)).Children(func() {
				ui.Text("加载中...").Style(s.TextColor(colTextMuted))
			})
		}, func() {
			ui.Show(func() bool { return len(a.displayedAssets.Get()) == 0 }, func() {
				ui.Column().Style(s.Width(s.Fill), s.Padding(80, 24), s.Align(s.Center)).Children(func() {
					ui.Text("无匹配主机").Style(s.TextColor(colTextMuted))
				})
			}, func() {
				ui.DynamicOn(a.viewMode.Get, func(vm int) {
					if vm == 0 {
						a.renderAssetsTable()
					} else {
						a.renderAssetsCards()
					}
				})
			})
		})
	})
}

func (a *App) renderAssetsTable() {
	ui.Box().Style(s.Width(s.Fill), s.Padding(14, 18, 28, 18)).Children(func() {
		ui.Column().Style(stCard, s.Width(s.Fill), s.Overflow(s.Clip)).Children(func() {
			// Table header
			ui.Box().Style(stTableHead).Children(func() {
				ui.Text("主机")
				ui.Text("地址")
				ui.Text("服务")
				ui.Box()
			})

			// Table rows
			ui.For(a.displayedAssets, func(r bastion.ResourceItem) int { return r.ResourceID }, func(r bastion.ResourceItem) {
				isSel := func() bool {
					sr := a.drawerResource.Get()
					return a.drawerOpen.Get() && sr != nil && sr.ResourceID == r.ResourceID
				}
				ui.Box().Style(stTableRow, s.When(a.isCompactRows, stTableRowCompact), s.When(isSel, s.Background(colAccentSoft))).Children(func() {
					// Host column
					ui.Row().Style(s.Align(s.Center), s.Gap(9), s.MinWidth(0)).Children(func() {
						renderHostRoleBadge(r, false)
						hTxt := ui.Text(r.ResourceName).Style(s.FontWeight(s.Semibold), s.SingleLine(true), s.MinWidth(0)).Tooltip(a.safeTooltip(r.ResourceName, a.hideHostName))
						a.bindPrivacyMask(hTxt, a.hideHostName)
						if r.GroupName != "" {
							ui.Show(func() bool {
								return a.filter.Get().Kind != "group" || a.searchQuery.Get() != ""
							}, func() {
								ui.Box().Style(stGroupChip).Tooltip(a.safeTooltip(r.GroupName, a.hideGroup)).Children(func() {
									gTxt := ui.Text(r.GroupName).Style(s.SingleLine(true))
									a.bindPrivacyMask(gTxt, a.hideGroup)
								})
							})
						}
					})

					// Address column
					a.renderAddressControl(r)

					// Services column
					ui.Row().Style(s.Wrap(true), s.Gap(6), s.Align(s.Center)).Children(func() {
						for _, sv := range r.Services {
							a.renderServiceSplitPill(r, sv)
						}
					})

					// Favorite action column
					ui.Row().Style(s.Justify(s.End)).Children(func() {
						a.renderFavoriteAction(r)
					})
				})
			})
		})
	})
}

func (a *App) renderAssetsCards() {
	c := ui.Current()
	cols := func() s.TrackList {
		w := c.Size().Get().Width - 222 - 36
		n := max(1, int(w/328))
		return s.Repeat(n, s.Fr(1))
	}

	ui.Box().Style(
		s.Width(s.Fill),
		s.Padding(16, 18, 28, 18),
		s.Columns(cols),
		s.Gap(12),
	).Children(func() {
		ui.For(a.displayedAssets, func(r bastion.ResourceItem) int { return r.ResourceID }, func(r bastion.ResourceItem) {
			isSel := func() bool {
				sr := a.drawerResource.Get()
				return a.drawerOpen.Get() && sr != nil && sr.ResourceID == r.ResourceID
			}
			ui.Column().Style(stCardHover, s.When(isSel, stCardSelected)).Children(func() {
				// Top block: 36px role badge + name/group + IP + fav button
				ui.Row().Style(s.Width(s.Fill), s.Padding(13, 13, 11, 13), s.Gap(10), s.Align(s.Start)).Children(func() {
					renderHostRoleBadge(r, true)
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(3)).Children(func() {
						ui.Row().Style(s.Align(s.Center), s.Gap(6), s.MinWidth(0)).Children(func() {
							hTxt := ui.Text(r.ResourceName).Style(s.FontSize(13), s.FontWeight(s.Semibold), s.SingleLine(true), s.MinWidth(0)).Tooltip(a.safeTooltip(r.ResourceName, a.hideHostName))
							a.bindPrivacyMask(hTxt, a.hideHostName)
							if r.GroupName != "" {
								ui.Show(func() bool {
									return a.filter.Get().Kind != "group" || a.searchQuery.Get() != ""
								}, func() {
									ui.Box().Style(stGroupChip).Tooltip(a.safeTooltip(r.GroupName, a.hideGroup)).Children(func() {
										gTxt := ui.Text(r.GroupName).Style(s.SingleLine(true))
										a.bindPrivacyMask(gTxt, a.hideGroup)
									})
								})
							}
						})
						a.renderAddressControl(r)
					})
					a.renderFavoriteAction(r)
				})

				// Bottom subtle footer: service quick-launch pills
				ui.Row().Style(
					s.Width(s.Fill),
					s.Padding(9, 13, 11, 13),
					s.Gap(7),
					s.Wrap(true),
					s.Align(s.Center),
					s.Background(colSurfaceSub),
					s.BorderWidth(1, 0, 0, 0),
					s.BorderColor(colBorder),
					s.Radius(0, 0, 12, 12),
				).Children(func() {
					for _, sv := range r.Services {
						a.renderServiceSplitPill(r, sv)
					}
				})
			})
		})
	})
}

func (a *App) renderAddressControl(r bastion.ResourceItem) {
	addrs := make([]string, 0, len(r.IPs)+len(r.Domains))
	addrs = append(addrs, r.IPs...)
	addrs = append(addrs, r.Domains...)

	if len(addrs) <= 1 {
		addr := "-"
		if len(addrs) == 1 {
			addr = addrs[0]
		}
		ui.Row().Style(s.Align(s.Center), s.Justify(s.Start)).Children(func() {
			ui.ButtonBase().Group().Tooltip("点击复制地址").Style(
				s.Padding(2, 6),
				s.Gap(5),
				s.Align(s.Center),
				s.Justify(s.Start),
				s.Radius(6),
				s.Font(a.monoFont),
				s.FontSize(12),
				s.TextColor(colTextMuted),
				s.Cursor(s.CursorPointer),
				s.Hover(s.Background(colSurface2), s.TextColor(colText)),
			).OnClick(func() {
				if addr != "-" {
					a.copyText(addr, addr)
				}
			}).Children(func() {
				ipTxt := ui.Text(addr).Style(s.SingleLine(true))
				if addr != "-" {
					a.bindPrivacyMask(ipTxt, a.hideAddress)
				}
				ui.Box().Style(s.Opacity(0), s.GroupHover(s.Opacity(0.8))).Children(func() {
					renderIcon(icCopy, 11, s.Color{})
				})
			})
		})
		return
	}

	selSig := ui.NewSignal(a.resourceAddrPeek(r))
	addrReady := false
	ui.Watch(selSig.Get, func(next, prev string) {
		if !addrReady {
			addrReady = true
			return
		}
		if next != "" && next != prev {
			a.setResourceAddr(r.ResourceID, next)
		}
	})
	ui.Row().Style(s.Align(s.Center), s.Gap(4)).Children(func() {
		a.renderPrivacySelect(
			selSig,
			func() []string { return addrs },
			func(v string) string { return v },
			a.hideAddress,
			"选择地址",
			s.Of(s.Height(24), s.Padding(0, 7), s.MaxWidth(156)),
			s.Of(s.Font(a.monoFont), s.FontSize(11.5)),
			"",
		)
		ui.ButtonBase().Label("复制地址").Tooltip("复制地址").Style(stGhostIconBtn, s.Width(22), s.Height(22)).OnClick(func() {
			a.copyText(selSig.Peek(), selSig.Peek())
		}).Children(func() {
			renderIcon(icCopy, 11, s.Color{})
		})
	})
}

func (a *App) renderFavoriteAction(r bastion.ResourceItem) {
	ui.Dynamic(func() {
		f := a.filter.Get()
		if f.Kind == "custom" {
			gid := f.ID
			ui.ButtonBase().Label("移出收藏").Tooltip("移出收藏").Style(stGhostDangerBtn).OnClick(func() {
				a.removeFromCustomGroup(gid, r.ResourceID)
			}).Children(func() {
				renderIcon(icX, 13, s.Color{})
			})
		} else {
			ui.ButtonBase().Label("收藏").Tooltip("加入收藏").Style(
				stGhostIconBtn, s.Hover(s.Background(colSurface2), s.TextColor(colStar)),
			).OnClick(func() {
				rc := r
				a.favModalRes.Set(&rc)
			}).Children(func() {
				renderIcon(icStar, 13, s.Color{})
			})
		}
	})
}

// renderServiceSplitPill renders:
// [Protocol Glyph + Label (click -> drawer)] | [Default App Real Icon (click -> quick launch)] | [v (click / right-click -> native ui.Popover)]
func (a *App) renderServiceSplitPill(r bastion.ResourceItem, svc bastion.ServiceBrief) {
	pv := getProtocolVisual(svc.ServiceType)
	label := compactServiceLabel(svc)
	popOpen := ui.NewSignal(false)

	isActive := func() bool {
		if popOpen.Get() {
			return true
		}
		sr := a.drawerResource.Get()
		ss := a.drawerService.Get()
		return a.drawerOpen.Get() && sr != nil && ss != nil && sr.ResourceID == r.ResourceID && ss.ServiceID == svc.ServiceID
	}

	split := ui.Row().Style(stSvcSplit, s.When(isActive, s.BorderColor(colAccent))).OnMenuPress(func(ui.Point) {
		if len(a.compatibleToolsPeek(svc.ServiceType)) > 0 {
			popOpen.Set(!popOpen.Peek())
		}
	}).Children(func() {
		// Left: protocol icon + name -> opens right drawer
		ui.ButtonBase().Tooltip("选择账号与客户端").Style(stSvcMainBtn).OnClick(func() {
			a.openDrawer(r, svc)
		}).Children(func() {
			renderIcon(pv.Icon, 12, pv.FG)
			ui.Text(label).Style(s.NoWrap(true))
		})

		// Middle: real native app icon -> one-click launch
		ui.ButtonBase().Tooltip(func() string {
			if dt := a.defaultToolFor(svc.ServiceType); dt != nil {
				return "一键使用 " + dt.Name
			}
			return "一键连接"
		}).Style(stSvcQuickBtn).OnClick(func() {
			a.quickConnect(r, svc, "")
		}).Children(func() {
			ui.Dynamic(func() {
				if dt := a.defaultToolFor(svc.ServiceType); dt != nil {
					renderToolIcon(dt, 14)
				} else {
					renderIcon(icBolt, 12, colAccent)
				}
			})
		})

		// Right: chevron -> opens native ui.Popover
		ui.Show(func() bool { return len(a.compatibleTools(svc.ServiceType)) > 0 }, func() {
			ui.ButtonBase().Label("切换客户端").Tooltip("切换客户端").Style(stSvcMenuBtn).OnClick(func() {
				popOpen.Set(!popOpen.Peek())
			}).Children(func() {
				renderIcon(icChevronDown, 11, s.Color{})
			})
		})
	})

	// Native GPU overlay Popover: auto-flips near bottom edge, follows scroll, immune to card z-index!
	ui.PopoverBase(split, popOpen, func(panel ui.Element) {
		panel.Style(stPopoverPanel)
		compat := a.compatibleToolsPeek(svc.ServiceType)
		prefKey := a.preferredKeys.Peek()[strconv.Itoa(svc.ServiceType)]
		for _, tool := range compat {
			t := tool
			ready := t.IsReady()
			isDef := t.Key == prefKey
			rowStyle := stPopoverRow
			if !ready {
				rowStyle = s.Of(rowStyle, s.Opacity(0.55))
			}
			ui.ButtonBase().Style(rowStyle).OnClick(func() {
				popOpen.Set(false)
				if !ready {
					a.drawerOpen.Set(false)
					a.page.Set(pageTools)
					a.toolFilter.Set(0)
					a.toast("info", "请先配置本机程序路径")
					return
				}
				a.quickConnect(r, svc, t.Key)
			}).Children(func() {
				renderToolIcon(&t, 16)
				ui.Text(t.Name).Style(s.FontSize(12.5), s.FontWeight(s.Medium), s.SingleLine(true), s.Grow(1), s.MinWidth(0))
				if isDef {
					renderIcon(icStarFill, 11, colStar)
				} else if !ready {
					ui.Text("未配").Style(s.FontSize(10.5), s.TextColor(colTextSubtle))
				}
			})
		}
	})
}
