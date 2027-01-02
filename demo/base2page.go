package main

import (
	"fmt"

	"github.com/twgh/xcgui/widget"
	"github.com/twgh/xcgui/xcc"
	"github.com/twgh/xui"
	ui "github.com/twgh/xui/components"
	"github.com/twgh/xui/icons"
)

// ===== 页 2: 基础2(徽章 / 分隔线 / 标签 / 头像 / 快捷键 / 加载 / 骨架) =====

func buildBase2Page(body *widget.LayoutEle) {
	r := row(body.Handle, 0, gap)

	// ---- 徽章 / 分隔线 / 标签 ----
	_, v2 := autoCard(xui.VStack(r.Handle, 1, gap).Handle, 10)
	xui.ItemFill(ui.NewCardTitle(0, 0, 0, "徽章 · 分隔线 · 标签", v2.Handle))
	xui.ItemFill(ui.NewCardDescription(0, 0, 0, "徽章 6 个变体; 分隔线横/竖; 标签含弱化与禁用态", v2.Handle))

	xui.ItemFill(hint(v2.Handle, "徽章"))
	rg := xui.HStack(v2.Handle, 24, 8)
	xui.ItemWidth(ui.NewBadge(0, 0, 0, 0, "Default", rg.Handle), 68)
	xui.ItemWidth(ui.NewBadge(0, 0, 0, 0, "Secondary", rg.Handle, ui.WithBadgeVariant(ui.BadgeSecondary)), 84)
	xui.ItemWidth(ui.NewBadge(0, 0, 0, 0, "Outline", rg.Handle, ui.WithBadgeVariant(ui.BadgeOutline)), 76)
	rg = xui.HStack(v2.Handle, 24, 8)
	xui.ItemWidth(ui.NewBadge(0, 0, 0, 0, "Destructive", rg.Handle, ui.WithBadgeVariant(ui.BadgeDestructive)), 92)
	xui.ItemWidth(ui.NewBadge(0, 0, 0, 0, "Ghost", rg.Handle, ui.WithBadgeVariant(ui.BadgeGhost)), 64)
	xui.ItemWidth(ui.NewBadge(0, 0, 0, 0, "Link", rg.Handle, ui.WithBadgeVariant(ui.BadgeLink)), 56)

	xui.ItemFill(hint(v2.Handle, "行内图标(inline-start/end) / 加载指示器 / 自定义配色"))
	ri := xui.HStack(v2.Handle, 24, 8)
	ui.NewBadge(0, 0, 0, 0, "Verified", ri.Handle, ui.WithBadgeLeadingIcon(icons.IconBadgeCheck))
	ui.NewBadge(0, 0, 0, 0, "Bookmark", ri.Handle, ui.WithBadgeTrailingIcon(icons.IconBookmark))
	ui.NewBadge(0, 0, 0, 0, "Generating", ri.Handle,
		ui.WithBadgeLoading(), ui.WithBadgeVariant(ui.BadgeSecondary))
	ui.NewBadge(0, 0, 0, 0, "Custom", ri.Handle,
		ui.WithBadgeColors(xui.Hex("#E6F4EA"), xui.Hex("#1E7E34"), xui.Hex("#B7E1CD")))

	xui.ItemFill(hint(v2.Handle, "可点击(链接形态): 回调 / 直接打开 URL + 悬停下划线"))
	rc := xui.HStack(v2.Handle, 24, 8)
	clickBadge := ui.NewBadge(0, 0, 0, 0, "打开文档", rc.Handle,
		ui.WithBadgeVariant(ui.BadgeLink), ui.WithBadgeTrailingIcon(icons.IconArrowUpRight))
	clickTip := ui.NewLabel(0, 0, 0, 20, "点一下试试", rc.Handle).SetMuted().SetFontSize(14)
	xui.ItemWidth(clickTip, 120)
	clickBadge.OnClick(func() { clickTip.SetText("已点击 ✓").Redraw() })
	ui.NewLinkBadge(0, 0, 0, 0, "shadcn 文档", "https://ui.shadcn.com", rc.Handle,
		ui.WithBadgeTrailingIcon(icons.IconArrowUpRight))

	xui.ItemFill(hint(v2.Handle, "键盘可达(可点击徽章进 Tab 链, Enter/空格触发) / 校验失败(红描边)"))
	rb := xui.HStack(v2.Handle, 24, 8)
	kb := ui.NewBadge(0, 0, 0, 0, "可聚焦徽章", rb.Handle,
		ui.WithBadgeVariant(ui.BadgeOutline), ui.WithBadgeLeadingIcon(icons.IconCircleCheck))
	kb.OnClick(func() { println("badge clicked") })
	ui.NewBadge(0, 0, 0, 0, "校验失败", rb.Handle,
		ui.WithBadgeVariant(ui.BadgeOutline), ui.WithBadgeInvalid())

	xui.ItemFill(ui.NewSeparator(0, 0, 0, v2.Handle))

	xui.ItemFill(hint(v2.Handle, "分隔线与标签"))
	rl := xui.HStack(v2.Handle, 24, 12)
	xui.ItemWidth(ui.NewLabel(0, 0, 0, 0, "常规文本", rl.Handle), 96)
	ui.NewSeparator(0, 0, 20, rl.Handle, ui.WithSeparatorVertical())
	xui.ItemWidth(ui.NewLabel(0, 0, 0, 0, "弱化文本", rl.Handle).SetMuted(), 96)
	ui.NewSeparator(0, 0, 20, rl.Handle, ui.WithSeparatorVertical())
	disLabel := ui.NewLabel(0, 0, 0, 0, "禁用文本", rl.Handle)
	xui.ItemWidth(disLabel, 96)
	disLabel.Enable(false)

	// ---- 头像 ----
	buildAvatarCard(xui.VStack(r.Handle, 1, gap).Handle)

	// ---- 第二行: 快捷键 / 加载指示器 / 骨架屏 ----
	r3 := row(body.Handle, 0, gap)

	// 快捷键键帽
	_, vkbd := autoCard(xui.VStack(r3.Handle, 1, gap).Handle, 10)
	xui.ItemFill(ui.NewCardTitle(0, 0, 0, "快捷键", vkbd.Handle))
	xui.ItemFill(ui.NewCardDescription(0, 0, 0,
		"Kbd 键帽: 高 20、宽度按文字量测; KbdGroup 负责组合键间距 4", vkbd.Handle))

	xui.ItemFill(hint(vkbd.Handle, "单键 / 组合键"))
	rk := xui.HStack(vkbd.Handle, 24, 12)
	ui.NewKbd(rk.Handle, "Esc")
	gk := ui.NewKbdGroup(rk.Handle)
	ui.NewKbd(gk.Handle, "Ctrl")
	ui.NewKbd(gk.Handle, "K")
	gk = ui.NewKbdGroup(rk.Handle)
	ui.NewKbd(gk.Handle, "⌘")
	ui.NewKbd(gk.Handle, "⇧")
	ui.NewKbd(gk.Handle, "P")
	xui.ItemFill(hint(vkbd.Handle, "快捷键紧跟说明文字"))
	rk2 := xui.HStack(vkbd.Handle, 24, 8)
	gk2 := ui.NewKbdGroup(rk2.Handle)
	ui.NewKbd(gk2.Handle, "Ctrl")
	ui.NewKbd(gk2.Handle, "S")
	xui.ItemWidth(ui.NewLabel(0, 0, 0, 20, "保存", rk2.Handle).SetFontSize(14), 48)

	// 加载指示器
	_, vspin := autoCard(xui.VStack(r3.Handle, 1, gap).Handle, 10)
	xui.ItemFill(ui.NewCardTitle(0, 0, 0, "加载指示器", vspin.Handle))
	xui.ItemFill(ui.NewCardDescription(0, 0, 0,
		"Spinner: Loader2 图标持续旋转, 1s/圈; 相位由运行时驱动, 不占组件定时器", vspin.Handle))

	xui.ItemFill(hint(vspin.Handle, "与文字同行"))
	spRow := xui.HStack(vspin.Handle, 24, 8)
	ui.NewSpinner(spRow.Handle)
	spText := ui.NewLabel(0, 0, 0, 20, "正在加载…", spRow.Handle).SetFontSize(14).SetMuted()
	xui.ItemWeight(spText, 1)

	xui.ItemFill(hint(vspin.Handle, "尺寸 16 / 20 / 24"))
	spSizes := xui.HStack(vspin.Handle, 32, 16)
	ui.NewSpinner(spSizes.Handle)
	ui.NewSpinner(spSizes.Handle, ui.WithSpinnerSize(20))
	ui.NewSpinner(spSizes.Handle, ui.WithSpinnerSize(24))

	xui.ItemFill(hint(vspin.Handle, "颜色: muted / primary"))
	spColors := xui.HStack(vspin.Handle, 24, 16)
	ui.NewSpinner(spColors.Handle, ui.WithSpinnerMuted())
	ui.NewSpinner(spColors.Handle, ui.WithSpinnerColorFunc(func(t *xui.Theme) xui.Color {
		return t.Primary
	}))

	// 骨架屏
	_, vsk := autoCard(xui.VStack(r3.Handle, 1, gap).Handle, 10)
	xui.ItemFill(ui.NewCardTitle(0, 0, 0, "骨架屏", vsk.Handle))
	xui.ItemFill(ui.NewCardDescription(0, 0, 0,
		"Skeleton: bg-muted + rounded-md, 2s 脉冲(1 → 0.5 → 1)", vsk.Handle))

	xui.ItemFill(hint(vsk.Handle, "头像 + 两行文本"))
	skRow := xui.HStack(vsk.Handle, 40, 12)
	ui.NewSkeleton(0, 0, 40, 40, skRow.Handle, ui.WithSkeletonCircle())
	skCol := widget.NewLayoutEle(0, 0, 0, 0, skRow.Handle)
	skCol.EnableHorizon(false)
	skCol.EnableLayout(true)
	skCol.EnableBkTransparent(true)
	skCol.EnableAutoWrap(false)
	skCol.SetSpace(8)
	skCol.LayoutItem_SetWidth(xcc.Layout_Size_Weight, 1)
	skCol.LayoutItem_SetHeight(xcc.Layout_Size_Auto, 0)
	ui.NewSkeleton(0, 0, 180, 12, skCol.Handle)
	ui.NewSkeleton(0, 0, 120, 12, skCol.Handle)

	xui.ItemFill(hint(vsk.Handle, "卡片占位"))
	xui.ItemFill(ui.NewSkeleton(0, 0, 0, 72, vsk.Handle))
	xui.ItemFill(ui.NewSkeleton(0, 0, 0, 12, vsk.Handle))
	lastSk := ui.NewSkeleton(0, 0, 0, 12, vsk.Handle)
	xui.ItemFill(lastSk)
	xui.ItemMarginRight(lastSk, 80)

	// ---- 第三行: 徽标数 / 状态点 / 缎带(antd Badge 借鉴) ----
	buildIndicatorCard(row(body.Handle, 0, gap).Handle)

	// ---- 第四行: 描述列表(antd Descriptions 借鉴) ----
	buildDescriptionsCard(row(body.Handle, 0, gap).Handle)

	// ---- 第五行: 图片(antd Image 借鉴) ----
	buildImageCard(row(body.Handle, 0, gap).Handle)
}

