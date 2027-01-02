package main

import (
	"fmt"

	"github.com/twgh/xcgui/widget"
	"github.com/twgh/xcgui/xc"
	"github.com/twgh/xcgui/xcc"
	"github.com/twgh/xui"
	ui "github.com/twgh/xui/components"
	"github.com/twgh/xui/icons"
)

func buildPopoverCard(body *widget.LayoutEle) {
	_, vpop := autoCard(body.Handle, 10)
	xui.ItemFill(ui.NewCardTitle(0, 0, 0, "弹出层", vpop.Handle))
	xui.ItemFill(ui.NewCardDescription(0, 0, 0,
		"Popover: 点击 / 悬停 / 聚焦 / 右键触发, 外部或 ESC 关闭, side/align/alignOffset 可调; HoverCard: 悬停或聚焦预览, 不抢焦点", vpop.Handle))

	popRow := xui.HStack(vpop.Handle, 36, 12)
	popBtn := ui.NewButton(0, 0, 0, 0, "打开 Popover", popRow.Handle,
		ui.WithVariant(ui.ButtonOutline), ui.WithButtonHasPopup(),
		ui.WithButtonTrailingIcon(icons.IconChevronDown))
	xui.ItemWidth(popBtn, 140)
	ui.NewPopover(popBtn.Handle, ui.WithPopoverContent(func(c int) {
		h := ui.PopoverHeader(c)
		ui.PopoverTitle(h.Handle, "维度设置")
		ui.PopoverDescription(h.Handle, "调整弹层宽度与内容间距。")
		xui.ItemFill(ui.NewLabel(0, 0, 0, 20, "宽度 288 · 内边距 16", c).SetMuted().SetFontSize(14))
		xui.ItemFill(ui.NewLabel(0, 0, 0, 20, "下方优先, 空间不足自动翻转", c).SetMuted().SetFontSize(14))
		// 行高给足按钮元素高(视觉高 + 按压预留 1); 只给视觉高时按下会裁掉下边框。
		btns := xui.HStack(c, ui.ButtonSizeDefault.Height()+1, 8)
		ui.NewButton(0, 0, 72, 0, "保存", btns.Handle)
		ui.NewButton(0, 0, 72, 0, "取消", btns.Handle, ui.WithVariant(ui.ButtonOutline))
	}))

	// align=start 再往左挪 8px: 卡片贴触发区左缘外侧, 演示 alignOffset(radix 的交叉轴偏移)
	popOffBtn := ui.NewButton(0, 0, 0, 0, "align start −8", popRow.Handle,
		ui.WithVariant(ui.ButtonOutline), ui.WithButtonHasPopup(),
		ui.WithButtonTrailingIcon(icons.IconChevronDown))
	xui.ItemWidth(popOffBtn, 130)
	ui.NewPopover(popOffBtn.Handle,
		ui.WithPopoverAlign(ui.PopoverAlignStart), ui.WithPopoverAlignOffset(-8),
		ui.WithPopoverContent(func(c int) {
			h := ui.PopoverHeader(c)
			ui.PopoverTitle(h.Handle, "alignOffset = -8")
			ui.PopoverDescription(h.Handle, "对齐触发区左缘后再向左偏移 8px。")
		}))

	// 受控开合: 触发区只发"意图", 状态由 OnOpenChange 里的 SetOpen 决定
	ctrlState := ui.NewLabel(0, 0, 0, 20, "受控开合: 已关闭", vpop.Handle).SetMuted().SetFontSize(14)
	ctrlBtn := ui.NewButton(0, 0, 0, 0, "受控开合", popRow.Handle,
		ui.WithVariant(ui.ButtonOutline), ui.WithButtonHasPopup(),
		ui.WithButtonTrailingIcon(icons.IconChevronDown))
	xui.ItemWidth(ctrlBtn, 120)
	var ctrlPop *ui.Popover
	ctrlPop = ui.NewPopover(ctrlBtn.Handle,
		ui.WithPopoverControlled(true),
		ui.WithPopoverOnOpenChange(func(open bool) {
			ctrlPop.SetOpen(open)
			if open {
				ctrlState.SetText("受控开合: 已打开")
			} else {
				ctrlState.SetText("受控开合: 已关闭")
			}
			ctrlState.Redraw()
		}),
		ui.WithPopoverContent(func(c int) {
			h := ui.PopoverHeader(c)
			ui.PopoverTitle(h.Handle, "受控开合")
			ui.PopoverDescription(h.Handle, "触发区只发意图, SetOpen 决定状态。")
		}))
	xui.ItemFill(ctrlState)

	// 触发方式: 悬停 / 悬停+点击 / 焦点 / 右键; 悬停与焦点打开不抢焦点, 点进卡片内容才激活面板
	trigRow := xui.HStack(vpop.Handle, ui.ButtonSizeDefault.Height()+1, 8)
	trigHoverBtn := ui.NewButton(0, 0, 0, 0, "悬停打开", trigRow.Handle, ui.WithVariant(ui.ButtonOutline))
	ui.NewPopover(trigHoverBtn.Handle,
		ui.WithPopoverTrigger(ui.PopoverTriggerHover),
		ui.WithPopoverContent(func(c int) {
			h := ui.PopoverHeader(c)
			ui.PopoverTitle(h.Handle, "悬停触发")
			ui.PopoverDescription(h.Handle, "移入打开, 移出 100ms 后收起; 指针移进卡片保持打开。")
		}))
	trigComboBtn := ui.NewButton(0, 0, 0, 0, "悬停 / 点击", trigRow.Handle, ui.WithVariant(ui.ButtonOutline))
	ui.NewPopover(trigComboBtn.Handle,
		ui.WithPopoverTrigger(ui.PopoverTriggerHover, ui.PopoverTriggerClick),
		ui.WithPopoverContent(func(c int) {
			h := ui.PopoverHeader(c)
			ui.PopoverTitle(h.Handle, "悬停 + 点击")
			ui.PopoverDescription(h.Handle, "悬停或点击都能打开, 移出或再次点击关闭。")
		}))
	trigFocusBtn := ui.NewButton(0, 0, 0, 0, "聚焦打开", trigRow.Handle, ui.WithVariant(ui.ButtonOutline))
	ui.NewPopover(trigFocusBtn.Handle,
		ui.WithPopoverTrigger(ui.PopoverTriggerFocus),
		ui.WithPopoverContent(func(c int) {
			h := ui.PopoverHeader(c)
			ui.PopoverTitle(h.Handle, "焦点触发")
			ui.PopoverDescription(h.Handle, "Tab 聚焦打开, 失焦 120ms 后关闭; 点进卡片不关。")
		}))
	trigCtxBtn := ui.NewButton(0, 0, 0, 0, "右键打开", trigRow.Handle, ui.WithVariant(ui.ButtonOutline))
	ui.NewPopover(trigCtxBtn.Handle,
		ui.WithPopoverTrigger(ui.PopoverTriggerContextMenu),
		ui.WithPopoverContent(func(c int) {
			h := ui.PopoverHeader(c)
			ui.PopoverTitle(h.Handle, "右键触发")
			ui.PopoverDescription(h.Handle, "在触发区右键打开, 点别处或右键别处关闭。")
		}))

	// 关闭即销毁: 每次打开都会重新执行内容构建回调
	rebuildCount := 0
	rebuildLabel := ui.NewLabel(0, 0, 0, 20, "关闭即销毁: 已构建 0 次", vpop.Handle).SetMuted().SetFontSize(14)
	rebuildBtn := ui.NewButton(0, 0, 0, 0, "关闭即销毁", trigRow.Handle, ui.WithVariant(ui.ButtonOutline))
	ui.NewPopover(rebuildBtn.Handle,
		ui.WithPopoverDestroyOnHide(),
		ui.WithPopoverContent(func(c int) {
			rebuildCount++
			rebuildLabel.SetText(fmt.Sprintf("关闭即销毁: 已构建 %d 次", rebuildCount))
			rebuildLabel.Redraw()
			h := ui.PopoverHeader(c)
			ui.PopoverTitle(h.Handle, "重建内容")
			ui.PopoverDescription(h.Handle, fmt.Sprintf("本次打开构建了第 %d 份内容。", rebuildCount))
		}))
	xui.ItemFill(rebuildLabel)

	hoverBtn := ui.NewButton(0, 0, 0, 0, "悬停 @xui 查看资料", vpop.Handle, ui.WithVariant(ui.ButtonLink))
	xui.ItemWidth(hoverBtn, 160)
	ui.NewHoverCard(hoverBtn.Handle, ui.WithHoverCardContent(func(c int) {
		r := xui.HStack(c, 40, 12)
		ui.NewAvatar(0, 0, 0, 0, r.Handle, "X",
			ui.WithAvatarSize(ui.AvatarSizeLg), ui.WithAvatarImageData(demoAvatar()))
		col := xui.VStackWeight(r.Handle, 1, 2)
		xui.ItemFill(ui.NewLabel(0, 0, 0, 20, "@xui", col.Handle).SetMedium().SetFontSize(14))
		xui.ItemFill(ui.NewLabel(0, 0, 0, 20, "xcgui 自绘组件库", col.Handle).SetMuted().SetFontSize(14))
		xui.ItemFill(ui.NewLabel(0, 0, 0, 20, "加入于 2026 年 10 月", c).SetMuted().SetFontSize(14))
	}))
	xui.ItemFill(ui.NewLabel(0, 0, 0, 20,
		"HoverCard: 悬停 600ms 或 Tab 聚焦打开, 移开 300ms 收起; 卡片宽 256 / 内边距 10 / alignOffset 4",
		vpop.Handle).SetFontSize(14).SetMuted())

}

