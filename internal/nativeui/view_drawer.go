package nativeui

import (
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"moongate/internal/bastion"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	stDrawerHead = s.Of(
		s.Width(s.Fill),
		s.Padding(14, 16),
		s.Gap(10),
		s.Align(s.Center),
		s.Justify(s.SpaceBetween),
		s.BorderWidth(0, 0, 1, 0),
		s.BorderColor(colBorder),
		s.NoShrink(true),
	)

	stDrawerFoot = s.Of(
		s.Width(s.Fill),
		s.Padding(12, 16),
		s.Background(colSurfaceSub),
		s.BorderWidth(1, 0, 0, 0),
		s.BorderColor(colBorder),
		s.NoShrink(true),
	)

	stDrawerToolCard = s.Of(
		s.Width(s.Fill),
		s.Padding(8, 10),
		s.Gap(9),
		s.Align(s.Center),
		s.Justify(s.Start),
		s.Radius(9),
		s.Background(colSurfaceSub),
		s.BorderWidth(1),
		s.BorderColor(colBorder),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(colSurface2), s.BorderColor(colBorderStrong)),
	)

	stDrawerToolSelected = s.Of(
		s.Background(colAccentSoft),
		s.BorderColor(colAccent),
		s.Hover(s.Background(colAccentSoft), s.BorderColor(colAccent)),
	)

	stDrawerLaunchBtn = s.Of(
		s.Width(s.Fill),
		s.Height(36),
		s.Padding(0, 14),
		s.Gap(8),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Radius(9),
		s.Background(colAccent),
		s.TextColor(colAccentText),
		s.FontSize(13),
		s.FontWeight(s.Semibold),
		s.Cursor(s.CursorPointer),
		s.Shadow(s.BoxShadow{Y: 2, Blur: 6, Color: colAccentRing}),
		s.Hover(s.Opacity(0.92)),
		s.Pressed(s.Opacity(0.84)),
		s.Disabled(s.Opacity(0.55)),
	)
)