// buildIndicatorCard 演示 Indicator(徽标数 / 状态点)与 Ribbon(缎带):
// 包裹形态把目标元素建在 Content().Handle 里, 独立形态直接作为流式项。
func buildIndicatorCard(parent int) {
	_, v := autoCard(parent, 10)
	xui.ItemFill(ui.NewCardTitle(0, 0, 0, "徽标数 · 状态点 · 缎带(Indicator / Ribbon)", v.Handle))
	xui.ItemFill(ui.NewCardDescription(0, 0, 0,
		"借鉴 Ant Design Badge: 右上角计数 / 小红点 / 封顶 99+ / 状态点 / 颜色 / 偏移 / 独立使用 / 缎带", v.Handle))

	xui.ItemFill(hint(v.Handle, "包裹形态: 计数 / 小红点 / 封顶 99+ / 小号 / 预设色 / 偏移 / 头像 / 包裹状态点(行高留出绘制带)"))
	rw := xui.HStack(v.Handle, 64, 20)
	mkIcon := func(parent int, icon string, opts ...ui.IndicatorOption) *ui.Indicator {
		ind := ui.NewIndicator(0, 0, 0, 0, parent, opts...)
		ui.NewButton(0, 0, 0, 0, "", ind.Content().Handle, ui.WithSize(ui.ButtonSizeIcon), ui.WithIcon(icon))
		return ind
	}
	mkIcon(rw.Handle, icons.IconBell, ui.WithIndicatorCount(5))
	mkIcon(rw.Handle, icons.IconHeart, ui.WithIndicatorDot())
	mkIcon(rw.Handle, icons.IconMail, ui.WithIndicatorCount(100))
	mkIcon(rw.Handle, icons.IconMessageSquare, ui.WithIndicatorCount(4), ui.WithIndicatorSize(ui.IndicatorSizeSmall))
	mkIcon(rw.Handle, icons.IconBell, ui.WithIndicatorCount(7), ui.WithIndicatorColor(ui.IndicatorPresetColor("green")))
	mkIcon(rw.Handle, icons.IconBell, ui.WithIndicatorCount(9), ui.WithIndicatorOffset(6, 4))
	avOK := ui.NewIndicator(0, 0, 0, 0, rw.Handle, ui.WithIndicatorCount(3))
	ui.NewAvatar(0, 0, 0, 0, avOK.Content().Handle, "U", ui.WithAvatarSize(ui.AvatarSizeSm))
	avSt := ui.NewIndicator(0, 0, 0, 0, rw.Handle, ui.WithIndicatorStatus(ui.IndicatorStatusSuccess))
	ui.NewAvatar(0, 0, 0, 0, avSt.Content().Handle, "OK")
	avTxt := ui.NewIndicator(0, 0, 0, 0, rw.Handle, ui.WithIndicatorStatus(ui.IndicatorStatusError), ui.WithIndicatorText("离线"))
	ui.NewAvatar(0, 0, 0, 0, avTxt.Content().Handle, "ER")

	xui.ItemFill(hint(v.Handle, "独立形态: 计数 / 0 隐藏 / 99+ / 自定义文本 / 预设色 / 小号 / 圆点 / showZero / 自定义底色自动挑对比字色"))
	r1 := xui.HStack(v.Handle, 32, 12)
	ui.NewIndicator(0, 0, 0, 0, r1.Handle, ui.WithIndicatorCount(5))
	ui.NewIndicator(0, 0, 0, 0, r1.Handle, ui.WithIndicatorCount(0))
	ui.NewIndicator(0, 0, 0, 0, r1.Handle, ui.WithIndicatorCount(100))
	ui.NewIndicator(0, 0, 0, 0, r1.Handle, ui.WithIndicatorCountText("NEW"))
	ui.NewIndicator(0, 0, 0, 0, r1.Handle, ui.WithIndicatorCount(25), ui.WithIndicatorColor(ui.IndicatorPresetColor("blue")))
	ui.NewIndicator(0, 0, 0, 0, r1.Handle, ui.WithIndicatorCount(5), ui.WithIndicatorSize(ui.IndicatorSizeSmall))
	ui.NewIndicator(0, 0, 0, 0, r1.Handle, ui.WithIndicatorDot())
	ui.NewIndicator(0, 0, 0, 0, r1.Handle, ui.WithIndicatorCount(0), ui.WithIndicatorShowZero())
	ui.NewIndicator(0, 0, 0, 0, r1.Handle, ui.WithIndicatorCount(42), ui.WithIndicatorColor(ui.IndicatorPresetColor("gold")))

	xui.ItemFill(hint(v.Handle, "状态点: success / processing(扩散环 1s/圈) / default / error / warning + 文字"))
	r2 := xui.HStack(v.Handle, 28, 16)
	ui.NewIndicator(0, 0, 0, 0, r2.Handle, ui.WithIndicatorStatus(ui.IndicatorStatusSuccess), ui.WithIndicatorText("Success"))
	ui.NewIndicator(0, 0, 0, 0, r2.Handle, ui.WithIndicatorStatus(ui.IndicatorStatusProcessing), ui.WithIndicatorText("Processing"))
	ui.NewIndicator(0, 0, 0, 0, r2.Handle, ui.WithIndicatorStatus(ui.IndicatorStatusDefault), ui.WithIndicatorText("Default"))
	ui.NewIndicator(0, 0, 0, 0, r2.Handle, ui.WithIndicatorStatus(ui.IndicatorStatusError), ui.WithIndicatorText("Error"))
	ui.NewIndicator(0, 0, 0, 0, r2.Handle, ui.WithIndicatorStatus(ui.IndicatorStatusWarning), ui.WithIndicatorText("Warning"))

	xui.ItemFill(hint(v.Handle, "动态变化: SetCount / SetDot / SetShowZero(实时重排包裹绘制带, 兄弟位置跟着让位)"))
	rd := xui.HStack(v.Handle, 64, 12)
	dynInd := ui.NewIndicator(0, 0, 0, 0, rd.Handle, ui.WithIndicatorCount(5))
	ui.NewButton(0, 0, 0, 0, "", dynInd.Content().Handle, ui.WithSize(ui.ButtonSizeIcon), ui.WithIcon(icons.IconBell))
	dynLabel := ui.NewLabel(0, 0, 0, 20, "count = 5", rd.Handle).SetMuted().SetFontSize(14)
	xui.ItemWidth(dynLabel, 96)
	dynCount, dynDot, dynZero := 5, false, false
	updateDyn := func() {
		switch {
		case dynDot:
			dynLabel.SetText("小红点")
		case dynCount == 0 && !dynZero:
			dynLabel.SetText("已隐藏")
		default:
			dynLabel.SetText(fmt.Sprintf("count = %d", dynCount))
		}
		dynLabel.Redraw()
	}
	plusBtn := ui.NewButton(0, 0, 0, 0, "+1", rd.Handle, ui.WithVariant(ui.ButtonOutline), ui.WithSize(ui.ButtonSizeSm))
	plusBtn.AddEvent_BnClick(func(hEle int, pbHandled *bool) int {
		dynCount++
		dynInd.SetCount(dynCount)
		updateDyn()
		return 0
	})
	minusBtn := ui.NewButton(0, 0, 0, 0, "-1", rd.Handle, ui.WithVariant(ui.ButtonOutline), ui.WithSize(ui.ButtonSizeSm))
	minusBtn.AddEvent_BnClick(func(hEle int, pbHandled *bool) int {
		if dynCount > 0 {
			dynCount--
		}
		dynInd.SetCount(dynCount)
		updateDyn()
		return 0
	})
	zeroBtn := ui.NewButton(0, 0, 0, 0, "清零", rd.Handle, ui.WithVariant(ui.ButtonOutline), ui.WithSize(ui.ButtonSizeSm))
	zeroBtn.AddEvent_BnClick(func(hEle int, pbHandled *bool) int {
		dynCount = 0
		dynInd.SetCount(0)
		updateDyn()
		return 0
	})
	showZeroBtn := ui.NewButton(0, 0, 0, 0, "显示 0", rd.Handle, ui.WithVariant(ui.ButtonOutline), ui.WithSize(ui.ButtonSizeSm))
	showZeroBtn.AddEvent_BnClick(func(hEle int, pbHandled *bool) int {
		dynZero = !dynZero
		dynInd.SetShowZero(dynZero)
		updateDyn()
		return 0
	})
	dotBtn := ui.NewButton(0, 0, 0, 0, "圆点", rd.Handle, ui.WithVariant(ui.ButtonOutline), ui.WithSize(ui.ButtonSizeSm))
	dotBtn.AddEvent_BnClick(func(hEle int, pbHandled *bool) int {
		dynDot = !dynDot
		dynInd.SetDot(dynDot)
		updateDyn()
		return 0
	})

	xui.ItemFill(hint(v.Handle, "缎带 Ribbon: 默认右上角 / 自定义底色 / placement=start 左上角(内容建在 Content().Handle 里)"))
	r5 := xui.HStack(v.Handle, 132, 16)
	mkRibbon := func(text string, placement ui.RibbonPlacement, c xui.Color) {
		var opts []ui.RibbonOption
		if placement == ui.RibbonPlacementStart {
			opts = append(opts, ui.WithRibbonPlacement(placement))
		}
		if c != xui.None {
			opts = append(opts, ui.WithRibbonColor(c))
		}
		rb := ui.NewRibbon(0, 0, 0, 0, text, r5.Handle, opts...)
		xui.ItemWeight(rb, 1)
		card := ui.NewCard(0, 0, 0, 0, rb.Content().Handle)
		card.LayoutItem_SetWidth(xcc.Layout_Size_Fill, 0)
		card.LayoutItem_SetHeight(xcc.Layout_Size_Fixed, 100)
		cs := card.ContentStack(4)
		ttl := ui.NewLabel(0, 0, 0, 20, "Ribbon 卡片", cs.Handle).SetBold().SetFontSize(14)
		xui.ItemFill(ttl)
		xui.ItemMarginTop(ttl, 12) // 让开顶部缎带(顶边 8 + 高 22)
		xui.ItemFill(ui.NewLabel(0, 0, 0, 20, "text · placement · color", cs.Handle).SetMuted().SetFontSize(12))
	}
	mkRibbon("Hippies", ui.RibbonPlacementEnd, xui.None)
	mkRibbon("New", ui.RibbonPlacementEnd, ui.IndicatorPresetColor("green"))
	mkRibbon("Start", ui.RibbonPlacementStart, ui.IndicatorPresetColor("purple"))
}