// buildAvatarCard 演示头像的尺寸 / 图片 / 徽标 / 叠放组。

// ===== 页 3: 基础3(弹出层 / 轮播 / 分栏 / 卡片 / 比例容器) =====

func buildBase3Page(body *widget.LayoutEle) {
	buildPopoverCard(body)

	// 轮播也放在页首: 交互密集的卡片长页滚到底后命中区会滞后(DESIGN 118)。
	buildCarouselCard(body.Handle)

	// 分栏同样放在页首(拖动 + 键盘焦点)。
	buildResizableCard(body.Handle)

	// ---- 卡片本身(直接以真卡片呈现, 不套外壳) ----
	cardDemo, vd := autoCard(body.Handle, 10)
	// 卡片头: 左列标题+说明, 右列动作区(CardAction) —— 动作贴右上、跨标题与说明两行。
	ch := ui.NewCardHeader(0, 0, 0, vd.Handle, 4)
	xui.ItemFill(ui.NewCardTitle(0, 0, 0, "卡片", ch.TitleStack().Handle))
	xui.ItemFill(ui.NewCardDescription(0, 0, 0, "圆角面板 + ring 描边; 内容区随卡片尺寸自适应, 页脚贴底且只有下两角圆角", ch.TitleStack().Handle))
	cardAct := ui.NewButton(0, 0, 0, 0, "", ch.ActionStack().Handle,
		ui.WithVariant(ui.ButtonGhost), ui.WithSize(ui.ButtonSizeIconSm), ui.WithIcon(icons.IconEllipsis))
	tip.Bind(cardAct.Handle, "CardAction")
	// 通栏块(FullBleed): 贴卡片左右边缘, 跨过内容区的内边距(上游 edge-to-edge 块)。
	// 必须做卡片的直接子项 —— 内容区的左右内边距是元素 padding, 子项出不去。
	fb := cardDemo.FullBleed(34)
	xui.ItemFill(ui.NewLabel(0, 0, 0, 0, "FullBleed · 贴卡片左右边缘的通栏块", fb.Handle).SetMuted().SetFontSize(14))

	rd := xui.HStack(vd.Handle, 36, 12)
	xui.ItemWidth(ui.NewButton(0, 0, 0, 0, "了解详情", rd.Handle, ui.WithVariant(ui.ButtonOutline)), 104)
	xui.ItemWidth(ui.NewButton(0, 0, 0, 0, "开始使用", rd.Handle), 104)

	footer := cardDemo.Footer(0)
	xui.ItemFill(ui.NewLabel(0, 0, 0, 0,
		"CardFooter · p-4 + items-center + border-t + bg-muted/50, 只随卡片下两角圆角", footer.Content().Handle))

	// ---- 比例容器(AspectRatio) + sm 卡片 ----
	rr := row(body.Handle, 0, gap)
	_, vr := autoCard(xui.VStack(rr.Handle, 2, gap).Handle, 10)
	xui.ItemFill(ui.NewCardTitle(0, 0, 0, "比例容器", vr.Handle))
	xui.ItemFill(ui.NewCardDescription(0, 0, 0,
		"AspectRatio: 宽度由布局/布局项决定, 高度 = 宽度 / ratio; 内容放 Content() 里铺满比例框", vr.Handle))
	ritems := row(vr.Handle, 0, 16)
	ratioPreview(ritems.Handle, 2, 16.0/9.0, "16 : 9")
	ratioPreview(ritems.Handle, 1, 1, "1 : 1")
	ratioPreview(ritems.Handle, 1, 9.0/16.0, "9 : 16")

	// sm 卡片: 内边距与页脚都是 p-3(12), 标题 text-sm(14)
	smCard := ui.NewCard(0, 0, 0, 0, xui.VStack(rr.Handle, 1, gap).Handle, ui.WithCardSize(ui.CardSizeSm))
	xui.ItemFill(smCard)
	smCard.LayoutItem_SetHeight(xcc.Layout_Size_Auto, 0)
	vsm := smCard.ContentStack(12)
	chsm := ui.NewCardHeader(0, 0, 0, vsm.Handle, 4)
	xui.ItemFill(ui.NewCardTitle(0, 0, 0, "小卡片", chsm.TitleStack().Handle).SetFontSize(smCard.TitleSize()))
	xui.ItemFill(ui.NewCardDescription(0, 0, 0, "size=sm: 内边距与页脚都是 12, 标题 14", chsm.TitleStack().Handle))
	xui.ItemFill(ui.NewButton(0, 0, 0, 0, "操作", vsm.Handle, ui.WithSize(ui.ButtonSizeSm), ui.WithVariant(ui.ButtonOutline)))
	smFooter := smCard.Footer(0)
	xui.ItemFill(ui.NewLabel(0, 0, 0, 0, "CardFooter · p-3", smFooter.Content().Handle).SetMuted())

	buildAntdCardDemo(body.Handle)
}

