package nativeui

import (
	"strconv"
	"strings"

	"bastion-ui/internal/bastion"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type toolCategoryMeta struct {
	Key   string
	Label string
}

var toolCategories = []toolCategoryMeta{
	{Key: "terminal", Label: "终端"},
	{Key: "database", Label: "数据库"},
	{Key: "file", Label: "文件传输"},
	{Key: "desktop", Label: "远程桌面"},
}

var (
	stAppCardDefault = s.Of(
		s.BorderColor(colAccent),
		s.Shadow(
			s.BoxShadow{Spread: 1, Color: colAccentSoft},
			s.BoxShadow{Y: 2, Blur: 6, Color: colShadowSm},
		),
	)

	stAppIconWell = s.Of(
		s.Width(44),
		s.Height(44),
		s.NoShrink(true),
		s.Radius(11),
		s.Background(colSurfaceSub),
		s.BorderWidth(1),
		s.BorderColor(colBorder),
		s.Align(s.Center),
		s.Justify(s.Center),
	)

	stProtoChip = s.Of(
		s.Padding(1, 6),
		s.Radius(5),
		s.Background(colAccentSoft),
		s.TextColor(colAccent),
		s.FontSize(10.5),
		s.FontWeight(s.Semibold),
		s.NoShrink(true),
	)

	stPathInputWrap = s.Of(
		s.Grow(1),
		s.MinWidth(0),
		s.Height(30),
		s.Padding(0, 6, 0, 9),
		s.Gap(4),
		s.Align(s.Center),
		s.Radius(7),
		s.Background(colSurface),
		s.BorderWidth(1),
		s.BorderColor(colBorder),
		s.FocusWithin(s.BorderColor(colAccent)),
	)
)

func (a *App) renderToolsPage() {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		// Toolbar
		ui.Row().Style(stToolbar).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(12), s.MinWidth(0)).Children(func() {
				ui.Text("本地应用").Style(s.FontSize(14.5), s.FontWeight(s.Bold))
				ui.Row().Style(stSegWrap).Children(func() {
					labels := []string{"全部", "终端", "数据库", "文件", "桌面"}
					for idx, lbl := range labels {
						i := idx
						ui.ButtonBase().Style(
							stSegBtn,
							s.When(func() bool { return a.toolFilter.Get() == i }, stSegBtnActive),
						).OnClick(func() { a.toolFilter.Set(i) }).Children(func() {
							ui.Text(lbl)
						})
					}
				})
			})

			ui.Row().Style(s.Align(s.Center), s.Gap(8), s.NoShrink(true)).Children(func() {
				// Compact filter input
				ui.Row().Style(
					s.Width(176), s.Height(30), s.Padding(0, 8), s.Gap(6),
					s.Align(s.Center), s.Radius(8), s.Background(colSurfaceSub),
					s.BorderWidth(1), s.BorderColor(colBorder),
					s.FocusWithin(s.BorderColor(colAccent), s.Background(colSurface)),
				).Children(func() {
					renderIcon(icSearch, 13, colTextSubtle)
					ui.TextInputBase(a.toolSearch).Placeholder("筛选...").Label("筛选应用").Style(
						s.Grow(1), s.MinWidth(0), s.FontSize(12.5), s.TextColor(colText),
					)
				})

				ui.ButtonBase().Style(stSecondaryBtn).OnClick(a.redetectLocalTools).Children(func() {
					renderIcon(icScan, 13, s.Color{})
					ui.Text("自动扫描").Style(s.NoWrap(true))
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
				ui.Dynamic(func() {
					tools := a.localTools.Get()
					tf := a.toolFilter.Get()
					q := strings.ToLower(strings.TrimSpace(a.toolSearch.Get()))
					catFilter := ""
					switch tf {
					case 1:
						catFilter = "terminal"
					case 2:
						catFilter = "database"
					case 3:
						catFilter = "file"
					case 4:
						catFilter = "desktop"
					}

					var filtered []bastion.LocalToolConfig
					for _, t := range tools {
						if catFilter != "" && t.Category != catFilter {
							continue
						}
						if q != "" {
							hay := strings.ToLower(t.Name + " " + t.Key + " " + t.Path)
							if !strings.Contains(hay, q) {
								continue
							}
						}
						filtered = append(filtered, t)
					}

					shownSections := 0
					for _, cat := range toolCategories {
						var items []bastion.LocalToolConfig
						for _, t := range filtered {
							if t.Category == cat.Key {
								items = append(items, t)
							}
						}
						if len(items) == 0 {
							continue
						}
						shownSections++
						ui.Column().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
							ui.Row().Style(s.Align(s.Center), s.Gap(7)).Children(func() {
								ui.Text(cat.Label).Style(s.FontSize(12.5), s.FontWeight(s.Semibold), s.TextColor(colTextMuted))
								ui.Text(strconv.Itoa(len(items))).Style(stSbCount)
							})
							ui.Box().Style(s.Width(s.Fill), s.Columns(gridCols), s.Gap(12)).Children(func() {
								for _, item := range items {
									a.renderAppCard(item)
								}
							})
						})
					}

					if shownSections == 0 {
						ui.Column().Style(s.Width(s.Fill), s.Padding(72, 24), s.Align(s.Center)).Children(func() {
							ui.Text("无匹配应用").Style(s.TextColor(colTextMuted))
						})
					}
				})
			})
		})
	})
}

