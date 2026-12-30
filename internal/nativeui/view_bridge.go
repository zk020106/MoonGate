package nativeui

import (
	"fmt"
	"strconv"
	"strings"

	"moongate/internal/bastion"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	stBridgeCols = s.Of(
		s.Columns(s.Tracks(
			s.Fr(1.3).Min(185),
			s.Fixed(186),
			s.Fixed(104),
			s.Fixed(112),
			s.Fixed(132),
		)),
		s.GapX(12),
		s.Align(s.Center),
		s.Padding(0, 14),
		s.Width(s.Fill),
	)

	stBridgeHead = s.Of(
		stBridgeCols,
		s.Height(34),
		s.Background(colSurfaceSub),
		s.BorderWidth(0, 0, 1, 0),
		s.BorderColor(colBorder),
		s.Radius(12, 12, 0, 0),
		s.FontSize(11),
		s.FontWeight(s.Semibold),
		s.TextColor(colTextSubtle),
	)

	stBridgeRow = s.Of(
		stBridgeCols,
		s.MinHeight(52),
		s.Padding(8, 14),
		s.BorderWidth(0, 0, 1, 0),
		s.BorderColor(colBorder),
		s.Hover(s.Background(colRowHover)),
	)
)

func (a *App) renderBridgePage() {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		// Toolbar
		ui.Row().Style(stToolbar).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(10), s.MinWidth(0)).Children(func() {
				ui.Text("SSH 桥接").Style(s.FontSize(14.5), s.FontWeight(s.Bold), s.NoWrap(true))

				ui.Dynamic(func() {
					cfg := a.bridgeCfg.Get()
					statuses := a.bridgeStatuses.Get()
					listeningN := 0
					activeN := 0
					for _, m := range cfg.Mappings {
						st := statuses[m.ID]
						if st.Listening {
							listeningN++
						}
						activeN += st.ActiveClients
					}
					ui.Row().Style(s.Align(s.Center), s.Gap(5), s.NoShrink(true)).Children(func() {
						statChip(fmt.Sprintf("%d 映射", len(cfg.Mappings)), colTextMuted, colSurface2, false)
						if listeningN > 0 {
							statChip(fmt.Sprintf("%d 监听", listeningN), colSuccess, colSSHBg, true)
						}
						if activeN > 0 {
							statChip(fmt.Sprintf("%d 活跃", activeN), colAccent, colAccentSoft, true)
						}
					})
				})
			})

			ui.Row().Style(s.Align(s.Center), s.Gap(8), s.NoShrink(true)).Children(func() {
				// Compact filter input
				ui.Row().Style(
					s.Width(172), s.Height(30), s.Padding(0, 8), s.Gap(6),
					s.Align(s.Center), s.Radius(8), s.Background(colSurfaceSub),
					s.BorderWidth(1), s.BorderColor(colBorder),
					s.FocusWithin(s.BorderColor(colAccent), s.Background(colSurface)),
				).Children(func() {
					renderIcon(icSearch, 13, colTextSubtle)
					ui.TextInputBase(a.bridgeSearch).Placeholder("筛选主机 / 端口...").Label("筛选桥接映射").Style(
						s.Grow(1), s.MinWidth(0), s.FontSize(12.5), s.TextColor(colText),
					)
				})

				ui.ButtonBase().Tooltip("导出 Netcatty / Motty 主机 CSV（按资源组自动分组，含密码与免密私钥）").Style(stPrimaryBtn, s.Height(30), s.Padding(0, 11)).OnClick(a.exportBridgeCSV).Children(func() {
					renderIcon(icDownload, 13, colAccentText)
					ui.Text("导出 CSV").Style(s.NoWrap(true))
				})

				ui.ButtonBase().Style(stSecondaryBtn).OnClick(a.copyBridgeSSHConfig).Children(func() {
					renderIcon(icCopy, 13, s.Color{})
					ui.Text("复制 SSH Config").Style(s.NoWrap(true))
				})

				ui.ButtonBase().Style(stSecondaryBtn).OnClick(a.exportBridgeSSHConfig).Children(func() {
					renderIcon(icDownload, 13, s.Color{})
					ui.Text("导出 Config").Style(s.NoWrap(true))
				})
			})
		})

		// Body
		ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(16, 20, 32, 20), s.Gap(14)).Children(func() {
				a.renderBridgeGlobalBar()
				a.renderBridgeMappingsTable()
			})
		})
	})
}