// demoMutedBox 建一个 bg-muted 圆角底盒(无边距容器), 用来放 borderless 卡片演示。
func demoMutedBox(parent int) *widget.LayoutEle {
	box := widget.NewLayoutEle(0, 0, 0, 0, parent)
	box.EnableHorizon(false)
	box.EnableLayout(true)
	box.EnableBkTransparent(true)
	box.EnableAutoWrap(false)
	box.EnableFocus(false)
	box.EnableSwitchFocus(false)
	box.LayoutItem_SetHeight(xcc.Layout_Size_Auto, 0)
	box.SetPadding(10, 10, 10, 10)
	box.AddEvent_Paint(func(hEle int, hDraw int, pbHandled *bool) int {
		p := xui.BeginPaint(hEle, hDraw)
		if p == nil {
			return 0
		}
		*pbHandled = true
		t := xui.Current()
		p.FillRound(&p.Rc, t.Muted, t.RadiusLg())
		return 0
	})
	xui.AttachWindow(box.Handle)
	return box
}

// buildAntdCardDemo 演示从 antd Card 汲取的交互语义:
// 形态变体(outlined / borderless / inner) / hoverable / loading / actions /
// Card.Meta / Card.Grid / Card + Tabs 组合。
func buildAntdCardDemo(parent int) {
	_, v := autoCard(parent, 10)
	xui.ItemFill(ui.NewCardTitle(0, 0, 0, "卡片 · antd Card 语义", v.Handle))
	xui.ItemFill(ui.NewCardDescription(0, 0, 0,
		"形态变体(outlined / borderless / inner) · hoverable · loading · actions · Card.Meta · Card.Grid", v.Handle))

	// ---- 形态变体 / hoverable ----
	xui.ItemFill(hint(v.Handle, "形态变体 / 悬停(hoverable 描边加深 + 底部内阴影; borderless 放在灰底上)"))
	vr := row(v.Handle, 0, 12)

	colOut := xui.VStack(vr.Handle, 1, 0)
	co := ui.NewCard(0, 0, 0, 0, colOut.Handle, ui.WithCardHoverable())
	xui.ItemFill(co)
	co.LayoutItem_SetHeight(xcc.Layout_Size_Auto, 0)
	cso := co.ContentStack(4)
	xui.ItemFill(ui.NewCardTitle(0, 0, 0, "Hoverable", cso.Handle))
	xui.ItemFill(ui.NewCardDescription(0, 0, 0, "悬停看描边与底部阴影过渡", cso.Handle))

	colIn := xui.VStack(vr.Handle, 1, 0)
	ci := ui.NewCard(0, 0, 0, 0, colIn.Handle, ui.WithCardVariant(ui.CardVariantInner))
	xui.ItemFill(ci)
	ci.LayoutItem_SetHeight(xcc.Layout_Size_Auto, 0)
	csi := ci.ContentStack(4)
	xui.ItemFill(ui.NewCardTitle(0, 0, 0, "Inner", csi.Handle))
	xui.ItemFill(ui.NewCardDescription(0, 0, 0, "嵌套层级: bg-muted/50", csi.Handle))

	colBd := xui.VStack(vr.Handle, 1, 0)
	box := demoMutedBox(colBd.Handle)
	xui.ItemFill(box)
	cb := ui.NewCard(0, 0, 0, 0, box.Handle, ui.WithCardVariant(ui.CardVariantBorderless))
	xui.ItemFill(cb)
	cb.LayoutItem_SetHeight(xcc.Layout_Size_Auto, 0)
	csb := cb.ContentStack(4)
	xui.ItemFill(ui.NewCardTitle(0, 0, 0, "Borderless", csb.Handle))
	xui.ItemFill(ui.NewCardDescription(0, 0, 0, "无描边, 保留卡片底色", csb.Handle))

	// ---- loading ----
	xui.ItemFill(hint(v.Handle, "加载占位 loading: 隐藏内容区 / 页脚为骨架块, 操作组保留(点下方「切换加载态」)"))
	ldCard := ui.NewCard(0, 0, 0, 0, v.Handle, ui.WithCardLoading())
	xui.ItemFill(ldCard)
	ldCard.LayoutItem_SetHeight(xcc.Layout_Size_Auto, 0)
	ldCS := ldCard.ContentStack(8)
	ldCh := ui.NewCardHeader(0, 0, 0, ldCS.Handle, 4)
	xui.ItemFill(ui.NewCardTitle(0, 0, 0, "预加载的卡片", ldCh.TitleStack().Handle))
	xui.ItemFill(ui.NewCardDescription(0, 0, 0, "标题条 40% + 三行占位, 末行 60%, 随卡片宽重算", ldCh.TitleStack().Handle))
	ldState := ui.NewLabel(0, 0, 0, 20, "内容区已显示", ldCS.Handle).SetMuted()
	xui.ItemFill(ldState)
	ldFooter := ldCard.Footer(0)
	xui.ItemFill(ui.NewLabel(0, 0, 0, 0, "页脚随内容子项一起隐藏 / 恢复", ldFooter.Content().Handle).SetMuted())
	ldCard.Actions(ui.CardAction{
		Icon: icons.IconRotateCw,
		Text: "切换加载态",
		OnClick: func() {
			on := !ldCard.Loading()
			ldCard.SetLoading(on)
			if on {
				ldState.SetText("内容区已隐藏")
			} else {
				ldState.SetText("内容区已显示")
			}
		},
	})

	// ---- actions ----
	xui.ItemFill(hint(v.Handle, "底部操作组 actions: 等宽分格 / 顶边与项间竖分隔线 / 悬停 Accent / 禁用项不响应"))
	acCard := ui.NewCard(0, 0, 0, 0, v.Handle)
	xui.ItemFill(acCard)
	acCard.LayoutItem_SetHeight(xcc.Layout_Size_Auto, 0)
	acCS := acCard.ContentStack(4)
	xui.ItemFill(ui.NewCardTitle(0, 0, 0, "卡片操作", acCS.Handle))
	acStatus := ui.NewLabel(0, 0, 0, 20, "点一个操作看看", acCS.Handle).SetMuted()
	xui.ItemFill(acStatus)
	acBar := acCard.Actions(
		ui.CardAction{Icon: icons.IconHeart, Text: "收藏", OnClick: func() { acStatus.SetText("OnClick: 收藏") }},
		ui.CardAction{Icon: icons.IconStar, Text: "评分", OnClick: func() { acStatus.SetText("OnClick: 评分") }},
		ui.CardAction{Icon: icons.IconShare2, Text: "分享(禁用)", Disabled: true},
	)
	acBar.OnAction(func(i int32) {
		if i == 0 {
			acStatus.SetText("OnClick 收藏 → OnAction(0)")
		} else if i == 1 {
			acStatus.SetText("OnClick 评分 → OnAction(1)")
		}
	})

	// ---- Card.Meta ----
	xui.ItemFill(hint(v.Handle, "Card.Meta: 左头像槽 + 右标题 / 描述"))
	mr := row(v.Handle, 0, 12)
	colM1 := xui.VStack(mr.Handle, 1, 0)
	mc1 := ui.NewCard(0, 0, 0, 0, colM1.Handle)
	xui.ItemFill(mc1)
	mc1.LayoutItem_SetHeight(xcc.Layout_Size_Auto, 0)
	mcs1 := mc1.ContentStack(8)
	m1 := ui.NewCardMeta(0, 0, 0, mcs1.Handle, "Object Card", "This is the description")
	xui.ItemFill(m1)
	ui.NewAvatar(0, 0, 0, 0, m1.AvatarSlot().Handle, "OC", ui.WithAvatarSize(ui.AvatarSizeLg))

	colM2 := xui.VStack(mr.Handle, 1, 0)
	mc2 := ui.NewCard(0, 0, 0, 0, colM2.Handle)
	xui.ItemFill(mc2)
	mc2.LayoutItem_SetHeight(xcc.Layout_Size_Auto, 0)
	if img := mc2.ImageData(demoCover()); img == nil {
		// 图片加载失败时不占布局; 本地生成的封面恒可用, 这里只是兜底。
		mc2.LayoutItem_SetHeight(xcc.Layout_Size_Auto, 0)
	}
	mcs2 := mc2.ContentStack(8)
	m2 := ui.NewCardMeta(0, 0, 0, mcs2.Handle, "Function Card", "封面在 Meta 上方(通栏图片槽)")
	xui.ItemFill(m2)
	ui.NewAvatar(0, 0, 0, 0, m2.AvatarSlot().Handle, "FC", ui.WithAvatarSize(ui.AvatarSizeLg))

	// ---- Card.Grid ----
	xui.ItemFill(hint(v.Handle, "Card.Grid: 通栏网格 3 列, 格子等宽、内距跟随卡 spacing, 悬停 Accent 高亮"))
	gCard := ui.NewCard(0, 0, 0, 0, v.Handle)
	xui.ItemFill(gCard)
	gCard.LayoutItem_SetHeight(xcc.Layout_Size_Auto, 0)
	gcs := gCard.ContentStack(8)
	gch := ui.NewCardHeader(0, 0, 0, gcs.Handle, 4)
	xui.ItemFill(ui.NewCardTitle(0, 0, 0, "栅格卡片", gch.TitleStack().Handle))
	xui.ItemFill(ui.NewCardDescription(0, 0, 0, "Card.Grid + Cell: 每格可放任意控件", gch.TitleStack().Handle))
	g := gCard.Grid()
	g.SetCols(3)
	for i := 1; i <= 6; i++ {
		cell := g.Cell()
		if i == 5 {
			cell.SetHoverable(false)
		}
		xui.ItemFill(ui.NewLabel(0, 0, 0, 24, fmt.Sprintf("格 %d", i), cell.Handle).SetFontSize(14))
		desc := "悬停高亮"
		if i == 5 {
			desc = "hoverable=false"
		}
		xui.ItemFill(ui.NewLabel(0, 0, 0, 20, desc, cell.Handle).SetMuted().SetFontSize(12))
	}

	// ---- Card + Tabs 组合(页签卡片不内建 tabList, 由现有 Tabs 承担) ----
	xui.ItemFill(hint(v.Handle, "页签卡片: 通栏页签头(TabsLine + 底边框 + 右侧额外操作) + 内容区"))
	tCard := ui.NewCard(0, 0, 0, 0, v.Handle)
	xui.ItemFill(tCard)
	tCard.LayoutItem_SetHeight(xcc.Layout_Size_Auto, 0)
	tabHead := demoCardTabHead(tCard.Handle, tCard.Spacing())
	tabs := ui.NewTabs(0, 0, 0, tabHead.Handle, []string{"概览", "详情"},
		ui.WithTabsVariant(ui.TabsLine), ui.WithTabsFitContent())
	sp := widget.NewLayoutEle(0, 0, 0, 0, tabHead.Handle)
	sp.EnableBkTransparent(true)
	sp.LayoutItem_SetWidth(xcc.Layout_Size_Weight, 1)
	sp.LayoutItem_SetHeight(xcc.Layout_Size_Auto, 0)
	ui.NewButton(0, 0, 0, 0, "更多", tabHead.Handle, ui.WithVariant(ui.ButtonLink), ui.WithSize(ui.ButtonSizeSm))
	tcs := tCard.ContentStack(8)
	p0 := ui.NewLabel(0, 0, 0, 24, "概览内容: 卡片 + Tabs 组合, 面板由 BindPanel 显隐", tcs.Handle).SetMuted()
	xui.ItemFill(p0)
	p1 := ui.NewLabel(0, 0, 0, 24, "详情内容: 第二页", tcs.Handle).SetMuted()
	xui.ItemFill(p1)
	tabs.BindPanel(0, p0.Handle)
	tabs.BindPanel(1, p1.Handle)
}

