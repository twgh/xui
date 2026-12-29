package main

import (
	"fmt"

	"github.com/twgh/xcgui/widget"
	"github.com/twgh/xui"
	ui "github.com/twgh/xui/components"
	"github.com/twgh/xui/icons"
)

// ===== 页 11: 导航2(标签页 / 面包屑 / 分页) =====

func buildNav2Page(body *widget.LayoutEle) {
	r := row(body.Handle, 0, gap)

	// ---- 列 1: 标签页 ----
	_, v := autoCard(xui.VStack(r.Handle, 1, gap).Handle, 10)
	xui.ItemFill(ui.NewCardTitle(0, 0, 0, "标签页", v.Handle))
	xui.ItemFill(ui.NewCardDescription(0, 0, 0, "default / line 两个变体 + 纵向取向; 行内图标、单标签禁用、点击回调、键盘导航", v.Handle))

	xui.ItemFill(hint(v.Handle, "default · 行内图标 / 单项禁用"))
	tabs := ui.NewTabsItems(0, 0, 240, v.Handle, []ui.TabsItem{
		{Text: "账户", Icon: icons.Path("user")},
		{Text: "密码", Icon: icons.Path("lock"), Disabled: true},
		{Text: "通知", Icon: icons.Path("bell")},
	}, ui.WithTabsValues("account", "password", "notice"))
	xui.ItemWidth(tabs, 240)
	panel := ui.NewLabel(0, 0, 0, 0, "账户设置面板", v.Handle).SetMuted()
	xui.ItemFill(panel)
	tabs.OnChange(func(i int32) {
		panel.SetText([]string{"账户设置面板", "密码设置面板", "通知设置面板"}[i]).Redraw()
	})

	xui.ItemFill(hint(v.Handle, "line(切换时指示条 150ms 从旧标签滑到新标签)"))
	// Tabs 的标签宽度按创建时给的 cx 等分, 不能被布局拉伸, 所以用固定宽度
	lineTabs := ui.NewTabs(0, 0, 200, v.Handle, []string{"概览", "详情"},
		ui.WithTabsVariant(ui.TabsLine), ui.WithTabsActive(1))
	xui.ItemWidth(lineTabs, 200)

	xui.ItemFill(hint(v.Handle, "选中项被禁用 → 自动回退到最近可用"))
	fbTabs := ui.NewTabs(0, 0, 200, v.Handle, []string{"一", "二", "三"}, ui.WithTabsActive(1))
	xui.ItemWidth(fbTabs, 200)
	fbInfo := ui.NewLabel(0, 0, 0, 20, "当前: 二", v.Handle).SetMuted().SetFontSize(14)
	xui.ItemFill(fbInfo)
	fbTabs.OnChange(func(i int32) {
		fbInfo.SetText(fmt.Sprintf("当前: %d", i)).Redraw()
	})
	fbRow := xui.HStack(v.Handle, ui.ButtonSizeXs.Height()+1, 8)
	toggleDis := ui.NewButton(0, 0, 0, 0, "禁用/启用「二」", fbRow.Handle, ui.WithSize(ui.ButtonSizeXs),
		ui.WithVariant(ui.ButtonOutline))
	xui.ItemWidth(toggleDis, 132)
	toggleDis.AddEvent_BnClick(func(hEle int, pbHandled *bool) int {
		fbTabs.SetDisabled(1, !fbTabs.Disabled(1))
		return 0
	})

	xui.ItemFill(hint(v.Handle, "可否决切换 / 无选中: 「发布」被拦下, 按钮可清空选中"))
	vetoTabs := ui.NewTabs(0, 0, 200, v.Handle, []string{"草稿", "预览", "发布"},
		ui.WithTabsValues("draft", "preview", "publish"))
	xui.ItemWidth(vetoTabs, 200)
	vetoInfo := ui.NewLabel(0, 0, 0, 20, "当前: draft", v.Handle).SetMuted().SetFontSize(14)
	xui.ItemFill(vetoInfo)
	vetoTabs.OnValueChangeVeto(func(v string) bool { return v != "publish" })
	vetoTabs.OnValueChange(func(v string) {
		if v == "" {
			v = "(无选中)"
		}
		vetoInfo.SetText("当前: " + v).Redraw()
	})
	vclear := ui.NewButton(0, 0, 0, 0, "清除选中", v.Handle, ui.WithSize(ui.ButtonSizeXs))
	xui.ItemWidth(vclear, 84)
	vclear.AddEvent_BnClick(func(hEle int, pbHandled *bool) int {
		vetoTabs.ClearActive()
		return 0
	})

	xui.ItemFill(hint(v.Handle, "点击回调(OnTabClick): 再点当前项只显示「点击」, 不触发 OnChange"))
	clickTabs := ui.NewTabs(0, 0, 200, v.Handle, []string{"概览", "详情", "日志"})
	xui.ItemWidth(clickTabs, 200)
	clickInfo := ui.NewLabel(0, 0, 0, 20, "当前: 概览", v.Handle).SetMuted().SetFontSize(14)
	xui.ItemFill(clickInfo)
	clickTabs.OnTabClick(func(i int32) {
		clickInfo.SetText(fmt.Sprintf("点击: %d", i)).Redraw()
	})
	clickTabs.OnChange(func(i int32) {
		clickInfo.SetText(fmt.Sprintf("切换: %d", i)).Redraw()
	})

	xui.ItemFill(hint(v.Handle, "可关闭 / 可新增: 概览固定不可关, 点 × 关闭, 点 + 新增并选中"))
	pinned := false
	editTabs := ui.NewTabsItems(0, 0, 320, v.Handle, []ui.TabsItem{
		{Text: "概览", Closable: &pinned},
		{Text: "详情"},
		{Text: "日志"},
	}, ui.WithTabsClosable(), ui.WithTabsAddable())
	xui.ItemWidth(editTabs, 320)
	editInfo := ui.NewLabel(0, 0, 0, 20, "当前: 0", v.Handle).SetMuted().SetFontSize(14)
	xui.ItemFill(editInfo)
	editTabs.OnChange(func(i int32) {
		if i < 0 {
			editInfo.SetText("当前: (无选中)").Redraw()
			return
		}
		editInfo.SetText(fmt.Sprintf("当前: %d", i)).Redraw()
	})
	added := 0
	editTabs.OnTabAdd(func() {
		added++
		idx := editTabs.AddTab(ui.TabsItem{Text: fmt.Sprintf("新%d", added)})
		editTabs.SetActive(idx)
	})

	xui.ItemFill(hint(v.Handle, "纵向 · 图标"))
	vTabs := ui.NewTabsItems(0, 0, 112, v.Handle, []ui.TabsItem{
		{Text: "账户", Icon: icons.Path("user")},
		{Text: "密码", Icon: icons.Path("lock")},
		{Text: "通知", Icon: icons.Path("bell")},
	}, ui.WithTabsVertical())
	xui.ItemWidth(vTabs, 112)

	xui.ItemFill(desc(v.Handle, "键盘: 整块列表是一个 Tab 站点, ←/→ 或 ↑/↓ 移动焦点, Home/End 首末; 默认(automatic)移动即切换, WithTabsManual 则 Enter/Space 才切换。"))

	// ---- 分页 ----
	_, v5 := autoCard(body.Handle, 10)
	xui.ItemFill(ui.NewCardTitle(0, 0, 0, "分页", v5.Handle))
	xui.ItemFill(ui.NewCardDescription(0, 0, 0,
		"折叠采用恒定槽位(默认 7 槽 / 紧凑 5 槽): 首段/中段/末段占位宽度一致, 连点同一坐标不会点空", v5.Handle))
	xui.ItemFill(desc(v5.Handle, "Tab 进入后用 ←/→ 移动、Home/End 首末、Enter/空格翻页; 焦点环只在键盘操作时出现。"))

	pagInfo := ui.NewLabel(0, 0, 0, 0, "", v5.Handle).SetMuted()
	xui.ItemFill(pagInfo)
	pag := ui.NewPagination(0, 0, 0, 0, v5.Handle,
		ui.WithPrevText("上一页"), ui.WithNextText("下一页"))
	xui.ItemFill(pag)
	pagInfo.SetText("共 120 条 · 每页 10 条 · 当前第 5 页")
	pag.SetTotal(120)
	pag.SetPageSize(10)
	pag.SetPage(5)
	pag.OnChange(func(p int) {
		pagInfo.SetText(fmt.Sprintf("共 120 条 · 每页 10 条 · 当前第 %d 页", p))
		pagInfo.Redraw(false)
	})

	// 简洁(只有页码) / 仅上一页下一页 / 只留 chevron 三种形态, 对应文档的三个示例
	xui.ItemFill(hint(v5.Handle, "简洁: 只有页码(WithPaginationSimple)"))
	pagSimple := ui.NewPagination(0, 0, 0, 0, v5.Handle, ui.WithPaginationSimple())
	xui.ItemFill(pagSimple)
	pagSimple.SetTotal(50)

	xui.ItemFill(hint(v5.Handle, "仅导航: 上一页 / 下一页(WithPaginationNavOnly, 配合每页行数)"))
	pagNav := ui.NewPagination(0, 0, 0, 0, v5.Handle,
		ui.WithPaginationNavOnly(), ui.WithPrevText("上一页"), ui.WithNextText("下一页"))
	xui.ItemFill(pagNav)
	pagNav.SetTotal(120)

	xui.ItemFill(hint(v5.Handle, "只留图标(WithPaginationHideText)"))
	pagIcon := ui.NewPagination(0, 0, 0, 0, v5.Handle, ui.WithPaginationHideText())
	xui.ItemFill(pagIcon)
	pagIcon.SetTotal(120)

	// 尺寸档 / 紧凑槽位 / 对齐(antd size / showLessItems / align)
	xui.ItemFill(hint(v5.Handle, "尺寸档 sm 28(WithPaginationSize)"))
	pagSm := ui.NewPagination(0, 0, 0, 0, v5.Handle,
		ui.WithPaginationSize(ui.SelectSizeSm), ui.WithPrevText("上一页"), ui.WithNextText("下一页"))
	xui.ItemFill(pagSm)
	pagSm.SetTotal(120)
	pagSm.SetPage(5)

	xui.ItemFill(hint(v5.Handle, "紧凑槽位: 折叠从 7 槽缩到 5 槽(WithPaginationCompact)"))
	pagCompact := ui.NewPagination(0, 0, 0, 0, v5.Handle,
		ui.WithPaginationCompact(), ui.WithPrevText("上一页"), ui.WithNextText("下一页"))
	xui.ItemFill(pagCompact)
	pagCompact.SetTotal(200)
	pagCompact.SetPage(10)

	xui.ItemFill(hint(v5.Handle, "对齐: 靠左 / 靠右(WithPaginationAlign)"))
	pagStart := ui.NewPagination(0, 0, 0, 0, v5.Handle,
		ui.WithPaginationAlign(ui.PaginationAlignStart), ui.WithPaginationSimple())
	xui.ItemFill(pagStart)
	pagStart.SetTotal(80)
	pagStart.SetPage(3)
	pagEnd := ui.NewPagination(0, 0, 0, 0, v5.Handle,
		ui.WithPaginationAlign(ui.PaginationAlignEnd), ui.WithPaginationSimple())
	xui.ItemFill(pagEnd)
	pagEnd.SetTotal(80)
	pagEnd.SetPage(3)

	// 整体禁用 / 单页隐藏(antd disabled / hideOnSinglePage)
	xui.ItemFill(hint(v5.Handle, "整体禁用(WithPaginationDisabled)"))
	pagDis := ui.NewPagination(0, 0, 0, 0, v5.Handle,
		ui.WithPaginationDisabled(), ui.WithPrevText("上一页"), ui.WithNextText("下一页"))
	xui.ItemFill(pagDis)
	pagDis.SetTotal(120)
	pagDis.SetPage(3)

	xui.ItemFill(hint(v5.Handle, "单页隐藏: 条数 5 ↔ 50(WithPaginationHideOnSinglePage)"))
	pagHideInfo := ui.NewLabel(0, 0, 0, 0, "共 5 条 · 1 页 · 已隐藏", v5.Handle).SetMuted()
	xui.ItemFill(pagHideInfo)
	pagHide := ui.NewPagination(0, 0, 0, 0, v5.Handle,
		ui.WithPaginationHideOnSinglePage(), ui.WithPrevText("上一页"), ui.WithNextText("下一页"))
	xui.ItemFill(pagHide)
	pagHide.SetTotal(5)
	toggleHide := ui.NewButton(0, 0, 0, 0, "切换条数(5 / 50)", v5.Handle,
		ui.WithSize(ui.ButtonSizeXs), ui.WithVariant(ui.ButtonOutline))
	xui.ItemWidth(toggleHide, 148)
	hideTotal := 5
	toggleHide.AddEvent_BnClick(func(hEle int, pbHandled *bool) int {
		if hideTotal == 5 {
			hideTotal = 50
		} else {
			hideTotal = 5
		}
		pagHide.SetTotal(hideTotal)
		if pagHide.PageCount() <= 1 {
			pagHideInfo.SetText("共 5 条 · 1 页 · 已隐藏")
		} else {
			pagHideInfo.SetText(fmt.Sprintf("共 %d 条 · %d 页 · 分页条已展开", hideTotal, pagHide.PageCount()))
		}
		pagHideInfo.Redraw(false)
		return 0
	})

	// DataTable 页脚: 快速跳转 + 总数区间格式化
	xui.ItemFill(hint(v5.Handle, "数据表页脚: 跳至 [ ] 页 + 总数区间(WithDataTableQuickJumper / WithDataTableTotalFormatter)"))
	jumpDT := ui.NewDataTable(0, 0, 0, 0, v5.Handle, []ui.DataColumn{
		{Title: "编号", Width: 72},
		{Title: "名称"},
	}, ui.WithDataTableNoSearch(),
		ui.WithDataTablePageSize(5),
		ui.WithDataTablePageSizes(5, 10),
		ui.WithDataTableQuickJumper(),
		ui.WithDataTableTotalFormatter(func(total, from, to int) string {
			return fmt.Sprintf("第 %d-%d 条 / 共 %d 条", from, to, total)
		}))
	xui.ItemFill(jumpDT)
	jumpRows := make([][]string, 0, 23)
	for i := 1; i <= 23; i++ {
		jumpRows = append(jumpRows, []string{fmt.Sprintf("T-%02d", i), fmt.Sprintf("示例记录 %d", i)})
	}
	jumpDT.SetRows(jumpRows)

	// DataTable 页脚: 改每页行数保留位置(antd recommendPage)
	xui.ItemFill(hint(v5.Handle, "数据表: 改每页行数保留位置(WithDataTableKeepPageOnResize)"))
	keepInfo := ui.NewLabel(0, 0, 0, 0, "", v5.Handle).SetMuted()
	xui.ItemFill(keepInfo)
	keepDT := ui.NewDataTable(0, 0, 0, 0, v5.Handle, []ui.DataColumn{
		{Title: "编号", Width: 72},
		{Title: "名称"},
	}, ui.WithDataTableNoSearch(),
		ui.WithDataTablePageSize(5),
		ui.WithDataTablePageSizes(5, 10, 20),
		ui.WithDataTableKeepPageOnResize())
	xui.ItemFill(keepDT)
	keepRows := make([][]string, 0, 43)
	for i := 1; i <= 43; i++ {
		keepRows = append(keepRows, []string{fmt.Sprintf("K-%02d", i), fmt.Sprintf("保位示例 %d", i)})
	}
	keepDT.SetRows(keepRows)
	updateKeepInfo := func() {
		keepInfo.SetText(fmt.Sprintf("第 %d / %d 页 · 每页 %d 行",
			keepDT.Page()+1, keepDT.PageCount(), keepDT.PageSize()))
		keepInfo.Redraw(false)
	}
	keepDT.OnPageChange(func(p int) { updateKeepInfo() })
	updateKeepInfo()

	// ---- 列 2: 面包屑 ----
	_, vbc := autoCard(xui.VStack(r.Handle, 1, gap).Handle, 10)
	xui.ItemFill(ui.NewCardTitle(0, 0, 0, "面包屑", vbc.Handle))
	xui.ItemFill(ui.NewCardDescription(0, 0, 0,
		"Breadcrumb: 链接 muted → 悬停过渡到前景色; 分隔符可用 14px 图标或文字; 条目间距 6, 列表间距 10 并自动换行", vbc.Handle))

	bcInfo := ui.NewLabel(0, 0, 0, 20, "点击任意链接查看回调", vbc.Handle).SetFontSize(14).SetMuted()
	xui.ItemFill(bcInfo)

	xui.ItemFill(hint(vbc.Handle, "完整路径"))
	bc := ui.NewBreadcrumb(0, 0, 0, 0, vbc.Handle)
	xui.ItemFill(bc)
	addBCLink := func(text string) {
		it := ui.NewBreadcrumbItem(bc.Handle)
		ui.NewBreadcrumbLink(it.Handle, text).OnClick(func() {
			bcInfo.SetText("点击了「" + text + "」").Redraw(false)
		})
	}
	addBCLink("首页")
	ui.NewBreadcrumbSeparator(bc.Handle)
	addBCLink("组件")
	ui.NewBreadcrumbSeparator(bc.Handle)
	itCur := ui.NewBreadcrumbItem(bc.Handle)
	ui.NewBreadcrumbPage(itCur.Handle, "面包屑")

	xui.ItemFill(hint(vbc.Handle, "自定义分隔符「/」+ 可点击省略号(36×36, 进 Tab 链、Enter 触发)"))
	bc2 := ui.NewBreadcrumb(0, 0, 0, 0, vbc.Handle)
	xui.ItemFill(bc2)
	itHome := ui.NewBreadcrumbItem(bc2.Handle)
	ui.NewBreadcrumbLink(itHome.Handle, "首页")
	ui.NewBreadcrumbSeparatorText(bc2.Handle, "/")
	itEll := ui.NewBreadcrumbItem(bc2.Handle)
	ui.NewBreadcrumbEllipsis(itEll.Handle, ui.WithBreadcrumbEllipsisOnClick(func() {
		bcInfo.SetText("点击了省略号(可挂菜单)").Redraw(false)
	}))
	ui.NewBreadcrumbSeparatorText(bc2.Handle, "/")
	itSet := ui.NewBreadcrumbItem(bc2.Handle)
	ui.NewBreadcrumbLink(itSet.Handle, "设置")
	ui.NewBreadcrumbSeparatorText(bc2.Handle, "/")
	itMe := ui.NewBreadcrumbItem(bc2.Handle)
	ui.NewBreadcrumbPage(itMe.Handle, "个人资料")
}
