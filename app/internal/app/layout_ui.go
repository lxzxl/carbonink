package app

import (
	"strconv"

	"app.carbonink.desktop/locales"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
)

// 1.x laid every route out inside a 24 pt page margin, a 24 pt vertical
// rhythm, and an 80 rem content cap. These helpers keep the whole 2.0 app on
// that grid instead of repeating the numbers per screen.
const (
	pageMaxWidth core.Points = 1280
	pagePadding  core.Points = 24
	pageGap      core.Points = 24
)

// appPage is a scrolling page: centered, capped, 24 pt around and between
// its blocks.
func appPage(children ...core.Node) core.Node {
	return core.Scroll{
		Style: core.Style{FlexGrow: 1, FlexShrink: 1, MinHeight: core.Pt(0)},
		Children: []core.Node{core.View{
			Style: core.Style{Padding: core.All(pagePadding), Gap: pageGap,
				Width: core.Pct(100), MaxWidth: core.Pt(pageMaxWidth), AlignSelf: core.AlignCenter},
			Children: children,
		}},
	}
}

// appFixedPage fills the content area so a table or split view can own its
// scroll, still centered and capped like every other page.
func appFixedPage(children ...core.Node) core.Node {
	return core.View{
		Style: core.Style{FlexGrow: 1, FlexShrink: 1, MinHeight: core.Pt(0),
			AlignItems: core.AlignCenter},
		Children: []core.Node{core.View{
			Style: core.Style{FlexGrow: 1, FlexShrink: 1, MinHeight: core.Pt(0),
				Width: core.Pct(100), MaxWidth: core.Pt(pageMaxWidth),
				Padding: core.All(pagePadding), Gap: 16},
			Children: children,
		}},
	}
}

// pageHeading is the route title: 20 pt semibold, actions flush right.
func pageHeading(cx *core.Scope, title func(*core.Scope) string, actions ...core.Node) core.Node {
	children := []core.Node{core.Text{ContentFunc: func() string { return title(cx) },
		Style: core.Style{FontSize: typePageTitle, FontWeight: ui.Semibold, FlexGrow: 1,
			FlexShrink: 1, MinWidth: core.Pt(0)}, MaxLines: 1}}
	if len(actions) > 0 {
		children = append(children, core.View{
			Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter,
				FlexShrink: 0, Gap: 8},
			Children: actions,
		})
	}
	return core.View{
		Style:    core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 12},
		Children: children,
	}
}

// pageHeadingWithDetail adds the one muted line 1.x showed under a route
// title on screens that explain themselves (reports, audit, settings).
func pageHeadingWithDetail(cx *core.Scope, title, detail func(*core.Scope) string,
	actions ...core.Node) core.Node {
	head := pageHeading(cx, title, actions...)
	if detail == nil {
		return head
	}
	return core.View{Style: core.Style{Gap: 4}, Children: []core.Node{
		head,
		core.Text{ContentFunc: func() string { return detail(cx) },
			Style:     core.Style{FontSize: typeBody, FlexShrink: 1, MinWidth: core.Pt(0)},
			StyleFunc: ui.Colored(ui.ColorsOf(cx).Muted), MaxLines: 3},
	}}
}

// splitPage is 1.x's list/detail two-pane layout. width is the list pane's
// share of the content area; the detail pane takes the rest.
func splitPage(cx *core.Scope, width float32, list, detail core.Node) core.Node {
	return core.View{
		Style: core.Style{FlexGrow: 1, FlexShrink: 1, MinHeight: core.Pt(0), Direction: core.Row},
		Children: []core.Node{
			core.View{Style: core.Style{FlexBasis: core.Pct(width), FlexGrow: 0, FlexShrink: 0,
				MinWidth: core.Pt(260), MinHeight: core.Pt(0), Borders: core.Edges{Right: 1}},
				StyleFunc: func() core.Style {
					return core.Style{BorderColor: ui.ColorsOf(cx).Line()}
				},
				Children: []core.Node{list}},
			core.View{Style: core.Style{FlexGrow: 1, FlexShrink: 1, MinWidth: core.Pt(0),
				MinHeight: core.Pt(0)}, Children: []core.Node{detail}},
		},
	}
}