// demoCardTabHead 建卡片通栏页签头: 高 44、左右内距 = 卡片 spacing、底边 1px Border, 放线型页签与额外操作。
func demoCardTabHead(parent int, pad int32) *widget.LayoutEle {
	h := xui.HStack(parent, 44, 8)
	h.SetPadding(pad, 0, pad, 0)
	h.AddEvent_Paint(func(hEle int, hDraw int, pbHandled *bool) int {
		p := xui.BeginPaint(hEle, hDraw)
		if p == nil {
			return 0
		}
		*pbHandled = true
		t := xui.Current()
		p.Line(p.Rc.Left, p.Rc.Bottom-1, p.Rc.Right, p.Rc.Bottom-1, t.Border, 1)
		return 0
	})
	xui.AttachWindow(h.Handle)
	return h
}

// buildCarouselCard 建一张轮播演示卡: 整页滑动 + 循环 + 指示点。
// 幻灯片背景与文字直接用主题令牌自绘, 演示"幻灯片里放任意自绘内容"的用法。
func buildCarouselCard(parent int) {
	_, vc := autoCard(parent, 10)
	xui.ItemFill(ui.NewCardTitle(0, 0, 0, "轮播", vc.Handle))
	xui.ItemFill(ui.NewCardDescription(0, 0, 0,
		"Carousel: 整页滑动(300ms) · 循环 · ←/→ 键盘翻页 · 拖拽松手吸附; 上/下张按钮在内容外侧 48px; 页码指示点随页切换", vc.Handle))

	car := ui.NewCarousel(0, 0, 0, 200, vc.Handle, ui.WithCarouselLoop(true))
	xui.ItemFill(car)
	car.LayoutItem_SetHeight(xcc.Layout_Size_Fixed, 200)

	captions := [...]string{
		"循环开启: 最后一张的下一页接着第一张",
		"用鼠标拖动后松手, 吸附到最近一页",
		"← / → 键在轮播内控件获焦时翻页",
		"按钮的悬停与焦点样式与 ui.Button 一致",
	}
	n := len(captions)
	for i := 0; i < n; i++ {
		label, caption := fmt.Sprintf("%d", i+1), captions[i]
		car.AddSlide(func(s *ui.CarouselSlide) {
			ph := widget.NewElement(0, 0, 0, 0, s.Handle)
			xui.ItemFill(ph)
			ph.LayoutItem_SetHeight(xcc.Layout_Size_Fill, 0)
			ph.AddEvent_Paint(func(hEle int, hDraw int, pbHandled *bool) int {
				p := xui.BeginPaint(hEle, hDraw)
				if p == nil {
					return 0
				}
				*pbHandled = true
				t := xui.Current()
				p.FillRound(&p.Rc, t.Muted, t.RadiusLg())
				p.Draw.SetFont(xui.FontHandle(xui.FontSpec{Family: t.FontDefault.Family, Size: 40, Bold: true}))
				numRc := xc.RECT{Left: p.Rc.Left, Top: p.Rc.Top, Right: p.Rc.Right, Bottom: p.Rc.Bottom - 20}
				p.Text(label, &numRc, t.Foreground, xcc.TextAlignFlag_Center|xcc.TextAlignFlag_Vcenter)
				p.Draw.SetFont(xui.FontHandle(t.FontDefault))
				capRc := xc.RECT{Left: p.Rc.Left + 16, Top: p.Rc.Bottom - 44, Right: p.Rc.Right - 16, Bottom: p.Rc.Bottom - 16}
				p.Text(caption, &capRc, t.MutedForeground,
					xcc.TextAlignFlag_Center|xcc.TextAlignFlag_Vcenter|xcc.TextFormatFlag_NoWrap)
				return 0
			})
		})
	}

	// 页码指示点(组件内建): 跟随页变化自动换当前页, 纯展示、不接鼠标。
	car.Dots(vc.Handle)
}