// buildPopoverCard 演示弹出层 / 悬停卡片。
// 放在基础3页顶部, 避免长页面滚到底后深层卡片命中区与绘制位置的累计偏移。

func buildAvatarCard(parent int) {
	_, vav := autoCard(parent, 10)
	xui.ItemFill(ui.NewCardTitle(0, 0, 0, "头像", vav.Handle))
	xui.ItemFill(ui.NewCardDescription(0, 0, 0,
		"Avatar: sm 24 / default 32 / lg 40; 圆形裁图 / 首字母回落 / 徽标 / 叠放组", vav.Handle))

	xui.ItemFill(hint(vav.Handle, "尺寸 / 图片 / 徽标"))
	avRow := xui.HStack(vav.Handle, 40, 14)
	ui.NewAvatar(0, 0, 0, 0, avRow.Handle, "JD")
	ui.NewAvatar(0, 0, 0, 0, avRow.Handle, "X",
		ui.WithAvatarImageData(demoAvatar()), ui.WithAvatarBadge(icons.IconCheck))
	ui.NewAvatar(0, 0, 0, 0, avRow.Handle, "AB", ui.WithAvatarSize(ui.AvatarSizeSm), ui.WithAvatarRing())
	ui.NewAvatar(0, 0, 0, 0, avRow.Handle, "L", ui.WithAvatarSize(ui.AvatarSizeLg), ui.WithAvatarBadge(""))

	xui.ItemFill(hint(vav.Handle, "徽标自定义底色 / 图标色 / 直径(上游 Badge 的 className 写法)"))
	avBadgeRow := xui.HStack(vav.Handle, 40, 14)
	ui.NewAvatar(0, 0, 0, 0, avBadgeRow.Handle, "ON", ui.WithAvatarBadge(""),
		ui.WithAvatarBadgeColor(xui.Hex("#16a34a"))) // bg-green-600
	ui.NewAvatar(0, 0, 0, 0, avBadgeRow.Handle, "OF", ui.WithAvatarBadge(""),
		ui.WithAvatarBadgeColor(xui.Hex("#dc2626"))) // bg-red-600
	ui.NewAvatar(0, 0, 0, 0, avBadgeRow.Handle, "ID", ui.WithAvatarBadge(icons.IconCheck),
		ui.WithAvatarBadgeColorFunc(func(t *xui.Theme) xui.Color { return t.Chart4 }),
		ui.WithAvatarBadgeSize(14))
	ui.NewAvatar(0, 0, 0, 0, avBadgeRow.Handle, "AW", ui.WithAvatarSize(ui.AvatarSizeLg),
		ui.WithAvatarBadge(icons.IconCheck), ui.WithAvatarBadgeColor(xui.Hex("#eab308")),
		ui.WithAvatarBadgeIconColor(xui.Hex("#1f2937")))

	xui.ItemFill(hint(vav.Handle, "运行时改尺寸 / 色环(SetSize 会按新直径重建圆形蒙版)"))
	rtRow := xui.HStack(vav.Handle, 40, 12)
	rtAvatar := ui.NewAvatar(0, 0, 0, 0, rtRow.Handle, "RT", ui.WithAvatarImageData(demoAvatar()),
		ui.WithAvatarBadge(icons.IconCheck))
	rtBtn := ui.NewButton(0, 0, 0, 0, "循环改尺寸", rtRow.Handle,
		ui.WithVariant(ui.ButtonOutline), ui.WithSize(ui.ButtonSizeSm))
	xui.ItemWidth(rtBtn, 110)
	rtSizes := []ui.AvatarSize{ui.AvatarSizeSm, ui.AvatarSizeDefault, ui.AvatarSizeLg}
	rtIdx := 1
	rtNames := []string{"sm", "default", "lg"}
	rtBtn.AddEvent_BnClick(func(hEle int, pbHandled *bool) int {
		rtIdx = (rtIdx + 1) % len(rtSizes)
		rtAvatar.SetSize(rtSizes[rtIdx])
		rtAvatar.SetRing(rtIdx == 2)
		rtBtn.SetText("当前: " + rtNames[rtIdx])
		return 0
	})

	xui.ItemFill(hint(vav.Handle, "图片状态回调(OnImageStatus: 加载成功/失败各自回一次, 失败回落首字母)"))
	avStatusRow := xui.HStack(vav.Handle, 40, 12)
	avStatusLabel := ui.NewLabel(0, 0, 0, 20, "状态: 未知", vav.Handle).SetMuted().SetFontSize(14)
	xui.ItemFill(avStatusLabel)
	avStatus := ui.NewAvatar(0, 0, 0, 0, avStatusRow.Handle, "IG", ui.WithAvatarImageData(demoAvatar()))
	avStatus.OnImageStatus(func(ok bool) {
		if ok {
			avStatusLabel.SetText("状态: 图片已加载").Redraw()
		} else {
			avStatusLabel.SetText("状态: 加载失败, 回落首字母").Redraw()
		}
	})
	avBadLabel := ui.NewLabel(0, 0, 0, 20, "缺图头像: 等待回调…", avStatusRow.Handle).SetMuted().SetFontSize(14)
	xui.ItemWidth(avBadLabel, 180)
	avBadStatus := ui.NewAvatar(0, 0, 0, 0, avStatusRow.Handle, "NF",
		ui.WithAvatarImage(`Z:\definitely-missing\avatar.png`))
	avBadStatus.OnImageStatus(func(ok bool) {
		if !ok {
			avBadLabel.SetText("缺图头像: 回落首字母").Redraw()
		}
	})

	xui.ItemFill(hint(vav.Handle, "可交互头像(作 Popover 触发区: 点它或聚焦后 Enter/空格)"))
	trigRow := xui.HStack(vav.Handle, 40, 12)
	trigAvatar := ui.NewAvatar(0, 0, 0, 0, trigRow.Handle, "TW",
		ui.WithAvatarImageData(demoAvatar()), ui.WithAvatarInteractive(), ui.WithAvatarBadge(icons.IconCheck))
	ui.NewPopover(trigAvatar.Handle, ui.WithPopoverAlign(ui.PopoverAlignStart),
		ui.WithPopoverContent(func(c int) {
			h := ui.PopoverHeader(c)
			ui.PopoverTitle(h.Handle, "twgh")
			ui.PopoverDescription(h.Handle, "点头像或聚焦后按 Enter / 空格打开。")
			ui.NewButton(0, 0, 96, 0, "查看资料", c,
				ui.WithVariant(ui.ButtonOutline), ui.WithSize(ui.ButtonSizeSm))
		}))

	xui.ItemFill(hint(vav.Handle, "叠放组(-space-x-2) + 计数 / 图标计数"))
	grp := ui.NewAvatarGroup(vav.Handle)
	grp.Add("A")
	grp.Add("B")
	grp.Add("C")
	grp.AddCount(3)
	grp.AddCountIcon(icons.IconPlus)
	xui.ItemFill(ui.NewLabel(0, 0, 0, 20,
		"AvatarGroup 用横向布局的负间距叠放; 组内头像默认带 2px 背景色环", vav.Handle).SetMuted().SetFontSize(14))
}