// listPaneHeader is the sticky heading above a list column.
func listPaneHeader(cx *core.Scope, title, detail func(*core.Scope) string,
	actions ...core.Node) core.Node {
	head := []core.Node{core.Text{ContentFunc: func() string { return title(cx) },
		Style: core.Style{FontSize: typeSectionTitle, FontWeight: ui.Semibold}, MaxLines: 1}}
	if detail != nil {
		head = append(head, core.Text{ContentFunc: func() string { return detail(cx) },
			Style: core.Style{FontSize: typeCaption}, StyleFunc: ui.Colored(ui.ColorsOf(cx).Muted),
			MaxLines: 2})
	}
	row := []core.Node{core.View{Style: core.Style{Gap: 2, FlexGrow: 1, FlexShrink: 1,
		MinWidth: core.Pt(0)}, Children: head}}
	if len(actions) > 0 {
		row = append(row, core.View{Style: core.Style{Direction: core.Row,
			AlignItems: core.AlignCenter, Gap: 8}, Children: actions})
	}
	return core.View{Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter,
		Gap: 12, Padding: core.Symmetric(12, 16), FlexShrink: 0,
		Borders: core.Edges{Bottom: 1}}, StyleFunc: func() core.Style {
		return core.Style{Background: ui.ColorsOf(cx).Background(),
			BorderColor: ui.ColorsOf(cx).Line()}
	}, Children: row}
}

// detailEmpty is the quiet placeholder a two-pane detail column shows before
// a row is picked.
func detailEmpty(cx *core.Scope, text func(*core.Scope) string) core.Node {
	return core.View{Style: core.Style{FlexGrow: 1, AlignItems: core.AlignCenter,
		JustifyContent: core.JustifyCenter, Padding: core.All(32)},
		Children: []core.Node{core.Text{ContentFunc: func() string { return text(cx) },
			Style:     core.Style{FontSize: typeBody, TextAlign: core.TextAlignCenter},
			StyleFunc: ui.Colored(ui.ColorsOf(cx).Muted), MaxLines: 2}}}
}

// detailEmptyIcon is the two-pane empty state 1.x showed before a row was
// picked: one large faint outline above a short explanation.
func detailEmptyIcon(cx *core.Scope, icon func() *core.SVG,
	text func(*core.Scope) string) core.Node {
	return core.View{Style: core.Style{FlexGrow: 1, AlignItems: core.AlignCenter,
		JustifyContent: core.JustifyCenter, Gap: 12, Padding: core.All(32)},
		Children: []core.Node{
			ui.Icon(icon, 44, ui.ColorsOf(cx).Faint),
			core.Text{ContentFunc: func() string { return text(cx) },
				Style:     core.Style{FontSize: typeBody, TextAlign: core.TextAlignCenter},
				StyleFunc: ui.Colored(ui.ColorsOf(cx).Muted), MaxLines: 2},
		}}
}

