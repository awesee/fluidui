package main

import (
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/animations"
)

// motionPage plays named presets, enters and leaves, component transitions
// and per-grapheme text motion. Everything here respects the reduced-motion
// switch in the sidebar: with it on, each animation jumps to its end state.
func (d *demo) motionPage() fluidui.Element {
	status := fluidui.NewProperty("点击按钮播放动画；状态与错误会显示在这里。")
	report := func(err error) {
		if err != nil {
			status.Set(err.Error())
		}
	}

	playPreset := func(name string) {
		if d.screen == nil {
			return
		}
		spec, ok := fluidui.AnimationPreset(name)
		if !ok {
			status.Set("未知的动画预设：" + name)
			return
		}
		if err := d.screen.Animate(motionPresetTileID, spec); err != nil {
			report(err)
			return
		}
		status.Set("正在播放预设：" + name)
	}

	presetButtons := fluidui.FlexRow().ID(motionPresetButtonsID).Gap(8).Wrap()
	for _, name := range []string{"bounce", "rubberBand", "tada", "wobble", "heartBeat", "backInLeft"} {
		preset := name
		presetButtons = presetButtons.WithChildren(
			fluidui.Button(preset).ID("preset-" + preset).Variant(fluidui.Outline).OnClick(func() { playPreset(preset) }),
		)
	}
	presetNames := fluidui.AnimationPresetNames()
	presetOptions := make([]fluidui.SelectOption, 0, len(presetNames))
	for _, name := range presetNames {
		presetOptions = append(presetOptions, fluidui.SelectOption{Value: name, Label: name})
	}
	presetCard := card("入场预设 Animation presets", "97 个命名动画，可作用于任何已在屏幕上的控件。",
		fluidui.FlexRow(
			colorTile(motionPresetTileID, "预设 Preset", fluidui.LinearFill(135, fluidui.ColorPrimary, indigo), 190, 100).
				WithAnimationPreset("fadeInUp"),
		).ID(motionPresetStageID).Gap(12).Height(fluidui.Px(132)).Align(fluidui.AlignCenter),
		presetButtons,
		fluidui.Select().ID(motionPresetSelectID).Options(presetOptions).Placeholder("全部 97 个预设…").
			Width(fluidui.Px(240)).OnChange(playPreset),
	)

	shown := fluidui.NewProperty(true)
	presenceMotion := &fluidui.MotionSpec{
		Initial:    animations.NewProps().WithOpacity(0).WithY(20).WithScale(.92),
		Animate:    animations.NewProps().WithOpacity(1),
		Exit:       animations.NewProps().WithOpacity(0).WithX(60).WithScale(.8),
		Transition: animations.TweenTransition(.35, animations.EaseOut),
	}
	hoverMotion := &fluidui.MotionSpec{
		Animate:    animations.NewProps().WithScale(1),
		WhileHover: animations.NewProps().WithScale(1.06),
		WhileTap:   animations.NewProps().WithScale(.94),
		Transition: animations.TweenTransition(.14, animations.EaseOut),
	}
	presenceCard := card("进入与离开 Enter & exit", "显示与隐藏播放进入、离开动画；悬停和按住时叠加缩放。",
		fluidui.FlexRow(
			colorTile(motionPresenceTileID, "BindVisible", fluidui.LinearFill(135, teal, cyan), 190, 100).
				WithMotion(presenceMotion).BindVisible(shown),
			colorTile(motionHoverTileID, "悬停或按住", fluidui.LinearFill(135, rose, amber), 190, 100).
				WithMotion(hoverMotion),
		).Gap(12).Height(fluidui.Px(124)),
		fluidui.Button("显示 / 隐藏").ID(motionPresenceToggleID).Variant(fluidui.Outline).
			OnClick(func() { shown.Set(!shown.Get()) }),
	)

	effectShown := fluidui.NewProperty(true)
	timing := fluidui.Transition{Duration: .6, Easing: fluidui.EaseInOut}
	effectTile := colorTile(motionEffectTileID, "组件过渡", fluidui.LinearFill(135, fluidui.ColorPrimary, violet), 280, 110).
		WithComponentTransition(fluidui.ComponentTransitionSpec{Effect: fluidui.TransitionFade, Timing: timing}).
		BindVisible(effectShown)
	applyEffect := func(effect fluidui.TransitionEffect) {
		if d.screen == nil {
			return
		}
		spec := fluidui.ComponentTransitionSpec{Effect: effect, Timing: timing}
		if err := d.screen.ConfigureComponentTransition(motionEffectTileID, spec); err != nil {
			report(err)
			return
		}
		effectShown.Set(!effectShown.Get())
		status.Set("播放组件过渡：" + string(effect))
	}
	effectButtons := fluidui.FlexRow().ID(motionEffectButtonsID).Gap(8).Wrap()
	for _, item := range []fluidui.TransitionEffect{
		fluidui.TransitionFade, fluidui.TransitionSlide, fluidui.TransitionScale, fluidui.TransitionBlur,
		fluidui.TransitionWipe, fluidui.TransitionIris, fluidui.TransitionDissolve, fluidui.TransitionPixelate,
		fluidui.TransitionRipple,
	} {
		effect := item
		effectButtons = effectButtons.WithChildren(
			fluidui.Button(string(effect)).ID("effect-" + string(effect)).Variant(fluidui.Outline).
				OnClick(func() { applyEffect(effect) }),
		)
	}
	effectCard := card("组件过渡 Component transitions", "对子树的像素做过渡，布局位置不变。点击任意效果隐藏或恢复色块。",
		fluidui.FlexRow(effectTile).ID("motion-effect-stage").Height(fluidui.Px(140)).Align(fluidui.AlignCenter),
		effectButtons,
	)

	textCard := card("文字逐个入场 Text motion", "按字素拆分文本，依次错开入场；ReplayMotion 可以重播。",
		fluidui.Text("FluidUI, natively.").ID(motionTextID).FontSize(34).Weight(700).WithMotion(&fluidui.MotionSpec{
			Animate: animations.NewProps(),
			Text: &fluidui.TextMotion{
				Split:      animations.SplitGraphemes,
				From:       animations.NewProps().WithOpacity(0).WithY(26).WithRotate(-8),
				To:         animations.NewProps(),
				Transition: animations.TweenTransition(.5, animations.EaseOut),
				Stagger:    .035,
			},
		}),
		fluidui.Button("重播 Replay").ID(motionReplayID).Variant(fluidui.Outline).OnClick(func() {
			if d.screen == nil {
				return
			}
			report(d.screen.ReplayMotion(motionTextID))
			status.Set("已重播文字入场动画。")
		}),
	)

	return page(pageMotion, "动效与过渡",
		"预设、进入与离开、组件过渡和文字动画，全部声明在 Go 里；开启“减少动态效果”后都会直接落到终点。",
		grid(presetCard, presenceCard, effectCard, textCard),
		fluidui.Text("").ID(motionStatusID).BindText(status).FontSize(13).Muted(),
	)
}
