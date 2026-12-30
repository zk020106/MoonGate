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
	stModalHead = s.Of(
		s.Width(s.Fill),
		s.Padding(13, 16),
		s.Align(s.Center),
		s.Justify(s.SpaceBetween),
		s.BorderWidth(0, 0, 1, 0),
		s.BorderColor(colBorder),
	)

	stModalBody = s.Of(
		s.Width(s.Fill),
		s.Padding(16, 18),
		s.Gap(12),
	)

	stModalFoot = s.Of(
		s.Width(s.Fill),
		s.Padding(11, 16),
		s.Gap(8),
		s.Align(s.Center),
		s.Justify(s.End),
		s.Background(colSurfaceSub),
		s.BorderWidth(1, 0, 0, 0),
		s.BorderColor(colBorder),
		s.Radius(0, 0, 12, 12),
	)

	stDangerBtn = s.Of(
		s.Height(30),
		s.Padding(0, 12),
		s.Gap(6),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Radius(8),
		s.Background(colDanger),
		s.TextColor(s.Hex("#ffffff")),
		s.FontSize(12.5),
		s.FontWeight(s.Semibold),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Opacity(0.9)),
	)
)

func (a *App) renderModalsOverlay() {
	// 1. Add / Edit Bastion Profile Modal
	ui.DialogFor(a.profileModal, func(m *profileModalDraft, panel ui.Element) {
		title := "添加堡垒机"
		if m.Mode == "edit" {
			title = "编辑堡垒机"
		}
		panel.Label(title).Style(stModalPanel, s.Width(430), s.Padding(0), s.Overflow(s.Clip))

		// Head
		ui.Row().Style(stModalHead).Children(func() {
			ui.Text(title).Style(s.FontSize(14), s.FontWeight(s.Bold))
			ui.ButtonBase().Label("关闭").Style(stGhostIconBtn).OnClick(func() {
				a.profileModal.Set(nil)
			}).Children(func() {
				renderIcon(icX, 14, s.Color{})
			})
		})

		// Body
		ui.Column().Style(stModalBody).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(5)).Children(func() {
				ui.Text("名称").Style(stFieldLabel)
				ui.TextInput(m.Name).Placeholder("生产 / 测试").Label("名称").AutoFocus().Style(s.Width(s.Fill))
			})

			ui.Column().Style(s.Width(s.Fill), s.Gap(5)).Children(func() {
				ui.Text("地址").Style(stFieldLabel)
				ui.TextInput(m.BaseURL).Placeholder("https://bastion.example.com").Label("地址").Style(s.Width(s.Fill), s.Font(a.monoFont))
			})

			ui.Box().Style(s.Width(s.Fill), s.Columns(s.Repeat(2, s.Fr(1))), s.Gap(10)).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(5)).Children(func() {
					ui.Text("用户名").Style(stFieldLabel)
					ui.TextInput(m.Username).Placeholder("用户名").Label("用户名").Style(s.Width(s.Fill))
				})

				ui.Column().Style(s.Width(s.Fill), s.Gap(5)).Children(func() {
					ui.Text("密码").Style(stFieldLabel)
					pwdPh := "登录密码"
					if m.Mode == "edit" {
						pwdPh = "留空不变"
					}
					ui.Row().Style(
						s.Width(s.Fill), s.Height(32), s.Padding(0, 6, 0, 10), s.Gap(4),
						s.Align(s.Center), s.Radius(7), s.Background(colSurface),
						s.BorderWidth(1), s.BorderColor(colBorderStrong),
						s.FocusWithin(s.BorderColor(colAccent)),
					).Children(func() {
						ui.TextInputBase(m.Password).
							Password(func() bool { return !m.ShowPassword.Get() }).
							Placeholder(pwdPh).
							OnSubmit(func() { a.saveProfileFromModal(true) }).
							Label("密码").
							Style(s.Grow(1), s.MinWidth(0), s.FontSize(13), s.TextColor(colText))

						ui.ButtonBase().Label("显示密码").Tooltip(func() string {
							if m.ShowPassword.Get() {
								return "隐藏密码"
							}
							return "显示密码"
						}).Style(stGhostIconBtn, s.Width(22), s.Height(22)).OnClick(func() {
							m.ShowPassword.Set(!m.ShowPassword.Peek())
						}).Children(func() {
							ui.Dynamic(func() {
								if m.ShowPassword.Get() {
									renderIcon(icEyeOff, 13, s.Color{})
								} else {
									renderIcon(icEye, 13, s.Color{})
								}
							})
						})
					})
				})
			})
		})

		// Foot
		ui.Row().Style(stModalFoot).Children(func() {
			ui.ButtonBase().Disabled(m.Saving).Style(stSecondaryBtn).OnClick(func() {
				a.saveProfileFromModal(false)
			}).Children(func() {
				ui.Text("保存")
			})
			ui.ButtonBase().Disabled(m.Saving).Style(stPrimaryBtn).OnClick(func() {
				a.saveProfileFromModal(true)
			}).Children(func() {
				ui.Text("保存并连接")
			})
		})
	})

	// 2. Login CAPTCHA Modal
	ui.DialogBase(a.captchaOpen, func(backdrop, panel ui.Element) {
		backdrop.Style(stModalBackdrop)
		panel.Label("验证码").Style(stModalPanel, s.Width(380), s.Padding(0), s.Overflow(s.Clip))

		submit := func() {
			code := strings.TrimSpace(a.captchaCode.Peek())
			if code == "" {
				a.captchaErr.Set("请输入验证码")
				return
			}
			a.connectProfile(a.captchaProfID, code)
		}

		ui.Row().Style(stModalHead).Children(func() {
			ui.Text("验证码").Style(s.FontSize(14), s.FontWeight(s.Bold))
			ui.ButtonBase().Label("关闭").Style(stGhostIconBtn).OnClick(func() {
				a.captchaOpen.Set(false)
			}).Children(func() {
				renderIcon(icX, 14, s.Color{})
			})
		})

		ui.Column().Style(stModalBody).Children(func() {
			ui.Show(func() bool { return a.captchaErr.Get() != "" }, func() {
				ui.Text(a.captchaErr).Style(
					s.Width(s.Fill), s.Padding(8, 10), s.Radius(7),
					s.Background(colDangerSoft), s.TextColor(colDanger), s.FontSize(12),
				)
			})
			ui.Row().Style(s.Width(s.Fill), s.Gap(10), s.Align(s.Center)).Children(func() {
				ui.ButtonBase().Label("刷新验证码").Tooltip("点击刷新验证码").Style(
					s.Width(116), s.Height(38), s.NoShrink(true),
					s.Radius(7), s.Background(colSurface2),
					s.BorderWidth(1), s.BorderColor(colBorder),
					s.Overflow(s.Clip), s.Cursor(s.CursorPointer),
				).OnClick(a.refreshCaptcha).Children(func() {
					ui.Dynamic(func() {
						if bmp := a.captchaBitmap.Get(); bmp != nil {
							ui.Image(bmp).Fit(ui.Contain).Style(s.Width(114), s.Height(36))
						} else {
							ui.Text("刷新").Style(s.FontSize(11.5), s.TextColor(colTextMuted))
						}
					})
				})

				ui.TextInput(a.captchaCode).
					Placeholder("输入验证码").
					OnSubmit(submit).
					Label("验证码").
					AutoFocus().
					Style(s.Grow(1), s.Font(a.monoFont), s.Height(38))
			})
		})

		ui.Row().Style(stModalFoot).Children(func() {
			ui.ButtonBase().Style(stSecondaryBtn).OnClick(func() {
				a.captchaOpen.Set(false)
			}).Children(func() {
				ui.Text("取消")
			})
			ui.ButtonBase().Style(stPrimaryBtn).OnClick(submit).Children(func() {
				ui.Text("登录")
			})
		})
	})

	// 3. Add to Favorite Group Modal
	ui.DialogFor(a.favModalRes, func(r *bastion.ResourceItem, panel ui.Element) {
		panel.Label("加入收藏").Style(stModalPanel, s.Width(380), s.Padding(0), s.Overflow(s.Clip))

		ui.Row().Style(stModalHead).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(4), s.MinWidth(0)).Children(func() {
				ui.Text("收藏 ·").Style(s.FontSize(13.5), s.FontWeight(s.Bold), s.NoShrink(true))
				hTxt := ui.Text(r.ResourceName).Style(s.FontSize(13.5), s.FontWeight(s.Bold), s.SingleLine(true), s.MinWidth(0))
				a.bindPrivacyMask(hTxt, a.hideHostName)
			})
			ui.ButtonBase().Label("关闭").Style(stGhostIconBtn).OnClick(func() {
				a.favModalRes.Set(nil)
			}).Children(func() {
				renderIcon(icX, 14, s.Color{})
			})
		})

		ui.Column().Style(stModalBody).Children(func() {
			ui.Dynamic(func() {
				cgs := a.customGroups.Get()
				if len(cgs) == 0 {
					ui.Column().Style(s.Width(s.Fill), s.Padding(16, 0), s.Align(s.Center), s.Gap(10)).Children(func() {
						ui.Text("暂无收藏分组，请先新建分组").Style(s.FontSize(12.5), s.TextColor(colTextMuted))
						ui.ButtonBase().Style(stPrimaryBtn).OnClick(func() {
							a.favModalRes.Set(nil)
							a.cgModal.Set(&cgModalDraft{Mode: "add", Name: ui.NewSignal("")})
						}).Children(func() {
							renderIcon(icPlus, 13, s.Hex("#ffffff"))
							ui.Text("新建分组")
						})
					})
					return
				}
				ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
					for _, g := range cgs {
						grp := g
						ui.ButtonBase().Style(
							s.Width(s.Fill), s.Height(36), s.Padding(0, 12), s.Gap(8),
							s.Align(s.Center), s.Justify(s.SpaceBetween), s.Radius(8),
							s.Background(colSurfaceSub), s.BorderWidth(1), s.BorderColor(colBorder),
							s.Cursor(s.CursorPointer),
							s.Hover(s.Background(colAccentSoft), s.BorderColor(colAccent)),
						).OnClick(func() {
							a.addToCustomGroup(grp.ID, r.ResourceID)
						}).Children(func() {
							ui.Row().Style(s.Align(s.Center), s.Gap(8), s.MinWidth(0)).Children(func() {
								renderIcon(icStarFill, 13, colStar)
								gTxt := ui.Text(grp.Name).Style(s.FontSize(13), s.FontWeight(s.Medium), s.SingleLine(true))
								a.bindPrivacyMask(gTxt, a.hideGroup)
							})
							ui.Text(strconv.Itoa(grp.Total)).Style(stSbCount)
						})
					}
				})
			})
		})
	})

	// 4. Create / Rename Custom Group Modal
	ui.DialogFor(a.cgModal, func(m *cgModalDraft, panel ui.Element) {
		title := "新建收藏分组"
		if m.Mode == "rename" {
			title = "重命名收藏分组"
		}
		panel.Label(title).Style(stModalPanel, s.Width(360), s.Padding(0), s.Overflow(s.Clip))

		ui.Row().Style(stModalHead).Children(func() {
			ui.Text(title).Style(s.FontSize(14), s.FontWeight(s.Bold))
			ui.ButtonBase().Label("关闭").Style(stGhostIconBtn).OnClick(func() {
				a.cgModal.Set(nil)
			}).Children(func() {
				renderIcon(icX, 14, s.Color{})
			})
		})

		ui.Column().Style(stModalBody).Children(func() {
			ui.TextInput(m.Name).
				Placeholder("分组名称").
				OnSubmit(a.saveCustomGroupModal).
				Label("分组名称").
				AutoFocus().
				Style(s.Width(s.Fill))
		})

		ui.Row().Style(stModalFoot).Children(func() {
			ui.ButtonBase().Style(stSecondaryBtn).OnClick(func() {
				a.cgModal.Set(nil)
			}).Children(func() {
				ui.Text("取消")
			})
			ui.ButtonBase().Style(stPrimaryBtn).OnClick(a.saveCustomGroupModal).Children(func() {
				ui.Text("确定")
			})
		})
	})

	// 5. Delete Confirmation Modal
	ui.DialogFor(a.deleteConfirm, func(st *deleteConfirmState, panel ui.Element) {
		panel.Label(st.Title).Style(stModalPanel, s.Width(360), s.Padding(0), s.Overflow(s.Clip))

		ui.Row().Style(stModalHead).Children(func() {
			ui.Text(st.Title).Style(s.FontSize(14), s.FontWeight(s.Bold))
			ui.ButtonBase().Label("关闭").Style(stGhostIconBtn).OnClick(func() {
				a.deleteConfirm.Set(nil)
			}).Children(func() {
				renderIcon(icX, 14, s.Color{})
			})
		})

		ui.Column().Style(stModalBody).Children(func() {
			ui.Text(st.Message).Style(s.FontSize(13), s.TextColor(colTextMuted))
		})

		ui.Row().Style(stModalFoot).Children(func() {
			ui.ButtonBase().Style(stSecondaryBtn).OnClick(func() {
				a.deleteConfirm.Set(nil)
			}).Children(func() {
				ui.Text("取消")
			})
			confirmLbl := st.ConfirmLabel
			if confirmLbl == "" {
				confirmLbl = "删除"
			}
			ui.ButtonBase().Style(stDangerBtn).OnClick(func() {
				fn := st.OnOK
				a.deleteConfirm.Set(nil)
				if fn != nil {
					fn()
				}
			}).Children(func() {
				ui.Text(confirmLbl)
			})
		})
	})

	// 6. Software Update Available Modal
	ui.DialogBase(a.updateModalOpen, func(backdrop, panel ui.Element) {
		backdrop.Style(stModalBackdrop)
		panel.Label("软件更新").Style(stModalPanel, s.Width(450))

		rel := a.updateAvailable.Peek()
		if rel == nil {
			return
		}
		relVal := *rel

		ui.Row().Style(stModalHead).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(9)).Children(func() {
				ui.Image(svgAppLogo).Style(s.Width(24), s.Height(24), s.NoShrink(true))
				ui.Text("发现新版本").Style(s.FontSize(14), s.FontWeight(s.Bold))
				if relVal.Prerelease {
					ui.Row().Style(stWarnPill).Children(func() { ui.Text("Beta") })
				}
			})
			ui.ButtonBase().Label("关闭").Disabled(a.updateInstalling).Style(stGhostIconBtn).OnClick(func() {
				a.updateModalOpen.Set(false)
			}).Children(func() {
				renderIcon(icX, 14, s.Color{})
			})
		})

		ui.Column().Style(stModalBody).Children(func() {
			// Version transition & metadata strip
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(8)).Children(func() {
				ui.Row().Style(s.Align(s.Center), s.Gap(7)).Children(func() {
					ui.Text("v"+a.appVersion()).Style(
						s.Padding(2, 7), s.Radius(6), s.Background(colSurface2),
						s.Font(a.monoFont), s.FontSize(11.5), s.TextColor(colTextMuted),
					)
					renderIcon(icArrowRight, 12, colTextSubtle)
					ui.Text("v"+relVal.Version).Style(
						s.Padding(2, 8), s.Radius(6), s.Background(colAccentSoft),
						s.Font(a.monoFont), s.FontSize(11.5), s.FontWeight(s.Semibold), s.TextColor(colAccent),
					)
				})

				meta := ""
				if !relVal.PublishedAt.IsZero() {
					meta = relVal.PublishedAt.Format("2006-01-02")
				}
				if relVal.AssetSize > 0 {
					mb := fmt.Sprintf("%.1f MB", float64(relVal.AssetSize)/(1024*1024))
					if meta != "" {
						meta += " · " + mb
					} else {
						meta = mb
					}
				}
				if meta != "" {
					ui.Text(meta).Style(s.Font(a.monoFont), s.FontSize(11), s.TextColor(colTextSubtle))
				}
			})

			// Release notes box
			notes := strings.TrimSpace(relVal.Notes)
			if notes == "" {
				notes = "本次版本包含体验优化与问题修复。"
			}
			ui.ScrollView().Style(
				s.Width(s.Fill), s.MinHeight(90), s.MaxHeight(220),
				s.Padding(11, 13), s.Radius(9),
				s.Background(colSurfaceSub), s.BorderWidth(1), s.BorderColor(colBorder),
			).Children(func() {
				ui.Text(notes).Style(s.FontSize(12.5), s.LineHeight(1.5), s.TextColor(colText))
			})

			// Download / install progress bar
			ui.Show(a.updateInstalling, func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
						status := "正在下载新版安装程序..."
						if relVal.ViaMyGoUpdater {
							status = "正在下载并校验签名更新..."
						}
						ui.Text(status).Style(s.FontSize(12), s.TextColor(colTextMuted))
						ui.Text(func() string {
							return fmt.Sprintf("%.0f%%", a.updateProgress.Get()*100)
						}).Style(s.Font(a.monoFont), s.FontSize(11.5), s.FontWeight(s.Semibold), s.TextColor(colAccent))
					})
					ui.Box().Style(
						s.Width(s.Fill), s.Height(6), s.Radius(999),
						s.Background(colSurface2), s.Overflow(s.Clip),
					).Children(func() {
						ui.Box().Style(
							s.Width(func() s.Length {
								p := a.updateProgress.Get() * 100
								if p < 4 {
									p = 4
								}
								return s.Percent(float32(p))
							}),
							s.Height(s.Fill), s.Radius(999), s.Background(colAccent),
						)
					})
				})
			})
		})

		ui.Row().Style(stModalFoot).Children(func() {
			ui.ButtonBase().Disabled(a.updateInstalling).Style(stSecondaryBtn).OnClick(func() {
				a.updateModalOpen.Set(false)
			}).Children(func() {
				ui.Text("稍后再说")
			})

			if relVal.HTMLURL != "" {
				ui.ButtonBase().Disabled(a.updateInstalling).Style(stSecondaryBtn).OnClick(a.openUpdateReleasePage).Children(func() {
					renderIcon(icGlobe, 13, s.Color{})
					ui.Text("发布页")
				})
			}

			ctaLabel := "前往下载"
			if relVal.ViaMyGoUpdater {
				ctaLabel = "立即更新并重启"
			} else if relVal.AssetURL != "" && strings.HasSuffix(strings.ToLower(relVal.AssetName), ".exe") {
				ctaLabel = "下载并安装"
			}
			ui.ButtonBase().Disabled(a.updateInstalling).Style(stPrimaryBtn).OnClick(a.installAvailableUpdate).Children(func() {
				renderIcon(icDownload, 13, colAccentText)
				ui.Text(func() string {
					if a.updateInstalling.Get() {
						return "下载中..."
					}
					return ctaLabel
				})
			})
		})
	})

	// 7. Add / Edit Static-Port SSH Bridge Mapping Modal
	ui.DialogFor(a.bridgeModal, func(m *bridgeModalDraft, panel ui.Element) {
		title := "配置 SSH 固定端口桥接"
		if m.Mode == "edit" {
			title = "编辑 SSH 桥接映射"
		}
		panel.Label(title).Style(stModalPanel, s.Width(430), s.Padding(0), s.Overflow(s.Clip))

		ui.Row().Style(stModalHead).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(8), s.MinWidth(0)).Children(func() {
				renderIcon(icPlug, 15, colSSH)
				ui.Text(title).Style(s.FontSize(14), s.FontWeight(s.Bold), s.NoWrap(true))
			})
			ui.ButtonBase().Label("关闭").Style(stGhostIconBtn).OnClick(func() {
				a.bridgeModal.Set(nil)
			}).Children(func() {
				renderIcon(icX, 14, s.Color{})
			})
		})

		ui.Column().Style(stModalBody).Children(func() {
			// Target asset summary chip
			ui.Row().Style(
				s.Width(s.Fill), s.Padding(9, 11), s.Gap(8), s.Align(s.Center),
				s.Radius(8), s.Background(colSurfaceSub), s.BorderWidth(1), s.BorderColor(colBorder),
			).Children(func() {
				renderIcon(icTerminal, 15, colSSH)
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
					hTxt := ui.Text(m.ServerName).Style(s.FontSize(13), s.FontWeight(s.Semibold), s.SingleLine(true))
					a.bindPrivacyMask(hTxt, a.hideHostName)
					ipTxt := ui.Text(m.ServerIP).Style(s.Font(a.monoFont), s.FontSize(11.5), s.TextColor(colTextMuted), s.SingleLine(true))
					a.bindPrivacyMask(ipTxt, a.hideAddress)
				})
				if m.ProfileName != "" {
					ui.Box().Style(stGroupChip).Children(func() {
						pTxt := ui.Text(m.ProfileName).Style(s.SingleLine(true))
						a.bindPrivacyMask(pTxt, a.hideGroup)
					})
				}
			})

			// Bound bastion account picker
			ui.Column().Style(s.Width(s.Fill), s.Gap(5)).Children(func() {
				ui.Text("绑定从账号").Style(stFieldLabel)
				ui.Dynamic(func() {
					if m.Loading.Get() {
						ui.Row().Style(s.Align(s.Center), s.Gap(8), s.Height(32)).Children(func() {
							ui.Spinner()
							ui.Text("加载从账号...").Style(s.FontSize(12), s.TextColor(colTextMuted))
						})
						return
					}
					accs := m.Accounts.Get()
					if len(accs) == 0 {
						ui.Text("无可用托管从账号").Style(s.FontSize(12.5), s.TextColor(colDanger))
						return
					}
					accIDs := make([]string, 0, len(accs))
					accNames := make(map[string]string, len(accs))
					for _, acc := range accs {
						accIDs = append(accIDs, acc.ID)
						accNames[acc.ID] = acc.Name
					}
					a.renderPrivacySelect(
						m.AccountID,
						func() []string { return accIDs },
						func(id string) string {
							if name, ok := accNames[id]; ok {
								return name
							}
							return id
						},
						a.hideUsername,
						"绑定从账号",
						s.Of(s.Width(s.Fill), s.Height(32), s.Padding(0, 10)),
						s.Of(s.FontSize(12.5)),
						"",
					)
				})
			})

			// Local port & display username
			ui.Box().Style(s.Width(s.Fill), s.Columns(s.Repeat(2, s.Fr(1))), s.Gap(10)).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(5)).Children(func() {
					ui.Text("本地固定端口 (127.0.0.1)").Style(stFieldLabel)
					ui.TextInput(m.LocalPort).
						Placeholder("22001").
						OnSubmit(a.saveBridgeModal).
						Label("本地端口").
						Style(s.Width(s.Fill), s.Font(a.monoFont))
				})
				ui.Column().Style(s.Width(s.Fill), s.Gap(5)).Children(func() {
					ui.Text("客户端用户名（展示/导出）").Style(stFieldLabel)
					ui.TextInput(m.LocalUser).
						Placeholder("root").
						OnSubmit(a.saveBridgeModal).
						Label("客户端用户名").
						Style(s.Width(s.Fill), s.Font(a.monoFont))
				})
			})

			ui.Checkbox(m.Enabled, "保存后立即监听该端口")
		})

		ui.Row().Style(stModalFoot).Children(func() {
			ui.ButtonBase().Style(stSecondaryBtn).OnClick(func() {
				a.bridgeModal.Set(nil)
			}).Children(func() {
				ui.Text("取消")
			})
			ui.ButtonBase().
				Disabled(func() bool { return m.Saving.Get() || m.Loading.Get() }).
				Style(stPrimaryBtn).
				OnClick(a.saveBridgeModal).
				Children(func() {
					ui.Text("保存映射")
				})
		})
	})
}
