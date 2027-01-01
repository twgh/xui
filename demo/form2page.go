package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/twgh/xcgui/app"
	"github.com/twgh/xcgui/widget"
	"github.com/twgh/xui"
	ui "github.com/twgh/xui/components"
	"github.com/twgh/xui/icons"
)

// ===== 页 6: 表单2(选择控件 / 下拉框 / 独立 Select) =====

func buildForm2Page(body *widget.LayoutEle) {
	r := row(body.Handle, 0, gap)
	colL := xui.VStack(r.Handle, 1, gap)
	colR := xui.VStack(r.Handle, 1, gap)

	// ---- 左列: 选择控件 ----
	_, v2 := autoCard(colL.Handle, 10)
	xui.ItemFill(ui.NewCardTitle(0, 0, 0, "选择控件", v2.Handle))
	xui.ItemFill(ui.NewCardDescription(0, 0, 0, "复选框 / 单选框 / 开关, 尺寸与状态语义逐条对齐 shadcn", v2.Handle))

	xui.ItemFill(hint(v2.Handle, "复选框"))
	c1 := ui.NewCheckbox(0, 0, 0, 0, "接收邮件通知", v2.Handle)
	c1.SetChecked(true)
	xui.ItemFill(c1)
	xui.ItemFill(ui.NewCheckbox(0, 0, 0, 0, "公开展示个人主页", v2.Handle))
	c3 := ui.NewCheckbox(0, 0, 0, 0, "不可勾选", v2.Handle)
	xui.ItemFill(c3)
	c3.Enable(false)

	xui.ItemFill(ui.NewSeparator(0, 0, 0, v2.Handle))

	xui.ItemFill(hint(v2.Handle, "单选框"))
	ra := ui.NewRadio(0, 0, 0, 0, "仅错误消息", v2.Handle)
	xui.ItemFill(ra)
	xui.ItemFill(ui.NewRadio(0, 0, 0, 0, "所有消息", v2.Handle))
	ra.SetCheck(true)
	rd := ui.NewRadio(0, 0, 0, 0, "不可选", v2.Handle)
	xui.ItemFill(rd)
	rd.Enable(false)

	xui.ItemFill(ui.NewSeparator(0, 0, 0, v2.Handle))

	xui.ItemFill(hint(v2.Handle, "开关(default / sm, 禁用)"))
	rs := xui.HStack(v2.Handle, 24, 12)
	ui.NewSwitch(0, 0, rs.Handle, ui.WithSwitchChecked(true))
	ui.NewSwitch(0, 0, rs.Handle)
	ui.NewSwitch(0, 0, rs.Handle, ui.WithSwitchSize(ui.SwitchSm), ui.WithSwitchChecked(true))
	ui.NewSwitch(0, 0, rs.Handle, ui.WithSwitchSize(ui.SwitchSm), ui.WithSwitchDisabled())

	xui.ItemFill(hint(v2.Handle, "校验失败(aria-invalid; 红边 + 常驻红环) / 空格键切换"))
	rsInv := xui.HStack(v2.Handle, 24, 12)
	ui.NewSwitch(0, 0, rsInv.Handle, ui.WithSwitchInvalid())
	ui.NewSwitch(0, 0, rsInv.Handle, ui.WithSwitchInvalid(), ui.WithSwitchChecked(true))
	ui.NewSwitch(0, 0, rsInv.Handle, ui.WithSwitchChecked(true))

	xui.ItemFill(hint(v2.Handle, "状态文案(checkedChildren / unCheckedChildren): 选中在左 / 未选在右, 轨道按较宽文案加宽"))
	rsText := xui.HStack(v2.Handle, 24, 16)
	ui.NewSwitch(0, 0, rsText.Handle, ui.WithSwitchChecked(true), ui.WithSwitchCheckedChildren("开启"), ui.WithSwitchUnCheckedChildren("关闭"))
	ui.NewSwitch(0, 0, rsText.Handle, ui.WithSwitchCheckedChildren("ON"), ui.WithSwitchUnCheckedChildren("OFF"))
	ui.NewSwitch(0, 0, rsText.Handle, ui.WithSwitchSize(ui.SwitchSm), ui.WithSwitchChecked(true), ui.WithSwitchCheckedChildren("开"), ui.WithSwitchUnCheckedChildren("关"))
	ui.NewSwitch(0, 0, rsText.Handle, ui.WithSwitchCheckedChildren("自动"), ui.WithSwitchUnCheckedChildren("手动"))

	xui.ItemFill(hint(v2.Handle, "加载态(滑块内旋转 loader, 暂时禁用交互) / OnClick 点击回调 + 焦点回调"))
	rsLoad := xui.HStack(v2.Handle, ui.ButtonSizeSm.Height()+1, 12)
	swLoad := ui.NewSwitch(0, 0, rsLoad.Handle, ui.WithSwitchChecked(true), ui.WithSwitchLoading())
	ui.NewSwitch(0, 0, rsLoad.Handle, ui.WithSwitchSize(ui.SwitchSm), ui.WithSwitchLoading())
	ui.NewSwitch(0, 0, rsLoad.Handle, ui.WithSwitchChecked(true), ui.WithSwitchDisabled(), ui.WithSwitchLoading())
	loadBtn := ui.NewButton(0, 0, 0, 0, "切换 loading", rsLoad.Handle, ui.WithSize(ui.ButtonSizeSm), ui.WithVariant(ui.ButtonOutline))
	loadBtn.AddEvent_BnClick(func(hEle int, pbHandled *bool) int {
		swLoad.SetLoading(!swLoad.Loading())
		return 0
	})
	swClick := ui.NewSwitch(0, 0, rsLoad.Handle, ui.WithSwitchUnCheckedChildren("关"), ui.WithSwitchCheckedChildren("开"))
	swState := ui.NewLabel(0, 0, 0, 0, "OnClick: - · 焦点: -", v2.Handle).SetMuted()
	xui.ItemFill(swState)
	setClick := func(ev string) { swState.SetText(ev).Redraw() }
	swClick.OnClick(func(checked bool) { setClick(fmt.Sprintf("OnClick: checked=%v · 焦点: -", checked)) })
	swClick.OnFocus(func() { setClick("OnClick: - · 焦点: 进入") })
	swClick.OnBlur(func() { setClick("OnClick: - · 焦点: 离开") })

	xui.ItemFill(ui.NewSeparator(0, 0, 0, v2.Handle))

	const (
		demoHeartFull = `<svg viewBox="0 0 24 24"><path fill="currentColor" d="M2 9.5A5.5 5.5 0 0 1 11.591 5.824A.56 .56 0 0 0 12.409 5.824A5.49 5.49 0 0 1 22 9.5C22 11.79 20.5 13.5 19 15L13.508 20.313A2 2 0 0 1 10.508 20.332L5 15C3.5 13.5 2 11.8 2 9.5 Z"/></svg>`
		demoHeartHalf = `<svg viewBox="0 0 24 24"><path fill="currentColor" d="M12 20.8 L10.508 20.332 L5 15 C3.5 13.5 2 11.8 2 9.5 A5.5 5.5 0 0 1 11.591 5.824 L12 5.82 Z"/></svg>`
	)

	xui.ItemFill(hint(v2.Handle, "评分(半星 / 文案 / 再点当前星清零; 点击与 ←/→/Home/End)"))
	rt := ui.NewRating(0, 0, 0, 0, v2.Handle, ui.WithRatingHalf(), ui.WithRatingValue(3.5),
		ui.WithRatingLabels([]string{"很差", "差", "一般", "好", "很好"}))
	xui.ItemFill(rt)
	rtState := ui.NewLabel(0, 0, 0, 0, "当前评分: 3.5 / 5", v2.Handle).SetMuted()
	xui.ItemFill(rtState)
	rtVal, rtPreview, rtFocus := 3.5, "", ""
	refreshRt := func() {
		rtState.SetText(fmt.Sprintf("当前评分: %g / 5%s%s", rtVal, rtPreview, rtFocus)).Redraw()
	}
	rt.OnChange(func(v float64) { rtVal = v; refreshRt() })
	rt.OnHoverChange(func(v float64) {
		if v < 0 {
			rtPreview = ""
		} else {
			rtPreview = fmt.Sprintf(" · 预览: %g", v)
		}
		refreshRt()
	})
	rt.OnFocus(func() { rtFocus = " · 焦点进入"; refreshRt() })
	rt.OnBlur(func() { rtFocus = " · 焦点离开"; refreshRt() })
	rt.OnKeyDown(func(vk uintptr) { rtFocus = fmt.Sprintf(" · 键 0x%X", vk); refreshRt() })

	xui.ItemFill(hint(v2.Handle, "只读(4 星) / 禁用(3 星) / 不允许清除"))
	rtRow := xui.HStack(v2.Handle, 24, 12)
	ui.NewRating(0, 0, 0, 0, rtRow.Handle, ui.WithRatingReadonly(), ui.WithRatingValue(4))
	ui.NewRating(0, 0, 0, 0, rtRow.Handle, ui.WithRatingDisabled(), ui.WithRatingValue(3))
	ui.NewRating(0, 0, 0, 0, rtRow.Handle, ui.WithRatingAllowClear(false), ui.WithRatingValue(3))

	xui.ItemFill(hint(v2.Handle, "尺寸 small / medium / large"))
	rtSizes := xui.HStack(v2.Handle, 34, 12)
	ui.NewRating(0, 0, 0, 0, rtSizes.Handle, ui.WithRatingSize(ui.RatingSmall), ui.WithRatingValue(2))
	ui.NewRating(0, 0, 0, 0, rtSizes.Handle, ui.WithRatingValue(3))
	ui.NewRating(0, 0, 0, 0, rtSizes.Handle, ui.WithRatingSize(ui.RatingLarge), ui.WithRatingValue(4))

	xui.ItemFill(hint(v2.Handle, "自定义图标(心形三态) / 关闭键盘(方向键交回焦点切换)"))
	rtIcons := xui.HStack(v2.Handle, 30, 12)
	ui.NewRating(0, 0, 0, 0, rtIcons.Handle, ui.WithRatingHalf(), ui.WithRatingValue(2.5),
		ui.WithRatingIcons(icons.IconHeart, demoHeartFull, demoHeartHalf))
	ui.NewRating(0, 0, 0, 0, rtIcons.Handle, ui.WithRatingKeyboard(false), ui.WithRatingValue(3))

	xui.ItemFill(hint(v2.Handle, "焦点 / 按键回调 + Blur()(聚焦后失焦按钮依次触发两个事件)"))
	// 行高给足 sm 按钮元素高(视觉高 + 按压预留 1); 只给视觉高时按下会裁掉下边框。
	rtFocusRow := xui.HStack(v2.Handle, ui.ButtonSizeSm.Height()+1, 8)
	focusBtn := ui.NewButton(0, 0, 0, 0, "聚焦", rtFocusRow.Handle,
		ui.WithSize(ui.ButtonSizeSm), ui.WithVariant(ui.ButtonOutline))
	focusBtn.AddEvent_BnClick(func(hEle int, pbHandled *bool) int {
		rt.SetFocus()
		return 0
	})
	blurBtn := ui.NewButton(0, 0, 0, 0, "聚焦后失焦", rtFocusRow.Handle,
		ui.WithSize(ui.ButtonSizeSm), ui.WithVariant(ui.ButtonOutline))
	blurBtn.AddEvent_BnClick(func(hEle int, pbHandled *bool) int {
		rt.SetFocus()
		rt.Blur()
		return 0
	})

	// ---- 左列 2: 穿梭框(Transfer) ----
	_, vTR := autoCard(colL.Handle, 10)
	xui.ItemFill(ui.NewCardTitle(0, 0, 0, "穿梭框(Transfer)", vTR.Handle))
	xui.ItemFill(ui.NewCardDescription(0, 0, 0,
		"双栏穿梭: 行点击选中 / 全选三态 / Shift 区间 / 移动回调; 键盘 ↑↓ 移行、←→ 切栏、Space 勾选、Enter 移动", vTR.Handle))

	xui.ItemFill(hint(vTR.Handle, "基本用法(含禁用项 content4; 标题 / 计数 / 空态)"))
	tr1 := ui.NewTransfer(0, 0, 0, 0, vTR.Handle,
		ui.WithTransferItems(transferDemoItems(11)),
		ui.WithTransferTargetKeys([]string{"k2", "k5", "k8"}),
		ui.WithTransferTitles("源列表", "目标列表"))
	xui.ItemFill(tr1)
	tr1State := ui.NewLabel(0, 0, 0, 0, "目标: k2,k5,k8", vTR.Handle).SetMuted()
	xui.ItemFill(tr1State)
	tr1Sel := ui.NewLabel(0, 0, 0, 0, "选中: 源 0 / 目标 0", vTR.Handle).SetMuted()
	xui.ItemFill(tr1Sel)
	tr1.OnChange(func(keys []string, dir ui.TransferDirection, move []string) {
		tr1State.SetText(fmt.Sprintf("目标: %s · 方向: %s · 移动: %s",
			strings.Join(keys, ","), dir.String(), strings.Join(move, ","))).Redraw()
	})
	tr1.OnSelectChange(func(src, tgt []string) {
		tr1Sel.SetText(fmt.Sprintf("选中: 源 %d (%s) / 目标 %d (%s)",
			len(src), strings.Join(src, ","), len(tgt), strings.Join(tgt, ","))).Redraw()
	})

	// ---- 右列 1: 下拉框 ----
	_, v4 := autoCard(colR.Handle, 10)
	xui.ItemFill(ui.NewCardTitle(0, 0, 0, "下拉框", v4.Handle))
	xui.ItemFill(ui.NewCardDescription(0, 0, 0, "原生 ComboBox 行为 + 自绘弹层(item-aligned 定位, 盖住触发区)", v4.Handle))

	xui.ItemFill(hint(v4.Handle, "默认尺寸"))
	combo := ui.NewNativeComboBox(0, 0, 0, 0, v4.Handle,
		[]string{"开发环境", "测试环境", "预发环境", "灰度环境", "生产环境", "本地调试"},
		ui.WithNativeComboBoxPlaceholder("选择环境"))
	xui.ItemFill(combo)
	combo.SetSelected(1)
	tip.Bind(combo.Handle, "切换运行时环境")

	xui.ItemFill(hint(v4.Handle, "sm 尺寸"))
	xui.ItemFill(ui.NewNativeComboBox(0, 0, 0, 0, v4.Handle,
		[]string{"开发环境", "测试环境", "生产环境"},
		ui.WithNativeComboBoxSize(ui.NativeComboBoxSizeSm), ui.WithNativeComboBoxPlaceholder("sm 尺寸")))

	xui.ItemFill(hint(v4.Handle, "NativeSelect(shadcn 原生 <select> 对应物, value 字符串语义)"))
	ns := ui.NewNativeSelect(0, 0, 0, 0, v4.Handle,
		[]string{"开发环境", "测试环境", "生产环境"},
		ui.WithNativeSelectPlaceholder("选择环境"), ui.WithNativeSelectValue("测试环境"))
	xui.ItemFill(ns)
	ns.OnValueChange(func(v string) { println("NativeSelect:", v) })

	xui.ItemFill(hint(v4.Handle, "NativeSelect 整体禁用(触发区置灰, 弹层打不开)"))
	xui.ItemFill(ui.NewNativeSelect(0, 0, 0, 0, v4.Handle,
		[]string{"开发环境", "测试环境", "生产环境"},
		ui.WithNativeSelectValue("生产环境"), ui.WithNativeSelectDisabled()))

	// ---- 右列 2: 独立 Select(自绘弹层) ----
	_, v5 := autoCard(colR.Handle, 10)
	xui.ItemFill(ui.NewCardTitle(0, 0, 0, "独立 Select", v5.Handle))
	xui.ItemFill(ui.NewCardDescription(0, 0, 0,
		"radix Select(item-aligned 定位): 富条目——图标 / 禁用 / 分组 / 分隔线; ↑↓ 移动高亮、Enter 选中、ESC 关闭、键入字母跳转", v5.Handle))

	xui.ItemFill(hint(v5.Handle, "分组 + 图标 + 禁用项"))
	sel := ui.NewSelect(0, 0, 0, 0, v5.Handle,
		ui.WithSelectPlaceholder("选择主题"),
		ui.WithSelectGroups([]ui.SelectGroup{
			{Label: "外观", Items: []ui.SelectItem{
				{Value: "light", Text: "浅色", Icon: icons.IconSun},
				{Value: "dark", Text: "深色", Icon: icons.IconMoon},
				{Value: "system", Text: "跟随系统", Icon: icons.IconMonitor},
			}},
			{Label: "更多", Items: []ui.SelectItem{
				{Value: "custom", Text: "自定义(不可选)", Icon: icons.IconPalette, Disabled: true},
			}},
		}))
	xui.ItemFill(sel)
	sel.SetValue("dark")
	sel.OnChange(func(item ui.SelectItem) { println("Select:", item.Value) })

	xui.ItemFill(hint(v5.Handle, "sm 尺寸 + 平铺条目"))
	xui.ItemFill(ui.NewSelect(0, 0, 0, 0, v5.Handle,
		ui.WithSelectSize(ui.SelectSizeSm), ui.WithSelectPlaceholder("选择框架"),
		ui.WithSelectItems([]ui.SelectItem{
			{Value: "react", Text: "React"},
			{Value: "vue", Text: "Vue"},
			{Value: "svelte", Text: "Svelte"},
		})))

	xui.ItemFill(hint(v5.Handle, "悬停无反馈(WithSelectHighlightOnHover(false): 高亮只跟键盘/初始选中项)"))
	xui.ItemFill(ui.NewSelect(0, 0, 0, 0, v5.Handle,
		ui.WithSelectHighlightOnHover(false), ui.WithSelectPlaceholder("悬停无反馈"),
		ui.WithSelectItems([]ui.SelectItem{
			{Value: "a", Text: "条目 A"},
			{Value: "b", Text: "条目 B"},
			{Value: "c", Text: "条目 C"},
		})))

	xui.ItemFill(hint(v5.Handle, "只读(可展开浏览, 选不进去) + 触发区自定义文字"))
	xui.ItemFill(ui.NewSelect(0, 0, 0, 0, v5.Handle,
		ui.WithSelectReadOnly(),
		ui.WithSelectValue("standard"),
		ui.WithSelectValueText(func(it ui.SelectItem) string { return "方案: " + it.Text }),
		ui.WithSelectItems([]ui.SelectItem{
			{Value: "standard", Text: "标准"},
			{Value: "pro", Text: "专业版"},
		})))

	xui.ItemFill(hint(v5.Handle, "常规锚定(alignItemWithTrigger=false, bottom/start + 6px) + 键入字母跳转"))
	xui.ItemFill(ui.NewSelect(0, 0, 0, 0, v5.Handle,
		ui.WithSelectAlignItem(false),
		ui.WithSelectSide(ui.PopoverSideBottom),
		ui.WithSelectAlign(ui.PopoverAlignStart),
		ui.WithSelectSideOffset(6),
		ui.WithSelectPlaceholder("打开后键入 r / v / s"),
		ui.WithSelectItems([]ui.SelectItem{
			{Value: "react", Text: "React"},
			{Value: "vue", Text: "Vue"},
			{Value: "svelte", Text: "Svelte"},
			{Value: "angular", Text: "Angular"},
			{Value: "solid", Text: "Solid"},
		})))

	xui.ItemFill(hint(v5.Handle, "多选(mode=multiple): chips + maxTagCount(2) + maxCount(3) + 清除; 点击切换 / × 移除 / 退格; 选中后清空搜索词"))
	selMulti := ui.NewSelect(0, 0, 0, 0, v5.Handle,
		ui.WithSelectMultiple(),
		ui.WithSelectMaxCount(3),
		ui.WithSelectMaxTagCount(2),
		ui.WithSelectClear(),
		ui.WithSelectPlaceholder("选择前端栈(最多 3 项)"),
		ui.WithSelectValues("ts", "go", "rs"),
		ui.WithSelectItems([]ui.SelectItem{
			{Value: "ts", Text: "TypeScript", Icon: icons.IconGlobe},
			{Value: "go", Text: "Golang", Icon: icons.IconServer},
			{Value: "rs", Text: "Rust", Icon: icons.IconServer},
			{Value: "py", Text: "Python", Icon: icons.IconServer, Disabled: true},
			{Value: "c", Text: "C++", Icon: icons.IconGlobe},
			{Value: "java", Text: "Java", Icon: icons.IconGlobe},
		}))
	xui.ItemFill(selMulti)
	selMultiState := ui.NewLabel(0, 0, 0, 0, "多选值: ts,go,rs", v5.Handle).SetMuted()
	xui.ItemFill(selMultiState)
	selMulti.OnChangeItems(func(items []ui.SelectItem) {
		selMultiState.SetText("多选值: " + strings.Join(selMulti.Values(), ",")).Redraw()
	})

	xui.ItemFill(hint(v5.Handle, "标签(mode=tags): 输入未匹配文本回车 / 点击新建行创建标签, 支持逗号分词与清除"))
	selTags := ui.NewSelect(0, 0, 0, 0, v5.Handle,
		ui.WithSelectTags(),
		ui.WithSelectTokenSeparators(","),
		ui.WithSelectClear(),
		ui.WithSelectPlaceholder("输入标签后回车, 或粘贴 露西,杰克"),
		ui.WithSelectItems([]ui.SelectItem{
			{Value: "vue", Text: "Vue"},
			{Value: "react", Text: "React"},
		}))
	xui.ItemFill(selTags)
	selTagsState := ui.NewLabel(0, 0, 0, 0, "标签值: (空)", v5.Handle).SetMuted()
	xui.ItemFill(selTagsState)
	selTags.OnChangeItems(func(items []ui.SelectItem) {
		selTagsState.SetText("标签值: " + strings.Join(selTags.Values(), ",")).Redraw()
	})

	xui.ItemFill(hint(v5.Handle, "搜索(showSearch): 输入即过滤(默认匹配 Text 与 Value), 空态 / 清除 / 前缀图标 + OnSearch/OnActive 状态"))
	selSearch := ui.NewSelect(0, 0, 0, 0, v5.Handle,
		ui.WithSelectSearch(),
		ui.WithSelectClear(),
		ui.WithSelectPrefixIcon(icons.IconSearch),
		ui.WithSelectPlaceholder("输入搜索框架..."),
		ui.WithSelectItems([]ui.SelectItem{
			{Value: "react", Text: "React", Icon: icons.IconGlobe},
			{Value: "vue", Text: "Vue", Icon: icons.IconGlobe},
			{Value: "svelte", Text: "Svelte", Icon: icons.IconGlobe},
			{Value: "solid", Text: "Solid", Icon: icons.IconGlobe},
			{Value: "angular", Text: "Angular(不可选)", Icon: icons.IconGlobe, Disabled: true},
		}))
	xui.ItemFill(selSearch)
	selSearchState := ui.NewLabel(0, 0, 0, 0, "搜索词: \"\" · 高亮: (无)", v5.Handle).SetMuted()
	xui.ItemFill(selSearchState)
	selSearchQuery, selSearchActive := "", ""
	refreshSelSearch := func() {
		selSearchState.SetText(fmt.Sprintf("搜索词: %q · 高亮: %s", selSearchQuery, selSearchActive)).Redraw()
	}
	selSearch.OnSearch(func(q string) { selSearchQuery = q; refreshSelSearch() })
	selSearch.OnActive(func(it ui.SelectItem) { selSearchActive = it.Text; refreshSelSearch() })

	xui.ItemFill(hint(v5.Handle, "搜索增强: 多选 + filterSort 字母序 + optionFilterProp=label + maxTagCount(3)"))
	xui.ItemFill(ui.NewSelect(0, 0, 0, 0, v5.Handle,
		ui.WithSelectMultiple(),
		ui.WithSelectClear(),
		ui.WithSelectMaxTagCount(3),
		ui.WithSelectOptionFilterProp("label"),
		ui.WithSelectFilterSort(func(a, b ui.SelectItem, _ string) int {
			return strings.Compare(a.Text, b.Text)
		}),
		ui.WithSelectPlaceholder("输入 e 看过滤 + 排序..."),
		ui.WithSelectItems([]ui.SelectItem{
			{Value: "apple", Text: "Apple"}, {Value: "elder", Text: "Elder"},
			{Value: "date", Text: "Date"}, {Value: "geek", Text: "Geek"},
			{Value: "zen", Text: "Zen"},
		})))

	xui.ItemFill(hint(v5.Handle, "清除 / 加载 / 前后缀: prefix 图标与文字 / suffix 文字 / loading 旋转 / 清除钮(悬停或聚焦显示)"))
	rowSelMisc := xui.HStack(v5.Handle, 32, 8)
	selClear := ui.NewSelect(0, 0, 0, 0, rowSelMisc.Handle,
		ui.WithSelectClear(),
		ui.WithSelectValue("dark"),
		ui.WithSelectPrefixText("主题"),
		ui.WithSelectItems([]ui.SelectItem{
			{Value: "light", Text: "浅色"}, {Value: "dark", Text: "深色"}, {Value: "system", Text: "跟随系统"},
		}))
	xui.ItemWidth(selClear, 170)
	selLoad := ui.NewSelect(0, 0, 0, 0, rowSelMisc.Handle,
		ui.WithSelectLoading(),
		ui.WithSelectSuffixText("项"),
		ui.WithSelectPlaceholder("加载中..."),
		ui.WithSelectItems([]ui.SelectItem{
			{Value: "a", Text: "条目 A"}, {Value: "b", Text: "条目 B"},
		}))
	xui.ItemWidth(selLoad, 160)
	selPrefix := ui.NewSelect(0, 0, 0, 0, rowSelMisc.Handle,
		ui.WithSelectPrefixIcon(icons.IconGlobe),
		ui.WithSelectSuffixIcon(icons.IconPalette),
		ui.WithSelectClear(),
		ui.WithSelectPlaceholder("图标前后缀"),
		ui.WithSelectItems([]ui.SelectItem{
			{Value: "a", Text: "条目 A"}, {Value: "b", Text: "条目 B"},
		}))
	xui.ItemWidth(selPrefix, 150)

	xui.ItemFill(hint(v5.Handle, "焦点与默认高亮: Focus/Blur + OnFocus/OnBlur + WithSelectDefaultActiveFirst(false)(打开不预亮首项)"))
	selFocus := ui.NewSelect(0, 0, 0, 0, v5.Handle,
		ui.WithSelectDefaultActiveFirst(false),
		ui.WithSelectClear(),
		ui.WithSelectPlaceholder("打开不预亮首项(↓ / 悬停点亮)"),
		ui.WithSelectItems([]ui.SelectItem{
			{Value: "a", Text: "条目 A"}, {Value: "b", Text: "条目 B"}, {Value: "c", Text: "条目 C"},
		}))
	xui.ItemFill(selFocus)
	selFocusState := ui.NewLabel(0, 0, 0, 0, "焦点: 未聚焦 · 高亮: (无)", v5.Handle).SetMuted()
	xui.ItemFill(selFocusState)
	selFocusOn, selFocusActive := false, ""
	refreshSelFocus := func() {
		state := "未聚焦"
		if selFocusOn {
			state = "已聚焦"
		}
		selFocusState.SetText(fmt.Sprintf("焦点: %s · 高亮: %s", state, selFocusActive)).Redraw()
	}
	selFocus.OnFocus(func() { selFocusOn = true; refreshSelFocus() })
	selFocus.OnBlur(func() { selFocusOn = false; refreshSelFocus() })
	selFocus.OnActive(func(it ui.SelectItem) { selFocusActive = it.Text; refreshSelFocus() })
	rowSelFocus := xui.HStack(v5.Handle, ui.ButtonSizeSm.Height()+1, 8)
	btnSelFocus := ui.NewButton(0, 0, 0, 0, "聚焦", rowSelFocus.Handle,
		ui.WithVariant(ui.ButtonOutline), ui.WithSize(ui.ButtonSizeSm))
	btnSelFocus.AddEvent_BnClick(func(hEle int, pbHandled *bool) int {
		selFocus.Focus()
		return 0
	})
	btnSelBlur := ui.NewButton(0, 0, 0, 0, "失焦", rowSelFocus.Handle,
		ui.WithVariant(ui.ButtonOutline), ui.WithSize(ui.ButtonSizeSm))
	btnSelBlur.AddEvent_BnClick(func(hEle int, pbHandled *bool) int {
		selFocus.Blur()
		return 0
	})
	btnSelLoad := ui.NewButton(0, 0, 0, 0, "切换 loading", rowSelFocus.Handle,
		ui.WithVariant(ui.ButtonOutline), ui.WithSize(ui.ButtonSizeSm))
	btnSelLoad.AddEvent_BnClick(func(hEle int, pbHandled *bool) int {
		selLoad.SetLoading(!selLoad.Loading())
		return 0
	})

	xui.ItemFill(hint(v5.Handle, "Field 必填校验(多选空值不通过, 选后通过)"))
	selFieldWrap := ui.NewField(0, 0, 0, 0, v5.Handle,
		ui.WithFieldRequired(), ui.WithFieldRequiredMessage("请至少选择一项"))
	xui.ItemFill(selFieldWrap)
	selFieldWrap.Label("技术栈")
	selField := ui.NewSelect(0, 0, 0, 0, selFieldWrap.Handle,
		ui.WithSelectMultiple(),
		ui.WithSelectClear(),
		ui.WithSelectPlaceholder("必选(可多选)"),
		ui.WithSelectItems([]ui.SelectItem{
			{Value: "go", Text: "Golang"}, {Value: "rust", Text: "Rust"}, {Value: "py", Text: "Python"},
		}))
	xui.ItemFill(selField)
	selFieldWrap.Attach(selField)
	selFieldErr := ui.NewFieldError(0, 0, 0, 0, selFieldWrap.Handle)
	xui.ItemFill(selFieldErr)
	selFieldWrap.AttachError(selFieldErr)
	selFieldState := ui.NewLabel(0, 0, 0, 0, "校验: (尚未校验)", v5.Handle).SetMuted()
	xui.ItemFill(selFieldState)
	rowSelField := xui.HStack(v5.Handle, ui.ButtonSizeSm.Height()+1, 8)
	btnSelValidate := ui.NewButton(0, 0, 0, 0, "校验必填", rowSelField.Handle,
		ui.WithVariant(ui.ButtonOutline), ui.WithSize(ui.ButtonSizeSm))
	btnSelValidate.AddEvent_BnClick(func(hEle int, pbHandled *bool) int {
		if selFieldWrap.Validate() {
			selFieldState.SetText("校验: 通过(" + selField.FieldValue() + ")")
		} else {
			selFieldState.SetText("校验: 未通过(空值)")
		}
		selFieldState.Redraw()
		return 0
	})

	// ---- 右列 3: 自动补全(Combobox) ----
	_, vc := autoCard(colR.Handle, 10)
	xui.ItemFill(ui.NewCardTitle(0, 0, 0, "自动补全", vc.Handle))
	xui.ItemFill(ui.NewCardDescription(0, 0, 0,
		"shadcn 文档的 Combobox: 输入过滤 + 建议列表。输入框形态 = 上游 Basic(输入框就是触发层), 按钮形态 = 上游 Popup(触发按钮 + 弹层搜索框); ↑↓ 移动、Enter 选中、ESC 关闭", vc.Handle))

	xui.ItemFill(hint(vc.Handle, "输入框形态(上游 Basic): 点开或 ↓ 全选, 直接打字过滤; 删空 = 取消选中"))
	cbInput := ui.NewCombobox(0, 0, 0, 0, vc.Handle,
		ui.WithComboboxInput(),
		ui.WithComboboxPlaceholder("Select a framework..."),
		ui.WithComboboxItems([]ui.SelectItem{
			{Value: "next", Text: "Next.js", Icon: icons.IconGlobe},
			{Value: "svelte", Text: "SvelteKit", Icon: icons.IconGlobe},
			{Value: "nuxt", Text: "Nuxt.js", Icon: icons.IconGlobe},
			{Value: "remix", Text: "Remix(不可选)", Icon: icons.IconGlobe, Disabled: true},
			{Value: "astro", Text: "Astro", Icon: icons.IconGlobe},
		}))
	xui.ItemFill(cbInput)
	cbInput.OnChange(func(items []ui.SelectItem) {
		if len(items) > 0 {
			println("Combobox(input):", items[0].Value)
		}
	})

	xui.ItemFill(hint(vc.Handle, "可编辑组合框: 任意输入(不搜索), 点箭头或 ↓ 展开固定选项"))
	cbEditable := ui.NewCombobox(0, 0, 0, 0, vc.Handle,
		ui.WithComboboxEditable(),
		ui.WithComboboxPlaceholder("输入或选择框架..."),
		ui.WithComboboxItems([]ui.SelectItem{
			{Value: "next", Text: "Next.js", Icon: icons.IconGlobe},
			{Value: "svelte", Text: "SvelteKit", Icon: icons.IconGlobe},
			{Value: "nuxt", Text: "Nuxt.js", Icon: icons.IconGlobe},
			{Value: "astro", Text: "Astro", Icon: icons.IconGlobe},
		}))
	xui.ItemFill(cbEditable)
	cbEditable.OnChange(func(items []ui.SelectItem) {
		if len(items) > 0 {
			println("Combobox(editable):", items[0].Value)
		}
	})

	xui.ItemFill(hint(vc.Handle, "单选(按钮触发 + 弹层搜索框; 分组 + 图标 + 禁用项)"))
	cb := ui.NewCombobox(0, 0, 0, 0, vc.Handle,
		ui.WithComboboxPlaceholder("Select framework..."),
		ui.WithComboboxSearchPlaceholder("Search framework..."),
		ui.WithComboboxGroups([]ui.SelectGroup{
			{Label: "前端", Items: []ui.SelectItem{
				{Value: "next", Text: "Next.js", Icon: icons.IconGlobe},
				{Value: "svelte", Text: "SvelteKit", Icon: icons.IconGlobe},
				{Value: "nuxt", Text: "Nuxt.js", Icon: icons.IconGlobe},
				{Value: "remix", Text: "Remix(不可选)", Icon: icons.IconGlobe, Disabled: true},
			}},
			{Label: "后端", Items: []ui.SelectItem{
				{Value: "go", Text: "Golang", Icon: icons.IconServer},
				{Value: "rust", Text: "Rust", Icon: icons.IconServer},
			}},
		}))
	xui.ItemFill(cb)
	cb.SetValue("next")
	cb.OnChange(func(items []ui.SelectItem) {
		if len(items) > 0 {
			println("Combobox:", items[0].Value)
		}
	})

	xui.ItemFill(hint(vc.Handle, "多选(点击切换, 弹层保持打开; 触发区显示 首个值 +N)"))
	cbMulti := ui.NewCombobox(0, 0, 0, 0, vc.Handle,
		ui.WithComboboxMultiple(), ui.WithComboboxPlaceholder("Select frameworks..."),
		ui.WithComboboxItems([]ui.SelectItem{
			{Value: "ts", Text: "TypeScript"}, {Value: "go", Text: "Golang"},
			{Value: "rs", Text: "Rust"}, {Value: "py", Text: "Python"},
		}))
	xui.ItemFill(cbMulti)
	cbMulti.SetValues("ts")

	xui.ItemFill(hint(vc.Handle, "多选 chips(每个可点 × 移除, 退格删末尾, 放不下折叠 +N)"))
	cbChips := ui.NewCombobox(0, 0, 0, 0, vc.Handle,
		ui.WithComboboxMultiple(), ui.WithComboboxChips(), ui.WithComboboxPlaceholder("Select frameworks..."),
		ui.WithComboboxItems([]ui.SelectItem{
			{Value: "ts", Text: "TypeScript"}, {Value: "go", Text: "Golang"},
			{Value: "rs", Text: "Rust"}, {Value: "py", Text: "Python"}, {Value: "c", Text: "C"}, {Value: "html", Text: "HTML"},
		}))
	xui.ItemFill(cbChips)
	cbChips.SetValues("ts", "go", "rs", "py")

	xui.ItemFill(hint(vc.Handle, "清除钮(悬停 / 聚焦时替代箭头, 点击清空) + autoHighlight"))
	xui.ItemFill(ui.NewCombobox(0, 0, 0, 0, vc.Handle,
		ui.WithComboboxClear(), ui.WithComboboxAutoHighlight(true),
		ui.WithComboboxPlaceholder("Select framework..."),
		ui.WithComboboxItems([]ui.SelectItem{
			{Value: "next", Text: "Next.js"}, {Value: "svelte", Text: "SvelteKit"},
			{Value: "nuxt", Text: "Nuxt.js"},
		})).SetValue("svelte"))

	xui.ItemFill(hint(vc.Handle, "autoHighlight 关闭(打字不自动高亮, ↓ 或悬停才点亮)"))
	xui.ItemFill(ui.NewCombobox(0, 0, 0, 0, vc.Handle,
		ui.WithComboboxAutoHighlight(false), ui.WithComboboxPlaceholder("Select framework..."),
		ui.WithComboboxItems([]ui.SelectItem{
			{Value: "next", Text: "Next.js"}, {Value: "svelte", Text: "SvelteKit"},
			{Value: "nuxt", Text: "Nuxt.js"},
		})))

	xui.ItemFill(hint(vc.Handle, "校验失败 / 禁用"))
	bad := ui.NewCombobox(0, 0, 0, 0, vc.Handle,
		ui.WithComboboxInvalid(), ui.WithComboboxPlaceholder("必选项未选择"))
	xui.ItemFill(bad)
	xui.ItemFill(ui.NewCombobox(0, 0, 0, 0, vc.Handle,
		ui.WithComboboxDisabled(), ui.WithComboboxPlaceholder("禁用"),
		ui.WithComboboxItems([]ui.SelectItem{{Value: "a", Text: "A"}})))

	// ---- 右列 4: 自动完成(AutoComplete) ----
	_, vac := autoCard(colR.Handle, 10)
	xui.ItemFill(ui.NewCardTitle(0, 0, 0, "自动完成(AutoComplete)", vac.Handle))
	xui.ItemFill(ui.NewCardDescription(0, 0, 0,
		"自由文本 + 实时建议 + 选中回填: 输入文字即值, 失焦 / Esc 保留输入; ↑↓ 移动、Enter 选中高亮项、Esc 关弹层", vac.Handle))

	xui.ItemFill(hint(vac.Handle, "基本: 输入过滤 + 默认高亮首项 + 清除钮 + 事件状态"))
	acVal, searchN, selectN := "", 0, 0
	ac := ui.NewAutoComplete(0, 0, 0, 0, vac.Handle,
		ui.WithAutoCompletePlaceholder("输入城市或邮箱前缀..."),
		ui.WithAutoCompleteClear(),
		ui.WithAutoCompleteItems([]ui.SelectItem{
			{Value: "beijing", Text: "Beijing 北京"},
			{Value: "shanghai", Text: "Shanghai 上海"},
			{Value: "shenzhen", Text: "Shenzhen 深圳"},
			{Value: "hangzhou", Text: "Hangzhou 杭州"},
			{Value: "chengdu", Text: "Chengdu 成都(禁用)", Disabled: true},
			{Value: "alice@example.com", Text: "alice@example.com"},
			{Value: "bob@example.com", Text: "bob@example.com"},
		}))
	xui.ItemFill(ac)
	acState := ui.NewLabel(0, 0, 0, 0, "值: \"\" · 搜索: 0 次 · 选中: 0 次", vac.Handle).SetMuted()
	xui.ItemFill(acState)
	refreshACState := func() {
		acState.SetText(fmt.Sprintf("值: %q · 搜索: %d 次 · 选中: %d 次", acVal, searchN, selectN)).Redraw()
	}
	ac.OnChange(func(v string) { acVal = v; refreshACState() })
	ac.OnSearch(func(v string) { searchN++; refreshACState() })
	ac.OnSelect(func(it ui.SelectItem) { selectN++; refreshACState() })

	xui.ItemFill(hint(vac.Handle, "分组 + 图标 + 禁用项 + 固定弹层宽 280"))
	acGroup := ui.NewAutoComplete(0, 0, 0, 0, vac.Handle,
		ui.WithAutoCompletePlaceholder("输入框架名..."),
		ui.WithAutoCompleteClear(),
		ui.WithAutoCompletePopupWidth(280),
		ui.WithAutoCompleteGroups([]ui.SelectGroup{
			{Label: "前端", Items: []ui.SelectItem{
				{Value: "Next.js", Text: "Next.js", Icon: icons.IconGlobe},
				{Value: "SvelteKit", Text: "SvelteKit", Icon: icons.IconGlobe},
				{Value: "Remix(禁用)", Text: "Remix(禁用)", Icon: icons.IconGlobe, Disabled: true},
			}},
			{Label: "后端", Items: []ui.SelectItem{
				{Value: "Golang", Text: "Golang", Icon: icons.IconServer},
				{Value: "Rust", Text: "Rust", Icon: icons.IconServer},
			}},
		}))
	xui.ItemFill(acGroup)

	xui.ItemFill(hint(vac.Handle, "backfill: ↑↓ 临时回填输入框, Esc 还原, Enter 落值; 关闭默认首项高亮"))
	xui.ItemFill(ui.NewAutoComplete(0, 0, 0, 0, vac.Handle,
		ui.WithAutoCompletePlaceholder("按 ↓ 高亮并临时回填..."),
		ui.WithAutoCompleteBackfill(),
		ui.WithAutoCompleteAutoHighlight(false),
		ui.WithAutoCompleteItems([]ui.SelectItem{
			{Value: "apple", Text: "Apple"},
			{Value: "banana", Text: "Banana"},
			{Value: "cherry", Text: "Cherry"},
		})))

	xui.ItemFill(hint(vac.Handle, "动态建议(OnSearch + SetItems + 关闭内置过滤; 空输入清空候选即不弹层)"))
	acDyn := ui.NewAutoComplete(0, 0, 0, 0, vac.Handle,
		ui.WithAutoCompletePlaceholder("输入任意关键词..."),
		ui.WithAutoCompleteFilterOff())
	xui.ItemFill(acDyn)
	acDyn.OnSearch(func(v string) {
		if strings.TrimSpace(v) == "" {
			acDyn.SetItems(nil)
			return
		}
		acDyn.SetItems([]ui.SelectItem{
			{Value: v + "-docs", Text: "文档: " + v},
			{Value: v + "-faq", Text: "FAQ: " + v},
		})
	})

	xui.ItemFill(hint(vac.Handle, "sm 尺寸 / 校验失败 / 禁用"))
	acMisc := xui.HStack(vac.Handle, 32, 8)
	acSm := ui.NewAutoComplete(0, 0, 0, 0, acMisc.Handle,
		ui.WithAutoCompleteSize(ui.SelectSizeSm),
		ui.WithAutoCompletePlaceholder("sm 尺寸"),
		ui.WithAutoCompleteItems([]ui.SelectItem{{Value: "a", Text: "Alpha"}, {Value: "b", Text: "Beta"}}))
	xui.ItemWidth(acSm, 160)
	acInv := ui.NewAutoComplete(0, 0, 0, 0, acMisc.Handle,
		ui.WithAutoCompleteInvalid(),
		ui.WithAutoCompletePlaceholder("校验失败"),
		ui.WithAutoCompleteItems([]ui.SelectItem{{Value: "a", Text: "Alpha"}, {Value: "b", Text: "Beta"}}))
	xui.ItemWidth(acInv, 160)
	acDis := ui.NewAutoComplete(0, 0, 0, 0, acMisc.Handle,
		ui.WithAutoCompleteDisabled(),
		ui.WithAutoCompletePlaceholder("禁用"),
		ui.WithAutoCompleteItems([]ui.SelectItem{{Value: "a", Text: "Alpha"}}))
	xui.ItemWidth(acDis, 140)

	// ---- 右列 5: 穿梭框 · 扩展(搜索 / 单向 / 分页 / 禁用 / 校验) ----
	_, vTR2 := autoCard(colR.Handle, 10)
	xui.ItemFill(ui.NewCardTitle(0, 0, 0, "穿梭框 · 扩展", vTR2.Handle))
	xui.ItemFill(ui.NewCardDescription(0, 0, 0,
		"双栏搜索 / 单向移除 / 分页 / 整体禁用 / 校验态与 Field 集成", vTR2.Handle))

	xui.ItemFill(hint(vTR2.Handle, "带搜索框(默认不区分大小写包含 Label; Esc 清空)"))
	trSearch := ui.NewTransfer(0, 0, 0, 0, vTR2.Handle,
		ui.WithTransferItems(transferDemoItems(8)),
		ui.WithTransferTargetKeys([]string{"k3", "k6"}),
		ui.WithTransferSearch(),
		ui.WithTransferSearchPlaceholder("搜索 content..."))
	xui.ItemFill(trSearch)
	trSearchState := ui.NewLabel(0, 0, 0, 0, "搜索: (空)", vTR2.Handle).SetMuted()
	xui.ItemFill(trSearchState)
	trSearch.OnSearch(func(dir ui.TransferDirection, value string) {
		trSearchState.SetText(fmt.Sprintf("搜索 %s: %q", dir.String(), value)).Redraw()
	})

	xui.ItemFill(hint(vTR2.Handle, "单向模式(WithTransferOneWay: 右栏行尾移除钮, 只留右移钮)"))
	trOne := ui.NewTransfer(0, 0, 0, 0, vTR2.Handle,
		ui.WithTransferItems(transferDemoItems(6)),
		ui.WithTransferTargetKeys([]string{"k2", "k5"}),
		ui.WithTransferOneWay())
	xui.ItemFill(trOne)

	xui.ItemFill(hint(vTR2.Handle, "分页(每页 5 条) + 搜索"))
	trPage := ui.NewTransfer(0, 0, 0, 0, vTR2.Handle,
		ui.WithTransferItems(transferDemoItems(12)),
		ui.WithTransferTargetKeys([]string{"k11"}),
		ui.WithTransferSearch(),
		ui.WithTransferPagination(5))
	xui.ItemFill(trPage)

	xui.ItemFill(hint(vTR2.Handle, "整体禁用 / 校验失败"))
	trDis := ui.NewTransfer(0, 0, 0, 0, vTR2.Handle,
		ui.WithTransferItems(transferDemoItems(5)),
		ui.WithTransferTargetKeys([]string{"k2"}),
		ui.WithTransferHeight(220),
		ui.WithTransferDisabled())
	xui.ItemFill(trDis)
	trInv := ui.NewTransfer(0, 0, 0, 0, vTR2.Handle,
		ui.WithTransferItems(transferDemoItems(5)),
		ui.WithTransferTargetKeys([]string{"k3"}),
		ui.WithTransferHeight(220),
		ui.WithTransferInvalid())
	xui.ItemFill(trInv)

	xui.ItemFill(hint(vTR2.Handle, "Field 必填校验(FieldValue / SetFieldState 级联禁用)"))
	trFieldWrap := ui.NewField(0, 0, 0, 0, vTR2.Handle,
		ui.WithFieldRequired(), ui.WithFieldRequiredMessage("请选择至少一项到目标栏"))
	xui.ItemFill(trFieldWrap)
	trFieldWrap.Label("目标条目")
	trField := ui.NewTransfer(0, 0, 0, 0, trFieldWrap.Handle,
		ui.WithTransferItems(transferDemoItems(4)),
		ui.WithTransferHeight(240))
	xui.ItemFill(trField)
	trFieldWrap.Attach(trField)
	trFieldErr := ui.NewFieldError(0, 0, 0, 0, trFieldWrap.Handle)
	xui.ItemFill(trFieldErr)
	trFieldWrap.AttachError(trFieldErr)
	trFieldState := ui.NewLabel(0, 0, 0, 0, "校验: (尚未校验)", vTR2.Handle).SetMuted()
	xui.ItemFill(trFieldState)
	trFieldBtnRow := xui.HStack(vTR2.Handle, ui.ButtonSizeSm.Height()+1, 8)
	trDisBtn := ui.NewButton(0, 0, 0, 0, "切换禁用", trFieldBtnRow.Handle,
		ui.WithVariant(ui.ButtonOutline), ui.WithSize(ui.ButtonSizeSm))
	trDisBtn.AddEvent_BnClick(func(hEle int, pbHandled *bool) int {
		trDis.SetDisabled(!trDis.Disabled())
		return 0
	})
	trFieldBtn := ui.NewButton(0, 0, 0, 0, "校验必填", trFieldBtnRow.Handle,
		ui.WithVariant(ui.ButtonOutline), ui.WithSize(ui.ButtonSizeSm))
	trFieldBtn.AddEvent_BnClick(func(hEle int, pbHandled *bool) int {
		if trFieldWrap.Validate() {
			trFieldState.SetText("校验: 通过(" + trField.FieldValue() + ")")
		} else {
			trFieldState.SetText("校验: 未通过")
		}
		trFieldState.Redraw()
		return 0
	})

	// ---- 右列 6: 提及(Mentions) ----
	_, vM := autoCard(colR.Handle, 10)
	xui.ItemFill(ui.NewCardTitle(0, 0, 0, "提及(Mentions)", vM.Handle))
	xui.ItemFill(ui.NewCardDescription(0, 0, 0,
		"输入 @ 触发成员建议: 过滤 / 选中回填与 split / OnSearch 异步 / ↑↓ Enter Esc; 弹层锚定前缀行, 不抢输入焦点", vM.Handle))

	xui.ItemFill(hint(vM.Handle, "基本: 输入 @ 触发, 候选过滤, 选中回填; OnChange / OnSearch / OnSelect 状态 + ParseMentions"))
	mentionVal, mentionSearch, mentionSelect := "", 0, 0
	m1 := ui.NewMentions(0, 0, 0, 0, vM.Handle,
		ui.WithMentionsPlaceholder("输入 @ 提及成员..."),
		ui.WithMentionsClear(),
		ui.WithMentionsItems(mentionsDemoItems()))
	xui.ItemFill(m1)
	m1State := ui.NewLabel(0, 0, 0, 0, "值: \"\" · 搜索: 0 次 · 选中: 0 次 · 解析: (无)", vM.Handle).SetMuted()
	xui.ItemFill(m1State)
	refreshMState := func() {
		var parsed []string
		for _, e := range ui.ParseMentions(mentionVal, nil, "") {
			parsed = append(parsed, e.Prefix+e.Value)
		}
		p := "(无)"
		if len(parsed) > 0 {
			p = strings.Join(parsed, " ")
		}
		m1State.SetText(fmt.Sprintf("值: %q · 搜索: %d 次 · 选中: %d 次 · 解析: %s",
			mentionVal, mentionSearch, mentionSelect, p)).Redraw()
	}
	m1.OnChange(func(v string) { mentionVal = v; refreshMState() })
	m1.OnSearch(func(text, prefix string) { mentionSearch++; refreshMState() })
	m1.OnSelect(func(it ui.MentionsItem, prefix string) { mentionSelect++; refreshMState() })

	xui.ItemFill(hint(vM.Handle, "多前缀(@ 与 #) + 自动大小(2~5 行) + 清除钮"))
	m2 := ui.NewMentions(0, 0, 0, 0, vM.Handle,
		ui.WithMentionsPlaceholder("输入 @ 或 # ..."),
		ui.WithMentionsPrefix("@", "#"),
		ui.WithMentionsAutoSize(),
		ui.WithMentionsRows(2),
		ui.WithMentionsMaxRows(5),
		ui.WithMentionsClear(),
		ui.WithMentionsItems(mentionsDemoItems()))
	xui.ItemFill(m2)

	xui.ItemFill(hint(vM.Handle, "异步加载(OnSearch 里 SetLoading + 延迟 SetItems) + 自定义过滤(按 Label)"))
	mAsync := ui.NewMentions(0, 0, 0, 0, vM.Handle,
		ui.WithMentionsPlaceholder("输入 @ 搜索成员(异步)..."),
		ui.WithMentionsFilter(func(input string, it ui.MentionsItem) bool {
			return strings.Contains(strings.ToLower(it.Label), strings.ToLower(input))
		}))
	xui.ItemFill(mAsync)
	mAsync.OnSearch(func(text, prefix string) {
		mAsync.SetLoading(true)
		app.AfterFunc(500*time.Millisecond, func() {
			mAsync.SetLoading(false)
			var out []ui.MentionsItem
			for _, it := range mentionsDemoItems() {
				if strings.Contains(strings.ToLower(it.Label), strings.ToLower(text)) {
					out = append(out, it)
				}
			}
			mAsync.SetItems(out)
		})
	})

	xui.ItemFill(hint(vM.Handle, "placement top(向上展开) + 自定义分隔符 split \", \" + 禁用 / 只读 / 校验"))
	mTop := ui.NewMentions(0, 0, 0, 0, vM.Handle,
		ui.WithMentionsPlacement(ui.MentionsPlacementTop),
		ui.WithMentionsSplit(", "),
		ui.WithMentionsPlaceholder("向上展开, 选中后以 \", \" 分隔"),
		ui.WithMentionsItems(mentionsDemoItems()))
	xui.ItemFill(mTop)
	xui.ItemFill(ui.NewMentions(0, 0, 0, 0, vM.Handle,
		ui.WithMentionsValue("禁用: @alice "),
		ui.WithMentionsDisabled(),
		ui.WithMentionsItems(mentionsDemoItems())))
	xui.ItemFill(ui.NewMentions(0, 0, 0, 0, vM.Handle,
		ui.WithMentionsValue("只读: @bob "),
		ui.WithMentionsReadOnly(),
		ui.WithMentionsItems(mentionsDemoItems())))
	xui.ItemFill(ui.NewMentions(0, 0, 0, 0, vM.Handle,
		ui.WithMentionsValue("校验失败"),
		ui.WithMentionsInvalid(),
		ui.WithMentionsItems(mentionsDemoItems())))

	xui.ItemFill(hint(vM.Handle, "Field 必填校验(FieldValue / SetFieldState 级联禁用)"))
	mFieldWrap := ui.NewField(0, 0, 0, 0, vM.Handle,
		ui.WithFieldRequired(), ui.WithFieldRequiredMessage("请填写提及内容"))
	xui.ItemFill(mFieldWrap)
	mFieldWrap.Label("提及内容")
	mField := ui.NewMentions(0, 0, 0, 0, mFieldWrap.Handle,
		ui.WithMentionsPlaceholder("输入 @ 提及后校验必填"),
		ui.WithMentionsItems(mentionsDemoItems()))
	xui.ItemFill(mField)
	mFieldWrap.Attach(mField)
	mFieldErr := ui.NewFieldError(0, 0, 0, 0, mFieldWrap.Handle)
	xui.ItemFill(mFieldErr)
	mFieldWrap.AttachError(mFieldErr)
	mFieldState := ui.NewLabel(0, 0, 0, 0, "校验: (尚未校验)", vM.Handle).SetMuted()
	xui.ItemFill(mFieldState)
	mFieldBtnRow := xui.HStack(vM.Handle, ui.ButtonSizeSm.Height()+1, 8)
	mFieldBtn := ui.NewButton(0, 0, 0, 0, "校验必填", mFieldBtnRow.Handle,
		ui.WithVariant(ui.ButtonOutline), ui.WithSize(ui.ButtonSizeSm))
	mFieldBtn.AddEvent_BnClick(func(hEle int, pbHandled *bool) int {
		if mFieldWrap.Validate() {
			mFieldState.SetText("校验: 通过(" + mField.FieldValue() + ")")
		} else {
			mFieldState.SetText("校验: 未通过")
		}
		mFieldState.Redraw()
		return 0
	})
}

// mentionsDemoItems 造一组提及候选项(含一条禁用).
func mentionsDemoItems() []ui.MentionsItem {
	return []ui.MentionsItem{
		{Value: "alice", Label: "Alice(产品)"},
		{Value: "bob", Label: "Bob(前端)"},
		{Value: "charlie", Label: "Charlie(禁用)", Disabled: true},
		{Value: "dave", Label: "Dave(后端)"},
		{Value: "erin", Label: "Erin(设计)"},
		{Value: "frank", Label: "Frank(测试)"},
	}
}

// transferDemoItems 造 n 条演示条目(k1..kn, k4 禁用).
func transferDemoItems(n int) []ui.TransferItem {
	items := make([]ui.TransferItem, 0, n)
	for i := 1; i <= n; i++ {
		items = append(items, ui.TransferItem{
			Key:      fmt.Sprintf("k%d", i),
			Label:    fmt.Sprintf("content%d", i),
			Disabled: i == 4,
		})
	}
	return items
}