// detailPaneShell is the right column of a 1.x list/detail screen: a pinned
// header, a scrolling body, and an optional action bar along the bottom.
func detailPaneShell(cx *core.Scope, testID, title string, actions, body, footer []core.Node) core.Node {
	header := []core.Node{
		core.Text{Content: title, Style: core.Style{FontSize: typeSectionTitle,
			FontWeight: ui.Semibold, FlexGrow: 1, FlexShrink: 1, MinWidth: core.Pt(0)},
			MaxLines: 2},
	}
	header = append(header, actions...)
	children := []core.Node{
		core.View{Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter,
			Gap: 8, Padding: core.Symmetric(12, 16), Borders: core.Edges{Bottom: 1},
			FlexShrink: 0}, StyleFunc: func() core.Style {
			return core.Style{BorderColor: ui.ColorsOf(cx).Line()}
		}, Children: header},
		enterFadeView(cx, durMicro, 0, core.Scroll{Style: core.Style{FlexGrow: 1, FlexShrink: 1, MinHeight: core.Pt(0)},
			Children: []core.Node{core.View{Style: core.Style{Width: core.Pct(100),
				MaxWidth: core.Pt(880), Padding: core.Symmetric(20, 24), Gap: 16},
				Children: body}}}),
	}
	if len(footer) > 0 {
		children = append(children, core.View{
			Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Wrap: core.Wrap,
				JustifyContent: core.JustifyEnd, Gap: 8, Padding: core.Symmetric(12, 16),
				FlexShrink: 0, Borders: core.Edges{Top: 1}},
			StyleFunc: func() core.Style {
				return core.Style{BorderColor: ui.ColorsOf(cx).Line()}
			}, Children: footer})
	}
	return core.View{
		TestID:   testID,
		Style:    core.Style{FlexGrow: 1, FlexShrink: 1, MinHeight: core.Pt(0)},
		Children: children,
	}
}

// segment is one choice in a 1.x scope filter: a label and an optional
// count.
type segment struct {
	Value  int
	Label  func(*core.Scope) string
	Count  func() int
	TestID string
}

// segmentedControl is 1.x's scope filter: transparent buttons whose selected
// one carries the text color's 12% wash. fill spreads them across the pane,
// as /sources does; without it they sit together at their natural width, as
// /activities does.
func segmentedControl(cx *core.Scope, options []segment, value func() int,
	onChange func(int), fill bool) core.Node {
	children := make([]core.Node, 0, len(options))
	for _, option := range options {
		option := option
		kids := []core.Node{core.Text{ContentFunc: func() string { return option.Label(cx) },
			Style: core.Style{FontSize: 12, FontWeight: ui.Medium},
			StyleFunc: func() core.Style {
				if value() == option.Value {
					return core.Style{}
				}
				return ui.Colored(ui.ColorsOf(cx).Muted)()
			}}}
		if option.Count != nil {
			kids = append(kids, countBadge(cx, option.Count, value() == option.Value))
		}
		style := core.Style{Direction: core.Row, AlignItems: core.AlignCenter,
			JustifyContent: core.JustifyCenter, Gap: 4, Height: core.Pt(ui.ButtonHeight),
			Padding: core.Symmetric(0, 10), CornerRadius: radiusItem,
			Transition: microTransition}
		if fill {
			style.FlexGrow = 1
			style.FlexBasis = core.Pt(0)
		}
		children = append(children, core.View{
			TestID: option.TestID,
			Role:   core.RoleButton,
			OnPress: func(core.PressEvent) {
				onChange(option.Value)
			},
			Style: style,
			StyleFunc: func() core.Style {
				colors := ui.ColorsOf(cx)
				st := core.Style{FocusVisible: ui.FocusRing(cx, -2)}
				if value() == option.Value {
					st.Background = ui.Alpha(colors.Text(), 0.12)
					return st
				}
				st.Hover = &core.Style{Background: ui.Alpha(colors.Text(), 0.05)}
				return st
			},
			Children: kids,
		})
	}
	style := core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 4}
	if fill {
		style.Width = core.Pct(100)
	}
	return core.View{Style: style, Children: children}
}

