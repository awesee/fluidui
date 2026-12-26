package main

import (
	"image/color"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

// Fixed colours for gradients, tiles and text on top of them. Widgets that sit
// on a theme surface use the theme's own colours instead, so they follow the
// light and dark switch.
var (
	white     = color.NRGBA{R: 255, G: 255, B: 255, A: 255}
	softWhite = color.NRGBA{R: 236, G: 238, B: 255, A: 235}
	violet    = fluidui.RGB(0x7C3AED)
	indigo    = fluidui.RGB(0x4F46E5)
	cyan      = fluidui.RGB(0x06B6D4)
	teal      = fluidui.RGB(0x0D9488)
	amber     = fluidui.RGB(0xF59E0B)
	rose      = fluidui.RGB(0xE11D48)
	slate     = fluidui.RGB(0x334155)
)

// page is one screen: a heading, then the content, inside a scroll area that
// fills the space beside the sidebar.
func page(id, title, subtitle string, children ...fluidui.Element) fluidui.Element {
	header := fluidui.FlexColumn(
		fluidui.Text(title).FontSize(26).Weight(700),
		fluidui.Text(subtitle).FontSize(14).Muted(),
	).ID(id + "-header").Gap(4)

	body := make([]fluidui.Element, 0, len(children)+1)
	body = append(body, header)
	body = append(body, children...)

	content := fluidui.FlexColumn(body...).
		ID(id+pageContentSuffix).Gap(16).Padding(28, 28, 28, 36).Fluid()
	return fluidui.NewScrollArea(fluidui.ScrollAreaProps{}, content).
		ID(id + pageScrollSuffix).
		WithFlex(fluidui.FlexStyle{
			Grow:      1,
			Width:     fluidui.Percent(100),
			MinWidth:  fluidui.Px(0),
			MinHeight: fluidui.Px(0),
		})
}

// grid is a row of cards that wraps onto another line when they do not fit.
func grid(children ...fluidui.Element) fluidui.Element {
	return fluidui.FlexRow(children...).Wrap().Gap(16).Align(fluidui.AlignStart)
}

// card is a titled panel that shares its row with its neighbours.
func card(title, desc string, children ...fluidui.Element) fluidui.Element {
	return fluidui.NewCard(fluidui.CardProps{Title: title, Description: desc}, children...).
		Grow(1).Basis(fluidui.Px(320)).MinWidth(fluidui.Px(280))
}

// row is a wrapping horizontal group of controls, centred vertically.
func row(children ...fluidui.Element) fluidui.Element {
	return fluidui.FlexRow(children...).Gap(10).Wrap().Align(fluidui.AlignCenter)
}

// colorTile is a rounded, raised block of colour with a label at its foot.
func colorTile(id, label string, surface fluidui.Paint, width, height float64) fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{
		Direction: fluidui.Column,
		Width:     fluidui.Px(width),
		Height:    fluidui.Px(height),
		Padding:   fluidui.AllEdges(16),
		NoShrink:  true,
		Justify:   fluidui.JustifyEnd,
	}, fluidui.Text(label).Color(white).Weight(600).FontSize(14)).
		ID(id).Background(surface).Radius(16).Shadow(fluidui.Elevation(2)...)
}

// iconBadge is a Lucide icon on a soft accent disc.
func iconBadge(icon lucide.Icon) fluidui.Element {
	return fluidui.FlexColumn(
		fluidui.NewIcon(icon, fluidui.IconOptions{Color: fluidui.ColorPrimary}).Size(20, 20),
	).Size(40, 40).Center().Background(fluidui.Solid(fluidui.ColorAccent)).Radius(10).NoShrink()
}

// smallText is a quiet caption.
func smallText(text string) fluidui.Element {
	return fluidui.Text(text).FontSize(12).Muted()
}

// notify shows a toast in the window's corner.
func (d *demo) notify(title, description string, variant fluidui.Variant) {
	if d.toasts == nil {
		return
	}
	d.toasts.Add(fluidui.ToastOptions{
		Title:       title,
		Description: description,
		Variant:     variant,
	})
}

// fail reports an unexpected error without interrupting the interface.
func (d *demo) fail(err error) {
	if err == nil {
		return
	}
	d.notify("操作未完成", err.Error(), fluidui.Destructive)
}
