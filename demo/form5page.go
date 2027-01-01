package main

import (
	"fmt"
	"strings"

	"github.com/twgh/xcgui/widget"
	"github.com/twgh/xui"
	ui "github.com/twgh/xui/components"
)

// ===== 页 9: 表单5(单选组 / 复选框三态与校验) =====

func buildForm5Page(body *widget.LayoutEle) {
	r := row(body.Handle, 0, gap)
	colL := xui.VStack(r.Handle, 1, gap)
	colR := xui.VStack(r.Handle, 1, gap)

	// ---- 左列: 单选组 ----
	_, vGrp := autoCard(colL.Handle, 10)
	xui.ItemFill(ui.NewCardTitle(0, 0, 0, "单选组(RadioGroup)", vGrp.Handle))
	xui.ItemFill(ui.NewCardDescription(0, 0, 0,
		"组值 + 跨层互斥; ↑↓/←→/Home/End 移动并选中(循环), 空格选中当前项", vGrp.Handle))

	xui.ItemFill(hint(vGrp.Handle, "默认(含一条 Field 说明项, Attach 跨层入组)"))
	grp := ui.NewRadioGroup(vGrp.Handle, ui.WithRadioGroupValue("mentions"))
	xui.ItemFill(grp)
	grp.AddItem("all", "所有消息")
	grp.AddItem("mentions", "仅提及")
	grp.AddItem("off", "关闭")
	grpState := ui.NewLabel(0, 0, 0, 0, "选中: mentions", vGrp.Handle).SetMuted()
	xui.ItemFill(grpState)
	grp.OnChange(func(v string) { grpState.SetText("选中: " + v).Redraw() })

	// 条目放在 Field 子容器里时不在组容器直下, xcgui 的"同父容器互斥"管不到;
	// Attach 把它接入组语义(互斥/方向键/变更回调仍然生效)。
	fCustom := ui.NewField(0, 0, 0, 0, grp.Handle)
	xui.ItemFill(fCustom)
	rCustom := ui.NewRadio(0, 0, 0, 0, "自定义(带说明)", fCustom.Handle)
	xui.ItemFill(rCustom)
	fCustom.Description("条目放在 Field 子容器里, 仍参与组互斥与键盘导航。")
	grp.Attach(rCustom, "custom")

	xui.ItemFill(hint(vGrp.Handle, "横向排列(WithRadioGroupHorizontal, 条目宽按文字量固定)"))
	grpH := ui.NewRadioGroup(vGrp.Handle, ui.WithRadioGroupHorizontal(), ui.WithRadioGroupValue("m"))
	xui.ItemFill(grpH)
	grpH.AddItem("s", "小")
	grpH.AddItem("m", "中")
	grpH.AddItem("l", "大")
	grpH.AddItem("xl", "特大")

	xui.ItemFill(hint(vGrp.Handle, "禁用整组"))
	grpDis := ui.NewRadioGroup(vGrp.Handle, ui.WithRadioGroupDisabled(), ui.WithRadioGroupValue("a"))
	xui.ItemFill(grpDis)
	grpDis.AddItem("a", "选项 A")
	grpDis.AddItem("b", "选项 B")

	xui.ItemFill(hint(vGrp.Handle, "整组只读 / 否决换选(未保存内容禁止切换)"))
	grpRO := ui.NewRadioGroup(vGrp.Handle, ui.WithRadioGroupValue("a"), ui.WithRadioGroupReadOnly())
	xui.ItemFill(grpRO)
	grpRO.AddItem("a", "只读 A(点 B 不会换)")
	grpRO.AddItem("b", "只读 B")
	grpVeto := ui.NewRadioGroup(vGrp.Handle, ui.WithRadioGroupValue("keep"))
	xui.ItemFill(grpVeto)
	grpVeto.AddItem("keep", "保持此项(换选被否决)")
	grpVeto.AddItem("other", "换不过去")
	grpVeto.OnValueChangeVeto(func(v string) bool { return v == "keep" })

	xui.ItemFill(hint(vGrp.Handle, "校验失败(aria-invalid 常驻红环, 可切换)"))
	grpInv := ui.NewRadioGroup(vGrp.Handle, ui.WithRadioGroupInvalid())
	xui.ItemFill(grpInv)
	grpInv.AddItem("x", "选项 X")
	grpInv.AddItem("y", "选项 Y")
	grpInvBtn := ui.NewButton(0, 0, 0, 0, "切换校验状态", vGrp.Handle,
		ui.WithVariant(ui.ButtonOutline), ui.WithSize(ui.ButtonSizeSm))
	xui.ItemWidth(grpInvBtn, 120)
	grpInvBtn.AddEvent_BnClick(func(hEle int, pbHandled *bool) int {
		grpInv.SetInvalid(!grpInv.Invalid())
		return 0
	})

	xui.ItemFill(hint(vGrp.Handle, "批量 options(WithRadioGroupItems, 含禁用项)"))
	grpItems := ui.NewRadioGroup(vGrp.Handle,
		ui.WithRadioGroupItems(
			ui.RadioItem{Value: "apple", Text: "苹果"},
			ui.RadioItem{Value: "pear"}, // Text 空回落 Value
			ui.RadioItem{Value: "orange", Text: "橙子(禁用)", Disabled: true},
		),
		ui.WithRadioGroupValue("apple"),
	)
	xui.ItemFill(grpItems)

	xui.ItemFill(hint(vGrp.Handle, "按钮样式(optionType=button): 描边 / 实心 / 尺寸档 / block 等分"))
	grpBtn := ui.NewRadioGroup(vGrp.Handle,
		ui.WithRadioGroupOptionType(ui.RadioOptionTypeButton),
		ui.WithRadioGroupHorizontal(), ui.WithRadioGroupValue("b"))
	xui.ItemFill(grpBtn)
	grpBtn.AddItems(
		ui.RadioItem{Value: "a", Text: "杭州"},
		ui.RadioItem{Value: "b", Text: "上海"},
		ui.RadioItem{Value: "c", Text: "北京"},
	)
	grpBtnSolid := ui.NewRadioGroup(vGrp.Handle,
		ui.WithRadioGroupOptionType(ui.RadioOptionTypeButton),
		ui.WithRadioGroupButtonStyle(ui.RadioButtonStyleSolid),
		ui.WithRadioGroupHorizontal(), ui.WithRadioGroupValue("m"))
	xui.ItemFill(grpBtnSolid)
	grpBtnSolid.AddItems(
		ui.RadioItem{Value: "s", Text: "小"},
		ui.RadioItem{Value: "m", Text: "中"},
		ui.RadioItem{Value: "l", Text: "大"},
	)
	grpBtnSmall := ui.NewRadioGroup(vGrp.Handle,
		ui.WithRadioGroupOptionType(ui.RadioOptionTypeButton),
		ui.WithRadioGroupSize(ui.RadioButtonSizeSmall),
		ui.WithRadioGroupHorizontal(), ui.WithRadioGroupValue("2"))
	xui.ItemFill(grpBtnSmall)
	grpBtnSmall.AddItems(
		ui.RadioItem{Value: "1", Text: "大"},
		ui.RadioItem{Value: "2", Text: "中"},
		ui.RadioItem{Value: "3", Text: "小"},
	)
	grpBlock := ui.NewRadioGroup(vGrp.Handle,
		ui.WithRadioGroupBlock(), ui.WithRadioGroupHorizontal(), ui.WithRadioGroupValue("y"))
	xui.ItemFill(grpBlock)
	grpBlock.AddItems(
		ui.RadioItem{Value: "x", Text: "Block 等分 1"},
		ui.RadioItem{Value: "y", Text: "Block 等分 2"},
	)

	xui.ItemFill(hint(vGrp.Handle, "焦点回调(OnFocus / OnBlur) + Focus() / Blur()"))
	grpFocusRadio := ui.NewRadio(0, 0, 0, 0, "焦点回调(点我聚焦)", vGrp.Handle)
	xui.ItemFill(grpFocusRadio)
	grpFocusState := ui.NewLabel(0, 0, 0, 0, "焦点: 未聚焦", vGrp.Handle).SetMuted()
	xui.ItemFill(grpFocusState)
	grpFocusRadio.OnFocus(func() { grpFocusState.SetText("焦点: 已聚焦").Redraw() })
	grpFocusRadio.OnBlur(func() { grpFocusState.SetText("焦点: 已失焦").Redraw() })

	// ---- 左列: 选择卡片(整卡可点的单选) ----
	_, vChoice := autoCard(colL.Handle, 10)
	xui.ItemFill(ui.NewCardTitle(0, 0, 0, "选择卡片(RadioGroup)", vChoice.Handle))
	xui.ItemFill(ui.NewCardDescription(0, 0, 0,
		"点卡片任意位置与点指示器等价; 选中 = border-primary + bg-accent", vChoice.Handle))
	buildRadioChoiceCards(vChoice.Handle)

	// ---- 右列: Checkbox 三态 / 校验 ----
	_, vCB := autoCard(colR.Handle, 10)
	xui.ItemFill(ui.NewCardTitle(0, 0, 0, "Checkbox 三态与校验", vCB.Handle))
	xui.ItemFill(ui.NewCardDescription(0, 0, 0,
		"不确定态(indeterminate)画减号, 点击/空格落到选中; aria-invalid 红环常驻", vCB.Handle))

	xui.ItemFill(hint(vCB.Handle, "不确定态(点击后变选中)"))
	indet := ui.NewCheckbox(0, 0, 0, 0, "部分选中", vCB.Handle, ui.WithCheckboxIndeterminate())
	xui.ItemFill(indet)
	indetState := ui.NewLabel(0, 0, 0, 0, "状态: 不确定", vCB.Handle).SetMuted()
	xui.ItemFill(indetState)
	indet.OnChange(func(checked bool) {
		switch {
		case indet.Indeterminate():
			indetState.SetText("状态: 不确定")
		case checked:
			indetState.SetText("状态: 已选中")
		default:
			indetState.SetText("状态: 未选中")
		}
		indetState.Redraw()
	})

	xui.ItemFill(hint(vCB.Handle, "校验失败(可切换)"))
	invCB := ui.NewCheckbox(0, 0, 0, 0, "必选条款", vCB.Handle, ui.WithCheckboxInvalid())
	xui.ItemFill(invCB)
	cbInvBtn := ui.NewButton(0, 0, 0, 0, "切换校验状态", vCB.Handle,
		ui.WithVariant(ui.ButtonOutline), ui.WithSize(ui.ButtonSizeSm))
	xui.ItemWidth(cbInvBtn, 120)
	cbInvBtn.AddEvent_BnClick(func(hEle int, pbHandled *bool) int {
		invCB.SetInvalid(!invCB.Invalid())
		return 0
	})

	xui.ItemFill(hint(vCB.Handle, "复选组(父项全选 / 半选联动 + 组值)"))
	cbAll := ui.NewCheckbox(0, 0, 0, 0, "全选", vCB.Handle)
	xui.ItemFill(cbAll)
	cbGrp := ui.NewCheckboxGroup(vCB.Handle,
		ui.WithCheckboxGroupValues("disks", "servers"), ui.WithCheckboxGroupSpacing(8))
	xui.ItemFill(cbGrp)
	cbGrp.SetParent(cbAll)
	cbGrp.Add("disks", "硬盘")
	cbGrp.Add("external", "外置磁盘")
	cbGrp.Add("cds", "CD / DVD")
	cbGrp.Add("servers", "连接的服务器")
	cbGrpState := ui.NewLabel(0, 0, 0, 0, "选中: disks, servers", vCB.Handle).SetMuted()
	xui.ItemFill(cbGrpState)
	cbGrp.OnChange(func(values []string) {
		if len(values) == 0 {
			cbGrpState.SetText("选中: (空)")
		} else {
			cbGrpState.SetText("选中: " + strings.Join(values, ", "))
		}
		cbGrpState.Redraw()
	})

	xui.ItemFill(hint(vCB.Handle, "纯指示器热区(默认 40×32) / 只读 / 可否决"))
	hotRow := xui.HStack(vCB.Handle, 32, 16)
	ui.NewCheckbox(0, 0, 0, 0, "", hotRow.Handle, ui.WithCheckboxChecked(true))
	ui.NewCheckbox(0, 0, 0, 0, "只读(点击不切换)", hotRow.Handle,
		ui.WithCheckboxReadOnly(), ui.WithCheckboxChecked(true))
	vetoCB := ui.NewCheckbox(0, 0, 0, 0, "否决取消(试试点掉)", vCB.Handle,
		ui.WithCheckboxChecked(true))
	xui.ItemFill(vetoCB)
	vetoCB.OnCheckedChange(func(checked bool) bool { return checked }) // 取消操作一律否决

	xui.ItemFill(hint(vCB.Handle, "标签关联(<label for>): 点文字聚焦并切换"))
	labRow := xui.HStack(vCB.Handle, 24, 8)
	cbLab := ui.NewCheckbox(0, 0, 0, 0, "", labRow.Handle)
	labText := ui.NewLabel(0, 0, 0, 24, "点这段文字也能切换复选框", labRow.Handle)
	xui.ItemWidth(labText, 200)
	labText.BindToggle(cbLab.Handle, func() { cbLab.Toggle() })

	xui.ItemFill(hint(vCB.Handle, "组级禁用(父项与子项一起变淡)"))
	cbGrpDis := ui.NewCheckboxGroup(vCB.Handle,
		ui.WithCheckboxGroupDisabled(), ui.WithCheckboxGroupValues("a"))
	xui.ItemFill(cbGrpDis)
	cbGrpDis.Add("a", "选项 A")
	cbGrpDis.Add("b", "选项 B")

	xui.ItemFill(hint(vCB.Handle, "带说明的字段(整卡可点)"))
	buildCheckboxChoiceCard(vCB.Handle)

	xui.ItemFill(hint(vCB.Handle, "批量 options(WithCheckboxGroupItems, 含禁用项; 父项只按可切换子项统计三态)"))
	cbAll2 := ui.NewCheckbox(0, 0, 0, 0, "全选(跳过禁用项)", vCB.Handle)
	xui.ItemFill(cbAll2)
	cbGrp2 := ui.NewCheckboxGroup(vCB.Handle,
		ui.WithCheckboxGroupItems(
			ui.CheckboxItem{Value: "a", Text: "选项 A"},
			ui.CheckboxItem{Value: "b"}, // Text 空回落 Value
			ui.CheckboxItem{Value: "c", Text: "选项 C(禁用)", Disabled: true},
		),
		ui.WithCheckboxGroupValues("a", "b"),
	)
	xui.ItemFill(cbGrp2)
	cbGrp2.SetParent(cbAll2)
	cbGrp2State := ui.NewLabel(0, 0, 0, 0, "选中: a, b · 父项应为选中", vCB.Handle).SetMuted()
	xui.ItemFill(cbGrp2State)
	cbGrp2.OnChange(func(values []string) {
		if len(values) == 0 {
			cbGrp2State.SetText("选中: (空)").Redraw()
			return
		}
		cbGrp2State.SetText("选中: " + strings.Join(values, ", ")).Redraw()
	})

	xui.ItemFill(hint(vCB.Handle, "横向排列(WithCheckboxGroupHorizontal, 条目按文字自然宽)"))
	cbGrpH := ui.NewCheckboxGroup(vCB.Handle,
		ui.WithCheckboxGroupHorizontal(), ui.WithCheckboxGroupValues("m"))
	xui.ItemFill(cbGrpH)
	cbGrpH.AddItems(
		ui.CheckboxItem{Value: "s", Text: "小"},
		ui.CheckboxItem{Value: "m", Text: "中"},
		ui.CheckboxItem{Value: "l", Text: "大"},
		ui.CheckboxItem{Value: "xl", Text: "特大"},
	)

	xui.ItemFill(hint(vCB.Handle, "焦点回调(OnFocus / OnBlur) + Blur()"))
	cbFocus := ui.NewCheckbox(0, 0, 0, 0, "焦点回调复选框", vCB.Handle)
	xui.ItemFill(cbFocus)
	cbFocusState := ui.NewLabel(0, 0, 0, 0, "焦点: 未聚焦", vCB.Handle).SetMuted()
	xui.ItemFill(cbFocusState)
	cbFocus.OnFocus(func() { cbFocusState.SetText("焦点: 已聚焦").Redraw() })
	cbFocus.OnBlur(func() { cbFocusState.SetText("焦点: 已失焦").Redraw() })
	cbFocusRow := xui.HStack(vCB.Handle, ui.ButtonSizeSm.Height()+1, 8)
	focusBtn2 := ui.NewButton(0, 0, 0, 0, "聚焦并失焦", cbFocusRow.Handle,
		ui.WithSize(ui.ButtonSizeSm), ui.WithVariant(ui.ButtonOutline))
	focusBtn2.AddEvent_BnClick(func(hEle int, pbHandled *bool) int {
		cbFocus.SetFocus()
		cbFocus.Blur()
		return 0
	})

	// ---- 右列: 颜色选择器 ----
	_, vCP := autoCard(colR.Handle, 10)
	xui.ItemFill(ui.NewCardTitle(0, 0, 0, "颜色选择器(ColorPicker)", vCP.Handle))
	xui.ItemFill(ui.NewCardDescription(0, 0, 0,
		"SV 方块调饱和度/亮度(可拖出方块继续调), 色相条, 预设色, Hex 输入满 6 位才应用; 清除钮 / 完成事件 / sm / Field", vCP.Handle))

	cp := ui.NewColorPicker(0, 0, 0, 0, vCP.Handle,
		ui.WithColorPickerValue("#3b82f6"), ui.WithColorPickerClear())
	xui.ItemFill(cp)
	cpState := ui.NewLabel(0, 0, 0, 0, "当前颜色: #3b82f6", vCP.Handle).SetMuted()
	xui.ItemFill(cpState)
	cpDone := ui.NewLabel(0, 0, 0, 0, "完成回调: (未触发)", vCP.Handle).SetMuted()
	xui.ItemFill(cpDone)
	cp.OnChange(func(hex string) {
		text := hex
		if text == "" {
			text = "(未选)"
		}
		cpState.SetText("当前颜色: " + text).Redraw()
	})
	cp.OnChangeComplete(func(hex string) {
		cpDone.SetText("完成回调: " + hex).Redraw()
	})

	xui.ItemFill(hint(vCP.Handle, "sm 尺寸(WithColorPickerSize(SelectSizeSm)) + 清除钮"))
	cpSm := ui.NewColorPicker(0, 0, 0, 0, vCP.Handle,
		ui.WithColorPickerValue("#f97316"), ui.WithColorPickerSize(ui.SelectSizeSm), ui.WithColorPickerClear())
	xui.ItemFill(cpSm)

	xui.ItemFill(hint(vCP.Handle, "禁用态(WithColorPickerDisabled / SetDisabled)"))
	cpDis := ui.NewColorPicker(0, 0, 0, 0, vCP.Handle,
		ui.WithColorPickerValue("#22c55e"), ui.WithColorPickerDisabled())
	xui.ItemFill(cpDis)
	cpDisRow := xui.HStack(vCP.Handle, ui.ButtonSizeSm.Height()+1, 8)
	cpDisBtn := ui.NewButton(0, 0, 0, 0, "切换禁用", cpDisRow.Handle,
		ui.WithVariant(ui.ButtonOutline), ui.WithSize(ui.ButtonSizeSm))
	cpDisBtn.AddEvent_BnClick(func(hEle int, pbHandled *bool) int {
		cpDis.SetDisabled(!cpDis.Disabled())
		return 0
	})

	xui.ItemFill(hint(vCP.Handle, "Field 必填校验(FieldValue / SetFieldState 级联禁用)"))
	fCP := ui.NewField(0, 0, 0, 0, vCP.Handle,
		ui.WithFieldRequired(), ui.WithFieldRequiredMessage("请选择颜色"))
	xui.ItemFill(fCP)
	fCP.Label("主题色")
	cpField := ui.NewColorPicker(0, 0, 0, 0, fCP.Handle, ui.WithColorPickerClear())
	xui.ItemFill(cpField)
	fCP.Attach(cpField)
	cpErr := ui.NewFieldError(0, 0, 0, 0, fCP.Handle)
	xui.ItemFill(cpErr)
	fCP.AttachError(cpErr)
	cpFieldState := ui.NewLabel(0, 0, 0, 0, "校验: (尚未校验)", vCP.Handle).SetMuted()
	xui.ItemFill(cpFieldState)
	cpValRow := xui.HStack(vCP.Handle, ui.ButtonSizeSm.Height()+1, 8)
	cpValBtn := ui.NewButton(0, 0, 0, 0, "校验必填", cpValRow.Handle,
		ui.WithVariant(ui.ButtonOutline), ui.WithSize(ui.ButtonSizeSm))
	cpValBtn.AddEvent_BnClick(func(hEle int, pbHandled *bool) int {
		if fCP.Validate() {
			cpFieldState.SetText("校验: 通过(" + cpField.Value() + ")")
		} else {
			cpFieldState.SetText("校验: 未通过")
		}
		cpFieldState.Redraw()
		return 0
	})

	// ---- 右列: 颜色选择器 · 扩展(透明度 / 格式 / 分组预设 / 定位 / 紧凑 / 焦点) ----
	_, vCP2 := autoCard(colR.Handle, 10)
	xui.ItemFill(ui.NewCardTitle(0, 0, 0, "颜色选择器 · 扩展", vCP2.Handle))
	xui.ItemFill(ui.NewCardDescription(0, 0, 0,
		"透明度(#rrggbbaa) + RGB 格式下拉切换 + 清除钮; 分组预设(可折叠) + 定位; 紧凑触发区 + 焦点回调", vCP2.Handle))

	xui.ItemFill(hint(vCP2.Handle, "透明度(WithColorPickerAlpha) + 格式下拉(HEX / RGB / HSB)"))
	cpAlpha := ui.NewColorPicker(0, 0, 0, 0, vCP2.Handle,
		ui.WithColorPickerValue("#8b5cf6cc"),
		ui.WithColorPickerAlpha(true),
		ui.WithColorPickerFormat(ui.ColorFormatRGB),
		ui.WithColorPickerClear())
	xui.ItemFill(cpAlpha)
	cpAlphaState := ui.NewLabel(0, 0, 0, 0, "当前: #8b5cf6cc  RGB  alpha=204", vCP2.Handle).SetMuted()
	xui.ItemFill(cpAlphaState)
	cpAlpha.OnChange(func(hex string) {
		cpAlphaState.SetText(fmt.Sprintf("当前: %s  %s  alpha=%d", hex, cpAlpha.Format(), cpAlpha.Alpha())).Redraw()
	})
	cpAlpha.OnFormatChange(func(f ui.ColorFormat) {
		cpAlphaState.SetText(fmt.Sprintf("当前: %s  %s  alpha=%d", cpAlpha.Value(), f, cpAlpha.Alpha())).Redraw()
	})

	xui.ItemFill(hint(vCP2.Handle, "分组预设(可折叠) + 定位(SideTop / AlignEnd / SideOffset 8)"))
	cpGroup := ui.NewColorPicker(0, 0, 0, 0, vCP2.Handle,
		ui.WithColorPickerValue("#ef4444"),
		ui.WithColorPickerPresetGroups([]ui.ColorPickerPresetGroup{
			{Label: "主色", DefaultOpen: true, Colors: []string{"#ef4444", "#f97316", "#eab308", "#22c55e", "#3b82f6"}},
			{Label: "中性色", Colors: []string{"#000000", "#404040", "#737373", "#a3a3a3", "#ffffff"}},
		}),
		ui.WithColorPickerSide(ui.PopoverSideTop),
		ui.WithColorPickerAlign(ui.PopoverAlignEnd),
		ui.WithColorPickerSideOffset(8))
	xui.ItemFill(cpGroup)

	xui.ItemFill(hint(vCP2.Handle, "紧凑触发区(仅色块, WithColorPickerHideText) + 焦点回调 / Focus() / Blur()"))
	cpCompactRow := xui.HStack(vCP2.Handle, 33, 8)
	cpCompact := ui.NewColorPicker(0, 0, 0, 0, cpCompactRow.Handle,
		ui.WithColorPickerValue("#22c55e"), ui.WithColorPickerHideText(), ui.WithColorPickerClear())
	cpCompactState := ui.NewLabel(0, 0, 0, 0, "焦点: 未聚焦", cpCompactRow.Handle).SetMuted()
	xui.ItemWidth(cpCompactState, 180)
	cpCompact.OnFocus(func() { cpCompactState.SetText("焦点: 已聚焦").Redraw() })
	cpCompact.OnBlur(func() { cpCompactState.SetText("焦点: 已失焦").Redraw() })
	cpFocRow := xui.HStack(vCP2.Handle, ui.ButtonSizeSm.Height()+1, 8)
	cpFocBtn := ui.NewButton(0, 0, 0, 0, "Focus()", cpFocRow.Handle,
		ui.WithVariant(ui.ButtonOutline), ui.WithSize(ui.ButtonSizeSm))
	cpFocBtn.AddEvent_BnClick(func(hEle int, pbHandled *bool) int {
		cpCompact.Focus()
		return 0
	})
	cpBlurBtn := ui.NewButton(0, 0, 0, 0, "Blur()", cpFocRow.Handle,
		ui.WithVariant(ui.ButtonOutline), ui.WithSize(ui.ButtonSizeSm))
	cpBlurBtn.AddEvent_BnClick(func(hEle int, pbHandled *bool) int {
		cpCompact.Blur()
		return 0
	})
}