// buildDescriptionsCard 演示 Descriptions(描述列表): 标题/额外区、水平·垂直、
// 带边框、跨列与填充整行、冒号、尺寸档、响应式列数与运行时修改。
func buildDescriptionsCard(parent int) {
	_, v := autoCard(parent, 12)
	xui.ItemFill(ui.NewCardTitle(0, 0, 0, "描述列表(Descriptions)", v.Handle))
	xui.ItemFill(ui.NewCardDescription(0, 0, 0,
		"借鉴 Ant Design Descriptions: 标题 + 额外区、水平/垂直、带边框、跨列与铺满整行、冒号、尺寸档、响应式列数", v.Handle))

	xui.ItemFill(hint(v.Handle, "基本: 标题 + 额外区(编辑钮) / 无边框水平 / 3 列 / 冒号 / Address 跨 2 列"))
	basic := ui.NewDescriptions(0, 0, 0, 0, v.Handle,
		ui.WithDescriptionsTitle("User Info"),
		ui.WithDescriptionsItems(
			ui.DescriptionsItem{Label: "UserName", Content: "Zhou Maomao"},
			ui.DescriptionsItem{Label: "Telephone", Content: "1810000000"},
			ui.DescriptionsItem{Label: "Live", Content: "Hangzhou, Zhejiang"},
			ui.DescriptionsItem{Label: "Remark", Content: "empty"},
			ui.DescriptionsItem{Label: "Address", Content: "No. 18, Wantang Road, Xihu District, Hangzhou, Zhejiang, China", Span: 2},
		))
	xui.ItemFill(basic)
	basicEdit := ui.NewButton(0, 0, 0, 0, "编辑", basic.Extra().Handle,
		ui.WithVariant(ui.ButtonOutline), ui.WithSize(ui.ButtonSizeSm))
	xui.ItemWidth(basicEdit, 56)
	basicEdited := false
	basicEdit.AddEvent_BnClick(func(hEle int, pbHandled *bool) int {
		basicEdited = !basicEdited
		if basicEdited {
			basic.SetTitle("User Info · 已编辑")
		} else {
			basic.SetTitle("User Info")
		}
		return 0
	})

	xui.ItemFill(hint(v.Handle, "带边框水平: 标签格 muted 底 + 网格线 + 圆角 / 多行内容(Config Info 跨 3 列)"))
	bordered := ui.NewDescriptions(0, 0, 0, 0, v.Handle,
		ui.WithDescriptionsTitle("User Info"),
		ui.WithDescriptionsBordered(),
		ui.WithDescriptionsItems(
			ui.DescriptionsItem{Label: "Product", Content: "Cloud Database"},
			ui.DescriptionsItem{Label: "Billing Mode", Content: "Prepaid"},
			ui.DescriptionsItem{Label: "Automatic Renewal", Content: "YES"},
			ui.DescriptionsItem{Label: "Order time", Content: "2018-04-24 18:00:00"},
			ui.DescriptionsItem{Label: "Usage Time", Content: "2019-04-24 18:00:00"},
			ui.DescriptionsItem{Label: "Status", Content: "Running"},
			ui.DescriptionsItem{Label: "Negotiated Amount", Content: "$80.00"},
			ui.DescriptionsItem{Label: "Discount", Content: "$20.00"},
			ui.DescriptionsItem{Label: "Official Receipts", Content: "$60.00"},
			ui.DescriptionsItem{
				Label:   "Config Info",
				Content: "Data disk type: MongoDB\nDatabase version: 3.4\nPackage: dds.mongo.mid\nStorage space: 10 GB\nReplication factor: 3\nRegion: East China 1",
				Span:    3,
			},
		))
	xui.ItemFill(bordered)
	borderedEdit := ui.NewButton(0, 0, 0, 0, "编辑", bordered.Extra().Handle, ui.WithSize(ui.ButtonSizeSm))
	xui.ItemWidth(borderedEdit, 56)

	xui.ItemFill(hint(v.Handle, "垂直(无边框) / 垂直带边框 small 尺寸 / 冒号关闭(WithDescriptionsColon(false))"))
	vrow := row(v.Handle, 0, 16)
	vcol1 := xui.VStack(vrow.Handle, 1, 8)
	vert := ui.NewDescriptions(0, 0, 0, 0, vcol1.Handle,
		ui.WithDescriptionsTitle("Vertical"),
		ui.WithDescriptionsLayout(ui.DescriptionsVertical),
		ui.WithDescriptionsItems(
			ui.DescriptionsItem{Label: "Product", Content: "Cloud Database"},
			ui.DescriptionsItem{Label: "Billing Mode", Content: "Prepaid"},
			ui.DescriptionsItem{Label: "Automatic Renewal", Content: "YES"},
			ui.DescriptionsItem{Label: "Order time", Content: "2018-04-24 18:00:00"},
			ui.DescriptionsItem{Label: "Usage Time", Content: "2019-04-24 18:00:00"},
			ui.DescriptionsItem{Label: "Address", Content: "No. 18, Wantang Road, Xihu District, Hangzhou, Zhejiang, China", Span: 2},
		))
	xui.ItemFill(vert)
	vcol2 := xui.VStack(vrow.Handle, 1, 8)
	vertBorder := ui.NewDescriptions(0, 0, 0, 0, vcol2.Handle,
		ui.WithDescriptionsTitle("Vertical · Bordered · Small"),
		ui.WithDescriptionsLayout(ui.DescriptionsVertical),
		ui.WithDescriptionsBordered(),
		ui.WithDescriptionsSize(ui.DescriptionsSizeSmall),
		ui.WithDescriptionsColon(false),
		ui.WithDescriptionsItems(
			ui.DescriptionsItem{Label: "Product", Content: "Cloud Database"},
			ui.DescriptionsItem{Label: "Billing Mode", Content: "Prepaid"},
			ui.DescriptionsItem{Label: "Automatic Renewal", Content: "YES"},
			ui.DescriptionsItem{Label: "Status", Content: "Running"},
		))
	xui.ItemFill(vertBorder)

	xui.ItemFill(hint(v.Handle, "响应式列数 + medium 尺寸 + 冒号关闭: 容器宽 < 560 → 1 列 / < 900 → 2 列 / ≥ 900 → 3 列(拖窗口宽窄看换行)"))
	resp := ui.NewDescriptions(0, 0, 0, 0, v.Handle,
		ui.WithDescriptionsColumn(3),
		ui.WithDescriptionsSize(ui.DescriptionsSizeMedium),
		ui.WithDescriptionsColon(false),
		ui.WithDescriptionsResponsive(
			ui.DescriptionsBreakpoint{MinWidth: 0, Column: 1},
			ui.DescriptionsBreakpoint{MinWidth: 560, Column: 2},
			ui.DescriptionsBreakpoint{MinWidth: 900, Column: 3},
		),
		ui.WithDescriptionsItems(
			ui.DescriptionsItem{Label: "实例", Content: "web-01"},
			ui.DescriptionsItem{Label: "区域", Content: "华东 1"},
			ui.DescriptionsItem{Label: "规格", Content: "2 核 4 GB"},
			ui.DescriptionsItem{Label: "系统盘", Content: "40 GB"},
			ui.DescriptionsItem{Label: "公网 IP", Content: "47.100.x.x"},
			ui.DescriptionsItem{Label: "状态", Content: "运行中"},
		))
	xui.ItemFill(resp)

	xui.ItemFill(hint(v.Handle, "运行时修改: SetBordered / SetLayout / SetColumn / SetItem(实时重排高度)"))
	dyn := ui.NewDescriptions(0, 0, 0, 0, v.Handle,
		ui.WithDescriptionsTitle("动态更新"),
		ui.WithDescriptionsBordered(),
		ui.WithDescriptionsItems(
			ui.DescriptionsItem{Label: "状态", Content: "运行中"},
			ui.DescriptionsItem{Label: "实例", Content: "web-01"},
			ui.DescriptionsItem{Label: "区域", Content: "华东 1"},
			ui.DescriptionsItem{Label: "备注", Content: "点按钮切换边框 / 布局 / 列数 / 文案", Span: ui.DescriptionsSpanFilled},
		))
	xui.ItemFill(dyn)
	dynRow := xui.HStack(v.Handle, 32, 8)
	dynStatus := ui.NewLabel(0, 0, 0, 20, "", dynRow.Handle).SetMuted().SetFontSize(14)
	setDynStatus := func() {
		lay := "水平"
		if dyn.Layout() == ui.DescriptionsVertical {
			lay = "垂直"
		}
		brd := "无边框"
		if dyn.Bordered() {
			brd = "带边框"
		}
		dynStatus.SetText(lay + " · " + brd + " · " + fmt.Sprintf("%d 列", dyn.Column()))
		dynStatus.Redraw(false)
	}
	dynBorderBtn := ui.NewButton(0, 0, 0, 0, "切换边框", dynRow.Handle,
		ui.WithVariant(ui.ButtonOutline), ui.WithSize(ui.ButtonSizeSm))
	xui.ItemWidth(dynBorderBtn, 88)
	dynBorderBtn.AddEvent_BnClick(func(hEle int, pbHandled *bool) int {
		dyn.SetBordered(!dyn.Bordered())
		setDynStatus()
		return 0
	})
	dynLayoutBtn := ui.NewButton(0, 0, 0, 0, "切换布局", dynRow.Handle,
		ui.WithVariant(ui.ButtonOutline), ui.WithSize(ui.ButtonSizeSm))
	xui.ItemWidth(dynLayoutBtn, 88)
	dynLayoutBtn.AddEvent_BnClick(func(hEle int, pbHandled *bool) int {
		if dyn.Layout() == ui.DescriptionsVertical {
			dyn.SetLayout(ui.DescriptionsHorizontal)
		} else {
			dyn.SetLayout(ui.DescriptionsVertical)
		}
		setDynStatus()
		return 0
	})
	dynColBtn := ui.NewButton(0, 0, 0, 0, "切换列数", dynRow.Handle,
		ui.WithVariant(ui.ButtonOutline), ui.WithSize(ui.ButtonSizeSm))
	xui.ItemWidth(dynColBtn, 88)
	colNext := 3
	dynColBtn.AddEvent_BnClick(func(hEle int, pbHandled *bool) int {
		colNext--
		if colNext < 1 {
			colNext = 3
		}
		dyn.SetColumn(colNext)
		setDynStatus()
		return 0
	})
	dynTextBtn := ui.NewButton(0, 0, 0, 0, "改文案", dynRow.Handle,
		ui.WithVariant(ui.ButtonOutline), ui.WithSize(ui.ButtonSizeSm))
	xui.ItemWidth(dynTextBtn, 76)
	textRuns := 0
	dynTextBtn.AddEvent_BnClick(func(hEle int, pbHandled *bool) int {
		textRuns++
		vals := []string{"运行中", "已停止", "升级中"}
		dyn.SetItem(0, ui.DescriptionsItem{Label: "状态", Content: vals[textRuns%len(vals)]})
		return 0
	})
	setDynStatus()
}