func (a *App) renderBridgeGlobalBar() {
	ui.Row().Style(
		stCard,
		s.Width(s.Fill),
		s.Padding(12, 16),
		s.Gap(14),
		s.Align(s.Center),
		s.Wrap(true),
		s.Justify(s.SpaceBetween),
	).Children(func() {
		// Left: Listen address + global local fixed password
		ui.Row().Style(s.Align(s.Center), s.Gap(12), s.Wrap(true), s.Grow(1), s.MinWidth(0)).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(6), s.NoShrink(true)).Children(func() {
				renderIcon(icLock, 13, colAccent)
				ui.Text("本地固定密码").Style(s.FontSize(12.5), s.FontWeight(s.Semibold), s.NoWrap(true))
			})

			ui.Row().Style(
				s.Width(210), s.Height(30), s.Padding(0, 6, 0, 9), s.Gap(4),
				s.Align(s.Center), s.Radius(7), s.Background(colSurfaceSub),
				s.BorderWidth(1), s.BorderColor(colBorder),
				s.FocusWithin(s.BorderColor(colAccent), s.Background(colSurface)),
			).Children(func() {
				ui.TextInputBase(a.bridgePassDraft).
					Password(func() bool { return !a.bridgeShowPass.Get() }).
					Placeholder("输入固定密码").
					OnSubmit(a.saveBridgePassword).
					Label("本地固定密码").
					Style(s.Grow(1), s.MinWidth(0), s.Font(a.monoFont), s.FontSize(12), s.TextColor(colText))

				ui.ButtonBase().Label("显示或隐藏密码").Tooltip("显示 / 隐藏").Style(stGhostIconBtn, s.Width(22), s.Height(22)).OnClick(func() {
					a.bridgeShowPass.Set(!a.bridgeShowPass.Peek())
				}).Children(func() {
					ui.Show(a.bridgeShowPass, func() {
						renderIcon(icEyeOff, 12, s.Color{})
					}, func() {
						renderIcon(icEye, 12, s.Color{})
					})
				})
			})

			ui.Show(func() bool {
				return strings.TrimSpace(a.bridgePassDraft.Get()) != a.bridgeCfg.Get().Password
			}, func() {
				ui.ButtonBase().Style(stPrimaryBtn, s.Height(30), s.Padding(0, 10)).OnClick(a.saveBridgePassword).Children(func() {
					renderIcon(icCheck, 12, colAccentText)
					ui.Text("保存").Style(s.NoWrap(true))
				})
			})

			ui.ButtonBase().Label("复制密码").Tooltip("复制本地固定密码").Style(stSecondaryBtn, s.Height(30), s.Padding(0, 9)).OnClick(func() {
				pw := a.bridgeCfg.Peek().Password
				a.copyText(pw, "本地固定密码")
			}).Children(func() {
				renderIcon(icCopy, 12, s.Color{})
				ui.Text("复制").Style(s.NoWrap(true))
			})

			ui.ButtonBase().Label("重置随机密码").Tooltip("随机生成新密码").Style(stSecondaryBtn, s.Height(30), s.Padding(0, 9)).OnClick(a.regenerateBridgePassword).Children(func() {
				renderIcon(icRefresh, 12, s.Color{})
				ui.Text("随机").Style(s.NoWrap(true))
			})
		})

		// Right: Listen host badge + base port
		ui.Row().Style(s.Align(s.Center), s.Gap(10), s.NoShrink(true)).Children(func() {
			ui.Row().Style(
				s.Height(26), s.Padding(0, 8), s.Gap(5), s.Align(s.Center),
				s.Radius(6), s.Background(colSurfaceSub), s.BorderWidth(1), s.BorderColor(colBorder),
			).Children(func() {
				ui.Box().Style(s.Width(6), s.Height(6), s.Radius(999), s.Background(colSuccess))
				ui.Text("127.0.0.1").Style(s.Font(a.monoFont), s.FontSize(11.5), s.TextColor(colTextMuted))
			})

			ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
				ui.Text("起始端口").Style(s.FontSize(12), s.TextColor(colTextMuted), s.NoWrap(true))
				ui.TextInput(a.bridgeBasePortDraft).
					OnSubmit(a.saveBridgeBasePort).
					Label("起始端口").
					Style(s.Width(76), s.Height(30), s.Font(a.monoFont), s.FontSize(12))
				ui.Show(func() bool {
					return strings.TrimSpace(a.bridgeBasePortDraft.Get()) != strconv.Itoa(a.bridgeCfg.Get().BasePort)
				}, func() {
					ui.ButtonBase().Style(stSecondaryBtn, s.Height(30), s.Padding(0, 8)).OnClick(a.saveBridgeBasePort).Children(func() {
						ui.Text("应用")
					})
				})
			})
		})
	})
}

