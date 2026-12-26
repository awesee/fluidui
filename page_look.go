package main

import (
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// swatch is one colour of the theme with its name beneath it.
func swatch(label string, c fluidui.ThemeColor) fluidui.Element {
	return fluidui.FlexColumn(
		fluidui.FlexColumn().Height(fluidui.Px(56)).Fluid().
			Background(fluidui.Solid(c)).Radius(10).Border(1, fluidui.Solid(fluidui.ColorBorder)),
		fluidui.Text(label).FontSize(12).Muted(),
	).Gap(6).Grow(1).Basis(fluidui.Px(96)).MinWidth(fluidui.Px(84))
}

// surfaceSample is a raised card in the theme's surface colour.
func surfaceSample(label string, radius float64, elevation int) fluidui.Element {
	return fluidui.FlexColumn(
		fluidui.Text(label).FontSize(13).Weight(600),
		smallText("SurfaceStyle"),
	).Gap(4).Padding(14).Background(fluidui.Solid(fluidui.ColorCard)).
		Radius(radius).Shadow(fluidui.Elevation(elevation)...).
		Grow(1).Basis(fluidui.Px(118)).MinWidth(fluidui.Px(104))
}

// lookPage shows theme tokens, gradients, surfaces and typography.
func (d *demo) lookPage() fluidui.Element {
	paletteCard := card("主题色板 Theme tokens", "使用主题色的控件会跟随侧边栏的深色模式开关实时变色，无需重新创建。",
		fluidui.FlexRow(
			swatch("主色 Primary", fluidui.ColorPrimary),
			swatch("强调 Accent", fluidui.ColorAccent),
			swatch("次要 Secondary", fluidui.ColorSecondary),
			swatch("柔和 Muted", fluidui.ColorMuted),
			swatch("破坏 Destructive", fluidui.ColorDestructive),
			swatch("侧栏 Sidebar", fluidui.ColorSidebar),
		).ID(lookPaletteID).Gap(10).Wrap(),
	)

	gradientCard := card("渐变与背景 Backgrounds", "LinearFill、RadialFill 与固定色值可以组合在任意元素的 Background 上。",
		fluidui.FlexRow(
			colorTile("look-grad-linear-1", "线性 135°", fluidui.LinearFill(135, fluidui.ColorPrimary, violet), 124, 112),
			colorTile("look-grad-linear-2", "线性 45°", fluidui.LinearFill(45, teal, cyan), 124, 112),
			colorTile("look-grad-radial", "径向发光", fluidui.RadialFill(indigo, slate), 124, 112),
		).ID(lookGradientsID).Gap(10).Wrap(),
	)

	surfaceCard := card("圆角与阴影 Radius & elevation", "Radius 与 Elevation 可以同填充、边框按任意顺序组合。",
		fluidui.FlexRow(
			surfaceSample("圆角 10 · 层级 1", 10, 1),
			surfaceSample("圆角 16 · 层级 2", 16, 2),
			surfaceSample("圆角 24 · 层级 3", 24, 3),
		).ID(lookSurfacesID).Gap(14).Wrap(),
	)

	typographyCard := card("排版 Typography", "NewTypography 提供语义化的标题、正文、引用与代码样式。",
		fluidui.NewTypography("标题一 Heading1", fluidui.TypographyProps{Style: fluidui.Heading1}),
		fluidui.NewTypography("标题二 Heading2", fluidui.TypographyProps{Style: fluidui.Heading2}),
		fluidui.NewTypography("标题三 Heading3", fluidui.TypographyProps{Style: fluidui.Heading3}),
		fluidui.NewTypography("引导段落 Lead：一段稍微放大、用于开篇的文字。", fluidui.TypographyProps{Style: fluidui.Lead}),
		fluidui.NewTypography("正文段落 Paragraph：文字会在分配到的宽度内自动换行，并参与 Flex 布局的高度计算。", fluidui.TypographyProps{Style: fluidui.Paragraph}),
		fluidui.NewTypography("引用 Blockquote：好的界面应当让状态只有一个可信来源。", fluidui.TypographyProps{Style: fluidui.Blockquote}),
		row(
			fluidui.NewTypography("InlineCode", fluidui.TypographyProps{Style: fluidui.InlineCode}),
			fluidui.NewTypography("SmallText 小号说明文字", fluidui.TypographyProps{Style: fluidui.SmallText}),
			fluidui.NewTypography("MutedText 弱化文字", fluidui.TypographyProps{Style: fluidui.MutedText}),
		),
	).ID(lookTypographyID).Basis(fluidui.Px(640))

	themeCard := card("明暗主题与皮肤", "侧边栏底部的“深色模式”开关控制整个窗口的明暗主题。",
		fluidui.Text("控件使用 ColorCard、ColorBorder、ColorPrimary 等主题令牌，切换主题时自动重绘。").FontSize(13).Muted(),
		fluidui.Text("除 Borealis 外，FluidUI 还带有 Australis 皮肤，创建窗口时用 window.Skin(skins.Australis) 选择。").FontSize(13).Muted(),
		fluidui.Text("动效、圆角与阴影同样来自主题，无需为明暗模式各写一套界面。").FontSize(13).Muted(),
		fluidui.FlexRow(
			fluidui.NewBadge("Borealis", fluidui.Default),
			fluidui.NewBadge("Australis", fluidui.Secondary),
			fluidui.NewBadge("Light / Dark", fluidui.Outline),
		).Gap(8).Wrap(),
	).ID(lookThemeCardID)

	return page(pageLook, "主题与外观",
		"颜色、渐变、圆角、阴影与排版：让界面保持统一的，是可组合的 Surface 与 Theme 令牌。",
		grid(paletteCard, gradientCard, surfaceCard, themeCard, typographyCard),
	)
}