// buildImageCard 演示 Image(图片): 尺寸 / 适配 / 加载占位 / 失败兜底 / 预览组 /
// 自定义预览图 / 预览选项 / 运行时换图。
func buildImageCard(parent int) {
	_, v := autoCard(parent, 12)
	xui.ItemFill(ui.NewCardTitle(0, 0, 0, "图片(Image)", v.Handle))
	xui.ItemFill(ui.NewCardDescription(0, 0, 0,
		"借鉴 Ant Design Image: 缩略图 + 适配 / 加载占位 / 失败兜底 / 点击预览(缩放·旋转·翻转·拖拽) / 多图组", v.Handle))
	bg := ui.WithImageBackdrop(func(t *xui.Theme) xui.Color { return t.Card })

	xui.ItemFill(hint(v.Handle, "基本尺寸: 只给宽 240 → 高按比例 / 只给高 110 → 宽按比例 / 圆角 8 / 悬停出现眼睛遮罩(点击预览)"))
	r1 := row(v.Handle, 0, 16)
	ui.NewImage(0, 0, 240, 0, r1.Handle,
		ui.WithImageData(demoImageSample(0)), ui.WithImageRadius(8), ui.WithImageAlt("蓝青渐变横图"))
	ui.NewImage(0, 0, 0, 110, r1.Handle,
		ui.WithImageData(demoImageSample(1)), ui.WithImageRadius(8), ui.WithImageAlt("竖图"))

	xui.ItemFill(hint(v.Handle, "适配方式(同一张宽图放进 150×110 框): Contain 留白 / Cover 裁切 / Fill 拉伸"))
	r2 := row(v.Handle, 0, 16)
	ui.NewImage(0, 0, 150, 110, r2.Handle, ui.WithImageData(demoImageSample(2)),
		ui.WithImageFit(ui.ImageFitContain), ui.WithImageRadius(6), bg, ui.WithImageAlt("Contain"))
	ui.NewImage(0, 0, 150, 110, r2.Handle, ui.WithImageData(demoImageSample(2)),
		ui.WithImageFit(ui.ImageFitCover), ui.WithImageRadius(6), bg, ui.WithImageAlt("Cover"))
	ui.NewImage(0, 0, 150, 110, r2.Handle, ui.WithImageData(demoImageSample(2)),
		ui.WithImageFit(ui.ImageFitFill), ui.WithImageRadius(6), bg, ui.WithImageAlt("Fill"))

	xui.ItemFill(hint(v.Handle, "加载占位: Spinner 旋转 / Progress 65%(SetLoading + SetProgress) / Skeleton 脉冲 / 失败兜底(alt)"))
	r3 := row(v.Handle, 0, 12)
	sp := ui.NewImage(0, 0, 160, 100, r3.Handle,
		ui.WithImagePlaceholder(ui.ImagePlaceholderSpinner), ui.WithImageRadius(6), bg)
	sp.SetLoading(true)
	pg := ui.NewImage(0, 0, 160, 100, r3.Handle,
		ui.WithImagePlaceholder(ui.ImagePlaceholderProgress), ui.WithImageRadius(6), bg)
	pg.SetLoading(true)
	pg.SetProgress(65)
	sk := ui.NewImage(0, 0, 160, 100, r3.Handle,
		ui.WithImagePlaceholder(ui.ImagePlaceholderSkeleton), ui.WithImageRadius(6), bg)
	sk.SetLoading(true)
	ui.NewImage(0, 0, 160, 100, r3.Handle,
		ui.WithImageSrc(`Z://missing//not-found.png`), ui.WithImageAlt("图片加载失败"), ui.WithImageRadius(6), bg)

	xui.ItemFill(hint(v.Handle, "预览组(点击任意一张): 左右切换 / ←→ / 左上计数 / 工具栏翻转·旋转·缩放·拖拽·双击; 右上角 × 或 ESC 关闭"))
	grp := ui.NewImageGroup(ui.WithImagePreviewMaskAlpha(0.78))
	r4 := row(v.Handle, 0, 16)
	for i := 0; i < 3; i++ {
		i := i
		ui.NewImage(0, 0, 160, 100, r4.Handle,
			ui.WithImageData(demoImageSample(i)),
			ui.WithImageFit(ui.ImageFitCover),
			ui.WithImageRadius(6), bg,
			ui.WithImageGroup(grp),
			ui.WithImageAlt(fmt.Sprintf("组图 %d", i+1)))
	}
	grpStatus := ui.NewLabel(0, 0, 0, 20, "组预览: 未打开", v.Handle).SetMuted().SetFontSize(14)
	xui.ItemFill(grpStatus)
	grp.OnOpenChange(func(open bool, current int) {
		if open {
			grpStatus.SetText(fmt.Sprintf("组预览已打开: 第 %d 张", current+1))
		} else {
			grpStatus.SetText("组预览已关闭")
		}
		grpStatus.Redraw(false)
	})
	grp.OnChange(func(cur, prev int) {
		grpStatus.SetText(fmt.Sprintf("切换到第 %d 张(上一张第 %d 张)", cur+1, prev+1))
		grpStatus.Redraw(false)
	})
	r5 := xui.HStack(v.Handle, 32, 8)
	openGrpBtn := ui.NewButton(0, 0, 0, 0, "程序打开第 2 张", r5.Handle,
		ui.WithVariant(ui.ButtonOutline), ui.WithSize(ui.ButtonSizeSm))
	xui.ItemWidth(openGrpBtn, 118)
	openGrpBtn.AddEvent_BnClick(func(hEle int, pbHandled *bool) int {
		grp.Preview(1)
		return 0
	})
	closeGrpBtn := ui.NewButton(0, 0, 0, 0, "关闭组预览", r5.Handle,
		ui.WithVariant(ui.ButtonOutline), ui.WithSize(ui.ButtonSizeSm))
	xui.ItemWidth(closeGrpBtn, 94)
	closeGrpBtn.AddEvent_BnClick(func(hEle int, pbHandled *bool) int {
		grp.Close()
		return 0
	})

	xui.ItemFill(hint(v.Handle, "单图预览选项: 最大 3× / 步长 0.25 / 点遮罩不关闭(只能 ESC 或 ×) / 自定义预览图"))
	r6 := row(v.Handle, 0, 16)
	ui.NewImage(0, 0, 150, 94, r6.Handle,
		ui.WithImageData(demoImageSample(2)), ui.WithImageFit(ui.ImageFitCover),
		ui.WithImageRadius(6), bg,
		ui.WithImagePreviewOptions(
			ui.WithImagePreviewMaxScale(3),
			ui.WithImagePreviewScaleStep(0.25),
			ui.WithImagePreviewMaskClosable(false),
			ui.WithImagePreviewMaskAlpha(0.9),
		),
		ui.WithImageAlt("单图选项"))
	ui.NewImage(0, 0, 150, 94, r6.Handle,
		ui.WithImageData(demoImageSample(0)), ui.WithImagePreviewData(demoImageSample(2)),
		ui.WithImageFit(ui.ImageFitCover), ui.WithImageRadius(6), bg,
		ui.WithImageAlt("自定义预览图"))

	xui.ItemFill(hint(v.Handle, "运行时换图 / 开关预览: SetImageData 按新图比例自动调高 / SetPreviewEnabled 同步手型光标"))
	r7 := row(v.Handle, 0, 12)
	dynImg := ui.NewImage(0, 0, 170, 0, r7.Handle,
		ui.WithImageData(demoImageSample(0)), ui.WithImageRadius(8), ui.WithImageAlt("运行时图片"))
	dynIdx := 0
	dynLabel := ui.NewLabel(0, 0, 0, 20, "当前: 横图", r7.Handle).SetMuted().SetFontSize(14)
	xui.ItemWidth(dynLabel, 120)
	dynSrcBtn := ui.NewButton(0, 0, 0, 0, "换图", r7.Handle,
		ui.WithVariant(ui.ButtonOutline), ui.WithSize(ui.ButtonSizeSm))
	xui.ItemWidth(dynSrcBtn, 64)
	dynSrcBtn.AddEvent_BnClick(func(hEle int, pbHandled *bool) int {
		dynIdx = (dynIdx + 1) % 3
		dynImg.SetImageData(demoImageSample(dynIdx))
		names := []string{"横图", "竖图", "宽图"}
		dynLabel.SetText("当前: " + names[dynIdx]).Redraw(false)
		return 0
	})
	dynPreviewBtn := ui.NewButton(0, 0, 0, 0, "关闭预览", r7.Handle,
		ui.WithVariant(ui.ButtonOutline), ui.WithSize(ui.ButtonSizeSm))
	xui.ItemWidth(dynPreviewBtn, 88)
	dynPreviewBtn.AddEvent_BnClick(func(hEle int, pbHandled *bool) int {
		on := !dynImg.PreviewEnabled()
		dynImg.SetPreviewEnabled(on)
		if on {
			dynPreviewBtn.SetText("关闭预览")
		} else {
			dynPreviewBtn.SetText("开启预览")
		}
		return 0
	})
}