func (a *App) renderDrawerOverlay() {
	ui.DialogBase(a.drawerOpen, func(backdrop, panel ui.Element) {
		backdrop.Style(stDrawerBackdrop)
		panel.Label("连接配置").Style(stDrawerPanel, s.Direction(s.Vertical), s.Align(s.Stretch))

		res := a.drawerResource.Peek()
		svc := a.drawerService.Peek()
		if res == nil || svc == nil {
			return
		}
		resVal := *res
		svcVal := *svc
		pv := getProtocolVisual(svcVal.ServiceType)

		// Drawer Header
		ui.Row().Style(stDrawerHead).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(10), s.Grow(1), s.MinWidth(0)).Children(func() {
				ui.Box().Style(
					s.Width(32), s.Height(32), s.NoShrink(true),
					s.Radius(8), s.Background(pv.BG),
					s.Align(s.Center), s.Justify(s.Center),
				).Children(func() {
					renderIcon(pv.Icon, 16, pv.FG)
				})
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
					hTxt := ui.Text(resVal.ResourceName).Style(
						s.FontSize(13.5), s.FontWeight(s.Bold), s.SingleLine(true),
					).Tooltip(a.safeTooltip(resVal.ResourceName, a.hideHostName))
					a.bindPrivacyMask(hTxt, a.hideHostName)
					ui.Row().Style(s.Align(s.Center), s.Gap(4), s.MinWidth(0)).Children(func() {
						ipTxt := ui.Text(func() string { return a.resourceAddr(resVal) }).Style(
							s.Font(a.monoFont), s.FontSize(11.5), s.TextColor(colTextMuted), s.SingleLine(true),
						)
						a.bindPrivacyMask(ipTxt, a.hideAddress)
						ui.Text("· "+compactServiceLabel(svcVal)).Style(
							s.Font(a.monoFont), s.FontSize(11.5), s.TextColor(colTextMuted), s.NoShrink(true),
						)
					})
				})
			})
			ui.ButtonBase().Label("关闭连接抽屉").Tooltip("关闭 (Esc)").Style(stGhostIconBtn).OnClick(func() {
				a.drawerOpen.Set(false)
			}).Children(func() {
				renderIcon(icX, 15, s.Color{})
			})
		})

		// Drawer Body
		ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill), s.Padding(14, 16), s.Gap(14)).Children(func() {
			ui.Dynamic(func() {
				if a.drawerLoading.Get() || a.drawerDetail.Get() == nil {
					ui.Column().Style(s.Width(s.Fill), s.Padding(48, 0), s.Align(s.Center), s.Gap(10)).Children(func() {
						ui.Spinner()
						ui.Text("加载服务配置...").Style(s.FontSize(12.5), s.TextColor(colTextMuted))
					})
					return
				}
				d := a.drawerDetail.Get()
				a.renderDrawerForm(svcVal, d)
			})
		})

		// Drawer Footer Launch CTA (+ Static SSH Bridge shortcut for SSH services)
		ui.Column().Style(stDrawerFoot, s.Gap(8)).Children(func() {
			if svcVal.ServiceType == 16 {
				ui.Dynamic(func() {
					accID := a.drawerAccountID.Get()
					mp := a.mappingForServiceAccount(resVal.ResourceID, svcVal.ServiceID, accID)
					if mp != nil {
						addr := "127.0.0.1:" + strconv.Itoa(mp.LocalPort)
						ui.ButtonBase().
							Label("已桥接 " + addr).
							Tooltip("点击管理固定端口映射").
							Style(
								stSecondaryBtn, s.Width(s.Fill), s.Height(32),
								s.Background(colSSHBg), s.BorderColor(colSSH), s.TextColor(colSSH),
							).
							OnClick(func() {
								a.drawerOpen.Set(false)
								a.page.Set(pageBridge)
							}).
							Children(func() {
								renderIcon(icPlug, 13, colSSH)
								ui.Text("已桥接 " + addr).Style(s.Font(a.monoFont), s.FontSize(12), s.FontWeight(s.Semibold))
							})
						return
					}
					ui.ButtonBase().
						Label("配置固定端口桥接").
						Disabled(func() bool {
							return a.drawerLoading.Get() || a.drawerDetail.Get() == nil || a.drawerAccountID.Get() == "" || a.drawerAccountID.Get() == "0"
						}).
						Style(stSecondaryBtn, s.Width(s.Fill), s.Height(32)).
						OnClick(func() {
							a.openBridgeModalForAsset(resVal, svcVal, a.drawerAccountID.Peek())
						}).
						Children(func() {
							renderIcon(icPlug, 13, colSSH)
							ui.Text("固定端口桥接").Style(s.NoWrap(true))
						})
				})
			}

			ui.ButtonBase().
				Label("连接").
				Disabled(func() bool {
					return a.connecting.Get() || a.drawerLoading.Get() || a.drawerDetail.Get() == nil
				}).
				Style(stDrawerLaunchBtn).
				OnClick(a.connectFromDrawer).
				Children(func() {
					ui.Dynamic(func() {
						connecting := a.connecting.Get()
						toolType := a.drawerToolType.Get()
						localKey := a.drawerLocalKey.Get()
						var picked *bastion.LocalToolConfig
						if toolType == 2 && localKey != "" {
							for _, t := range a.localTools.Get() {
								if t.Key == localKey {
									tc := t
									picked = &tc
									break
								}
							}
						}
						if picked != nil {
							renderToolIcon(picked, 16)
						} else {
							renderIcon(icPlay, 12, colAccentText)
						}
						label := "连接"
						if connecting {
							label = "连接中..."
						} else if picked != nil {
							label = "使用 " + picked.Name + " 连接"
						}
						ui.Text(label).Style(s.NoWrap(true))
					})
				})
		})
	})
}