// buildResizableCard 建一张分栏演示卡: 横向拖动 + 右侧嵌套纵向分组。
func buildResizableCard(parent int) {
	_, vr := autoCard(parent, 10)
	xui.ItemFill(ui.NewCardTitle(0, 0, 0, "可调整分栏", vr.Handle))
	xui.ItemFill(ui.NewCardDescription(0, 0, 0,
		"Resizable: 拖动分隔条伸缩相邻面板 · 点击分隔条后 ←/→ 每次 5% · Home/End 到边界 · 双击复位 · 分隔条聚焦后 Enter 折叠/展开左侧面板(折叠到 0)", vr.Handle))

	box := borderedBox(vr.Handle, 240, false)
	g := ui.NewResizableGroup(0, 0, 0, 0, box.Handle)
	xui.ItemFill(g)
	xui.ItemHeight(g, 240)
	left := g.AddPanel(ui.WithResizableSize(35), ui.WithResizableMin(20), ui.WithResizableCollapsedSize(0))
	leftPane := newResizablePreview(left.Handle, "左 35%", "最小 20% · Enter 折叠")
	g.AddHandle(ui.WithResizableGrip())
	right := g.AddPanel(ui.WithResizableSize(65))

	vg := ui.NewResizableGroup(0, 0, 0, 0, right.Handle, ui.WithResizableVertical())
	xui.ItemFill(vg)
	xui.ItemFillHeight(vg)
	top := vg.AddPanel(ui.WithResizableSize(40))
	topPane := newResizablePreview(top.Handle, "上 40%", "嵌套纵向分组")
	vg.AddHandle(ui.WithResizableGrip())
	// 面板级禁用: 相邻分隔条跟着不可拖/不可聚焦, 抓手也隐藏。
	bottom := vg.AddPanel(ui.WithResizableSize(60), ui.WithResizablePanelDisabled())
	bottomPane := newResizablePreview(bottom.Handle, "下 60%", "已锁定(面板级禁用)")

	// 百分比文案跟着调整实时更新(自绘文字不重绘就只是静态数字)。
	g.OnResize(func(s []float64) {
		if left.Collapsed() {
			leftPane.SetText("已折叠", "Enter 或拖动分隔条恢复")
			return
		}
		leftPane.SetText(fmt.Sprintf("左 %.0f%%", s[0]), "最小 20% · Enter 折叠")
	})
	vg.OnResize(func(s []float64) {
		topPane.SetText(fmt.Sprintf("上 %.0f%%", s[0]), "嵌套纵向分组")
		bottomPane.SetText(fmt.Sprintf("下 %.0f%%", s[1]), "已锁定(面板级禁用)")
	})
}

