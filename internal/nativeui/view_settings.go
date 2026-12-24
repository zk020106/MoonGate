package nativeui

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"bastion-ui/internal/bastion"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	stSettingsWrap = s.Of(
		s.Width(s.Fill),
		s.MaxWidth(780),
		s.Gap(18),
	)

	stSettingsSecHead = s.Of(
		s.Align(s.Center),
		s.Gap(7),
		s.Padding(0, 2),
	)

	stSettingsCard = s.Of(
		stCard,
		s.Width(s.Fill),
		s.Overflow(s.Clip),
	)

	stSettingsRow = s.Of(
		s.Width(s.Fill),
		s.MinHeight(50),
		s.Padding(11, 16),
		s.Gap(16),
		s.Align(s.Center),
		s.Justify(s.SpaceBetween),
	)

	stSettingsDivider = s.Of(
		s.Width(s.Fill),
		s.Height(1),
		s.Background(colBorder),
	)

	stSettingsToggleChip = s.Of(
		s.Height(26),
		s.Padding(0, 9),
		s.Gap(5),
		s.Align(s.Center),
		s.Radius(7),
		s.Background(colSurfaceSub),
		s.BorderWidth(1),
		s.BorderColor(colBorder),
		s.FontSize(12),
		s.FontWeight(s.Medium),
		s.TextColor(colTextMuted),
		s.Cursor(s.CursorPointer),
		s.Hover(s.BorderColor(colBorderStrong), s.TextColor(colText)),
	)

	stSettingsToggleChipOn = s.Of(
		s.Background(colAccentSoft),
		s.BorderColor(colAccent),
		s.TextColor(colAccent),
		s.FontWeight(s.Semibold),
		s.Hover(s.Background(colAccentSoft), s.BorderColor(colAccent), s.TextColor(colAccent)),
	)
)

func (a *App) renderSettingsPage() {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		// Top toolbar with section filter tabs
		ui.Row().Style(stToolbar).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(12), s.MinWidth(0)).Children(func() {
				ui.Text("设置").Style(s.FontSize(14.5), s.FontWeight(s.Bold))
				ui.Row().Style(stSegWrap).Children(func() {
					tabs := []string{"全部", "外观", "系统", "隐私", "连接", "快捷键", "维护"}
					for idx, lbl := range tabs {
						i := idx
						ui.ButtonBase().Style(
							stSegBtn,
							s.When(func() bool { return a.settingsTab.Get() == i }, stSegBtnActive),
						).OnClick(func() { a.settingsTab.Set(i) }).Children(func() {
							ui.Text(lbl).Style(s.NoWrap(true))
						})
					}
				})
			})

			ui.ButtonBase().Style(stSecondaryBtn).OnClick(a.confirmResetSettings).Children(func() {
				renderIcon(icRotateCcw, 13, s.Color{})
				ui.Text("恢复默认").Style(s.NoWrap(true))
			})
		})

		// Scrollable grouped preference cards
		ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
			ui.Column().Style(
				s.Width(s.Fill),
				s.Padding(18, 22, 36, 22),
				s.Align(s.Center),
			).Children(func() {
				ui.Column().Style(stSettingsWrap).Children(func() {
					ui.DynamicOn(a.settingsTab.Get, func(tab int) {
						if tab == 0 || tab == 1 {
							a.renderSettingsAppearance()
						}
						if tab == 0 || tab == 2 {
							a.renderSettingsSystem()
						}
						if tab == 0 || tab == 3 {
							a.renderSettingsPrivacy()
						}
						if tab == 0 || tab == 4 {
							a.renderSettingsConnection()
						}
						if tab == 0 || tab == 5 {
							a.renderSettingsShortcuts()
						}
						if tab == 0 || tab == 6 {
							a.renderSettingsDataAndAbout()
						}
					})
				})
			})
		})
	})
}

func settingsSection(ic *ui.SVG, title string, body func()) {
	ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
		ui.Row().Style(stSettingsSecHead).Children(func() {
			renderIcon(ic, 14, colAccent)
			ui.Text(title).Style(s.FontSize(13), s.FontWeight(s.Bold), s.TextColor(colText))
		})
		ui.Column().Style(stSettingsCard).Children(body)
	})
}

func settingsRow(title, subtitle string, control func()) {
	ui.Row().Style(stSettingsRow).Children(func() {
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
			ui.Text(title).Style(s.FontSize(13), s.FontWeight(s.Medium), s.TextColor(colText))
			if subtitle != "" {
				ui.Text(subtitle).Style(s.FontSize(11.5), s.TextColor(colTextSubtle), s.SingleLine(true))
			}
		})
		ui.Row().Style(s.Align(s.Center), s.Gap(8), s.NoShrink(true)).Children(control)
	})
}

func settingsDivider() {
	ui.Box().Style(stSettingsDivider)
}

// bindBoolSwitch wires a ui.Switch cleanly to an external reactive bool getter/setter
// with zero owned writes on mount and zero update loops.
func bindBoolSwitch(label string, get func() bool, peek func() bool, disabled func() bool, set func(bool)) {
	sig := ui.NewSignal(peek())
	watchReady := false
	ui.Watch(sig.Get, func(v, prev bool) {
		if !watchReady {
			watchReady = true
			return
		}
		if v != peek() {
			set(v)
		}
	})
	ui.Watch(get, func(ext, _ bool) {
		if sig.Peek() != ext {
			sig.Set(ext)
		}
	})
	sw := ui.Switch(sig, "").Label(label)
	if disabled != nil {
		sw.Disabled(disabled)
	}
}