// countBadge is 1.x's ChipCountBadge: an 18 pt rounded square holding a
// small, semibold count.
func countBadge(cx *core.Scope, count func() int, active bool) core.Node {
	return core.View{
		Style: core.Style{Height: core.Pt(18), MinWidth: core.Pt(18),
			AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter,
			Padding: core.Symmetric(0, 4), CornerRadius: radiusMark},
		StyleFunc: func() core.Style {
			colors := ui.ColorsOf(cx)
			if active {
				return core.Style{Background: ui.Alpha(colors.Text(), 0.20)}
			}
			return core.Style{Background: ui.Alpha(colors.Text(), 0.08)}
		},
		Children: []core.Node{core.Text{ContentFunc: func() string {
			return strconv.Itoa(count())
		}, Style: core.Style{FontSize: typeMicro, FontWeight: ui.Semibold,
			FontVariant: core.FontTabularNums}, MaxLines: 1,
			StyleFunc: func() core.Style {
				if active {
					return core.Style{}
				}
				return core.Style{Color: ui.ColorsOf(cx).Muted()}
			}}},
	}
}

// appBadge wraps ui.Badge so it follows its parent Row's vertical alignment.
// NSGo's ui.Badge sets AlignSelf: core.AlignStart (to stay content-sized in a
// Column), which overrides AlignItems: core.AlignCenter in a Row and pins the
// capsule to the row's top edge. Wrapping it in a neutral view preserves
// content-sizing inside Columns while honoring Row cross-axis alignment.
type appBadge struct {
	Text        string
	TextFunc    func() string
	Variant     ui.BadgeVariant
	VariantFunc func() ui.BadgeVariant
	TestID      string
}

func (b appBadge) Render(cx *core.Scope) core.Node {
	return core.View{
		TestID: b.TestID,
		Style:  core.Style{FlexShrink: 0},
		Children: []core.Node{ui.Badge{
			Text:        b.Text,
			TextFunc:    b.TextFunc,
			Variant:     b.Variant,
			VariantFunc: b.VariantFunc,
		}},
	}
}

// filterChip is 1.x's compact status filter: a borderless label and count.
// dense is the 11 pt variant the questionnaire lists use; documents use the
// 12 pt one.
func filterChip(cx *core.Scope, dense bool, testID, label string, count func() int,
	selected func() bool, onPress func(),
	labelColor ...func(*core.Scope) core.Color) core.Node {
	var color func(*core.Scope) core.Color
	if len(labelColor) > 0 {
		color = labelColor[0]
	}
	fontSize, padX, padY := typeCaption, core.Points(8), core.Points(4)
	if dense {
		fontSize, padX, padY = typeMicro, 6, 2
	}
	return core.View{
		TestID: testID,
		Role:   core.RoleButton,
		OnPress: func(core.PressEvent) {
			onPress()
		},
		Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 4,
			Padding: core.Symmetric(padY, padX), CornerRadius: radiusItem, FlexShrink: 0,
			Transition: microTransition},
		StyleFunc: func() core.Style {
			colors := ui.ColorsOf(cx)
			st := core.Style{FocusVisible: ui.FocusRing(cx, -2)}
			if selected() {
				st.Background = ui.Alpha(colors.Text(), 0.12)
				return st
			}
			st.Hover = &core.Style{Background: ui.Alpha(colors.Text(), 0.05)}
			return st
		},
		Children: []core.Node{
			core.Text{Content: label, Style: core.Style{FontSize: fontSize,
				FontWeight: ui.Medium}, MaxLines: 1, StyleFunc: func() core.Style {
				if color != nil {
					return core.Style{Color: color(cx)}
				}
				return core.Style{}
			}},
			countBadge(cx, count, selected()),
		},
	}
}

// searchField is 1.x's list search: a magnifier inside the field's left edge.
func searchField(cx *core.Scope, value func() string, placeholder string,
	onChange func(string), testID string) core.Node {
	colors := ui.ColorsOf(cx)
	return core.View{
		Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter},
		Children: []core.Node{
			ui.Input{Value: value, Placeholder: placeholder, OnChange: onChange,
				TestID: testID, Role: core.RoleSearchField,
				LabelFunc: func() string { return placeholder },
				Style:     core.Style{FlexGrow: 1, Padding: core.Edges{Left: 30, Right: 10}}},
			core.View{Style: core.Style{Position: core.Absolute, Left: core.Pt(9),
				Top: core.Pt(0), Bottom: core.Pt(0), Width: core.Pt(16),
				AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter,
				PointerEvents: core.PointerEventsNone},
				Children: []core.Node{ui.Icon(lucide.Search, 14, colors.Muted)}},
		},
	}
}