func (a *App) renderDrawerForm(svc bastion.ServiceBrief, d *bastion.ServiceDetail) {
	var usable []bastion.ServiceAccount
	for _, acc := range d.Accounts {
		if !(acc.IsPrivileged && acc.OnlySwitchFromNormal) {
			usable = append(usable, acc)
		}
	}

	// 1. Account picker
	accIDs := make([]string, 0, len(usable)+1)
	accNames := make(map[string]string, len(usable)+1)
	for _, acc := range usable {
		accIDs = append(accIDs, acc.ID)
		accNames[acc.ID] = acc.Name
	}
	if d.CustomAccountSwitch {
		accIDs = append(accIDs, "0")
		accNames["0"] = "自定义账号"
	}

	ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
		ui.Text("从账号").Style(stFieldLabel)
		if len(accIDs) == 0 {
			ui.Text("无可用从账号").Style(s.FontSize(12.5), s.TextColor(colTextSubtle))
		} else {
			accReady := false
			ui.Watch(a.drawerAccountID.Get, func(next, prev string) {
				if !accReady {
					accReady = true
					return
				}
				if next != prev {
					a.drawerParamIdx.Set(0)
				}
			})
			a.renderPrivacySelect(
				a.drawerAccountID,
				func() []string { return accIDs },
				func(id string) string {
					if name, ok := accNames[id]; ok {
						return name
					}
					return id
				},
				a.hideUsername,
				"从账号",
				s.Of(s.Width(s.Fill), s.Height(32), s.Padding(0, 10)),
				s.Of(s.FontSize(12.5)),
				"0",
			)
		}
	})

	// 1b. Custom account credentials
	ui.Show(func() bool { return a.drawerAccountID.Get() == "0" }, func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
			ui.TextInput(a.drawerCustomUser).Placeholder("账号").Label("自定义账号").Style(s.Width(s.Fill))
			ui.TextInput(a.drawerCustomPass).Password(true).Placeholder("密码").Label("自定义密码").Style(s.Width(s.Fill))
			if d.CustomAccountSaveSwitch {
				ui.Checkbox(a.drawerCustomSave, "保存账号")
			}
		})
	})

	// 2. DB Instance parameter group (if selected account has ParamGroups)
	ui.Dynamic(func() {
		selID := a.drawerAccountID.Get()
		var groups [][]bastion.AccountParamKV
		for _, acc := range usable {
			if acc.ID == selID {
				groups = acc.ParamGroups
				break
			}
		}
		if len(groups) == 0 {
			return
		}
		idxKeys := make([]string, len(groups))
		idxLabels := make(map[string]string, len(groups))
		for i, grp := range groups {
			k := strconv.Itoa(i)
			idxKeys[i] = k
			parts := make([]string, 0, len(grp))
			for _, kv := range grp {
				parts = append(parts, kv.Key+"="+kv.Value)
			}
			idxLabels[k] = strings.Join(parts, ", ")
		}
		idxSig := ui.NewSignal(strconv.Itoa(a.drawerParamIdx.Peek()))
		pReady := false
		ui.Watch(idxSig.Get, func(next, prev string) {
			if !pReady {
				pReady = true
				return
			}
			if v, err := strconv.Atoi(next); err == nil {
				a.drawerParamIdx.Set(v)
			}
		})
		ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
			ui.Text("实例参数").Style(stFieldLabel)
			ui.SelectNamed(idxSig, idxKeys, func(k string) string {
				if lbl, ok := idxLabels[k]; ok {
					return lbl
				}
				return k
			}).Label("实例参数").Style(s.Width(s.Fill), s.Height(32))
		})
	})

	// 3. Mode toggle (Local App vs App Proxy)
	localCompat := a.compatibleTools(svc.ServiceType)
	if len(d.ProxyTools) > 0 && len(localCompat) > 0 {
		ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
			ui.Text("方式").Style(stFieldLabel)
			ui.Row().Style(stSegWrap, s.Width(s.Fill)).Children(func() {
				ui.ButtonBase().Style(
					stSegBtn, s.Grow(1),
					s.When(func() bool { return a.drawerToolType.Get() == 2 }, stSegBtnActive),
				).OnClick(func() { a.drawerToolType.Set(2) }).Children(func() {
					ui.Text("本地应用")
				})
				ui.ButtonBase().Style(
					stSegBtn, s.Grow(1),
					s.When(func() bool { return a.drawerToolType.Get() == 1 }, stSegBtnActive),
				).OnClick(func() { a.drawerToolType.Set(1) }).Children(func() {
					ui.Text("应用发布")
				})
			})
		})
	}

	// 4. Client picker cards
	ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
			ui.Text("客户端").Style(stFieldLabel)
			ui.ButtonBase().Style(
				s.FontSize(11.5), s.FontWeight(s.Medium), s.TextColor(colAccent),
				s.Cursor(s.CursorPointer), s.Hover(s.Underline(true)),
			).OnClick(func() {
				a.drawerOpen.Set(false)
				a.page.Set(pageTools)
			}).Children(func() {
				ui.Text("管理应用")
			})
		})

		ui.Dynamic(func() {
			tt := a.drawerToolType.Get()
			if tt == 2 {
				tools := a.compatibleTools(svc.ServiceType)
				prefKey := a.preferredKeys.Get()[strconv.Itoa(svc.ServiceType)]
				ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
					for _, tool := range tools {
						t := tool
						ready := t.IsReady()
						starred := prefKey == t.Key
						sub := toolShortSubtitle(t)

						cardStyle := stDrawerToolCard
						if !ready {
							cardStyle = s.Of(cardStyle, s.Opacity(0.58))
						}
						isSel := func() bool { return a.drawerLocalKey.Get() == t.Key }

						ui.Row().Style(cardStyle, s.When(isSel, stDrawerToolSelected)).Tooltip(toolTooltip(t)).OnClick(func() {
							if !ready {
								a.drawerOpen.Set(false)
								a.page.Set(pageTools)
								a.toolFilter.Set(0)
								a.toast("info", "请先配置本机程序路径")
								return
							}
							a.drawerLocalKey.Set(t.Key)
						}).Children(func() {
							renderToolIcon(&t, 22)
							ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(1)).Children(func() {
								ui.Text(t.Name).Style(s.FontSize(12.5), s.FontWeight(s.Semibold), s.SingleLine(true))
								ui.Text(sub).Style(s.Font(a.monoFont), s.FontSize(10.5), s.TextColor(colTextSubtle), s.SingleLine(true))
							})
							if ready {
								ui.ButtonBase().Label("设为默认").Tooltip("设为默认").Style(
									stGhostIconBtn, s.Width(24), s.Height(24),
									s.When(starred, s.TextColor(colStar)),
								).OnClick(func() {
									a.setPreferredForServiceType(svc.ServiceType, t.Key)
								}).Children(func() {
									if starred {
										renderIcon(icStarFill, 12, colStar)
									} else {
										renderIcon(icStar, 12, s.Color{})
									}
								})
							}
						})
					}
				})
			} else {
				ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
					for _, pt := range d.ProxyTools {
						p := pt
						isSel := func() bool { return a.drawerProxyID.Get() == p.ID }
						ui.Row().Style(stDrawerToolCard, s.When(isSel, stDrawerToolSelected)).OnClick(func() {
							a.drawerProxyID.Set(p.ID)
						}).Children(func() {
							renderIcon(icGlobe, 16, colAccent)
							ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(1)).Children(func() {
								ui.Text(p.Name).Style(s.FontSize(12.5), s.FontWeight(s.Semibold), s.SingleLine(true))
								ui.Text("应用发布").Style(s.FontSize(10.5), s.TextColor(colTextSubtle))
							})
						})
					}
				})
			}
		})
	})

	// 5. RDP Options
	if svc.ServiceType == 15 {
		rdpSizes := []string{"auto", "full", "1920x1080", "1600x900", "1440x900", "1366x768", "1280x800", "1024x768"}
		ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
			ui.Text("RDP 选项").Style(stFieldLabel)
			ui.Box().Style(s.Width(s.Fill), s.Columns(s.Repeat(2, s.Fr(1))), s.Gap(8)).Children(func() {
				ui.SelectNamed(a.drawerRDPSize, rdpSizes, func(v string) string {
					switch v {
					case "auto":
						return "自适应"
					case "full":
						return "全屏"
					default:
						return v
					}
				}).Label("分辨率").Style(s.Width(s.Fill), s.Height(30))
				ui.Select(a.drawerRDPMode, []string{"NORMAL", "CONSOLE"}).Label("会话模式").Style(s.Width(s.Fill), s.Height(30))
			})
			if d.RDPClipboard {
				ui.Checkbox(a.drawerRDPClip, "共享剪贴板")
			}
			if d.RDPDisk {
				ui.Show(func() bool { return a.drawerToolType.Get() == 2 }, func() {
					ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
						ui.Checkbox(a.drawerRDPDisk, "本地磁盘映射")
						ui.Show(a.drawerRDPDisk, func() {
							ui.Row().Style(s.Gap(10), s.Wrap(true), s.Padding(2, 0, 0, 4)).Children(func() {
								for _, drv := range []string{"C", "D", "E", "F", "G"} {
									dName := drv
									drvSig := ui.NewSignal(slices.Contains(a.drawerRDPDrives.Peek(), dName))
									dReady := false
									ui.Watch(drvSig.Get, func(checked, prev bool) {
										if !dReady {
											dReady = true
											return
										}
										cur := append([]string(nil), a.drawerRDPDrives.Peek()...)
										if checked {
											if !slices.Contains(cur, dName) {
												cur = append(cur, dName)
											}
										} else {
											cur = slices.DeleteFunc(cur, func(x string) bool { return x == dName })
										}
										a.drawerRDPDrives.Set(cur)
									})
									ui.Checkbox(drvSig, dName+":")
								}
							})
						})
					})
				})
			}
		})
	}
}

func toolShortSubtitle(t bastion.LocalToolConfig) string {
	if strings.TrimSpace(t.Path) != "" {
		return filepath.Base(strings.TrimSpace(t.Path))
	}
	if t.Mode == "bridge-dbx" {
		return "dbx://"
	}
	if t.Mode == "bridge-motty-sftp" {
		return "sftp://"
	}
	if strings.HasPrefix(t.Mode, "bridge-netcatty") || t.Mode == "bridge-motty" {
		return "ssh://"
	}
	if t.Builtin {
		return "内置"
	}
	return "未配置"
}

func toolTooltip(t bastion.LocalToolConfig) string {
	if strings.TrimSpace(t.Path) != "" {
		return t.Path
	}
	return t.Name
}