// bindHexColorWell wires a native ui.ColorWell cleanly to a "#rrggbb" hex field in AppSettings.
func bindHexColorWell(label string, getHex func() string, peekHex func() string, onSet func(hex string)) {
	parse := func(h string) s.Color {
		c, err := s.ParseHex(h)
		if err != nil {
			return s.Hex("#3b82f6")
		}
		c.A = 255
		return c
	}
	colSig := ui.NewSignal(parse(peekHex()))
	ready := false
	ui.Watch(colSig.Get, func(c, _ s.Color) {
		if !ready {
			ready = true
			return
		}
		h := colorToHex(c)
		if !strings.EqualFold(h, peekHex()) {
			onSet(h)
		}
	})
	ui.Watch(getHex, func(ext, _ string) {
		want := parse(ext)
		if colorToHex(colSig.Peek()) != colorToHex(want) {
			colSig.Set(want)
		}
	})
	ui.ColorWell(colSig).Label(label)
}

// ---- 1. Appearance ----

func (a *App) renderSettingsAppearance() {
	uiFonts := bastion.AvailableUIFonts()
	if cur := a.settings.Peek().UIFont; cur != "" && !slices.Contains(uiFonts, cur) {
		uiFonts = append(uiFonts, cur)
	}
	monoFonts := bastion.AvailableMonoFonts()
	if cur := a.settings.Peek().MonoFont; cur != "" && !slices.Contains(monoFonts, cur) {
		monoFonts = append(monoFonts, cur)
	}

	// Live ColorWell + Hex input synced with AccentColor (presets OR arbitrary custom #rrggbb)
	initAccentColor := accentColorForSettings(a.settings.Peek().AccentColor, a.isDarkActive())
	accentWellSig := ui.NewSignal(initAccentColor)
	accentHexSig := ui.NewSignal(strings.ToUpper(colorToHex(initAccentColor)))

	accentWellReady := false
	ui.Watch(accentWellSig.Get, func(c, _ s.Color) {
		if !accentWellReady {
			accentWellReady = true
			return
		}
		h := colorToHex(c)
		curHex := colorToHex(accentColorForSettings(a.settings.Peek().AccentColor, a.isDarkActive()))
		if !strings.EqualFold(h, curHex) {
			a.updateSettings(func(st *bastion.AppSettings) { st.AccentColor = h })
		}
	})
	ui.Watch(func() string {
		return colorToHex(accentColorForSettings(a.settings.Get().AccentColor, a.themeMode.Get() == "dark"))
	}, func(hexStr, _ string) {
		if parsed, err := s.ParseHex(hexStr); err == nil {
			parsed.A = 255
			if colorToHex(accentWellSig.Peek()) != hexStr {
				accentWellSig.Set(parsed)
			}
		}
		upper := strings.ToUpper(hexStr)
		if accentHexSig.Peek() != upper {
			accentHexSig.Set(upper)
		}
	})

	applyHexDraft := func() {
		raw := strings.TrimSpace(accentHexSig.Peek())
		if c, err := s.ParseHex(raw); err == nil {
			h := colorToHex(c)
			accentHexSig.Set(strings.ToUpper(h))
			a.updateSettings(func(st *bastion.AppSettings) { st.AccentColor = h })
		} else {
			cur := colorToHex(accentColorForSettings(a.settings.Peek().AccentColor, a.isDarkActive()))
			accentHexSig.Set(strings.ToUpper(cur))
		}
	}

	settingsSection(icPalette, "外观与排版", func() {
		// Theme mode
		isCustomScheme := func() bool { return a.settings.Get().ColorScheme == "custom" }
		settingsRow("主题模式", "跟随系统自动切换浅色或深色外观", func() {
			ui.Row().Style(stSegWrap, s.When(isCustomScheme, s.Opacity(0.5))).Children(func() {
				modes := []struct {
					key   string
					label string
				}{
					{"system", "跟随系统"},
					{"light", "浅色"},
					{"dark", "深色"},
				}
				for _, m := range modes {
					mk := m.key
					ui.ButtonBase().Disabled(isCustomScheme).Style(
						stSegBtn,
						s.When(func() bool { return a.themeMode.Get() == mk }, stSegBtnActive),
					).OnClick(func() {
						a.setThemeMode(mk)
					}).Children(func() {
						ui.Text(m.label)
					})
				}
			})
		})
		settingsDivider()

		// Theme accent color: 6 quick presets + native ColorWell picker + editable Hex
		settingsRow("主题强调色", "支持预设色或点击色块 / 输入 Hex 自定义任意主题色", func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(7)).Children(func() {
				for _, p := range accentPresets {
					preset := p
					isSel := func() bool { return a.settings.Get().AccentColor == preset.Key }
					swatchColor := s.LightDark(preset.Light, preset.Dark)
					ui.ButtonBase().
						Label(preset.Label).
						Tooltip(preset.Label).
						Style(
							s.Width(22), s.Height(22), s.Radius(999),
							s.Align(s.Center), s.Justify(s.Center),
							s.Background(swatchColor),
							s.BorderWidth(2),
							s.BorderColor(s.Transparent),
							s.Cursor(s.CursorPointer),
							s.When(isSel, s.BorderColor(colSurface), s.Shadow(s.BoxShadow{Spread: 2, Color: swatchColor})),
						).
						OnClick(func() {
							a.updateSettings(func(st *bastion.AppSettings) { st.AccentColor = preset.Key })
						}).
						Children(func() {
							ui.Show(isSel, func() {
								renderIcon(icCheck, 11, s.Hex("#ffffff"))
							})
						})
				}

				ui.Box().Style(s.Width(1), s.Height(18), s.Background(colBorder), s.Margin(0, 2))

				ui.ColorWell(accentWellSig).Label("自定义主题色").Tooltip("打开颜色选择器")

				ui.Row().Style(
					s.Width(78), s.Height(28), s.Padding(0, 7), s.Align(s.Center),
					s.Radius(7), s.Background(colSurfaceSub),
					s.BorderWidth(1), s.BorderColor(colBorder),
					s.FocusWithin(s.BorderColor(colAccent), s.Background(colSurface)),
				).Children(func() {
					ui.TextInputBase(accentHexSig).
						Placeholder("#007AFF").
						OnSubmit(applyHexDraft).
						Label("主题色 Hex").
						Style(s.Grow(1), s.MinWidth(0), s.Font(a.monoFont), s.FontSize(11.5), s.TextColor(colText)).
						OnFocusLeave(applyHexDraft)
				})
			})
		})
		settingsDivider()

		// Interface color scheme presets + custom 4-surface color editor
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			settingsRow("界面配色方案", "选择预设背景风格，或切换自定义配置背景/侧栏/卡片/文字颜色", func() {
				ui.Row().Style(stSegWrap).Children(func() {
					for _, sc := range colorSchemes {
						key := sc.Key
						lbl := sc.Label
						ui.ButtonBase().Style(
							stSegBtn,
							s.When(func() bool { return a.settings.Get().ColorScheme == key }, stSegBtnActive),
						).OnClick(func() {
							a.updateSettings(func(st *bastion.AppSettings) { st.ColorScheme = key })
						}).Children(func() {
							ui.Text(lbl).Style(s.NoWrap(true))
						})
					}
					ui.ButtonBase().Style(
						stSegBtn,
						s.When(isCustomScheme, stSegBtnActive),
					).OnClick(func() {
						a.updateSettings(func(st *bastion.AppSettings) { st.ColorScheme = "custom" })
					}).Children(func() {
						ui.Text("自定义").Style(s.NoWrap(true))
					})
				})
			})

			ui.Show(isCustomScheme, func() {
				ui.Column().Style(
					s.Width(s.Fill),
					s.Padding(0, 16, 13, 16),
					s.Gap(10),
				).Children(func() {
					ui.Row().Style(
						s.Width(s.Fill),
						s.Padding(10, 12),
						s.Gap(12),
						s.Align(s.Center),
						s.Justify(s.SpaceBetween),
						s.Radius(9),
						s.Background(colSurfaceSub),
						s.BorderWidth(1),
						s.BorderColor(colBorder),
						s.Wrap(true),
					).Children(func() {
						// 4 customizable theme colors
						ui.Row().Style(s.Align(s.Center), s.Gap(14), s.Wrap(true)).Children(func() {
							ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
								ui.Text("主背景").Style(s.FontSize(11.5), s.TextColor(colTextMuted))
								bindHexColorWell("主背景色",
									func() string { return a.settings.Get().CustomBg },
									func() string { return a.settings.Peek().CustomBg },
									func(h string) { a.updateSettings(func(st *bastion.AppSettings) { st.CustomBg = h }) },
								)
							})
							ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
								ui.Text("侧边栏").Style(s.FontSize(11.5), s.TextColor(colTextMuted))
								bindHexColorWell("侧边栏色",
									func() string { return a.settings.Get().CustomSidebar },
									func() string { return a.settings.Peek().CustomSidebar },
									func(h string) { a.updateSettings(func(st *bastion.AppSettings) { st.CustomSidebar = h }) },
								)
							})
							ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
								ui.Text("卡片").Style(s.FontSize(11.5), s.TextColor(colTextMuted))
								bindHexColorWell("卡片表面色",
									func() string { return a.settings.Get().CustomSurface },
									func() string { return a.settings.Peek().CustomSurface },
									func(h string) { a.updateSettings(func(st *bastion.AppSettings) { st.CustomSurface = h }) },
								)
							})
							ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
								ui.Text("文字").Style(s.FontSize(11.5), s.TextColor(colTextMuted))
								bindHexColorWell("主文字色",
									func() string { return a.settings.Get().CustomText },
									func() string { return a.settings.Peek().CustomText },
									func(h string) { a.updateSettings(func(st *bastion.AppSettings) { st.CustomText = h }) },
								)
							})
						})

						// Quick light/dark base seed buttons
						ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
							ui.ButtonBase().Style(stSecondaryBtn, s.Height(26), s.Padding(0, 9), s.FontSize(11.5)).OnClick(func() {
								a.updateSettings(func(st *bastion.AppSettings) {
									st.CustomBg = "#f5f6f8"
									st.CustomSidebar = "#eef0f4"
									st.CustomSurface = "#ffffff"
									st.CustomText = "#111827"
								})
							}).Children(func() { ui.Text("浅色基底") })
							ui.ButtonBase().Style(stSecondaryBtn, s.Height(26), s.Padding(0, 9), s.FontSize(11.5)).OnClick(func() {
								a.updateSettings(func(st *bastion.AppSettings) {
									st.CustomBg = "#15171c"
									st.CustomSidebar = "#1b1e25"
									st.CustomSurface = "#20242d"
									st.CustomText = "#eef1f7"
								})
							}).Children(func() { ui.Text("深色基底") })
						})
					})
				})
			})
		})
		settingsDivider()

		// UI Font family
		uiFontSig := ui.NewSignal(a.settings.Peek().UIFont)
		uiFontReady := false
		ui.Watch(uiFontSig.Get, func(next, _ string) {
			if !uiFontReady {
				uiFontReady = true
				return
			}
			if next != a.settings.Peek().UIFont {
				a.updateSettings(func(st *bastion.AppSettings) { st.UIFont = next })
			}
		})
		ui.Watch(func() string { return a.settings.Get().UIFont }, func(ext, _ string) {
			if uiFontSig.Peek() != ext {
				uiFontSig.Set(ext)
			}
		})
		settingsRow("界面字体", "应用于界面文本、侧栏与表单标签", func() {
			ui.SelectNamed(uiFontSig, uiFonts, func(v string) string {
				if v == "" {
					return "系统默认"
				}
				return v
			}).Label("界面字体").Style(s.Width(190), s.Height(30))
		})
		settingsDivider()

		// Monospace Font family
		monoFontSig := ui.NewSignal(a.settings.Peek().MonoFont)
		monoFontReady := false
		ui.Watch(monoFontSig.Get, func(next, _ string) {
			if !monoFontReady {
				monoFontReady = true
				return
			}
			if next != a.settings.Peek().MonoFont {
				a.updateSettings(func(st *bastion.AppSettings) { st.MonoFont = next })
			}
		})
		ui.Watch(func() string { return a.settings.Get().MonoFont }, func(ext, _ string) {
			if monoFontSig.Peek() != ext {
				monoFontSig.Set(ext)
			}
		})
		settingsRow("等宽字体", "应用于 IP 地址、URL、端口号与路径", func() {
			ui.Text("192.0.2.10:22").Style(
				s.Font(a.monoFont), s.FontSize(11.5), s.TextColor(colTextMuted),
				s.Padding(3, 8), s.Radius(6), s.Background(colSurfaceSub),
				s.BorderWidth(1), s.BorderColor(colBorder),
			)
			ui.Select(monoFontSig, monoFonts).Label("等宽字体").Style(s.Width(168), s.Height(30))
		})
		settingsDivider()

		// Font size / interface zoom scale
		settingsRow("字体大小与缩放", "按比例调整整体字号与界面密度", func() {
			ui.Row().Style(stSegWrap).Children(func() {
				scales := []struct {
					val   float64
					label string
				}{
					{0.90, "90%"},
					{1.00, "100%"},
					{1.10, "110%"},
					{1.20, "120%"},
				}
				for _, sc := range scales {
					sv := sc.val
					ui.ButtonBase().Style(
						stSegBtn,
						s.When(func() bool { return math.Abs(a.settings.Get().FontScale-sv) < 0.02 }, stSegBtnActive),
					).OnClick(func() {
						a.updateSettings(func(st *bastion.AppSettings) { st.FontScale = sv })
					}).Children(func() {
						ui.Text(sc.label)
					})
				}
			})
		})
		settingsDivider()

		// Default asset view mode
		settingsRow("默认资产视图", "打开资产列表时默认使用的展示模式", func() {
			ui.Row().Style(stSegWrap).Children(func() {
				ui.ButtonBase().Style(
					stSegBtn,
					s.When(func() bool { return a.viewMode.Get() == 0 }, stSegBtnActive),
				).OnClick(func() { a.setViewMode(0) }).Children(func() {
					ui.Text("表格视图")
				})
				ui.ButtonBase().Style(
					stSegBtn,
					s.When(func() bool { return a.viewMode.Get() == 1 }, stSegBtnActive),
				).OnClick(func() { a.setViewMode(1) }).Children(func() {
					ui.Text("卡片视图")
				})
			})
		})
		settingsDivider()

		// Compact table rows
		settingsRow("紧凑表格行高", "缩小资产表格上下内边距，同屏展示更多主机", func() {
			bindBoolSwitch(
				"紧凑表格行高",
				func() bool { return a.settings.Get().CompactRows },
				func() bool { return a.settings.Peek().CompactRows },
				nil,
				func(on bool) {
					a.updateSettings(func(st *bastion.AppSettings) { st.CompactRows = on })
				},
			)
		})
	})
}

