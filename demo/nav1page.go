package main

import (
	"github.com/twgh/xcgui/widget"
	"github.com/twgh/xui"
	ui "github.com/twgh/xui/components"
	"github.com/twgh/xui/icons"
)

// ===== 页 10: 导航1(命令面板 / 下拉菜单 / 右键菜单) =====

// buildCommandCard 命令面板演示; 放导航1页顶部, 保证输入框/条目的命中区无需滚动即可用。
func buildCommandCard(body *widget.LayoutEle) {
	_, vcmd := autoCard(body.Handle, 10)
	xui.ItemFill(ui.NewCardTitle(0, 0, 0, "命令面板", vcmd.Handle))
	xui.ItemFill(ui.NewCardDescription(0, 0, 0,
		"Command: 输入即过滤, ↑/↓ 跳过禁用, Enter 选中, ESC 清空; 列表超高自动滚动", vcmd.Handle))

	cmdRow := xui.HStack(vcmd.Handle, 360, 24)
	cmdStatus := ui.NewLabel(0, 0, 0, 20, "选中: (无)", vcmd.Handle).SetMuted().SetFontSize(14)
	xui.ItemFill(cmdStatus)
	cmd := ui.NewCommand(0, 0, 560, 360, cmdRow.Handle,
		ui.WithCommandOnSelect(func(v string) {
			cmdStatus.SetText("选中: " + v)
			cmdStatus.Redraw(false)
		}))
	sug := cmd.AddGroup("建议")
	sug.AddItem("calendar", "日历", ui.WithCommandItemIcon(icons.IconCalendar), ui.WithCommandItemShortcut("Ctrl+C"))
	sug.AddItem("emoji", "搜索表情", ui.WithCommandItemIcon(icons.IconSmile))
	sug.AddItem("calculator", "计算器", ui.WithCommandItemIcon(icons.IconCalculator), ui.WithCommandItemShortcut("Ctrl+Shift+C"))
	sug.AddItem("user", "用户资料", ui.WithCommandItemIcon(icons.IconUser))
	cmd.AddSeparator()
	set := cmd.AddGroup("设置")
	set.AddItem("profile", "个人资料", ui.WithCommandItemIcon(icons.IconUser), ui.WithCommandItemShortcut("Ctrl+P"))
	set.AddItem("settings", "设置", ui.WithCommandItemIcon(icons.IconSettings), ui.WithCommandItemShortcut("Ctrl+S"))
	set.AddItem("keyboard", "键盘快捷键", ui.WithCommandItemIcon(icons.IconKeyboard), ui.WithCommandItemKeywords("快捷键 hotkey"))
	set.AddItem("help", "帮助与反馈", ui.WithCommandItemIcon(icons.IconCircleHelp))
	set.AddItem("disabled", "禁用条目", ui.WithCommandItemIcon(icons.IconX), ui.WithCommandItemDisabled())

	cmdInfo := xui.VStackWeight(cmdRow.Handle, 1, 10)
	xui.ItemFill(ui.NewLabel(0, 0, 0, 20, "键盘优先", cmdInfo.Handle).SetMedium().SetFontSize(14))
	for _, text := range []string{
		"输入即过滤(不区分大小写, 支持 keywords)",
		"↑/↓ 循环移动, 自动跳过禁用项",
		"Home / End 跳到首尾",
		"Enter 选中并回写状态",
		"ESC 清空搜索词",
	} {
		xui.ItemFill(ui.NewLabel(0, 0, 0, 20, "· "+text, cmdInfo.Handle).SetMuted().SetFontSize(14))
	}
	focusCmd := ui.NewButton(0, 0, 0, 0, "聚焦搜索框", cmdInfo.Handle, ui.WithVariant(ui.ButtonOutline), ui.WithSize(ui.ButtonSizeSm))
	focusCmd.AddEvent_BnClick(func(hEle int, pbHandled *bool) int {
		cmd.Focus()
		return 0
	})
	xui.ItemFill(focusCmd)
}