// buildRadioChoiceCards 是 shadcn radio-group「选择卡片」示例: 三张套餐卡片, 整卡可点。
// 单选指示器放在卡片右端, 卡片本体(标题/说明)点击走 radio.Select(), 与点指示器同一条路径。
func buildRadioChoiceCards(parent int) {
	plans := []struct{ value, title, desc string }{
		{"plus", "Plus", "面向个人与小团队。"},
		{"pro", "Pro", "面向成长中的团队。"},
		{"enterprise", "Enterprise", "面向大型团队与企业。"},
	}
	grp := ui.NewRadioGroup(parent, ui.WithRadioGroupValue("pro"), ui.WithRadioGroupSpacing(12))
	xui.ItemFill(grp)
	cards := make([]*ui.FieldChoiceCard, 0, len(plans))
	for _, plan := range plans {
		card := ui.NewFieldChoiceCard(0, 0, 0, 0, grp.Handle)
		if card == nil {
			continue
		}
		cards = append(cards, card)
		xui.ItemFill(card)
		// 先建内容列 → 指示器排在右端
		card.Label(plan.title)
		card.Description(plan.desc)
		radio := ui.NewRadio(0, 0, 0, 0, "", card.Handle)
		card.Attach(radio) // 穿透 / 焦点环代理 / 宿主底色 / 点卡片换选都由卡片处理
		grp.Attach(radio, plan.value)
	}
	// 选中变化时同步所有卡片: 条目分属不同父级(各自卡片), 原生互斥管不到别的卡片,
	// 被取消选中的卡片不会收到 OnChange(false), 只能在这里统一刷。
	grp.OnChange(func(v string) {
		for i, plan := range plans {
			if i < len(cards) {
				cards[i].SetActive(plan.value == v)
			}
		}
	})
	for i, plan := range plans {
		if i < len(cards) && plan.value == grp.Value() {
			cards[i].SetActive(true)
		}
	}
}

// buildCheckboxChoiceCard 是 shadcn checkbox「描述」示例: 指示器在左, 标题 + 说明在右,
// 点卡片任意位置切换勾选(整卡一个命中区, 与 shadcn 的 Field label 包裹一致)。
func buildCheckboxChoiceCard(parent int) {
	card := ui.NewFieldChoiceCard(0, 0, 0, 0, parent)
	if card == nil {
		return
	}
	xui.ItemFill(card)
	// 指示器先建 → 内容列排在右端
	cb := ui.NewCheckbox(0, 0, 24, 24, "", card.Handle)
	cb.SetChecked(true)
	card.Attach(cb)
	card.Label("启用通知")
	card.Description("你可以随时开启或关闭通知。")
}