func (a *App) renderBridgeMappingsTable() {
	ui.Dynamic(func() {
		cfg := a.bridgeCfg.Get()
		statuses := a.bridgeStatuses.Get()
		q := strings.ToLower(strings.TrimSpace(a.bridgeSearch.Get()))

		var list []bastion.SSHBridgeMapping
		for _, m := range cfg.Mappings {
			if q != "" {
				hay := strings.ToLower(fmt.Sprintf("%s %s %s %s %d", m.ServerName, m.ServerIP, m.AccountName, m.GroupName, m.LocalPort))
				if !strings.Contains(hay, q) {
					continue
				}
			}
			list = append(list, m)
		}

		if len(list) == 0 {
			ui.Column().Style(
				stCard, s.Width(s.Fill), s.Padding(44, 24), s.Align(s.Center), s.Gap(10),
			).Children(func() {
				ui.Box().Style(
					s.Width(42), s.Height(42), s.Radius(11), s.Background(colSSHBg),
					s.Align(s.Center), s.Justify(s.Center),
				).Children(func() {
					renderIcon(icPlug, 20, colSSH)
				})
				if len(cfg.Mappings) == 0 {
					ui.Text("暂无固定端口映射").Style(s.FontSize(14), s.FontWeight(s.Semibold))
					ui.Text("在「全部资产」或连接抽屉中点击桥接图标，即可为任意 SSH 主机分配固定本地端口").Style(
						s.FontSize(12), s.TextColor(colTextMuted),
					)
					ui.ButtonBase().Style(stPrimaryBtn, s.Margin(4, 0, 0, 0)).OnClick(func() {
						a.page.Set(pageAssets)
					}).Children(func() {
						renderIcon(icLayers, 13, colAccentText)
						ui.Text("前往全部资产")
					})
				} else {
					ui.Text("无匹配的端口映射").Style(s.FontSize(13.5), s.TextColor(colTextMuted))
				}
			})
			return
		}

		ui.Column().Style(stCard, s.Width(s.Fill), s.Overflow(s.Clip)).Children(func() {
			// Table header
			ui.Box().Style(stBridgeHead).Children(func() {
				ui.Text("目标主机")
				ui.Text("本地固定地址")
				ui.Text("绑定账号")
				ui.Text("状态")
				ui.Box()
			})

			for _, item := range list {
				mp := item
				st := statuses[mp.ID]
				addr := fmt.Sprintf("127.0.0.1:%d", mp.LocalPort)
				user := mp.LocalUser
				if user == "" {
					user = mp.AccountName
				}
				if user == "" {
					user = "root"
				}
				sshCmd := fmt.Sprintf("ssh %s@127.0.0.1 -p %d", user, mp.LocalPort)

				ui.Box().Style(stBridgeRow).Children(func() {
					// 1. Target host & IP
					ui.Row().Style(s.Align(s.Center), s.Gap(9), s.MinWidth(0)).Children(func() {
						dotColor := colTextSubtle
						if mp.Enabled {
							if st.ListenErr != "" {
								dotColor = colDanger
							} else if st.ActiveClients > 0 {
								dotColor = colAccent
							} else if st.Listening {
								dotColor = colSuccess
							} else {
								dotColor = colWarning
							}
						}
						ui.Box().Style(s.Width(8), s.Height(8), s.Radius(999), s.Background(dotColor), s.NoShrink(true))

						ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
							ui.Row().Style(s.Align(s.Center), s.Gap(6), s.MinWidth(0)).Children(func() {
								hTxt := ui.Text(mp.ServerName).Style(s.FontSize(13), s.FontWeight(s.Semibold), s.SingleLine(true), s.MinWidth(0)).
									Tooltip(a.safeTooltip(mp.ServerName, a.hideHostName))
								a.bindPrivacyMask(hTxt, a.hideHostName)
								if mp.GroupName != "" {
									ui.Box().Style(stGroupChip).Children(func() {
										gTxt := ui.Text(mp.GroupName).Style(s.SingleLine(true))
										a.bindPrivacyMask(gTxt, a.hideGroup)
									})
								}
							})
							ipTxt := ui.Text(mp.ServerIP).Style(s.Font(a.monoFont), s.FontSize(11), s.TextColor(colTextSubtle), s.SingleLine(true))
							a.bindPrivacyMask(ipTxt, a.hideAddress)
						})
					})

					// 2. Fixed local endpoint + copy
					ui.Row().Style(s.Align(s.Center), s.Gap(4), s.MinWidth(0)).Children(func() {
						ui.ButtonBase().Group().Tooltip("点击复制 " + addr).Style(
							s.Padding(3, 8), s.Gap(5), s.Align(s.Center), s.Radius(6),
							s.Background(colSurfaceSub), s.BorderWidth(1), s.BorderColor(colBorder),
							s.Font(a.monoFont), s.FontSize(12), s.FontWeight(s.Semibold), s.TextColor(colText),
							s.Cursor(s.CursorPointer),
							s.Hover(s.Background(colAccentSoft), s.BorderColor(colAccent), s.TextColor(colAccent)),
						).OnClick(func() {
							a.copyText(addr, addr)
						}).Children(func() {
							ui.Text(addr).Style(s.NoWrap(true))
							renderIcon(icCopy, 11, s.Color{})
						})

						ui.ButtonBase().Label("复制 SSH 命令").Tooltip("复制命令: " + sshCmd).Style(stGhostIconBtn, s.Width(26), s.Height(26)).OnClick(func() {
							a.copyText(sshCmd, sshCmd)
						}).Children(func() {
							renderIcon(icTerminal, 12, s.Color{})
						})
					})

					// 3. Bound account
					accTxt := ui.Text(user).Style(s.Font(a.monoFont), s.FontSize(12), s.TextColor(colTextMuted), s.SingleLine(true))
					a.bindPrivacyMask(accTxt, a.hideUsername)

					// 4. Live status
					statusLabel := "已停用"
					statusFG := colTextSubtle
					statusBG := colSurface2
					statusTip := ""
					if mp.Enabled {
						switch {
						case st.ListenErr != "":
							statusLabel = "端口异常"
							statusFG = colDanger
							statusBG = colDangerSoft
							statusTip = st.ListenErr
						case st.ActiveClients > 0:
							statusLabel = fmt.Sprintf("%d 活跃会话", st.ActiveClients)
							statusFG = colAccent
							statusBG = colAccentSoft
							if st.ActiveChannels > 0 {
								statusTip = fmt.Sprintf("活跃客户端: %d · 通道: %d", st.ActiveClients, st.ActiveChannels)
							}
						case st.UpstreamOnline:
							statusLabel = "隧道保活"
							statusFG = colSuccess
							statusBG = colSSHBg
							statusTip = "上游隧道处于空闲保活中，下次连接毫秒级秒开"
						case st.Listening:
							statusLabel = "监听中"
							statusFG = colSuccess
							statusBG = colSSHBg
							statusTip = "等待客户端连接 " + addr
						default:
							statusLabel = "待启动"
							statusFG = colWarning
							statusBG = colDBBg
						}
						if st.LastError != "" && statusTip == "" {
							statusTip = "最近错误: " + st.LastError
						}
					}
					chip := ui.Row().Style(
						s.Height(22), s.Padding(0, 8), s.Gap(4), s.Align(s.Center), s.Radius(999),
						s.Background(statusBG), s.TextColor(statusFG),
						s.FontSize(11), s.FontWeight(s.Semibold), s.NoShrink(true),
					).Children(func() {
						ui.Text(statusLabel).Style(s.NoWrap(true))
					})
					if statusTip != "" {
						chip.Tooltip(statusTip)
					}

					// 5. Actions
					ui.Row().Style(s.Align(s.Center), s.Justify(s.End), s.Gap(4)).Children(func() {
						// Enable/disable button
						toggleTip := "启用监听"
						toggleIcon := icPlay
						toggleColor := colSuccess
						if mp.Enabled {
							toggleTip = "停止监听"
							toggleIcon = icStop
							toggleColor = colTextMuted
						}
						ui.ButtonBase().Label(toggleTip).Tooltip(toggleTip).Style(stGhostIconBtn, s.Width(26), s.Height(26)).OnClick(func() {
							a.toggleBridgeMapping(mp.ID, !mp.Enabled)
						}).Children(func() {
							renderIcon(toggleIcon, 11, toggleColor)
						})

						if st.UpstreamOnline {
							ui.ButtonBase().Label("重置上游隧道").Tooltip("断开并重置缓存的上游隧道").Style(stGhostIconBtn, s.Width(26), s.Height(26)).OnClick(func() {
								a.resetBridgeUpstream(mp.ID)
							}).Children(func() {
								renderIcon(icRotateCcw, 12, s.Color{})
							})
						}

						ui.ButtonBase().Label("编辑映射").Tooltip("修改端口 / 绑定账号").Style(stGhostIconBtn, s.Width(26), s.Height(26)).OnClick(func() {
							a.openEditBridgeModal(mp)
						}).Children(func() {
							renderIcon(icEdit, 12, s.Color{})
						})

						ui.ButtonBase().Label("删除映射").Tooltip("删除映射").Style(
							stGhostIconBtn, s.Width(26), s.Height(26),
							s.Hover(s.Background(colDangerSoft), s.TextColor(colDanger)),
						).OnClick(func() {
							a.deleteBridgeMapping(mp)
						}).Children(func() {
							renderIcon(icTrash, 12, s.Color{})
						})
					})
				})
			}
		})
	})
}
