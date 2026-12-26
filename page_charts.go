package main

import (
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// chartCard is a card holding one native chart.
func chartCard(id, title, desc string, opts fluidui.ChartOptions) fluidui.Element {
	return fluidui.NewCard(fluidui.CardProps{Title: title, Description: desc},
		fluidui.NewChart(fluidui.ChartProps{Options: opts}).ID(id).Fluid().Height(fluidui.Px(240)),
	).Grow(1).Basis(fluidui.Px(360)).MinWidth(fluidui.Px(300))
}

// chartsPage shows a bar, a donut and an area chart, drawn natively by FluidUI.
func (d *demo) chartsPage() fluidui.Element {
	bar := chartCard(chartBarID, "月度销售额", "柱状图 ChartBar：单序列、隐藏图例。", fluidui.ChartOptions{
		Type:       fluidui.ChartBar,
		Labels:     []string{"1月", "2月", "3月", "4月", "5月", "6月", "7月", "8月"},
		Series:     []fluidui.ChartSeries{{Key: "sales", Label: "销售额（万元）", Values: []float64{32, 45, 38, 52, 61, 58, 72, 68}}},
		HideLegend: true,
	})

	donut := chartCard(chartDonutID, "访问来源", "环形图 ChartDonut：单序列非负值，适合展示占比。", fluidui.ChartOptions{
		Type:     fluidui.ChartDonut,
		Labels:   []string{"直接访问", "搜索引擎", "邮件", "社交媒体"},
		Series:   []fluidui.ChartSeries{{Key: "visits", Label: "访问量", Values: []float64{563, 460, 267, 193}}},
		HideAxes: true,
	})

	area := chartCard(chartAreaID, "今年与去年", "面积图 ChartArea：多序列、自动图例，点击数据点可选中。", fluidui.ChartOptions{
		Type:   fluidui.ChartArea,
		Labels: []string{"1月", "2月", "3月", "4月", "5月", "6月"},
		Series: []fluidui.ChartSeries{
			{Key: "this", Label: "今年", Values: []float64{32, 45, 38, 52, 61, 58}},
			{Key: "last", Label: "去年", Values: []float64{28, 34, 41, 44, 50, 49}},
		},
	})

	return page(pageCharts, "数据图表",
		"FluidUI 内置原生图表：折线、面积、柱状、饼图、环形图、径向图与矩形树图。",
		grid(bar, donut, area),
	)
}
