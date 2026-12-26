package main

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

// statePage shows properties and computed values, long-running jobs, toasts,
// failed actions, dialogs, alert dialogs and a sheet.
func (d *demo) statePage() fluidui.Element {
	count := fluidui.NewProperty(0)
	countText := fluidui.Computed(count, func(n int) string { return fmt.Sprintf("%d", n) })
	parity := fluidui.Computed(count, func(n int) string {
		if n%2 == 0 {
			return fmt.Sprintf("%d 是偶数", n)
		}
		return fmt.Sprintf("%d 是奇数", n)
	})

	counterCard := card("属性 Property 与计算 Computed", "count 是线程安全的可观察值；Update 原子地读取并写回，不需要加锁。",
		fluidui.FlexRow(
			fluidui.Text("").ID(counterValueID).BindText(countText).FontSize(48).Weight(700),
			fluidui.FlexColumn(
				row(
					fluidui.Button("+1").ID(counterIncID).OnClick(func() {
						count.Update(func(n int) int { return n + 1 })
					}),
					fluidui.Button("-1").ID(counterDecID).Variant(fluidui.Outline).OnClick(func() {
						count.Update(func(n int) int { return n - 1 })
					}),
					fluidui.Button("重置").ID(counterResetID).Variant(fluidui.Ghost).OnClick(func() { count.Set(0) }),
				),
				fluidui.Text("").ID(counterParityID).BindText(parity).FontSize(13).Muted(),
			).Gap(8),
		).Gap(20).Align(fluidui.AlignCenter).Wrap(),
	)

	// A job gives long work a context and a progress value. Cancel runs on the
	// UI thread, not the action queue, so it can stop the work it belongs to.
	job := fluidui.NewJob()
	notRunning := fluidui.Computed(job.Running, func(running bool) bool { return !running })
	jobStatus := fluidui.Computed2(job.Running, job.Progress, func(running bool, p float64) string {
		switch {
		case running:
			return fmt.Sprintf("正在导出… %.0f%%", p*100)
		case p >= 1:
			return "导出完成"
		default:
			return "尚未开始"
		}
	})
	exportWork := func(ctx context.Context, progress func(float64)) error {
		const steps = 40
		for i := 1; i <= steps; i++ {
			select {
			case <-ctx.Done():
				return ctx.Err()
			default:
			}
			time.Sleep(70 * time.Millisecond)
			progress(float64(i) / steps)
		}
		return nil
	}
	jobCard := card("后台任务 Job 与进度", "Job.Run 在后台报告进度；取消时返回 ctx.Err()，不弹出错误提示。",
		fluidui.NewProgress(0).ID(jobProgressID).BindNumber(job.Progress).Fluid(),
		fluidui.FlexRow(
			fluidui.Text("").ID(jobStatusID).BindText(jobStatus).FontSize(13).Muted().Grow(1),
			fluidui.NewButton("开始导出", fluidui.ButtonProps{
				Icons: fluidui.IconSlots{Leading: lucide.Download},
			}).ID(jobStartID).Do(job.Run(exportWork)).BindEnabled(notRunning),
			fluidui.Button("取消").ID(jobCancelID).Variant(fluidui.Outline).OnClick(job.Cancel).
				BindEnabled(job.Running),
		).Gap(10).Align(fluidui.AlignCenter),
	)

	toastCard := card("动作、错误与 Toast", "动作在 UI 线程之外按顺序执行；返回的 error 会自动变成 Toast。",
		row(
			fluidui.Button("成功提示").ID(toastSuccessID).OnClick(func() {
				d.notify("保存成功", "所有更改已写入本地文件。", fluidui.Default)
			}),
			fluidui.Button("错误提示").ID(toastErrorID).Variant(fluidui.Destructive).OnClick(func() {
				d.notify("导出失败", "目标文件夹不可写，请更换位置后重试。", fluidui.Destructive)
			}),
			fluidui.Button("带操作的提示").ID(toastActionID).Variant(fluidui.Outline).OnClick(func() {
				if d.toasts == nil {
					return
				}
				_, _ = d.toasts.Add(fluidui.ToastOptions{
					Title:       "已删除草稿",
					Description: "草稿已移入回收站，计数也已归零。",
					ActionLabel: "撤销",
					OnAction:    func() { count.Set(0) },
				})
			}),
		),
		fluidui.Button("运行会失败的动作").ID(failActionID).Variant(fluidui.Outline).Do(func() error {
			time.Sleep(350 * time.Millisecond)
			return errors.New("网络不可用，请稍后重试（演示错误）")
		}),
	)

	displayName := fluidui.NewProperty("FluidUI 用户")
	applied := fluidui.NewProperty("尚未修改显示名称。")
	dialogCard := card("对话框、确认框与侧边面板", "对话框保持挂载：关闭再打开，里面输入的内容仍然在。",
		row(
			fluidui.Button("打开对话框").ID(dialogOpenID).Trigger(dialogID),
			fluidui.Button("删除项目…").ID(alertOpenID).Variant(fluidui.Destructive).Trigger(alertID),
			fluidui.Button("打开侧边面板").ID(sheetOpenID).Variant(fluidui.Outline).Trigger(sheetID),
		),
		fluidui.Text("").ID(stateAppliedID).BindText(applied).FontSize(13).Muted(),
		fluidui.NewDialog(fluidui.DialogProps{
			Title:       "编辑显示名称",
			Description: "修改后点击保存，会同步到卡片里的提示文本。",
		},
			fluidui.NewField(fluidui.FieldProps{Label: "显示名称"},
				fluidui.Input().ID(dialogInputID).BindValue(displayName).Fluid()),
			fluidui.FlexRow(
				fluidui.Button("取消").ID(dialogCancelID).Variant(fluidui.Outline).CloseTarget(dialogID),
				fluidui.Button("保存").ID(dialogSaveID).CloseTarget(dialogID).OnClick(func() {
					name := strings.TrimSpace(displayName.Get())
					if name == "" {
						applied.Set("显示名称不能为空。")
						return
					}
					applied.Set("已更新显示名称为：" + name)
				}),
			).Gap(8).Justify(fluidui.JustifyEnd).Fluid(),
		).ID(dialogID),
		fluidui.AlertDialog(
			fluidui.FlexRow(
				fluidui.Button("取消").ID(alertCancelID).Variant(fluidui.Outline).CloseTarget(alertID),
				fluidui.Button("确认删除").ID(alertConfirmID).Variant(fluidui.Destructive).CloseTarget(alertID).OnClick(func() {
					d.notify("已删除", "项目已移入回收站。", fluidui.Default)
				}),
			).Gap(8).Justify(fluidui.JustifyEnd).Fluid(),
		).ID(alertID).Title("确认删除这个项目？").Description("删除之后无法恢复，请确认。").
			CancelID(alertCancelID),
		fluidui.NewSheet(fluidui.SheetProps{
			Title:       "筛选条件",
			Description: "侧边面板同样保持挂载，可以放任意控件。",
		},
			fluidui.FlexColumn(
				fluidui.Text("状态").FontSize(13).Weight(600),
				fluidui.NewRadioGroup(fluidui.RadioGroupProps{
					Options: []fluidui.Choice{
						{Value: "all", Text: "全部"},
						{Value: "active", Text: "进行中"},
						{Value: "done", Text: "已完成"},
					},
					Value: "all",
				}),
			).Gap(10).Padding(4),
			fluidui.Button("应用筛选").ID(sheetApplyID).CloseTarget(sheetID).OnClick(func() {
				d.notify("筛选已应用", "列表会按所选条件刷新。", fluidui.Default)
			}),
		).ID(sheetID),
	).ID(dialogCardID)

	return page(pageState, "状态与任务",
		"Property、Job、Toast 与对话框：交互状态由 Go 驱动，耗时的活放到后台按顺序执行。",
		grid(counterCard, jobCard, toastCard, dialogCard),
	)
}