// ---- 2. Startup & System Tray ----

func (a *App) renderSettingsSystem() {
	trayDisabled := func() bool { return !a.settings.Get().EnableTray }

	settingsSection(icMonitor, "启动与系统托盘", func() {
		settingsRow("开机自动启动", "登录 Windows 时自动运行 BastionHub", func() {
			bindBoolSwitch(
				"开机自动启动",
				a.openAtLogin.Get,
				a.openAtLogin.Peek,
				nil,
				a.setOpenAtLogin,
			)
		})
		settingsDivider()

		settingsRow("启用系统托盘", "在任务栏通知区域常驻图标，支持单击唤起与右键菜单", func() {
			bindBoolSwitch(
				"启用系统托盘",
				func() bool { return a.settings.Get().EnableTray },
				func() bool { return a.settings.Peek().EnableTray },
				nil,
				func(on bool) {
					a.updateSettings(func(st *bastion.AppSettings) { st.EnableTray = on })
				},
			)
		})
		settingsDivider()

		settingsRow("开机时静默启动到托盘", "开机自启时不弹出主窗口，后台静默保活", func() {
			bindBoolSwitch(
				"开机时静默启动到托盘",
				func() bool { return a.settings.Get().StartHiddenToTray },
				func() bool { return a.settings.Peek().StartHiddenToTray },
				trayDisabled,
				func(on bool) {
					a.updateSettings(func(st *bastion.AppSettings) { st.StartHiddenToTray = on })
				},
			)
		})
		settingsDivider()

		settingsRow("关闭主窗口时", "点击窗口右上角关闭按钮后的行为", func() {
			ui.Row().Style(stSegWrap, s.When(trayDisabled, s.Opacity(0.5))).Children(func() {
				ui.ButtonBase().
					Disabled(trayDisabled).
					Style(stSegBtn, s.When(func() bool { return a.settings.Get().CloseToTray }, stSegBtnActive)).
					OnClick(func() {
						a.updateSettings(func(st *bastion.AppSettings) { st.CloseToTray = true })
					}).
					Children(func() { ui.Text("最小化到托盘") })
				ui.ButtonBase().
					Disabled(trayDisabled).
					Style(stSegBtn, s.When(func() bool { return !a.settings.Get().CloseToTray }, stSegBtnActive)).
					OnClick(func() {
						a.updateSettings(func(st *bastion.AppSettings) { st.CloseToTray = false })
					}).
					Children(func() { ui.Text("直接退出") })
			})
		})
		settingsDivider()

		settingsRow("单实例运行", "重复启动程序时自动置前已有窗口，不重复多开", func() {
			ui.Row().Style(stOnlinePill).Children(func() {
				ui.Text("已启用")
			})
		})
	})
}