// resizablePreview 是面板里的演示内容: 圆角弱化底色 + 居中标题/说明,
// 标题与说明可运行时更新(跟随拖动/键盘调整后的百分比)。
type resizablePreview struct {
	*widget.Element
	title   string
	caption string
}

func newResizablePreview(parent int, title, caption string) *resizablePreview {
	v := &resizablePreview{title: title, caption: caption}
	ph := widget.NewElement(0, 0, 0, 0, parent)
	xui.ItemFill(ph)
	ph.LayoutItem_SetHeight(xcc.Layout_Size_Fill, 0)
	ph.EnableBkTransparent(true)
	ph.EnableDrawBorder(false)
	ph.EnableFocus(false)
	ph.AddEvent_Paint(func(hEle int, hDraw int, pbHandled *bool) int {
		p := xui.BeginPaint(hEle, hDraw)
		if p == nil {
			return 0
		}
		*pbHandled = true
		rc := p.Rc
		rc.Left += 6
		rc.Top += 6
		rc.Right -= 6
		rc.Bottom -= 6
		if rc.Right <= rc.Left || rc.Bottom <= rc.Top {
			return 0
		}
		t := xui.Current()
		p.FillRound(&rc, t.Muted, t.RadiusMd())
		mid := rc.Top + (rc.Bottom-rc.Top)/2
		titleRc := xc.RECT{Left: rc.Left, Top: rc.Top, Right: rc.Right, Bottom: mid}
		p.Draw.SetFont(xui.FontHandle(xui.FontSpec{Family: t.FontDefault.Family, Size: 14}))
		p.Text(v.title, &titleRc, t.Foreground, xcc.TextAlignFlag_Center|xcc.TextAlignFlag_Vcenter)
		captionRc := xc.RECT{Left: rc.Left, Top: mid, Right: rc.Right, Bottom: rc.Bottom}
		p.Draw.SetFont(xui.FontHandle(xui.FontSpec{Family: t.FontDefault.Family, Size: 12}))
		p.Text(v.caption, &captionRc, t.MutedForeground, xcc.TextAlignFlag_Center|xcc.TextAlignFlag_Vcenter)
		return 0
	})
	v.Element = ph
	return v
}

func (v *resizablePreview) SetText(title, caption string) {
	if v == nil || (v.title == title && v.caption == caption) {
		return
	}
	v.title, v.caption = title, caption
	v.Redraw(false)
}
