package nativeui

import (
	"bastion-ui/internal/bastion"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const privacyBlurRadius = 5.0

var (
	stPrivacyBtnActive = s.Of(
		s.Background(colAccentSoft),
		s.BorderColor(colAccent),
		s.TextColor(colAccent),
		s.Hover(s.Background(colAccentSoft), s.BorderColor(colAccent), s.TextColor(colAccent)),
	)

	stPrivacyPanel = s.Of(
		s.Width(212),
		s.Padding(6),
		s.Gap(2),
		s.Radius(12),
		s.Background(colSurface),
		s.BorderWidth(1),
		s.BorderColor(colBorderStrong),
		s.Shadow(s.BoxShadow{Y: 10, Blur: 28, Color: colShadowMd}),
	)

	stPrivacyRow = s.Of(
		s.Width(s.Fill),
		s.Height(32),
		s.Padding(0, 10),
		s.Gap(9),
		s.Align(s.Center),
		s.Justify(s.SpaceBetween),
		s.Radius(8),
		s.TextColor(colText),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(colSurface2)),
	)

	stSelectPopupPanel = s.Of(
		s.MinWidth(148),
		s.MaxHeight(260),
		s.Padding(4),
		s.Gap(2),
		s.Radius(10),
		s.Background(colSurface),
		s.BorderWidth(1),
		s.BorderColor(colBorderStrong),
		s.Shadow(s.BoxShadow{Y: 10, Blur: 28, Color: colShadowMd}),
		s.Overflow(s.Scroll),
	)

	stSelectPopupItem = s.Of(
		s.Width(s.Fill),
		s.Height(28),
		s.Padding(0, 9),
		s.Gap(8),
		s.Align(s.Center),
		s.Justify(s.SpaceBetween),
		s.Radius(6),
		s.FontSize(12.5),
		s.TextColor(colText),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(colSurface2)),
		s.Focused(s.Background(colAccentSoft), s.TextColor(colAccent)),
	)
)

// bindPrivacyMask attaches a live GPU Gaussian blur to el while hidden() is true,
// dynamically tracking the user's configured blur radius and removing it when false.
func (a *App) bindPrivacyMask(el ui.Element, hidden func() bool) ui.Element {
	ui.Watch(func() float32 {
		if !hidden() {
			return 0
		}
		r := a.privacy.Get().BlurRadius
		if r <= 0 {
			r = privacyBlurRadius
		}
		return float32(r)
	}, func(radius, _ float32) {
		el.Blur(radius)
	})
	return el
}

// renderPrivacySelect renders a select dropdown whose border and chevron stay razor-sharp
// while the selected text and option labels receive GPU Gaussian blur when hidden() is true.
func (a *App) renderPrivacySelect(
	selected *ui.Signal[string],
	options func() []string,
	nameOf func(value string) string,
	hidden func() bool,
	label string,
	triggerStyle s.Attr,
	textStyle s.Attr,
	unmaskedValue string,
) {
	sel := ui.SelectBase(selected)
	sel.Trigger.Label(label).Style(
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Justify(s.SpaceBetween),
		s.Gap(6),
		s.Radius(7),
		s.Background(colSurface),
		s.BorderWidth(1),
		s.BorderColor(colBorder),
		s.TextColor(colText),
		s.Cursor(s.CursorPointer),
		s.Hover(s.BorderColor(colBorderStrong)),
		triggerStyle,
	).Children(func() {
		triggerText := ui.Text(func() string {
			return nameOf(selected.Get())
		}).Style(s.SingleLine(true), s.Grow(1), s.MinWidth(0), textStyle)
		a.bindPrivacyMask(triggerText, func() bool {
			if unmaskedValue != "" && selected.Get() == unmaskedValue {
				return false
			}
			return hidden()
		})
		renderIcon(icChevronDown, 12, colTextMuted)
	})

	sel.Popup(func(panel ui.Element) {
		panel.Style(stSelectPopupPanel)
		for _, v := range options() {
			val := v
			disp := nameOf(val)
			itemHidden := func() bool {
				if unmaskedValue != "" && val == unmaskedValue {
					return false
				}
				return hidden()
			}
			sel.Item(val).Label(disp).Style(stSelectPopupItem).Children(func() {
				txt := ui.Text(disp).Style(s.SingleLine(true), s.Grow(1), s.MinWidth(0), textStyle)
				a.bindPrivacyMask(txt, itemHidden)
				ui.Show(func() bool { return selected.Get() == val }, func() {
					renderIcon(icCheck, 12, colAccent)
				})
			})
		}
	})
}