func buildNav1Page(body *widget.LayoutEle) {
	buildCommandCard(body)

	r := row(body.Handle, 0, gap)

	// ---- 列 1: 下拉菜单 ----
	_, v2 := autoCard(xui.VStack(r.Handle, 1, gap).Handle, 10)
	xui.ItemFill(ui.NewCardTitle(0, 0, 0, "下拉菜单", v2.Handle))
	xui.ItemFill(ui.NewCardDescription(0, 0, 0, "原生菜单承载行为 + 窗口级自绘皮肤", v2.Handle))
	xui.ItemFill(ui.NewLabel(0, 0, 0, 0,
		"条目 / 勾选 / 单选组 / 子菜单 / 快捷键 / 分组标签 / 禁用 / 破坏性", v2.Handle).SetMuted())
	rm := xui.HStack(v2.Handle, 36, 8)
	menuBtn := ui.NewButton(0, 0, 0, 0, "打开菜单", rm.Handle,
		ui.WithVariant(ui.ButtonOutline), ui.WithButtonHasPopup(),
		ui.WithButtonTrailingIcon(icons.IconChevronDown))
	xui.ItemWidth(menuBtn, 120)
	menuBtn.AddEvent_BnClick(func(hEle int, pbHandled *bool) int {
		// PopupAtElement 阻塞到菜单关闭; 期间保持 aria-expanded 的底色, 且不整体下沉。
		menuBtn.SetExpanded(true)
		showDemoMenu(hEle)
		menuBtn.SetExpanded(false)
		return 0
	})
	xui.ItemFill(ui.NewLabel(0, 0, 0, 0, "条目 hover 走 bg-accent, 与表格行 / 树行同一口径", v2.Handle).SetMuted())

	xui.ItemFill(hint(v2.Handle, "定位参数(朝右 + 两侧偏移 8) / 单选组取值 / 整菜单禁用"))
	rpos := xui.HStack(v2.Handle, 36, 8)
	posBtn := ui.NewButton(0, 0, 0, 0, "朝右弹出", rpos.Handle,
		ui.WithVariant(ui.ButtonOutline), ui.WithButtonHasPopup(),
		ui.WithButtonTrailingIcon(icons.IconChevronRight))
	xui.ItemWidth(posBtn, 120)
	posBtn.AddEvent_BnClick(func(hEle int, pbHandled *bool) int {
		posBtn.SetExpanded(true)
		defer posBtn.SetExpanded(false)
		m := ui.NewMenu()
		m.Width(160).Side(ui.MenuSideRight).Align(ui.MenuAlignStart).Offset(8, 0)
		m.Label("密度")
		m.Radio("紧凑", true, ui.MenuGroup(1))
		m.Radio("宽松", false, ui.MenuGroup(1))
		m.OnRadioGroupChange(func(group int32, value string) {
			println("菜单单选组:", group, value)
		})
		m.PopupAtElement(hEle)
		return 0
	})
	disMenuBtn := ui.NewButton(0, 0, 0, 0, "整菜单禁用", rpos.Handle,
		ui.WithVariant(ui.ButtonOutline), ui.WithButtonHasPopup())
	xui.ItemWidth(disMenuBtn, 120)
	disMenuBtn.AddEvent_BnClick(func(hEle int, pbHandled *bool) int {
		disMenuBtn.SetExpanded(true)
		defer disMenuBtn.SetExpanded(false)
		m := ui.NewMenu()
		m.Width(160).SetDisabled(true)
		m.Item("不可用", ui.MenuShortcut("Ctrl+X"))
		m.Item("也不可用")
		m.PopupAtElement(hEle)
		return 0
	})

	// ---- 列 2: 右键菜单 ----
	_, v3 := autoCard(xui.VStack(r.Handle, 1, gap).Handle, 10)
	xui.ItemFill(ui.NewCardTitle(0, 0, 0, "右键菜单", v3.Handle))
	xui.ItemFill(ui.NewCardDescription(0, 0, 0,
		"右键触发区: 含子元素, 每次弹出按状态重建", v3.Handle))
	contextTrigger(v3.Handle)
	xui.ItemFill(ui.NewLabel(0, 0, 0, 0, "前置图标 / inset / 子菜单 / 勾选 / 单选 / 破坏性", v3.Handle).SetMuted())

	// ---- 第三块: 定位对照 / 分裂按钮 / 可选菜单 ----
	r2 := row(body.Handle, 0, gap)
	_, v4 := autoCard(xui.VStack(r2.Handle, 1, gap).Handle, 10)
	xui.ItemFill(ui.NewCardTitle(0, 0, 0, "下拉菜单 · 对照示例", v4.Handle))
	xui.ItemFill(ui.NewCardDescription(0, 0, 0,
		"12 向定位 / 分裂按钮(含 loading) / 可选菜单(Check·Radio) / 禁用子菜单", v4.Handle))
	menuEventStatus := ui.NewLabel(0, 0, 0, 20, "最近菜单操作: (无)", v4.Handle).SetMuted().SetFontSize(14)
	setMenuEventStatus := func(s string) {
		menuEventStatus.SetText("最近菜单操作: " + s)
		menuEventStatus.Redraw(false)
	}
	onOff := func(on bool) string {
		if on {
			return "开启"
		}
		return "关闭"
	}
	xui.ItemFill(menuEventStatus)

	xui.ItemFill(hint(v4.Handle, "12 向定位(Side × Align; 放不下自动翻转并夹进工作区)"))
	placements := []struct {
		name  string
		side  ui.MenuSide
		align ui.MenuAlign
	}{
		{"bottomLeft", ui.MenuSideBottom, ui.MenuAlignStart},
		{"bottom", ui.MenuSideBottom, ui.MenuAlignCenter},
		{"bottomRight", ui.MenuSideBottom, ui.MenuAlignEnd},
		{"topLeft", ui.MenuSideTop, ui.MenuAlignStart},
		{"top", ui.MenuSideTop, ui.MenuAlignCenter},
		{"topRight", ui.MenuSideTop, ui.MenuAlignEnd},
		{"leftTop", ui.MenuSideLeft, ui.MenuAlignStart},
		{"left", ui.MenuSideLeft, ui.MenuAlignCenter},
		{"leftBottom", ui.MenuSideLeft, ui.MenuAlignEnd},
		{"rightTop", ui.MenuSideRight, ui.MenuAlignStart},
		{"right", ui.MenuSideRight, ui.MenuAlignCenter},
		{"rightBottom", ui.MenuSideRight, ui.MenuAlignEnd},
	}
	for rowIdx := 0; rowIdx < 2; rowIdx++ {
		pr := xui.HStack(v4.Handle, 36, 8)
		for _, pl := range placements[rowIdx*6 : rowIdx*6+6] {
			pl := pl
			posBtn := ui.NewButton(0, 0, 0, 0, pl.name, pr.Handle,
				ui.WithSize(ui.ButtonSizeSm), ui.WithVariant(ui.ButtonOutline), ui.WithButtonHasPopup())
			posBtn.AddEvent_BnClick(func(hEle int, _ *bool) int {
				posBtn.SetExpanded(true)
				posBtn.Redraw(true)
				m := ui.NewMenu()
				m.Width(176).Side(pl.side).Align(pl.align)
				m.Label("placement: " + pl.name)
				m.Item("菜单项 A", ui.MenuOnSelect(func() { setMenuEventStatus("定位 " + pl.name + " / A") }))
				m.Item("菜单项 B", ui.MenuOnSelect(func() { setMenuEventStatus("定位 " + pl.name + " / B") }))
				m.Item("菜单项 C")
				m.PopupAtElement(hEle)
				posBtn.SetExpanded(false)
				return 0
			})
		}
	}

	xui.ItemFill(hint(v4.Handle, "分裂按钮(Dropdown.Button): ButtonGroup + 左主按钮 + 右图标触发钮; loading 走 Button 选项"))
	rs := xui.HStack(v4.Handle, 36, 16)
	bgSplit := ui.NewButtonGroup(rs.Handle)
	splitMain := ui.NewButton(0, 0, 0, 0, "提交", bgSplit.Handle, ui.WithVariant(ui.ButtonOutline))
	splitMain.AddEvent_BnClick(func(hEle int, _ *bool) int {
		setMenuEventStatus("分裂按钮 / 主按钮提交")
		return 0
	})
	splitMore := ui.NewButton(0, 0, 0, 0, "", bgSplit.Handle,
		ui.WithSize(ui.ButtonSizeIcon), ui.WithIcon(icons.IconMoreHorizontal),
		ui.WithVariant(ui.ButtonOutline), ui.WithButtonHasPopup())
	splitMore.AddEvent_BnClick(func(hEle int, _ *bool) int {
		splitMore.SetExpanded(true)
		splitMore.Redraw(true)
		m := ui.NewMenu()
		m.Width(176)
		m.Item("重新提交", ui.MenuIcon(icons.IconRotateCw), ui.MenuOnSelect(func() {
			setMenuEventStatus("分裂按钮 / 重新提交")
		}))
		m.Item("取消任务", ui.MenuIcon(icons.IconX), ui.MenuDestructive(), ui.MenuOnSelect(func() {
			setMenuEventStatus("分裂按钮 / 取消任务")
		}))
		m.PopupAtElement(hEle)
		splitMore.SetExpanded(false)
		return 0
	})
	bgLoading := ui.NewButtonGroup(rs.Handle)
	loadMain := ui.NewButton(0, 0, 0, 0, "提交中", bgLoading.Handle,
		ui.WithVariant(ui.ButtonPrimary), ui.WithButtonLoading())
	loadMain.Enable(false)
	loadMore := ui.NewButton(0, 0, 0, 0, "", bgLoading.Handle,
		ui.WithSize(ui.ButtonSizeIcon), ui.WithIcon(icons.IconMoreHorizontal),
		ui.WithVariant(ui.ButtonPrimary), ui.WithButtonHasPopup())
	loadMore.AddEvent_BnClick(func(hEle int, _ *bool) int {
		loadMore.SetExpanded(true)
		loadMore.Redraw(true)
		m := ui.NewMenu()
		m.Width(176)
		m.Label("提交中")
		m.Item("查看进度", ui.MenuOnSelect(func() {
			setMenuEventStatus("loading 分裂按钮 / 查看进度")
		}))
		m.PopupAtElement(hEle)
		loadMore.SetExpanded(false)
		return 0
	})

	xui.ItemFill(hint(v4.Handle, "可选菜单(selectable): Check 多选 / Radio 单选组 / 禁用子菜单"))
	rc := xui.HStack(v4.Handle, 36, 8)
	optLine, optGrid := true, false
	density := "紧凑"
	selBtn := ui.NewButton(0, 0, 0, 0, "可选菜单", rc.Handle,
		ui.WithVariant(ui.ButtonOutline), ui.WithButtonHasPopup(),
		ui.WithButtonTrailingIcon(icons.IconChevronDown))
	selBtn.AddEvent_BnClick(func(hEle int, _ *bool) int {
		selBtn.SetExpanded(true)
		selBtn.Redraw(true)
		m := ui.NewMenu()
		m.Width(176)
		m.Label("显示")
		m.Check("显示行号", optLine, ui.MenuOnCheck(func(on bool) {
			optLine = on
			setMenuEventStatus("显示行号 = " + onOff(on))
		}))
		m.Check("显示网格", optGrid, ui.MenuOnCheck(func(on bool) {
			optGrid = on
			setMenuEventStatus("显示网格 = " + onOff(on))
		}))
		m.Separator()
		m.Label("密度(单选组)")
		m.Radio("紧凑", density == "紧凑", ui.MenuGroup(1))
		m.Radio("宽松", density == "宽松", ui.MenuGroup(1))
		m.OnRadioGroupChange(func(_ int32, value string) {
			density = value
			setMenuEventStatus("密度 = " + value)
		})
		m.Separator()
		m.Sub("高级选项(禁用子菜单)", func(s *ui.Menu) {
			s.Item("不可展开的子项")
		}, ui.MenuDisabled())
		m.PopupAtElement(hEle)
		selBtn.SetExpanded(false)
		return 0
	})
	xui.ItemFill(ui.NewLabel(0, 0, 0, 0,
		"点选后重开可见状态保留(菜单一次性对象, 状态由调用方持有)", v4.Handle).SetMuted())
}
