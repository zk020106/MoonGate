package nativeui

import (
	"fmt"
	"strconv"

	"moongate/internal/bastion"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	stTableCols = s.Of(
		s.Columns(s.Tracks(s.Fr(1.25).Min(190), s.Fr(0.85).Min(150), s.Fr(2).Min(240), s.Fixed(62))),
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

	stBatchCheckBox = s.Of(
		s.Width(17),
		s.Height(17),
		s.NoShrink(true),
		s.Radius(5),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Background(colSurface),
		s.BorderWidth(1.5),
		s.BorderColor(colBorderStrong),
		s.Cursor(s.CursorPointer),
		s.Hover(s.BorderColor(colAccent)),
	)

	stBatchCheckBoxOn = s.Of(
		s.Background(colAccent),
		s.BorderColor(colAccent),
		s.Hover(s.Background(colAccent), s.BorderColor(colAccent)),
	)

	stBatchBar = s.Of(
		s.Width(s.Fill),
		s.NoShrink(true),
		s.Padding(10, 18),
		s.Gap(12),
		s.Align(s.Center),
		s.Justify(s.SpaceBetween),
		s.Background(colSurface),
		s.BorderWidth(1, 0, 0, 0),
		s.BorderColor(colBorderStrong),
		s.Shadow(s.BoxShadow{Y: -6, Blur: 20, Color: colShadowSm}),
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
			ui.Show(a.batchMode, func() {
				a.renderBatchActionBar()
			})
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

			// Batch multi-connect mode toggle
			ui.ButtonBase().
				Label("批量连接模式").
				Tooltip("批量选择并同时连接多台主机").
				Style(
					stSecondaryBtn, s.Height(30), s.Padding(0, 10), s.Gap(5),
					s.When(a.batchMode, stPrivacyBtnActive),
				).
				OnClick(a.toggleBatchMode).
				Children(func() {
					renderIcon(icCheckSquare, 13, s.Color{})
					ui.Text("批量").Style(s.FontSize(12), s.NoWrap(true))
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
				ui.Row().Style(s.Align(s.Center), s.Gap(9)).Children(func() {
					ui.Show(a.batchMode, func() {
						a.renderBatchCheckbox("全选当前资产", a.batchAllVisibleSelected, a.batchSelectAllVisible)
					})
					ui.Text("主机")
				})
				ui.Text("地址")
				ui.Text("服务")
				ui.Box()
			})

			// Table rows
			ui.For(a.displayedAssets, func(r bastion.ResourceItem) int { return r.ResourceID }, func(r bastion.ResourceItem) {
				resID := r.ResourceID
				isSel := func() bool {
					if a.batchMode.Get() && a.isBatchSelected(resID) {
						return true
					}
					sr := a.drawerResource.Get()
					return a.drawerOpen.Get() && sr != nil && sr.ResourceID == resID
				}
				ui.Box().Style(stTableRow, s.When(a.isCompactRows, stTableRowCompact), s.When(isSel, s.Background(colAccentSoft))).Children(func() {
					// Host column (checkbox + sibling clickable host info to avoid double-toggle bubbling)
					ui.Row().Style(s.Align(s.Center), s.Gap(9), s.MinWidth(0)).Children(func() {
						ui.Show(a.batchMode, func() {
							a.renderBatchCheckbox(
								"选择 "+r.ResourceName,
								func() bool { return a.isBatchSelected(resID) },
								func() { a.toggleBatchSelect(resID) },
							)
						})
						ui.Row().Style(
							s.Align(s.Center), s.Gap(9), s.Grow(1), s.MinWidth(0),
							s.When(a.batchMode, s.Cursor(s.CursorPointer)),
						).OnClick(func() {
							if a.batchMode.Peek() {
								a.toggleBatchSelect(resID)
							}
						}).Children(func() {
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
					})

					// Address column
					a.renderAddressControl(r)

					// Services column
					ui.Row().Style(s.Wrap(true), s.Gap(6), s.Align(s.Center)).Children(func() {
						for _, sv := range r.Services {
							a.renderServiceSplitPill(r, sv)
						}
					})

					// Bridge + Favorite actions column
					ui.Row().Style(s.Justify(s.End), s.Align(s.Center), s.Gap(2)).Children(func() {
						a.renderBridgeAction(r)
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
			resID := r.ResourceID
			isSel := func() bool {
				if a.batchMode.Get() && a.isBatchSelected(resID) {
					return true
				}
				sr := a.drawerResource.Get()
				return a.drawerOpen.Get() && sr != nil && sr.ResourceID == resID
			}
			ui.Column().Style(stCardHover, s.When(isSel, stCardSelected)).Children(func() {
				// Top block: optional batch checkbox + sibling clickable host header + fav button
				ui.Row().Style(s.Width(s.Fill), s.Padding(13, 13, 11, 13), s.Gap(10), s.Align(s.Start)).Children(func() {
					ui.Show(a.batchMode, func() {
						ui.Box().Style(s.Padding(9, 0, 0, 0)).Children(func() {
							a.renderBatchCheckbox(
								"选择 "+r.ResourceName,
								func() bool { return a.isBatchSelected(resID) },
								func() { a.toggleBatchSelect(resID) },
							)
						})
					})
					ui.Row().Style(
						s.Grow(1), s.MinWidth(0), s.Gap(10), s.Align(s.Start),
						s.When(a.batchMode, s.Cursor(s.CursorPointer)),
					).OnClick(func() {
						if a.batchMode.Peek() {
							a.toggleBatchSelect(resID)
						}
					}).Children(func() {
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
					})
					ui.Row().Style(s.Align(s.Center), s.Gap(2), s.NoShrink(true)).Children(func() {
						a.renderBridgeAction(r)
						a.renderFavoriteAction(r)
					})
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

func (a *App) renderBridgeAction(r bastion.ResourceItem) {
	sshSvc := firstSSHService(r)
	if sshSvc == nil {
		return
	}
	res := r
	svc := *sshSvc
	ui.Dynamic(func() {
		mp := a.mappingForResource(res.ResourceID)
		if mp != nil {
			addr := fmt.Sprintf("127.0.0.1:%d", mp.LocalPort)
			ui.ButtonBase().
				Label("管理 SSH 桥接").
				Tooltip("已桥接 " + addr + "（点击查看）").
				Style(
					stGhostIconBtn,
					s.Background(colSSHBg),
					s.TextColor(colSSH),
					s.Hover(s.Background(colAccentSoft), s.TextColor(colAccent)),
				).
				OnClick(func() {
					a.drawerOpen.Set(false)
					a.page.Set(pageBridge)
				}).
				Children(func() {
					renderIcon(icPlug, 13, s.Color{})
				})
			return
		}
		ui.ButtonBase().
			Label("配置 SSH 桥接").
			Tooltip("分配固定本地 SSH 端口").
			Style(stGhostIconBtn).
			OnClick(func() {
				a.openBridgeModalForAsset(res, svc, "")
			}).
			Children(func() {
				renderIcon(icPlug, 13, s.Color{})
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

func (a *App) renderBatchCheckbox(label string, checked func() bool, onToggle func()) {
	ui.ButtonBase().
		Label(label).
		Style(stBatchCheckBox, s.When(checked, stBatchCheckBoxOn)).
		OnClick(onToggle).
		Children(func() {
			ui.Show(checked, func() {
				renderIcon(icCheck, 11, colAccentText)
			})
		})
}

func (a *App) renderBatchActionBar() {
	toolPopOpen := ui.NewSignal(false)

	matchCountFor := func(proto string) int {
		sel := a.batchSelected.Get()
		if len(sel) == 0 {
			return 0
		}
		items := a.batchSelectedResources(sel)
		n := 0
		for _, r := range items {
			if batchMatchingService(r, proto) != nil {
				n++
			}
		}
		return n
	}

	ui.Row().Style(stBatchBar).Children(func() {
		// Left: selection counter + select-all + clear
		ui.Row().Style(s.Align(s.Center), s.Gap(8), s.NoShrink(true)).Children(func() {
			ui.Row().Style(
				s.Height(26), s.Padding(0, 9), s.Gap(5), s.Align(s.Center), s.Radius(999),
				s.Background(colAccentSoft), s.TextColor(colAccent),
				s.FontSize(12), s.FontWeight(s.Semibold),
			).Children(func() {
				ui.Text(func() string {
					return fmt.Sprintf("已选 %d 台", len(a.batchSelected.Get()))
				}).Style(s.NoWrap(true))
			})

			ui.ButtonBase().Style(stSecondaryBtn, s.Height(28), s.Padding(0, 9), s.FontSize(12)).OnClick(a.batchSelectAllVisible).Children(func() {
				ui.Text(func() string {
					if a.batchAllVisibleSelected() {
						return "取消全选"
					}
					return "全选当前"
				}).Style(s.NoWrap(true))
			})

			ui.Show(func() bool { return len(a.batchSelected.Get()) > 0 }, func() {
				ui.ButtonBase().Style(
					s.Height(28), s.Padding(0, 7), s.Radius(7), s.Align(s.Center), s.Justify(s.Center),
					s.FontSize(12), s.TextColor(colTextMuted), s.Cursor(s.CursorPointer),
					s.Hover(s.Background(colSurface2), s.TextColor(colText)),
				).OnClick(a.clearBatchSelection).Children(func() {
					ui.Text("清空").Style(s.NoWrap(true))
				})
			})
		})

		// Middle: protocol picker + native client picker popover with .exe icons
		ui.Row().Style(s.Align(s.Center), s.Gap(8), s.Wrap(true)).Children(func() {
			ui.Row().Style(stSegWrap).Children(func() {
				for _, pm := range batchProtos {
					key := pm.Key
					baseLbl := pm.Label
					ui.ButtonBase().
						Disabled(a.batchRunning).
						Style(stSegBtn, s.When(func() bool { return a.batchProto.Get() == key }, stSegBtnActive)).
						OnClick(func() { a.setBatchProto(key) }).
						Children(func() {
							ui.Text(func() string {
								if len(a.batchSelected.Get()) == 0 {
									return baseLbl
								}
								return fmt.Sprintf("%s %d", baseLbl, matchCountFor(key))
							}).Style(s.NoWrap(true))
						})
				}
			})

			// Client selector button + upward popover
			toolBtn := ui.ButtonBase().
				Label("选择批量客户端").
				Disabled(a.batchRunning).
				Style(stSecondaryBtn, s.Height(30), s.Padding(0, 10), s.Gap(6)).
				OnClick(func() { toolPopOpen.Set(!toolPopOpen.Peek()) }).
				Children(func() {
					ui.Dynamic(func() {
						proto := a.batchProto.Get()
						tools := a.batchToolsForProto(proto, true)
						curKey := a.batchToolKey.Get()
						var picked *bastion.LocalToolConfig
						for i := range tools {
							if tools[i].Key == curKey && tools[i].IsReady() {
								picked = &tools[i]
								break
							}
						}
						if picked == nil {
							for i := range tools {
								if tools[i].IsReady() {
									picked = &tools[i]
									break
								}
							}
						}
						if picked != nil {
							renderToolIcon(picked, 15)
							ui.Text(picked.Name).Style(s.FontSize(12), s.FontWeight(s.Semibold), s.NoWrap(true))
						} else {
							ui.Text("未配置客户端").Style(s.FontSize(12), s.TextColor(colTextMuted), s.NoWrap(true))
						}
						renderIcon(icChevronDown, 12, colTextMuted)
					})
				})

			ui.PopoverBase(toolBtn, toolPopOpen, func(panel ui.Element) {
				panel.Label("批量连接客户端").Style(stPopoverPanel)
				proto := a.batchProto.Peek()
				curKey := a.batchToolKey.Peek()
				for _, tool := range a.batchToolsForProto(proto, false) {
					t := tool
					ready := t.IsReady()
					isCur := t.Key == curKey
					rowStyle := stPopoverRow
					if !ready {
						rowStyle = s.Of(rowStyle, s.Opacity(0.55))
					}
					ui.ButtonBase().Style(rowStyle).OnClick(func() {
						toolPopOpen.Set(false)
						if !ready {
							a.page.Set(pageTools)
							a.toolFilter.Set(0)
							a.toast("info", "请先配置「"+t.Name+"」的本机路径")
							return
						}
						a.batchToolKey.Set(t.Key)
					}).Children(func() {
						renderToolIcon(&t, 16)
						ui.Text(t.Name).Style(s.FontSize(12.5), s.FontWeight(s.Medium), s.SingleLine(true), s.Grow(1), s.MinWidth(0))
						if isCur && ready {
							renderIcon(icCheck, 13, colAccent)
						} else if !ready {
							ui.Text("未配").Style(s.FontSize(10.5), s.TextColor(colTextSubtle))
						}
					})
				}
			}, ui.Placement{Side: ui.SideTop, Align: s.Start, Offset: 6})
		})

		// Right: Launch CTA / live progress + Stop / Exit
		ui.Row().Style(s.Align(s.Center), s.Gap(8), s.NoShrink(true)).Children(func() {
			ui.Show(a.batchRunning, func() {
				ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
					ui.Spinner()
					ui.Text(a.batchProgress).Style(s.Font(a.monoFont), s.FontSize(11.5), s.TextColor(colTextMuted), s.NoWrap(true))
					ui.ButtonBase().Style(stDangerBtn, s.Height(30), s.Padding(0, 11)).OnClick(a.stopBatchConnect).Children(func() {
						renderIcon(icStop, 11, s.Hex("#ffffff"))
						ui.Text("停止").Style(s.NoWrap(true))
					})
				})
			}, func() {
				ui.Row().Style(s.Align(s.Center), s.Gap(7)).Children(func() {
					ui.ButtonBase().
						Label("开始批量连接").
						Disabled(func() bool {
							return matchCountFor(a.batchProto.Get()) == 0
						}).
						Style(stPrimaryBtn, s.Height(30), s.Padding(0, 13)).
						OnClick(a.startBatchConnect).
						Children(func() {
							renderIcon(icPlay, 11, colAccentText)
							ui.Text(func() string {
								n := matchCountFor(a.batchProto.Get())
								if n > 0 {
									return fmt.Sprintf("批量连接 (%d)", n)
								}
								return "批量连接"
							}).Style(s.NoWrap(true))
						})

					ui.ButtonBase().Label("退出批量模式").Tooltip("退出批量模式").Style(stGhostIconBtn).OnClick(a.toggleBatchMode).Children(func() {
						renderIcon(icX, 14, s.Color{})
					})
				})
			})
		})
	})
}