func (a *App) renderAppCard(t bastion.LocalToolConfig) {
	isProto := t.Mode == "bridge-dbx" || strings.HasPrefix(t.Mode, "bridge-netcatty") || strings.HasPrefix(t.Mode, "bridge-motty")
	ready := t.IsReady()
	isDef := func() bool {
		pst := primaryServiceTypeForTool(t)
		return a.preferredKeys.Get()[strconv.Itoa(pst)] == t.Key
	}

	ph := "选择本地 .exe"
	if isProto {
		ph = "可选（留空走系统协议）"
	} else if t.Builtin {
		ph = "内置"
	}

	statusText := "未配置"
	if strings.TrimSpace(t.Path) != "" {
		statusText = "已就绪"
	} else if isProto {
		statusText = "系统协议"
	} else if t.Builtin {
		statusText = "内置"
	}

	draft := ui.NewSignal(t.Path)

	cardStyle := stCardHover
	if !ready {
		cardStyle = s.Of(cardStyle, s.Opacity(0.84))
	}

	ui.Column().Style(cardStyle, s.When(isDef, stAppCardDefault)).Children(func() {
		// Card head: real .exe icon well + name/status + star default button
		ui.Row().Style(s.Width(s.Fill), s.Padding(13, 14, 12, 14), s.Gap(11), s.Align(s.Center)).Children(func() {
			ui.Box().Style(stAppIconWell).Children(func() {
				renderToolIcon(&t, 28)
			})
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(3)).Children(func() {
				ui.Row().Style(s.Align(s.Center), s.Gap(6), s.MinWidth(0)).Children(func() {
					ui.Text(t.Name).Style(s.FontSize(13.5), s.FontWeight(s.Semibold), s.SingleLine(true))
					if isProto {
						ui.Text("协议").Style(stProtoChip)
					}
				})
				ui.Row().Style(s.Align(s.Center), s.Gap(5)).Children(func() {
					dotColor := colTextSubtle
					if ready {
						dotColor = colSuccess
					}
					ui.Box().Style(s.Width(6), s.Height(6), s.Radius(999), s.Background(dotColor))
					ui.Text(statusText).Style(s.FontSize(11.5), s.TextColor(colTextMuted))
				})
			})

			ui.ButtonBase().
				Label("设为默认").
				Tooltip("设为默认").
				Disabled(!ready).
				Style(stGhostIconBtn, s.Width(28), s.Height(28)).
				OnClick(func() { a.setToolAsCategoryDefault(t) }).
				Children(func() {
					ui.Dynamic(func() {
						if isDef() {
							renderIcon(icStarFill, 14, colStar)
						} else {
							renderIcon(icStar, 14, colTextSubtle)
						}
					})
				})
		})

		// Card footer: path input + clear + native file browse
		ui.Row().Style(
			s.Width(s.Fill),
			s.Padding(9, 12),
			s.Gap(7),
			s.Align(s.Center),
			s.Background(colSurfaceSub),
			s.BorderWidth(1, 0, 0, 0),
			s.BorderColor(colBorder),
			s.Radius(0, 0, 12, 12),
		).Children(func() {
			ui.Row().Style(stPathInputWrap).Children(func() {
				ui.TextInputBase(draft).
					Placeholder(ph).
					OnSubmit(func() {
						a.autoSaveToolPath(t.Key, draft.Peek())
					}).
					Label(t.Name + " 路径").
					Style(s.Grow(1), s.MinWidth(0), s.Font(a.monoFont), s.FontSize(11.5), s.TextColor(colText)).
					OnFocusLeave(func() {
						a.autoSaveToolPath(t.Key, draft.Peek())
					})

				ui.Show(func() bool { return strings.TrimSpace(draft.Get()) != "" }, func() {
					ui.ButtonBase().Label("清空路径").Tooltip("清空").Style(
						s.Width(18), s.Height(18), s.Align(s.Center), s.Justify(s.Center),
						s.Radius(4), s.TextColor(colTextSubtle), s.Cursor(s.CursorPointer),
						s.Hover(s.Background(colSurface2), s.TextColor(colText)),
					).OnClick(func() {
						draft.Set("")
						a.autoSaveToolPath(t.Key, "")
					}).Children(func() {
						renderIcon(icX, 11, s.Color{})
					})
				})
			})

			ui.ButtonBase().Style(stSecondaryBtn, s.Height(30), s.Padding(0, 10)).Tooltip("浏览可执行文件").OnClick(func() {
				a.browseToolExecutable(t.Key, t.Name)
			}).Children(func() {
				renderIcon(icFolderOpen, 13, s.Color{})
				ui.Text("浏览").Style(s.NoWrap(true))
			})
		})
	})
}