// ---- 3. Privacy ----

func (a *App) renderSettingsPrivacy() {
	blurSig := ui.NewSignal(a.privacy.Peek().BlurRadius)
	blurReady := false
	ui.Watch(blurSig.Get, func(v, _ float64) {
		if !blurReady {
			blurReady = true
			return
		}
		rounded := math.Round(v*2) / 2
		if math.Abs(rounded-a.privacy.Peek().BlurRadius) >= 0.1 {
			a.updatePrivacy(func(p *bastion.PrivacyConfig) { p.BlurRadius = rounded })
		}
	})
	ui.Watch(func() float64 { return a.privacy.Get().BlurRadius }, func(ext, _ float64) {
		if math.Abs(blurSig.Peek()-ext) >= 0.1 {
			blurSig.Set(ext)
		}
	})

	settingsSection(icShield, "隐私保护", func() {
		settingsRow("隐私模式", "使用 GPU 高斯模糊实时隐藏屏幕上的敏感信息 (Ctrl+Shift+P)", func() {
			bindBoolSwitch(
				"隐私模式",
				func() bool { return a.privacy.Get().Enabled },
				func() bool { return a.privacy.Peek().Enabled },
				nil,
				func(on bool) {
					a.updatePrivacy(func(p *bastion.PrivacyConfig) { p.Enabled = on })
				},
			)
		})
		settingsDivider()

		// Blur radius slider + live Gaussian preview
		ui.Column().Style(s.Width(s.Fill), s.Padding(11, 16), s.Gap(10)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(16)).Children(func() {
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
					ui.Text("高斯模糊强度").Style(s.FontSize(13), s.FontWeight(s.Medium))
					ui.Text("拖动实时调节遮罩半径，右侧可预览效果").Style(s.FontSize(11.5), s.TextColor(colTextSubtle))
				})
				ui.Row().Style(s.Align(s.Center), s.Gap(10), s.NoShrink(true)).Children(func() {
					ui.Slider(blurSig, 3.0, 8.0).Label("高斯模糊强度").Style(s.Width(140))
					ui.Text(func() string {
						return fmt.Sprintf("%.1f px", a.privacy.Get().BlurRadius)
					}).Style(s.Font(a.monoFont), s.FontSize(11.5), s.TextColor(colTextMuted), s.Width(46), s.TextAlign(s.End))
				})
			})

			// Live blur preview bar
			ui.Row().Style(
				s.Width(s.Fill), s.Padding(8, 12), s.Gap(12), s.Align(s.Center), s.Justify(s.SpaceBetween),
				s.Radius(8), s.Background(colSurfaceSub), s.BorderWidth(1), s.BorderColor(colBorder),
			).Children(func() {
				ui.Text("模糊预览").Style(s.FontSize(11), s.FontWeight(s.Semibold), s.TextColor(colTextSubtle), s.NoShrink(true))
				ui.Row().Style(s.Align(s.Center), s.Gap(12)).Children(func() {
					sample := ui.Row().Style(s.Align(s.Center), s.Gap(10)).Children(func() {
						ui.Text("prod-api-01").Style(s.FontSize(12.5), s.FontWeight(s.Semibold))
						ui.Text("192.0.2.10").Style(s.Font(a.monoFont), s.FontSize(12), s.TextColor(colTextMuted))
						ui.Text("ops_admin").Style(s.Font(a.monoFont), s.FontSize(11.5), s.TextColor(colTextMuted))
					})
					ui.Watch(func() float32 {
						return float32(a.privacy.Get().BlurRadius)
					}, func(r, _ float32) {
						sample.Blur(r)
					})
				})
			})
		})
		settingsDivider()

		// Individual hidden fields
		settingsRow("隐藏内容", "开启隐私模式时参与模糊遮罩的字段", func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(6), s.Wrap(true)).Children(func() {
				a.privacyFieldPill("主机名称",
					func() bool { return a.privacy.Get().HideHostName },
					func() { a.updatePrivacy(func(p *bastion.PrivacyConfig) { p.HideHostName = !p.HideHostName }) },
				)
				a.privacyFieldPill("IP / 域名",
					func() bool { return a.privacy.Get().HideAddress },
					func() { a.updatePrivacy(func(p *bastion.PrivacyConfig) { p.HideAddress = !p.HideAddress }) },
				)
				a.privacyFieldPill("用户名",
					func() bool { return a.privacy.Get().HideUsername },
					func() { a.updatePrivacy(func(p *bastion.PrivacyConfig) { p.HideUsername = !p.HideUsername }) },
				)
				a.privacyFieldPill("分组",
					func() bool { return a.privacy.Get().HideGroup },
					func() { a.updatePrivacy(func(p *bastion.PrivacyConfig) { p.HideGroup = !p.HideGroup }) },
				)
			})
		})
		settingsDivider()

		settingsRow("安全复制提示", "隐私模式下复制 IP 或地址时，不在 Toast 中显示明文内容", func() {
			bindBoolSwitch(
				"安全复制提示",
				func() bool { return a.privacy.Get().SafeCopy },
				func() bool { return a.privacy.Peek().SafeCopy },
				nil,
				func(on bool) {
					a.updatePrivacy(func(p *bastion.PrivacyConfig) { p.SafeCopy = on })
				},
			)
		})
	})
}

