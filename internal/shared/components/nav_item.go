package components

import (
	"flowlog-desktop/internal/shared/design"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"strconv"
)

type NavItemProps struct {
	Icon    *ui.SVG
	Label   string
	Badge   int
	Active  bool
	OnClick func()
}

func NavItem(props NavItemProps) ui.Element {
	p := design.PaletteOf()
	fg := p.OnSurfaceVariant
	if props.Active {
		fg = p.OnPrimaryContainer
	}

	item := ui.ButtonBase().Key("nav-"+props.Label).Label(props.Label).Style(
		s.Height(44),
		s.Padding(0, 14),
		s.Radius(design.RadiusFull),
		s.Gap(12),
		s.NoShrink(true),
		design.HoverLayer(p.OnSurface),
		s.Dynamic(func() s.Attr {
			if props.Active {
				return s.Background(p.PrimaryContainer)
			}
			return s.Attr{}
		}),
	)

	item.Children(func() {
		ui.Icon(props.Icon).Style(
			s.FontSize(design.FontHeading),
			s.TextColor(fg),
		)
		ui.Text(props.Label).Style(
			s.FontSize(design.FontBody), s.FontWeight(s.Bold),
			s.TextColor(fg), s.Grow(1), s.SingleLine(true),
		)
		if props.Badge > 0 {
			Chip(strconv.Itoa(props.Badge), ToneSecondary)
		}
	})

	item.OnClick(props.OnClick)
	return item
}
