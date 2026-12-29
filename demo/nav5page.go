package main

import (
	"github.com/twgh/xcgui/widget"
	"github.com/twgh/xui"
	ui "github.com/twgh/xui/components"
	"github.com/twgh/xui/icons"
)

// ===== 页 14: 导航5(导航菜单 / 菜单栏) =====

func buildNav5Page(body *widget.LayoutEle) {
	// ---- 导航菜单(共享视口) ----
	_, vn := autoCard(body.Handle, 10)
	xui.ItemFill(ui.NewCardTitle(0, 0, 0, "导航菜单", vn.Handle))
	xui.ItemFill(ui.NewCardDescription(0, 0, 0,
		"共享视口贴在列表下方: 悬停 50ms 打开、离开 50ms 收起; 切换菜单时视口随内容收放, 新页面从切换方向滑入; 当前页内容链接与所属顶级项都带当前页底色(SetActive)", vn.Handle))
	navStatus := ui.NewLabel(0, 0, 0, 20, "尚未选择链接", vn.Handle).SetFontSize(14).SetMuted()
	xui.ItemFill(navStatus)
	setNavStatus := func(text string) { navStatus.SetText(text).Redraw(false) }
	navState := ui.NewLabel(0, 0, 0, 20, "菜单: 已收起", vn.Handle).SetFontSize(14).SetMuted()
	xui.ItemFill(navState)

	var startItem, compItem, docItem *ui.NavigationMenuItem
	var activeNav *ui.NavigationMenuLink
	setTopActive := func(target *ui.NavigationMenuItem) {
		for _, item := range []*ui.NavigationMenuItem{startItem, compItem, docItem} {
			if item != nil {
				item.SetActive(item == target)
			}
		}
	}
	setNavActive := func(l *ui.NavigationMenuLink, top *ui.NavigationMenuItem, text string) {
		if activeNav != nil && activeNav != l {
			activeNav.SetActive(false)
		}
		activeNav = l
		if l != nil {
			l.SetActive(true)
		}
		setTopActive(top)
		setNavStatus(text)
	}

	nav := ui.NewNavigationMenu(vn.Handle)
	startItem = nav.AddMenu("开始使用", func(c *ui.NavigationMenuContent) {
		var l1, l2, l3 *ui.NavigationMenuLink
		l1 = c.Link("组件介绍", "可复用的自绘组件, 基于 xcgui 构建", func() {
			setNavActive(l1, startItem, "开始使用 / 组件介绍")
		})
		// 初始当前页是「开始使用 / 组件介绍」: 还没切换过栏目时, 首次建内容勾上 l1.
		if activeNav == nil && startItem.Active() {
			l1.SetActive(true)
			activeNav = l1
		}
		l2 = c.Link("安装", "把组件源码拷进你的项目", func() {
			setNavActive(l2, startItem, "开始使用 / 安装")
		})
		l2.SetIcon(icons.IconDownload)
		l3 = c.Link("排版", "标题、正文与间距的基本规则", func() {
			setNavActive(l3, startItem, "开始使用 / 排版")
		})
	}, ui.WithNavigationMenuWidth(400))
	startItem.SetActive(true) // 初始当前页所属的顶级栏目

	compItem = nav.AddMenu("组件", func(c *ui.NavigationMenuContent) {
		grid := [][2][2]string{
			{{"按钮", "6 个变体 × 8 档尺寸"}, {"对话框", "窗口内覆盖元素 + 焦点陷阱"}},
			{{"下拉菜单", "自绘弹层, 支持子菜单"}, {"表格", "原生 List 载体, 外观全自绘"}},
			{{"月历", "范围选择 / 多月并排"}, {"通知", "堆叠、倒计时与富文本配色"}},
		}
		for _, pair := range grid {
			rh := xui.HStack(c.Handle(), 60, 8)
			for _, cell := range pair {
				cell := cell // go.mod 还是 1.18: 循环变量按旧语义共享, 回调里必须拷一份
				var l *ui.NavigationMenuLink
				l = c.LinkIn(rh.Handle, cell[0], cell[1], func() {
					setNavActive(l, compItem, "组件 / "+cell[0])
				})
				xui.ItemWeight(l, 1)
			}
		}
	}, ui.WithNavigationMenuWidth(520))
	docItem = nav.AddLink("文档", func() {
		if activeNav != nil {
			activeNav.SetActive(false)
			activeNav = nil
		}
		setTopActive(docItem)
		setNavStatus("文档")
	})
	nav.OnValueChange(func(value string) {
		if value == "" {
			navState.SetText("菜单: 已收起").Redraw(false)
		} else {
			navState.SetText("菜单: " + value).Redraw(false)
		}
	})
	xui.ItemFill(desc(vn.Handle,
		"悬停 50ms 打开 · 离开 50ms 收起 · 关闭后 300ms 内切到其它触发区直接打开; ←→ 移动焦点, ↓ 进入内容, ↑↓ 选择, Enter 激活, ESC 关闭。"))

	_, v := autoCard(body.Handle, 10)
	xui.ItemFill(ui.NewCardTitle(0, 0, 0, "菜单栏", v.Handle))
	xui.ItemFill(ui.NewCardDescription(0, 0, 0,
		"Menubar: 打开任一菜单后, 鼠标移到其它触发区即切换; 勾选/单选/子菜单/快捷键; 可整条禁用并监听开合", v.Handle))

	status := ui.NewLabel(0, 0, 0, 20, "尚未选择条目", v.Handle).SetFontSize(14).SetMuted()
	xui.ItemFill(status)
	setStatus := func(text string) { status.SetText(text).Redraw(false) }
	mbState := ui.NewLabel(0, 0, 0, 20, "菜单栏: 已收起", v.Handle).SetFontSize(14).SetMuted()
	xui.ItemFill(mbState)

	mb := ui.NewMenubar(v.Handle)
	mb.OnOpenChange(func(open bool) {
		if open {
			mbState.SetText("菜单栏: 已打开")
		} else {
			mbState.SetText("菜单栏: 已收起")
		}
		mbState.Redraw(false)
	})

	file := mb.AddMenu("文件")
	file.Item("新建标签页", ui.MenuShortcut("Ctrl+T"), ui.MenuOnSelect(func() {
		setStatus("文件 / 新建标签页")
	}))
	file.Item("新建窗口", ui.MenuShortcut("Ctrl+N"), ui.MenuOnSelect(func() {
		setStatus("文件 / 新建窗口")
	}))
	file.Item("新建无痕窗口", ui.MenuDisabled())
	file.Separator()
	file.Sub("分享", func(s *ui.MenubarMenu) {
		s.Item("邮件链接", ui.MenuOnSelect(func() { setStatus("文件 / 分享 / 邮件链接") }))
		s.Item("消息", ui.MenuOnSelect(func() { setStatus("文件 / 分享 / 消息") }))
		s.Item("备忘录", ui.MenuOnSelect(func() { setStatus("文件 / 分享 / 备忘录") }))
	})
	file.Separator()
	file.Item("打印…", ui.MenuShortcut("Ctrl+P"), ui.MenuOnSelect(func() {
		setStatus("文件 / 打印…")
	}))

	edit := mb.AddMenu("编辑")
	edit.Item("撤销", ui.MenuShortcut("Ctrl+Z"), ui.MenuOnSelect(func() { setStatus("编辑 / 撤销") }))
	edit.Item("重做", ui.MenuShortcut("Ctrl+Y"), ui.MenuOnSelect(func() { setStatus("编辑 / 重做") }))
	edit.Separator()
	edit.Item("剪切", ui.MenuOnSelect(func() { setStatus("编辑 / 剪切") }))
	edit.Item("复制", ui.MenuOnSelect(func() { setStatus("编辑 / 复制") }))
	edit.Item("粘贴", ui.MenuOnSelect(func() { setStatus("编辑 / 粘贴") }))

	view := mb.AddMenu("视图")
	view.Check("显示行号", true, ui.MenuOnCheck(func(on bool) {
		if on {
			setStatus("视图 / 显示行号: 开")
		} else {
			setStatus("视图 / 显示行号: 关")
		}
	}))
	view.Check("显示书签栏", false, ui.MenuOnCheck(func(on bool) {
		if on {
			setStatus("视图 / 显示书签栏: 开")
		} else {
			setStatus("视图 / 显示书签栏: 关")
		}
	}))
	view.Separator()
	view.Item("重新加载", ui.MenuShortcut("F5"), ui.MenuOnSelect(func() { setStatus("视图 / 重新加载") }))
	view.Item("强制重新加载", ui.MenuDisabled())

	profile := mb.AddMenu("用户")
	profile.Label("账号")
	profile.Radio("浅色主题", true, ui.MenuGroup(1))
	profile.Radio("深色主题", false, ui.MenuGroup(1))
	profile.OnRadioGroupChange(func(group int32, value string) {
		setStatus("用户 / 主题: " + value)
	})
	profile.Separator()
	profile.Item("退出登录", ui.MenuDestructive(), ui.MenuOnSelect(func() { setStatus("用户 / 退出登录") }))

	row := xui.HStack(v.Handle, 28, 8)
	xui.ItemFill(row)
	disBtn := ui.NewButton(0, 0, 0, 0, "禁用菜单栏", row.Handle,
		ui.WithVariant(ui.ButtonOutline), ui.WithSize(ui.ButtonSizeSm))
	xui.ItemWidth(disBtn, 104)
	xui.ItemFill(ui.NewLabel(0, 0, 0, 20, "禁用后触发区变灰、不响应鼠标与键盘", row.Handle).SetFontSize(14).SetMuted())
	disBtn.AddEvent_BnClick(func(hEle int, pbHandled *bool) int {
		disable := !mb.Disabled()
		mb.SetDisabled(disable)
		if disable {
			disBtn.SetText("启用菜单栏")
			setStatus("菜单栏已禁用")
		} else {
			disBtn.SetText("禁用菜单栏")
			setStatus("菜单栏已启用")
		}
		disBtn.Redraw(false)
		return 0
	})

	xui.ItemFill(desc(v.Handle,
		"↑↓ 移动 · Enter 选中 · ←→ 切换顶级菜单 · ESC 关闭并把焦点还给触发区; 子菜单悬停展开(非激活弹层, 不抢焦点)。"))

	// ---- 横向溢出折叠(省略号): MaxWidth 受限时把放不下的末尾顶级项收进省略号菜单 ----
	_, vo := autoCard(body.Handle, 10)
	xui.ItemFill(ui.NewCardTitle(0, 0, 0, "横向溢出折叠(省略号)", vo.Handle))
	xui.ItemFill(ui.NewCardDescription(0, 0, 0,
		"MaxWidth 受限时, 放不下的末尾顶级项收进末尾省略号触发菜单(对应 antd overflowedIndicator); 菜单栏在省略号里可继续展开子菜单, 导航菜单在省略号里按菜单项打开共享视口", vo.Handle))
	ovfStatus := ui.NewLabel(0, 0, 0, 20, "尚未操作溢出菜单", vo.Handle).SetFontSize(14).SetMuted()
	xui.ItemFill(ovfStatus)
	setOvfStatus := func(text string) { ovfStatus.SetText(text).Redraw(false) }

	omb := ui.NewMenubar(vo.Handle, ui.WithMenubarMaxWidth(240))
	ofile := omb.AddMenu("文件")
	ofile.Item("新建", ui.MenuShortcut("Ctrl+N"), ui.MenuOnSelect(func() { setOvfStatus("菜单栏 / 文件 / 新建") }))
	ofile.Item("打开", ui.MenuShortcut("Ctrl+O"), ui.MenuOnSelect(func() { setOvfStatus("菜单栏 / 文件 / 打开") }))
	oedit := omb.AddMenu("编辑")
	oedit.Item("撤销", ui.MenuShortcut("Ctrl+Z"), ui.MenuOnSelect(func() { setOvfStatus("菜单栏 / 编辑 / 撤销") }))
	oview := omb.AddMenu("视图")
	oview.Check("显示行号", true, ui.MenuOnCheck(func(on bool) {
		if on {
			setOvfStatus("菜单栏 / 视图 / 行号: 开")
		} else {
			setOvfStatus("菜单栏 / 视图 / 行号: 关")
		}
	}))
	ohelp := omb.AddMenu("帮助")
	ohelp.Item("文档", ui.MenuOnSelect(func() { setOvfStatus("菜单栏 / 帮助 / 文档") }))
	ohelp.Sub("关于", func(s *ui.MenubarMenu) {
		s.Item("检查更新", ui.MenuOnSelect(func() { setOvfStatus("菜单栏 / 帮助 / 关于 / 检查更新") }))
	})
	owin := omb.AddMenu("窗口")
	owin.Item("新建窗口", ui.MenuOnSelect(func() { setOvfStatus("菜单栏 / 窗口 / 新建窗口") }))
	owin.Item("关闭窗口", ui.MenuDestructive(), ui.MenuOnSelect(func() { setOvfStatus("菜单栏 / 窗口 / 关闭窗口") }))
	otool := omb.AddMenu("工具")
	otool.Item("开发者工具", ui.MenuOnSelect(func() { setOvfStatus("菜单栏 / 工具 / 开发者工具") }))

	onav := ui.NewNavigationMenu(vo.Handle, ui.WithNavigationMenuMaxWidth(240))
	onav.AddLink("首页", func() { setOvfStatus("导航 / 首页") })
	onav.AddMenu("开始使用", func(c *ui.NavigationMenuContent) {
		c.Link("组件介绍", "可复用的自绘组件", func() { setOvfStatus("导航 / 开始使用 / 组件介绍") })
		c.Link("安装", "", func() { setOvfStatus("导航 / 开始使用 / 安装") })
	})
	onav.AddLink("文档", func() { setOvfStatus("导航 / 文档") })
	onav.AddMenu("组件", func(c *ui.NavigationMenuContent) {
		c.Link("按钮", "6 个变体 × 8 档尺寸", func() { setOvfStatus("导航 / 组件 / 按钮") })
		c.Link("表格", "原生 List 载体", func() { setOvfStatus("导航 / 组件 / 表格") })
	})
	onav.AddLink("定价", func() { setOvfStatus("导航 / 定价") })

	xui.ItemFill(desc(vo.Handle,
		"窗口过窄时省略号出现: 菜单栏点省略号后在子菜单里选被收起项; 导航菜单点省略号后点被收起链接或其菜单(共享视口贴省略号下方打开)。"))
}
