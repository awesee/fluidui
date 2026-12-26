package main

import (
	"strconv"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

// overviewPage is the landing page: a gradient hero, live statistics, the
// toolkit's main ideas and shortcuts to the other pages.
func (d *demo) overviewPage() fluidui.Element {
	likes := fluidui.NewProperty(128)
	likeText := fluidui.Computed(likes, func(n int) string { return strconv.Itoa(n) + " 次点赞" })
	likeCount := fluidui.Computed(likes, strconv.Itoa)

	hero := fluidui.FlexColumn(
		fluidui.Text("FluidUI 完整演示").Color(white).FontSize(30).Weight(700),
		fluidui.Text("用纯 Go 描述界面，由 GPU 原生绘制：没有 WebView，没有前端构建，状态始终留在 Go 中。").
			Color(softWhite).FontSize(15),
		fluidui.FlexRow(
			fluidui.NewButton("开始探索", fluidui.ButtonProps{
				Variant: fluidui.Secondary,
				Icons:   fluidui.IconSlots{Trailing: lucide.ArrowRight},
				OnClick: func() { d.nav.Set(pageControls) },
			}).ID(overviewStartID),
			fluidui.NewButton("点个赞", fluidui.ButtonProps{
				Variant: fluidui.Secondary,
				Icons:   fluidui.IconSlots{Leading: lucide.Heart},
				OnClick: func() { likes.Update(func(n int) int { return n + 1 }) },
			}).ID(overviewLikeID),
			fluidui.Text("").ID(overviewLikesID).BindText(likeText).Color(softWhite).FontSize(14),
		).Gap(14).Wrap().Align(fluidui.AlignCenter),
	).ID(overviewHeroID).Gap(12).Padding(28).
		Background(fluidui.LinearFill(135, fluidui.ColorPrimary, violet)).
		Radius(20).Shadow(fluidui.Elevation(2)...)

	stats := fluidui.FlexRow(
		statTile("stat-pages", "演示页面", "8", nil),
		statTile("stat-widgets", "原生控件", "40+", nil),
		statTile("stat-webview", "WebView 依赖", "0", nil),
		statTile("stat-likes", "点赞次数", "", likeCount),
	).ID(overviewStatsID).Gap(12).Wrap()

	features := grid(
		featureCard("feature-native", lucide.Sparkles, "GPU 原生绘制",
			"每个控件直接画在 GPU 上，启动快、帧率高，不依赖系统 WebView。"),
		featureCard("feature-state", lucide.Braces, "状态留在 Go",
			"fluidui.Property 是线程安全的可观察值，绑定后界面随它更新，无需 JS 桥。"),
		featureCard("feature-motion", lucide.WandSparkles, "声明式动效",
			"一行 WithAnimationPreset 或 MotionSpec，即可获得入场、退出、悬浮与过渡动画。"),
		featureCard("feature-desktop", lucide.PanelsTopLeft, "桌面原生集成",
			"菜单、托盘、对话框与多窗口仍是标准 Wails 能力，与其它 Wails 应用一致。"),
	).ID(overviewFeaturesID)

	jumps := []struct{ page, label string }{
		{pageControls, "基础控件"},
		{pageForms, "表单校验"},
		{pageLists, "列表与表格"},
		{pageState, "状态与任务"},
		{pageCharts, "数据图表"},
		{pageMotion, "动效与过渡"},
		{pageLook, "主题与外观"},
	}
	links := []fluidui.Element{fluidui.Text("快速跳转").FontSize(13).Muted()}
	for _, jump := range jumps {
		target := jump.page
		links = append(links, fluidui.Button(jump.label).Variant(fluidui.Outline).
			OnClick(func() { d.nav.Set(target) }))
	}

	return page(pageOverview, "概览",
		"一个窗口里的 FluidUI 全貌：从基础控件到表单、列表、任务、图表与动效。",
		hero, stats, features, row(links...).ID(overviewLinksID),
	)
}

// statTile is a small figure card. A nil ref shows value as written; otherwise
// the figure follows ref.
func statTile(id, caption, value string, ref fluidui.Ref[string]) fluidui.Element {
	number := fluidui.Text(value).FontSize(24).Weight(700)
	if ref != nil {
		number = fluidui.Text("").BindText(ref).FontSize(24).Weight(700)
	}
	return fluidui.FlexColumn(
		fluidui.Text(caption).FontSize(12).Muted(),
		number,
	).ID(id).Gap(2).Padding(16, 18).Grow(1).Basis(fluidui.Px(140)).MinWidth(fluidui.Px(130)).
		Background(fluidui.Solid(fluidui.ColorCard)).
		Border(1, fluidui.Solid(fluidui.ColorBorder)).Radius(14)
}

// featureCard explains one idea with an icon above its title.
func featureCard(id string, icon lucide.Icon, title, desc string) fluidui.Element {
	return fluidui.FlexColumn(
		iconBadge(icon),
		fluidui.Text(title).FontSize(16).Weight(600),
		fluidui.Text(desc).FontSize(13).Muted(),
	).ID(id).Gap(8).Padding(18).Grow(1).Basis(fluidui.Px(360)).MinWidth(fluidui.Px(300)).
		Background(fluidui.Solid(fluidui.ColorCard)).
		Border(1, fluidui.Solid(fluidui.ColorBorder)).Radius(16)
}