func (a *App) privacyFieldPill(label string, active func() bool, onClick func()) {
	ui.ButtonBase().
		Label("隐藏" + label).
		Style(stSettingsToggleChip, s.When(active, stSettingsToggleChipOn)).
		OnClick(onClick).
		Children(func() {
			ui.Show(active, func() {
				renderIcon(icCheck, 11, colAccent)
			})
			ui.Text(label).Style(s.NoWrap(true))
		})
}

// ---- 4. Connection & Session ----

func (a *App) renderSettingsConnection() {
	rdpSizes := []string{"auto", "full", "1920x1080", "1600x900", "1440x900", "1366x768", "1280x800", "1024x768"}
	rdpSizeSig := ui.NewSignal(a.settings.Peek().RDPDefaultSize)
	rdpSizeReady := false
	ui.Watch(rdpSizeSig.Get, func(next, _ string) {
		if !rdpSizeReady {
			rdpSizeReady = true
			return
		}
		if next != a.settings.Peek().RDPDefaultSize {
			a.updateSettings(func(st *bastion.AppSettings) { st.RDPDefaultSize = next })
		}
	})
	ui.Watch(func() string { return a.settings.Get().RDPDefaultSize }, func(ext, _ string) {
		if rdpSizeSig.Peek() != ext {
			rdpSizeSig.Set(ext)
		}
	})

	rdpModeSig := ui.NewSignal(a.settings.Peek().RDPDefaultMode)
	rdpModeReady := false
	ui.Watch(rdpModeSig.Get, func(next, _ string) {
		if !rdpModeReady {
			rdpModeReady = true
			return
		}
		if next != a.settings.Peek().RDPDefaultMode {
			a.updateSettings(func(st *bastion.AppSettings) { st.RDPDefaultMode = next })
		}
	})
	ui.Watch(func() string { return a.settings.Get().RDPDefaultMode }, func(ext, _ string) {
		if rdpModeSig.Peek() != ext {
			rdpModeSig.Set(ext)
		}
	})

	settingsSection(icSliders, "连接与会话", func() {
		settingsRow("启动自动连接", "启动应用时自动登录上次使用的堡垒机环境", func() {
			bindBoolSwitch(
				"启动自动连接",
				func() bool { return a.settings.Get().AutoConnectLast },
				func() bool { return a.settings.Peek().AutoConnectLast },
				nil,
				func(on bool) {
					a.updateSettings(func(st *bastion.AppSettings) { st.AutoConnectLast = on })
				},
			)
		})
		settingsDivider()

		settingsRow("心跳保活间隔", "定时同步堡垒机会话状态，防止空闲超时断开", func() {
			ui.Row().Style(stSegWrap).Children(func() {
				for _, sec := range []int{10, 15, 30} {
					sv := sec
					ui.ButtonBase().Style(
						stSegBtn,
						s.When(func() bool { return a.settings.Get().HeartbeatSec == sv }, stSegBtnActive),
					).OnClick(func() {
						a.updateSettings(func(st *bastion.AppSettings) { st.HeartbeatSec = sv })
					}).Children(func() {
						ui.Text(fmt.Sprintf("%d 秒", sv))
					})
				}
			})
		})
		settingsDivider()

		settingsRow("默认连接方式", "服务同时支持本地工具与堡垒机应用发布时的优先级", func() {
			ui.Row().Style(stSegWrap).Children(func() {
				ui.ButtonBase().Style(
					stSegBtn,
					s.When(func() bool { return a.settings.Get().DefaultToolMode != "proxy" }, stSegBtnActive),
				).OnClick(func() {
					a.updateSettings(func(st *bastion.AppSettings) { st.DefaultToolMode = "local" })
				}).Children(func() { ui.Text("本地应用优先") })
				ui.ButtonBase().Style(
					stSegBtn,
					s.When(func() bool { return a.settings.Get().DefaultToolMode == "proxy" }, stSegBtnActive),
				).OnClick(func() {
					a.updateSettings(func(st *bastion.AppSettings) { st.DefaultToolMode = "proxy" })
				}).Children(func() { ui.Text("应用发布优先") })
			})
		})
		settingsDivider()

		settingsRow("RDP 默认分辨率与模式", "快连或新建 RDP 会话时的默认画面配置", func() {
			ui.SelectNamed(rdpSizeSig, rdpSizes, func(v string) string {
				switch v {
				case "auto":
					return "自适应"
				case "full":
					return "全屏"
				default:
					return v
				}
			}).Label("RDP 默认分辨率").Style(s.Width(124), s.Height(30))
			ui.Select(rdpModeSig, []string{"NORMAL", "CONSOLE"}).Label("RDP 会话模式").Style(s.Width(108), s.Height(30))
		})
		settingsDivider()

		settingsRow("RDP 默认共享剪贴板", "支持剪贴板策略的 RDP 资产默认勾选剪贴板共享", func() {
			bindBoolSwitch(
				"RDP 默认共享剪贴板",
				func() bool { return a.settings.Get().RDPDefaultClip },
				func() bool { return a.settings.Peek().RDPDefaultClip },
				nil,
				func(on bool) {
					a.updateSettings(func(st *bastion.AppSettings) { st.RDPDefaultClip = on })
				},
			)
		})
		settingsDivider()

		// RDP default disk mapping + default drive letters
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			settingsRow("RDP 默认本地磁盘映射", "支持磁盘映射策略的 RDP 资产默认开启盘符映射", func() {
				bindBoolSwitch(
					"RDP 默认本地磁盘映射",
					func() bool { return a.settings.Get().RDPDefaultDisk },
					func() bool { return a.settings.Peek().RDPDefaultDisk },
					nil,
					func(on bool) {
						a.updateSettings(func(st *bastion.AppSettings) { st.RDPDefaultDisk = on })
					},
				)
			})
			ui.Show(func() bool { return a.settings.Get().RDPDefaultDisk }, func() {
				ui.Row().Style(s.Width(s.Fill), s.Padding(0, 16, 12, 16), s.Gap(8), s.Align(s.Center)).Children(func() {
					ui.Text("默认盘符").Style(s.FontSize(11.5), s.TextColor(colTextSubtle))
					for _, drv := range []string{"C", "D", "E", "F", "G"} {
						dName := drv
						hasDrv := func() bool { return slices.Contains(a.settings.Get().RDPDefaultDrive, dName) }
						ui.ButtonBase().
							Label("盘符 " + dName).
							Style(stSettingsToggleChip, s.Height(24), s.Padding(0, 8), s.When(hasDrv, stSettingsToggleChipOn)).
							OnClick(func() {
								a.updateSettings(func(st *bastion.AppSettings) {
									cur := append([]string(nil), st.RDPDefaultDrive...)
									if slices.Contains(cur, dName) {
										if len(cur) > 1 {
											cur = slices.DeleteFunc(cur, func(x string) bool { return x == dName })
										}
									} else {
										cur = append(cur, dName)
									}
									st.RDPDefaultDrive = cur
								})
							}).
							Children(func() {
								ui.Text(dName + ":")
							})
					}
				})
			})
		})
	})
}