// sortMenu is 1.x's sort control: a bordered 28 pt pill carrying the sort
// glyph, a muted "Sort:" label and the current choice, opening a check menu.
func sortMenu[T comparable](cx *core.Scope, options []ui.Option[T],
	value func() T, onChange func(T), testID string) core.Node {
	open := core.NewSignal(cx, false)
	colors := ui.ColorsOf(cx)
	current := func() string {
		v := value()
		for _, option := range options {
			if option.Value == v {
				return option.Label
			}
		}
		return ""
	}
	face := core.View{
		Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 6,
			Height: core.Pt(ui.ButtonHeight), Padding: core.Symmetric(0, 8),
			CornerRadius: radiusItem, Transition: microTransition},
		StyleFunc: func() core.Style {
			return core.Style{BorderWidth: 1, BorderColor: colors.Border(),
				Background:   colors.Background(),
				Hover:        &core.Style{Background: ui.Alpha(colors.Text(), 0.05)},
				FocusVisible: ui.FocusRing(cx, -2)}
		},
		Children: []core.Node{
			ui.Icon(lucide.ArrowUpDown, 12, colors.Muted),
			core.Text{Content: locales.SortLabel(cx) + ":", Style: core.Style{FontSize: 12},
				StyleFunc: ui.Colored(colors.Muted), MaxLines: 1},
			core.Text{ContentFunc: current, Style: core.Style{FontSize: 12,
				FontWeight: ui.Medium}, MaxLines: 1},
		},
	}
	items := make([]core.Node, 0, len(options))
	for i, option := range options {
		option := option
		items = append(items, ui.MenuItem{
			Text:    option.Label,
			Checked: func() bool { return value() == option.Value },
			OnSelect: func() {
				onChange(option.Value)
			},
			TestID: testID + "-" + strconv.Itoa(i),
		})
	}
	return ui.Menu{Open: open.Get,
		OnOpenChange: func(value bool, _ base.Reason) { open.Set(value) },
		Trigger:      ui.Button{Text: locales.SortLabel(cx)},
		Face:         face,
		Children:     items,
		Align:        core.AlignEnd,
		Label:        locales.SortLabel(cx),
		TestID:       testID,
	}
}

// settingsSectionHeading is the title + description at the top of a settings
// section's right pane.
func settingsSectionHeading(cx *core.Scope, title, detail func(*core.Scope) string) core.Node {
	return core.View{Style: core.Style{Gap: 4}, Children: []core.Node{
		core.Text{ContentFunc: func() string { return title(cx) },
			Style: core.Style{FontSize: typePageTitle, FontWeight: ui.Semibold}},
		core.Text{ContentFunc: func() string { return detail(cx) },
			Style:     core.Style{FontSize: typeBody},
			StyleFunc: ui.Colored(ui.ColorsOf(cx).Muted), MaxLines: 3},
	}}
}

// hairline draws a 1 pt internal divider colored with Line().
func hairline(cx *core.Scope) core.Node {
	return core.View{
		Style:     core.Style{Height: core.Pt(1), FlexShrink: 0, AlignSelf: core.AlignStretch},
		StyleFunc: ui.Filled(ui.ColorsOf(cx).Line),
	}
}

// settingsColumns lays out fields side by side inside Settings (which also hosts
// the app sidebar and 200 pt settings rail), stacking below 1120 pt.
func settingsColumns(cx *core.Scope, gap core.Points, children ...core.Node) core.Node {
	columns := make([]core.Node, 0, len(children))
	for _, child := range children {
		columns = append(columns, core.View{
			StyleFunc: func() core.Style {
				if cx.Env().Window().Width < 1120 {
					return core.Style{}
				}
				return core.Style{FlexGrow: 1, FlexShrink: 1, FlexBasis: core.Pt(0), MinWidth: core.Pt(0)}
			},
			Children: []core.Node{child},
		})
	}
	return core.View{
		StyleFunc: func() core.Style {
			if cx.Env().Window().Width < 1120 {
				return core.Style{Gap: gap}
			}
			return core.Style{Direction: core.Row, Gap: gap}
		},
		Children: columns,
	}
}

