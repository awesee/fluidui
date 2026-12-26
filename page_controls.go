package main

import (
	"fmt"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

// controlsPage shows buttons, inputs, selectors, sliders, progress, tabs and
// feedback widgets, every one of them live.
func (d *demo) controlsPage() fluidui.Element {
	lastAction := fluidui.NewProperty("还没有点击任何按钮。")
	note := func(name string) func() {
		return func() { lastAction.Set("点击了：" + name) }
	}

	buttonCard := card("按钮 Button", "六种变体、图标、仅图标与禁用状态，均由 GPU 绘制。",
		row(
			fluidui.Button("主要操作").ID(btnPrimaryID).OnClick(note("主要操作")),
			fluidui.Button("次要操作").Variant(fluidui.Secondary).OnClick(note("次要操作")),
			fluidui.Button("描边按钮").Variant(fluidui.Outline).OnClick(note("描边按钮")),
			fluidui.Button("危险操作").Variant(fluidui.Destructive).OnClick(note("危险操作")),
			fluidui.Button("幽灵按钮").Variant(fluidui.Ghost).OnClick(note("幽灵按钮")),
			fluidui.Button("链接按钮").Variant(fluidui.Link).OnClick(note("链接按钮")),
		),
		row(
			fluidui.NewButton("保存", fluidui.ButtonProps{
				Icons:   fluidui.IconSlots{Leading: lucide.Save},
				OnClick: note("保存"),
			}).ID(btnSaveID),
			fluidui.NewButton("通知", fluidui.ButtonProps{
				Variant:  fluidui.Outline,
				Icons:    fluidui.IconSlots{Leading: lucide.Bell},
				IconOnly: true,
				OnClick:  note("通知"),
			}).ID(btnBellID).WithTooltip("查看通知"),
			fluidui.Button("不可用").Disabled(),
		),
		fluidui.Text("").ID(controlsLastID).BindText(lastAction).FontSize(13).Muted(),
	)

	name := fluidui.NewProperty("")
	bio := fluidui.NewProperty("")
	greeting := fluidui.Computed(name, func(n string) string {
		if n == "" {
			return "你好，陌生人！在下面输入名字试试。"
		}
		return "你好，" + n + "！输入已实时同步到 Go 属性。"
	})
	inputCard := card("输入 Input & Textarea", "双向绑定 Property：输入即写入 Go，修改属性也会更新控件。",
		fluidui.NewField(fluidui.FieldProps{Label: "姓名"},
			fluidui.Input().ID(controlsNameID).Placeholder("请输入姓名").BindValue(name)),
		fluidui.NewField(fluidui.FieldProps{Label: "个人简介"},
			fluidui.Textarea().ID(controlsBioID).Placeholder("写点自我介绍…").BindValue(bio).Height(fluidui.Px(84))),
		fluidui.Text("").ID(controlsGreetingID).BindText(greeting).FontSize(14).Weight(600),
	)

	plan := fluidui.NewProperty("pro")
	planText := fluidui.Computed(plan, func(v string) string {
		switch v {
		case "free":
			return "当前方案：免费版"
		case "pro":
			return "当前方案：专业版"
		case "team":
			return "当前方案：团队版"
		}
		return "当前方案：未选择"
	})
	pickerCard := card("选择控件 Select / Checkbox / Switch / Toggle / Radio", "每个选择都会写回 Go 属性或回调。",
		fluidui.NewField(fluidui.FieldProps{Label: "所在城市"},
			fluidui.Select().ID(controlsCityID).Value("shanghai").Fluid().Options([]fluidui.SelectOption{
				{Value: "beijing", Label: "北京"},
				{Value: "shanghai", Label: "上海"},
				{Value: "shenzhen", Label: "深圳"},
				{Value: "hangzhou", Label: "杭州"},
				{Value: "chengdu", Label: "成都"},
			})),
		row(
			fluidui.Checkbox().ID(controlsNotifyID).Checked(true),
			fluidui.Text("接收产品更新"),
		),
		row(
			fluidui.Switch().ID(controlsAutosaveID).Checked(true),
			fluidui.Text("自动保存更改"),
		),
		row(
			fluidui.Toggle("实时预览").ID(controlsLiveID).Pressed(true),
			smallText("Toggle 是带按下状态的按钮"),
		),
		fluidui.NewRadioGroup(fluidui.RadioGroupProps{
			Options: []fluidui.Choice{
				{Value: "free", Text: "免费版"},
				{Value: "pro", Text: "专业版"},
				{Value: "team", Text: "团队版"},
			},
			Value:    "pro",
			OnChange: func(v string) { plan.Set(v) },
		}).ID(controlsPlanID),
		fluidui.Text("").ID(controlsPlanTextID).BindText(planText).FontSize(13).Muted(),
	)

	volume := fluidui.NewProperty(60.0)
	volumeFraction := fluidui.Computed(volume, func(v float64) float64 { return v / 100 })
	percentText := fluidui.Computed(volume, func(v float64) string { return fmt.Sprintf("音量 %d%%", int(v)) })
	density := fluidui.NewProperty("标准")
	densityText := fluidui.Computed(density, func(v string) string { return "当前密度：" + v })
	rangeCard := card("滑块、进度与分段选择", "Slider 与 Progress 跟随同一个属性，ToggleGroup 选择密度。",
		fluidui.Text("").ID(controlsPercentID).BindText(percentText).FontSize(13).Muted(),
		fluidui.Slider().ID(controlsSliderID).Range(0, 100).Step(1).Position(60).Fluid().
			OnChange(func(v float64) { volume.Set(v) }),
		fluidui.NewProgress(0.6).ID(controlsProgressID).BindNumber(volumeFraction).Fluid(),
		fluidui.NewToggleGroup(fluidui.ToggleGroupProps{
			Options: []fluidui.Choice{
				{Value: "compact", Text: "紧凑"},
				{Value: "normal", Text: "标准"},
				{Value: "relaxed", Text: "宽松"},
			},
			Values: []string{"normal"},
			OnChange: func(values []string) {
				if len(values) > 0 {
					labels := map[string]string{"compact": "紧凑", "normal": "标准", "relaxed": "宽松"}
					density.Set(labels[values[0]])
				}
			},
		}).ID(controlsDensityID),
		fluidui.Text("").ID(controlsDensityTextID).BindText(densityText).FontSize(13).Muted(),
	)

	tabsCard := card("标签页 Tabs", "每个面板保持挂载：切换之后，里面的内容与状态都还在。",
		fluidui.NewTabs(fluidui.TabsProps{
			Items: []fluidui.TabItem{
				{Value: "explain", Text: "说明", Children: []fluidui.Element{
					fluidui.Text("Tabs 保留每个面板的控件实例，来回切换不会丢失输入或选择。").FontSize(13),
				}},
				{Value: "shortcut", Text: "快捷键", Children: []fluidui.Element{
					row(fluidui.NewKbd("Ctrl"), fluidui.Text("+"), fluidui.NewKbd("K"), smallText("呼出命令面板")),
					row(fluidui.NewKbd("Esc"), smallText("关闭对话框与弹出层")),
				}},
				{Value: "badges", Text: "状态徽章", Children: []fluidui.Element{
					row(
						fluidui.NewBadge("新功能", fluidui.Default),
						fluidui.NewBadge("Beta", fluidui.Secondary),
						fluidui.NewBadge("已归档", fluidui.Outline),
						fluidui.NewBadge("已删除", fluidui.Destructive),
					),
				}},
			},
		}).ID(controlsTabsID),
	)

	feedbackCard := card("提示与状态", "Alert、Spinner、骨架屏与头像组。",
		fluidui.NewAlert("小提示", fluidui.AlertProps{
			Description: "Alert 的颜色与边框会自动适配当前明暗主题。",
			Variant:     fluidui.Default,
		}),
		row(
			fluidui.NewSpinner(),
			fluidui.Text("正在加载数据…").FontSize(13).Muted(),
			fluidui.NewSkeleton().Width(fluidui.Px(90)).Height(fluidui.Px(12)),
		),
		fluidui.NewAvatarGroup(fluidui.AvatarGroupProps{Label: "团队成员", Size: 36, Max: 5},
			fluidui.AvatarMember{Name: "王硕", Fallback: "王"},
			fluidui.AvatarMember{Name: "Ada", Fallback: "A"},
			fluidui.AvatarMember{Name: "Lin", Fallback: "L"},
			fluidui.AvatarMember{Name: "Mateo", Fallback: "M"},
			fluidui.AvatarMember{Name: "Priya", Fallback: "P"},
			fluidui.AvatarMember{Name: "Chen", Fallback: "C"},
		).ID(controlsAvatarsID),
	)

	return page(pageControls, "基础控件",
		"按钮、输入框、选择器、滑块、标签页与反馈组件，全部由 FluidUI 原生绘制并保持实时状态。",
		grid(buttonCard, inputCard, pickerCard, rangeCard, tabsCard, feedbackCard),
	)
}