// ---- 5. Shortcuts ----

func (a *App) renderSettingsShortcuts() {
	initKS, _ := ui.ParseKeyShortcut(a.settings.Peek().GlobalShortcutKey)
	ksSig := ui.NewSignal(initKS)
	ksReady := false
	ui.Watch(ksSig.Get, func(next, _ ui.KeyShortcut) {
		if !ksReady {
			ksReady = true
			return
		}
		acc := next.Accelerator()
		if acc != a.settings.Peek().GlobalShortcutKey {
			a.updateSettings(func(st *bastion.AppSettings) {
				st.GlobalShortcutKey = acc
				if acc == "" {
					st.GlobalShortcutEnabled = false
				}
			})
		}
	})
	ui.Watch(func() string { return a.settings.Get().GlobalShortcutKey }, func(ext, _ string) {
		parsed, _ := ui.ParseKeyShortcut(ext)
		if ksSig.Peek() != parsed {
			ksSig.Set(parsed)
		}
	})

	settingsSection(icKeyboard, "快捷键", func() {
		settingsRow("全局唤起主窗口", "在任意应用中按组合键显示或隐藏 BastionHub", func() {
			bindBoolSwitch(
				"全局唤起主窗口",
				func() bool { return a.settings.Get().GlobalShortcutEnabled },
				func() bool { return a.settings.Peek().GlobalShortcutEnabled },
				nil,
				func(on bool) {
					a.updateSettings(func(st *bastion.AppSettings) { st.GlobalShortcutEnabled = on })
				},
			)
		})
		settingsDivider()

		settingsRow("全局唤起组合键", "点击输入框按下组合键进行录制，Backspace 清除", func() {
			ui.ShortcutRecorder(ksSig).
				Placeholder("点击录制快捷键").
				OnRecording(func(recording bool) {
					if recording {
						a.pauseGlobalShortcut()
					} else {
						st := a.settings.Peek()
						a.syncGlobalShortcut(st.GlobalShortcutEnabled, st.GlobalShortcutKey, true)
					}
				}).
				Label("全局唤起组合键").
				Style(s.Width(190))
		})
		settingsDivider()

		// Built-in in-app shortcut reference
		settingsRow("应用内快捷键", "窗口聚焦时可用的快捷操作", func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(10), s.Wrap(true)).Children(func() {
				a.shortcutBadge("快连", "Ctrl+K")
				a.shortcutBadge("隐私", "Ctrl+Shift+P")
				a.shortcutBadge("刷新", "Ctrl+R")
				a.shortcutBadge("设置", "Ctrl+,")
			})
		})
	})
}