func (a *App) renderPrivacyMenuButton() {
	popOpen := ui.NewSignal(false)
	isOn := func() bool { return a.privacy.Get().Enabled }

	btn := ui.ButtonBase().
		Label("隐私模式").
		Tooltip(func() string {
			if a.privacy.Get().Enabled {
				return "隐私模式已开启 (Ctrl+Shift+P)"
			}
			return "隐私模式 (Ctrl+Shift+P)"
		}).
		Style(stIconBtn, s.When(isOn, stPrivacyBtnActive)).
		OnClick(func() {
			popOpen.Set(!popOpen.Peek())
		}).
		Children(func() {
			ui.DynamicOn(isOn, func(on bool) {
				if on {
					renderIcon(icEyeOff, 14, s.Color{})
				} else {
					renderIcon(icEye, 14, s.Color{})
				}
			})
		})

	ui.PopoverBase(btn, popOpen, func(panel ui.Element) {
		panel.Label("隐私模式设置").Style(stPrivacyPanel)

		// Master switch row
		ui.ButtonBase().Style(stPrivacyRow).OnClick(func() {
			a.updatePrivacy(func(p *bastion.PrivacyConfig) {
				p.Enabled = !p.Enabled
			})
		}).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(9)).Children(func() {
				renderIcon(icEyeOff, 15, colText)
				ui.Text("隐私模式").Style(s.FontSize(13), s.FontWeight(s.Medium))
			})
			ui.Show(isOn, func() {
				renderIcon(icCheck, 14, colAccent)
			})
		})

		// Hairline divider
		ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(colBorder), s.Margin(5, 0, 3, 0))

		// Section header aligned with text column
		ui.Text("隐藏内容").Style(
			s.FontSize(11),
			s.FontWeight(s.Medium),
			s.TextColor(colTextSubtle),
			s.Padding(4, 10, 4, 34),
		)

		// Individual field toggles
		a.privacyFieldToggle("主机名称",
			func() bool { return a.privacy.Get().HideHostName },
			func() { a.updatePrivacy(func(p *bastion.PrivacyConfig) { p.HideHostName = !p.HideHostName }) },
		)
		a.privacyFieldToggle("IP / 域名",
			func() bool { return a.privacy.Get().HideAddress },
			func() { a.updatePrivacy(func(p *bastion.PrivacyConfig) { p.HideAddress = !p.HideAddress }) },
		)
		a.privacyFieldToggle("用户名",
			func() bool { return a.privacy.Get().HideUsername },
			func() { a.updatePrivacy(func(p *bastion.PrivacyConfig) { p.HideUsername = !p.HideUsername }) },
		)
		a.privacyFieldToggle("分组",
			func() bool { return a.privacy.Get().HideGroup },
			func() { a.updatePrivacy(func(p *bastion.PrivacyConfig) { p.HideGroup = !p.HideGroup }) },
		)
	}, ui.Placement{Side: ui.SideBottom, Align: s.End, Offset: 6})
}

func (a *App) privacyFieldToggle(label string, checked func() bool, onToggle func()) {
	ui.ButtonBase().
		Label(label).
		Style(stPrivacyRow, s.Padding(0, 10, 0, 34)).
		OnClick(onToggle).
		Children(func() {
			ui.Text(label).Style(s.FontSize(12.5))
			ui.Show(checked, func() {
				renderIcon(icCheck, 14, colText)
			})
		})
}
