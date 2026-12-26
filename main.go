package main

import (
	"bytes"
	_ "embed"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/skins"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// appIconPNG is a small copy of build/appicon.png, which is rasterized from
// build/appicon.svg. The sidebar shows it beside the application's name.
//
//go:embed build/appicon-128.png
var appIconPNG []byte

// look is the Borealis skin and its light and dark themes.
var look, lookFound = skins.Lookup(skins.Borealis)

// themeFor returns the light or dark theme the window draws with.
func themeFor(dark bool) fluidui.Theme {
	if lookFound {
		if dark {
			return look.Dark
		}
		return look.Light
	}
	if dark {
		return fluidui.NeutralDark()
	}
	return fluidui.NeutralLight()
}

// demo holds what the window's pages share: the window's UI and view, the
// sidebar's navigation, the toast queue, and the chosen appearance.
type demo struct {
	screen *fluidui.UI
	view   *window.View
	toasts *fluidui.Toaster
	nav    *fluidui.Nav
	icon   *fluidui.Bitmap
}

// setDark switches the whole window between the light and dark themes. It runs
// on the UI thread, where OnChange callbacks run.
func (d *demo) setDark(dark bool) {
	if d.view != nil {
		d.view.Theme = themeFor(dark)
	}
}

// setReducedMotion stops control transitions and OnFrame work, as the system's
// own reduced-motion setting would.
func (d *demo) setReducedMotion(reduce bool) {
	if d.screen != nil {
		d.screen.ReducedMotion = reduce
	}
}

// brand is the sidebar's heading: the icon beside the application's name.
func (d *demo) brand() fluidui.Element {
	text := fluidui.FlexColumn(
		fluidui.Text("FluidUI").FontSize(18).Weight(700),
		fluidui.Text("原生界面演示").FontSize(12).Muted(),
	).Gap(1)

	children := []fluidui.Element{}
	if d.icon != nil {
		children = append(children, fluidui.NewImage(fluidui.ImageProps{Image: d.icon, Radius: 9}).
			ID(brandLogoID).Width(fluidui.Px(36)).Height(fluidui.Px(36)).NoShrink())
	}
	children = append(children, text)
	return fluidui.FlexRow(children...).ID(brandID).Gap(10).Align(fluidui.AlignCenter).Padding(18, 16, 10, 16)
}

// content builds the window: a sidebar of pages, the pages themselves, and the
// toaster last so its toasts draw above everything else.
func (d *demo) content() fluidui.Element {
	d.nav = fluidui.NewNav(pageOverview)

	sidebar := fluidui.NewSidebar(fluidui.SidebarOptions{
		Width:  232,
		Active: pageOverview,
		Header: []fluidui.Element{d.brand()},
		Items: []fluidui.SidebarItem{
			{Value: pageOverview, Text: "概览"},
			{Value: pageControls, Text: "基础控件"},
			{Value: pageForms, Text: "表单校验"},
			{Value: pageLists, Text: "列表与表格"},
			{Value: pageState, Text: "状态与任务"},
			{Value: pageCharts, Text: "数据图表"},
			{Value: pageMotion, Text: "动效与过渡"},
			{Value: pageLook, Text: "主题与外观"},
		},
		Footer: []fluidui.Element{
			fluidui.FlexColumn(
				fluidui.FlexRow(
					fluidui.Switch().ID(themeSwitchID).OnChange(d.setDark),
					fluidui.Text("深色模式").FontSize(13).Muted(),
				).ID(themeSwitchID+"-row").Gap(10).Align(fluidui.AlignCenter),
				fluidui.FlexRow(
					fluidui.Switch().ID(reducedSwitchID).OnChange(d.setReducedMotion),
					fluidui.Text("减少动态效果").FontSize(13).Muted(),
				).ID(reducedSwitchID+"-row").Gap(10).Align(fluidui.AlignCenter),
			).ID(sidebarFooterID).Gap(12).Padding(16),
		},
	}).ID(sidebarID).NoShrink().BindValue(d.nav)

	pages := fluidui.Pages(d.nav).ID(pagesID).
		Scene(fluidui.SceneTransition{
			Effect: fluidui.TransitionSlide,
			Angle:  90,
			Timing: fluidui.Transition{Duration: .35, Easing: fluidui.EaseInOut},
		}).
		Page(pageOverview, d.overviewPage()).
		Page(pageControls, d.controlsPage()).
		Page(pageForms, d.formsPage()).
		Page(pageLists, d.listsPage()).
		Page(pageState, d.statePage()).
		Page(pageCharts, d.chartsPage()).
		Page(pageMotion, d.motionPage()).
		Page(pageLook, d.lookPage())

	mainArea := fluidui.FlexColumn(pages).ID(mainID).
		WithFlex(fluidui.FlexStyle{
			Grow:     1,
			MinWidth: fluidui.Px(0),
			Height:   fluidui.Percent(100),
		}).
		Background(fluidui.Solid(fluidui.ColorBackground))

	toaster := fluidui.NewToaster(fluidui.ToasterOptions{}).ID(toasterID).Into(&d.toasts)

	return fluidui.FlexRow(sidebar, mainArea, toaster).
		ID(rootID).
		WithFlex(fluidui.FlexStyle{
			Direction: fluidui.Row,
			Width:     fluidui.Percent(100),
			Height:    fluidui.Percent(100),
		})
}

func main() {
	d := &demo{}
	icon, err := fluidui.DecodeBitmap(bytes.NewReader(appIconPNG))
	if err != nil {
		log.Printf("app icon: %v", err)
	} else {
		d.icon = icon
	}

	app := application.New(application.Options{
		Name: "FluidUI 演示",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title:     "FluidUI 演示",
		Width:     1180,
		Height:    760,
		MinWidth:  900,
		MinHeight: 600,
		Content: window.Content(d.content, window.WithView(func(v *window.View) {
			d.view = v
			d.screen = v.UI
		})),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