func (a *App) shortcutBadge(label, keys string) {
	ui.Row().Style(s.Align(s.Center), s.Gap(5)).Children(func() {
		ui.Text(label).Style(s.FontSize(11.5), s.TextColor(colTextMuted))
		ui.Text(keys).Style(
			s.Padding(2, 6), s.Radius(5),
			s.Background(colSurface2), s.BorderWidth(1), s.BorderColor(colBorder),
			s.Font(a.monoFont), s.FontSize(10.5), s.FontWeight(s.Semibold), s.TextColor(colText),
		)
	})
}

// ---- 6. Data, Maintenance & About ----

func (a *App) renderSettingsDataAndAbout() {
	repoSig := ui.NewSignal(a.settings.Peek().UpdateRepo)
	ui.Watch(func() string { return a.settings.Get().UpdateRepo }, func(ext, _ string) {
		if repoSig.Peek() != ext {
			repoSig.Set(ext)
		}
	})
	saveRepo := func() {
		raw := strings.TrimSpace(repoSig.Peek())
		norm := ""
		if raw != "" {
			norm = bastion.NormalizeGitHubRepo(raw)
			if norm == "" {
				a.toast("error", "仓库格式应为 owner/repo")
				repoSig.Set(a.settings.Peek().UpdateRepo)
				return
			}
		}
		if norm != a.settings.Peek().UpdateRepo {
			a.updateSettings(func(st *bastion.AppSettings) { st.UpdateRepo = norm })
			repoSig.Set(norm)
			if norm != "" {
				a.toast("success", "已保存更新仓库 "+norm)
			} else {
				a.toast("info", "已恢复默认更新仓库")
			}
		}
	}
	repoPlaceholder := "owner/repo"
	if bastion.DefaultUpdateRepo != "" {
		repoPlaceholder = bastion.DefaultUpdateRepo + "（默认）"
	}

	settingsSection(icInfo, "数据与维护", func() {
		settingsRow("启动自动检查更新", "启动后静默检查新版本，不打扰当前操作", func() {
			bindBoolSwitch(
				"启动自动检查更新",
				func() bool { return a.settings.Get().AutoCheckUpdates },
				func() bool { return a.settings.Peek().AutoCheckUpdates },
				nil,
				func(on bool) {
					a.updateSettings(func(st *bastion.AppSettings) { st.AutoCheckUpdates = on })
				},
			)
		})
		settingsDivider()

		settingsRow("接收预发布版本 (Beta)", "包含带预发布标记的测试版更新", func() {
			bindBoolSwitch(
				"接收预发布版本",
				func() bool { return a.settings.Get().IncludePrereleases },
				func() bool { return a.settings.Peek().IncludePrereleases },
				nil,
				func(on bool) {
					a.updateSettings(func(st *bastion.AppSettings) { st.IncludePrereleases = on })
				},
			)
		})
		settingsDivider()

		settingsRow("GitHub 更新仓库", "留空使用构建内置仓库，可填写自定义 Fork（owner/repo）", func() {
			ui.Row().Style(
				s.Width(210), s.Height(30), s.Padding(0, 8), s.Align(s.Center),
				s.Radius(7), s.Background(colSurfaceSub),
				s.BorderWidth(1), s.BorderColor(colBorder),
				s.FocusWithin(s.BorderColor(colAccent), s.Background(colSurface)),
			).Children(func() {
				ui.TextInputBase(repoSig).
					Placeholder(repoPlaceholder).
					OnSubmit(saveRepo).
					Label("GitHub 更新仓库").
					Style(s.Grow(1), s.MinWidth(0), s.Font(a.monoFont), s.FontSize(11.5), s.TextColor(colText)).
					OnFocusLeave(saveRepo)
			})
		})
		settingsDivider()

		settingsRow("本地配置目录", a.store.UserDataDir(), func() {
			ui.ButtonBase().Style(stSecondaryBtn).OnClick(a.openConfigDir).Children(func() {
				renderIcon(icFolderOpen, 13, s.Color{})
				ui.Text("打开目录").Style(s.NoWrap(true))
			})
		})
		settingsDivider()

		settingsRow("隧道运行时与桥接日志", a.launcher.RuntimeDir(), func() {
			ui.ButtonBase().Style(stSecondaryBtn).OnClick(a.openRuntimeDir).Children(func() {
				renderIcon(icFolderOpen, 13, s.Color{})
				ui.Text("打开目录").Style(s.NoWrap(true))
			})
			ui.ButtonBase().Style(stSecondaryBtn).OnClick(a.clearRuntimeCache).Children(func() {
				renderIcon(icTrash, 13, s.Color{})
				ui.Text("清理缓存").Style(s.NoWrap(true))
			})
		})
		settingsDivider()

		settingsRow("本地配置迁移", "导入或导出工具路径、外观、隐私与连接偏好（不含堡垒机密码）", func() {
			ui.ButtonBase().Style(stSecondaryBtn).OnClick(a.exportLocalConfig).Children(func() {
				renderIcon(icUpload, 13, s.Color{})
				ui.Text("导出配置").Style(s.NoWrap(true))
			})
			ui.ButtonBase().Style(stSecondaryBtn).OnClick(a.importLocalConfig).Children(func() {
				renderIcon(icDownload, 13, s.Color{})
				ui.Text("导入配置").Style(s.NoWrap(true))
			})
		})
		settingsDivider()

		// About + Check for updates row
		ui.Row().Style(stSettingsRow, s.Padding(14, 16), s.Background(colSurfaceSub)).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(12), s.Grow(1), s.MinWidth(0)).Children(func() {
				ui.Image(svgAppLogo).Style(s.Width(34), s.Height(34), s.NoShrink(true))
				ui.Column().Style(s.Gap(2), s.MinWidth(0)).Children(func() {
					ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
						ui.Text("BastionHub").Style(s.FontSize(13.5), s.FontWeight(s.Bold))
						ui.Text("v" + a.appVersion()).Style(
							s.Padding(1, 7), s.Radius(999),
							s.Background(colAccentSoft), s.TextColor(colAccent),
							s.Font(a.monoFont), s.FontSize(11), s.FontWeight(s.Semibold),
						)
						ui.Show(func() bool { return a.updateStatusText.Get() != "" }, func() {
							ui.Text(a.updateStatusText).Style(s.FontSize(11.5), s.TextColor(colTextMuted), s.SingleLine(true))
						})
					})
					ui.Text("Pure Go · MyGo GPU Native Engine · Zero WebView2").Style(
						s.Font(a.monoFont), s.FontSize(11), s.TextColor(colTextSubtle),
					)
				})
			})

			ui.Row().Style(s.Align(s.Center), s.Gap(8), s.NoShrink(true)).Children(func() {
				ui.Show(func() bool { return a.updateAvailable.Get() != nil }, func() {
					ui.ButtonBase().Style(stPrimaryBtn).OnClick(func() {
						a.updateModalOpen.Set(true)
					}).Children(func() {
						renderIcon(icDownload, 13, colAccentText)
						ui.Text(func() string {
							if up := a.updateAvailable.Get(); up != nil {
								return "更新 v" + up.Version
							}
							return "查看更新"
						}).Style(s.NoWrap(true))
					})
				})

				ui.ButtonBase().
					Disabled(a.updateChecking).
					Style(stSecondaryBtn).
					OnClick(func() { a.checkForUpdates(false) }).
					Children(func() {
						renderIcon(icRefresh, 13, s.Color{})
						ui.Text(func() string {
							if a.updateChecking.Get() {
								return "检查中..."
							}
							return "检查更新"
						}).Style(s.NoWrap(true))
					})
			})
		})
	})
}
