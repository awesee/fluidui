package main

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

const roleDefault = "developer"

// signup is the value the form edits. FormOf submits a copy of it off the UI
// thread, once every Required field is filled in.
type signup struct {
	Name  string
	Email string
	Role  string
	Bio   string
	Agree bool
}

func roleLabel(value string) string {
	switch value {
	case "developer":
		return "开发者"
	case "designer":
		return "设计师"
	case "manager":
		return "产品经理"
	}
	return "未选择"
}

func orDash(value string) string {
	if strings.TrimSpace(value) == "" {
		return "（未填写）"
	}
	return value
}

// previewRow is a muted label beside a bound value.
func previewRow(label string, value fluidui.Ref[string]) fluidui.Element {
	return fluidui.FlexRow(
		fluidui.Text(label).FontSize(13).Muted().Width(fluidui.Px(56)).NoShrink(),
		fluidui.Text("").BindText(value).FontSize(13).Weight(600).Grow(1),
	).Gap(8).Align(fluidui.AlignStart)
}

// formsPage is a validated registration form beside a live view of the struct
// it edits.
func (d *demo) formsPage() fluidui.Element {
	current := fluidui.NewProperty(signup{Role: roleDefault})
	lastSaved := fluidui.NewProperty("尚未提交")
	savedCount := fluidui.NewProperty(0)
	savedText := fluidui.Computed(savedCount, func(n int) string { return fmt.Sprintf("已成功提交 %d 次", n) })

	name := fluidui.FieldOf(current, func(s *signup) *string { return &s.Name })
	email := fluidui.FieldOf(current, func(s *signup) *string { return &s.Email })
	role := fluidui.FieldOf(current, func(s *signup) *string { return &s.Role })
	bio := fluidui.FieldOf(current, func(s *signup) *string { return &s.Bio })
	agree := fluidui.FieldOf(current, func(s *signup) *bool { return &s.Agree })

	// save runs on the action queue, off the UI thread. Returning a
	// *fluidui.FieldError puts the message on that field; any other error
	// becomes a toast.
	save := func(s signup) error {
		time.Sleep(450 * time.Millisecond) // stand in for a network round trip
		if !strings.Contains(s.Email, "@") || strings.HasPrefix(s.Email, "@") || strings.HasSuffix(s.Email, "@") {
			return &fluidui.FieldError{Field: formEmailInputID, Message: "请输入有效的邮箱地址，例如 ada@example.com"}
		}
		if !s.Agree {
			return errors.New("请先勾选“我已阅读并同意服务条款”")
		}
		savedCount.Update(func(n int) int { return n + 1 })
		lastSaved.Set("已保存：" + s.Name + " · " + s.Email + " · " + roleLabel(s.Role))
		return nil
	}

	form := fluidui.FormOf(current, save,
		fluidui.Field(fluidui.Input().ID(formNameInputID).Placeholder("例如：王小明").BindValue(name)).
			Label("姓名").Required(),
		fluidui.Field(fluidui.Input().ID(formEmailInputID).Placeholder("name@example.com").BindValue(email)).
			Label("邮箱").Required(),
		fluidui.Field(fluidui.Select().ID(formRoleSelectID).BindValue(role).Fluid().Options([]fluidui.SelectOption{
			{Value: "developer", Label: "开发者"},
			{Value: "designer", Label: "设计师"},
			{Value: "manager", Label: "产品经理"},
		})).Label("角色"),
		fluidui.Field(fluidui.Textarea().ID(formBioInputID).Placeholder("一句话介绍自己（选填）").
			BindValue(bio).Height(fluidui.Px(76))).Label("简介"),
		fluidui.FlexRow(
			fluidui.Checkbox().ID(formAgreeCheckID).BindChecked(agree),
			fluidui.Text("我已阅读并同意服务条款"),
		).Gap(8).Align(fluidui.AlignCenter),
		fluidui.FlexRow(
			fluidui.Button("重置").ID(formResetID).Variant(fluidui.Outline).OnClick(func() {
				current.Set(signup{Role: roleDefault})
			}),
			fluidui.Button("提交注册").ID(formSubmitID),
		).Gap(10).Wrap(),
	).ID(formID)

	formCard := card("注册表单", "带 * 的字段必填；提交函数运行在 UI 线程之外，期间提交按钮保持按住。", form).
		Basis(fluidui.Px(420))

	previewName := fluidui.Computed(current, func(s signup) string { return orDash(s.Name) })
	previewEmail := fluidui.Computed(current, func(s signup) string { return orDash(s.Email) })
	previewRole := fluidui.Computed(current, func(s signup) string { return roleLabel(s.Role) })
	previewBio := fluidui.Computed(current, func(s signup) string { return orDash(s.Bio) })
	previewAgree := fluidui.Computed(current, func(s signup) string {
		if s.Agree {
			return "已同意"
		}
		return "未同意"
	})

	previewCard := card("实时数据", "表单绑定的是同一个 Property，填写时这里同步变化。",
		previewRow("姓名", previewName),
		previewRow("邮箱", previewEmail),
		previewRow("角色", previewRole),
		previewRow("简介", previewBio),
		previewRow("条款", previewAgree),
		fluidui.NewSeparator(),
		fluidui.Text("").ID(formSavedCountID).BindText(savedText).FontSize(13).Muted(),
		fluidui.Text("").ID(formStatusID).BindText(lastSaved).FontSize(13).Weight(600),
	).ID(formPreviewID).Basis(fluidui.Px(280))

	notesCard := card("校验规则", "FormOf 负责组织字段、收集错误并把校验结果送回界面。",
		fluidui.Text("• Required 字段为空时，提示出现在字段下方，焦点移到第一个不合格的字段。").FontSize(13).Muted(),
		fluidui.Text("• 提交函数返回 *fluidui.FieldError，可以把错误显示在指定字段下面。").FontSize(13).Muted(),
		fluidui.Text("• 返回普通 error 时会以 Toast 提示；无论哪种失败，表单内容都不会丢失。").FontSize(13).Muted(),
		fluidui.Text("• 校验通过后，整个 signup 结构体被交给提交函数，界面线程不会被阻塞。").FontSize(13).Muted(),
	).ID(formNotesID).Basis(fluidui.Px(280))

	return page(pageForms, "表单校验",
		"FormOf 把结构体、字段绑定与校验连在一起：点提交、看错误、再修正。",
		grid(formCard, previewCard, notesCard),
	)
}