// settingsCard is the standard Settings group container: an icon-titled header,
// optional explanation, and controls inside a 1 pt bordered card.
func settingsCard(cx *core.Scope, icon func() *core.SVG,
	title, detail func(*core.Scope) string, children ...core.Node) core.Node {
	return settingsCardWithActions(cx, icon, title, detail, nil, children...)
}

// settingsCardWithActions renders a settingsCard whose header also carries
// trailing action buttons that wrap cleanly on narrow windows via dataHeaderRow.
func settingsCardWithActions(cx *core.Scope, icon func() *core.SVG,
	title, detail func(*core.Scope) string, actions []core.Node, children ...core.Node) core.Node {
	head := []core.Node{
		core.View{Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter,
			Gap: 8}, Children: []core.Node{
			ui.Icon(icon, 16, ui.ColorsOf(cx).Text),
			core.Text{ContentFunc: func() string { return title(cx) },
				Style: core.Style{FontSize: typeSectionTitle, FontWeight: ui.Semibold,
					FlexShrink: 1, MinWidth: core.Pt(0)}, MaxLines: 2},
		}},
	}
	if detail != nil {
		head = append(head, core.Text{ContentFunc: func() string { return detail(cx) },
			Style:     core.Style{FontSize: typeCaption},
			StyleFunc: ui.Colored(ui.ColorsOf(cx).Muted), MaxLines: 4})
	}
	header := core.Node(core.View{Style: core.Style{Gap: 6}, Children: head})
	if len(actions) > 0 {
		header = dataHeaderRow(cx, header, actions...)
	}
	body := []core.Node{header}
	body = append(body, children...)
	return core.View{
		Style:     core.Style{Gap: 14, Padding: core.All(16), AlignSelf: core.AlignStretch},
		StyleFunc: cardSurface(cx),
		Children:  body,
	}
}

// settingsDangerCard is settingsCard tinted with the destructive palette, as
// 1.x's Reset group was.
func settingsDangerCard(cx *core.Scope, icon func() *core.SVG,
	title, detail func(*core.Scope) string, children ...core.Node) core.Node {
	head := []core.Node{
		core.View{Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter,
			Gap: 8}, Children: []core.Node{
			ui.Icon(icon, 16, ui.ColorsOf(cx).Danger),
			core.Text{ContentFunc: func() string { return title(cx) },
				Style: core.Style{FontSize: typeSectionTitle, FontWeight: ui.Semibold,
					FlexShrink: 1, MinWidth: core.Pt(0)},
				StyleFunc: ui.Colored(ui.ColorsOf(cx).Danger), MaxLines: 2},
		}},
	}
	if detail != nil {
		head = append(head, core.Text{ContentFunc: func() string { return detail(cx) },
			Style:     core.Style{FontSize: typeCaption},
			StyleFunc: ui.Colored(ui.ColorsOf(cx).Muted), MaxLines: 4})
	}
	body := []core.Node{core.View{Style: core.Style{Gap: 6}, Children: head}}
	body = append(body, children...)
	return core.View{
		Style: core.Style{Gap: 14, Padding: core.All(16), AlignSelf: core.AlignStretch},
		StyleFunc: func() core.Style {
			colors := ui.ColorsOf(cx)
			return core.Style{CornerRadius: radiusCard, BorderWidth: 1,
				Background:  ui.Alpha(colors.Danger(), 0.05),
				BorderColor: ui.Alpha(colors.Danger(), 0.4)}
		},
		Children: body,
	}
}
