package main

import (
	"fmt"

	"github.com/twgh/xcgui/widget"
	"github.com/twgh/xui"
	ui "github.com/twgh/xui/components"
)

// ===== 页 12: 时间框(TimePicker: 基础 / 格式 / 禁用 / 页脚 / 预览 / 键盘 / 关闭动作) =====

func buildTimePickerPage(body *widget.LayoutEle) {
	// ---- 第一行: 基础 / 格式 / 步长 / 12 小时制 / 尺寸 / 禁用 | 禁用时间 / 清除 / 页脚 ----
	r1 := row(body.Handle, 0, gap)
	colL1 := xui.VStack(r1.Handle, 1, gap)
	colR1 := xui.VStack(r1.Handle, 1, gap)

	// ---- 左列 1: 基础 / 格式 / 步长 / 12 小时制 / 尺寸 / 禁用 ----
	_, v16 := autoCard(colL1.Handle, 10)
	xui.ItemFill(ui.NewCardTitle(0, 0, 0, "时间框: 基础 / 格式 / 步长 / 12 小时制", v16.Handle))
	xui.ItemFill(ui.NewCardDescription(0, 0, 0,
		"触发区自绘(outline 按钮), 弹层是自建阴影窗: 两列滚动列表(时 / 分); format 决定列(秒列 / 列显隐); 步长只列倍数; 12 小时制 = 12,01..11 + 上午 / 下午; 尺寸 default 32 / sm 28", v16.Handle))

	xui.ItemFill(hint(v16.Handle, "基础两列列表(时 / 分): 选择即生效"))
	// 直接挂在卡片内容区, 不再套 HStack: 隐藏页首次显示时, 嵌套水平容器的
	// 元素矩形会停在旧位置, 时间框的命中区与画面错位(需滚一下滚轮才恢复)。
	tp := ui.NewTimePicker(0, 0, 0, 0, v16.Handle, ui.WithTimePickerValue(9, 30))
	xui.ItemFill(tp)
	tpVal := ui.NewLabel(0, 0, 0, 0, "当前: "+tp.Text(), v16.Handle).SetMuted()
	xui.ItemFill(tpVal)
	tp.OnChange(func(h, m int) {
		tpVal.SetText("当前: " + tp.Text()).Redraw()
	})

	xui.ItemFill(hint(v16.Handle, "时:分:秒 + 分步长 15 + 秒步长 20(默认显示 09:30:00)"))
	tpSec := ui.NewTimePicker(0, 0, 0, 0, v16.Handle,
		ui.WithTimePickerValue(9, 30),
		ui.WithTimePickerFormat("15:04:05"),
		ui.WithTimePickerMinuteStep(15),
		ui.WithTimePickerSecondStep(20),
		ui.WithTimePickerClearable())
	xui.ItemFill(tpSec)
	tpSecVal := ui.NewLabel(0, 0, 0, 0, "当前: "+tpSec.Text(), v16.Handle).SetMuted()
	xui.ItemFill(tpSecVal)
	tpSec.OnChange(func(h, m int) {
		tpSecVal.SetText(fmt.Sprintf("当前: %s (Second=%d)", tpSec.Text(), tpSec.Second())).Redraw()
	})
	tpSec.OnClear(func() { tpSecVal.SetText("当前: 已清空").Redraw() })

	xui.ItemFill(hint(v16.Handle, "12 小时制(use12Hours): 小时列 12,01..11 + 上午 / 下午, 内部仍存 0-23"))
	tp12 := ui.NewTimePicker(0, 0, 0, 0, v16.Handle,
		ui.WithTimePickerValue(15, 4),
		ui.WithTimePicker12Hours())
	xui.ItemFill(tp12)
	tp12Val := ui.NewLabel(0, 0, 0, 0, "当前: "+tp12.Text(), v16.Handle).SetMuted()
	xui.ItemFill(tp12Val)
	tp12.OnChange(func(h, m int) {
		tp12Val.SetText(fmt.Sprintf("当前: %s (Hour=%d)", tp12.Text(), tp12.Hour())).Redraw()
	})

	xui.ItemFill(hint(v16.Handle, "sm 尺寸(28 高) / 整控件禁用"))
	tpSm := ui.NewTimePicker(0, 0, 0, 0, v16.Handle,
		ui.WithTimePickerSize(ui.SelectSizeSm),
		ui.WithTimePickerValue(8, 15))
	xui.ItemFill(tpSm)
	tpDis := ui.NewTimePicker(0, 0, 0, 0, v16.Handle,
		ui.WithTimePickerValue(18, 45),
		ui.WithTimePickerDisabled())
	xui.ItemFill(tpDis)

	// ---- 右列 1: 禁用时间 / 清除 / 页脚 ----
	_, v17 := autoCard(colR1.Handle, 10)
	xui.ItemFill(ui.NewCardTitle(0, 0, 0, "时间框: 禁用时间 / 清除 / 页脚", v17.Handle))
	xui.ItemFill(ui.NewCardDescription(0, 0, 0,
		"disabledTime 动态禁用(置灰不可选; hideDisabledOptions 直接移除); 触发区清除钮 ×; 页脚 = 自定义项 + 此刻 + 清空", v17.Handle))

	xui.ItemFill(hint(v17.Handle, "禁用 00-07 与 19-23 点、分钟 30 / 45(置灰不可选, 键盘跳过)"))
	tpDisable := ui.NewTimePicker(0, 0, 0, 0, v17.Handle,
		ui.WithTimePickerValue(9, 15),
		ui.WithTimePickerDisabledTime(func(h, m, s int) ([]int, []int, []int) {
			return []int{0, 1, 2, 3, 4, 5, 6, 7, 19, 20, 21, 22, 23}, []int{30, 45}, nil
		}))
	xui.ItemFill(tpDisable)
	tpDisableVal := ui.NewLabel(0, 0, 0, 0, "当前: "+tpDisable.Text(), v17.Handle).SetMuted()
	xui.ItemFill(tpDisableVal)
	tpDisable.OnChange(func(h, m int) {
		tpDisableVal.SetText("当前: " + tpDisable.Text()).Redraw()
	})

	xui.ItemFill(hint(v17.Handle, "hideDisabledOptions: 禁用项从列中移除, 只留可选值"))
	tpHide := ui.NewTimePicker(0, 0, 0, 0, v17.Handle,
		ui.WithTimePickerValue(9, 0),
		ui.WithTimePickerMinuteStep(15),
		ui.WithTimePickerDisabledTime(func(h, m, s int) ([]int, []int, []int) {
			return []int{0, 1, 2, 3, 4, 5, 6, 7, 19, 20, 21, 22, 23}, []int{45}, nil
		}),
		ui.WithTimePickerHideDisabledOptions())
	xui.ItemFill(tpHide)

	xui.ItemFill(hint(v17.Handle, "清除钮 ×: 有值且悬停 / 聚焦 / 弹层打开时显示, 点击清空不展开面板"))
	tpClear := ui.NewTimePicker(0, 0, 0, 0, v17.Handle,
		ui.WithTimePickerValue(9, 30))
	xui.ItemFill(tpClear)
	tpClearVal := ui.NewLabel(0, 0, 0, 0, "当前: "+tpClear.Text(), v17.Handle).SetMuted()
	xui.ItemFill(tpClearVal)
	tpClear.OnChange(func(h, m int) {
		tpClearVal.SetText("当前: " + tpClear.Text()).Redraw()
	})
	tpClear.OnClear(func() { tpClearVal.SetText("当前: 已清空(OnClear)").Redraw() })

	xui.ItemFill(hint(v17.Handle, "页脚: 自定义「重置」+「此刻」+ 旧 Clearable「清空」自动换行 / 弹层重算高度"))
	var tpFooter *ui.TimePicker
	tpFooterVal := ui.NewLabel(0, 0, 0, 0, "当前: 09:30", v17.Handle).SetMuted()
	tpFooter = ui.NewTimePicker(0, 0, 0, 0, v17.Handle,
		ui.WithTimePickerValue(9, 30),
		ui.WithTimePickerShowNow(),
		ui.WithTimePickerClearable(),
		ui.WithTimePickerFooter(ui.CalendarFooterItem{Text: "重置", OnClick: func() {
			tpFooter.SetTime(9, 30)
			tpFooterVal.SetText("当前: 重置为 09:30").Redraw()
		}}))
	xui.ItemFill(tpFooter)
	xui.ItemFill(tpFooterVal)
	tpFooter.OnChange(func(h, m int) {
		tpFooterVal.SetText("当前: " + tpFooter.Text()).Redraw()
	})
	tpFooter.OnClear(func() { tpFooterVal.SetText("当前: 已清空").Redraw() })

	// ---- 第二行: 预览 / 键盘 / 关闭动作 | 滚动即改变 / 默认打开值 ----
	r2 := row(body.Handle, 0, gap)
	colL2 := xui.VStack(r2.Handle, 1, gap)
	colR2 := xui.VStack(r2.Handle, 1, gap)

	// ---- 左列 1: 预览 / 键盘 / 关闭动作 ----
	_, v18 := autoCard(colL2.Handle, 10)
	xui.ItemFill(ui.NewCardTitle(0, 0, 0, "时间框: 预览 / 键盘 / 关闭动作", v18.Handle))
	xui.ItemFill(ui.NewCardDescription(0, 0, 0,
		"previewValue 悬停条目淡色预览; Enter / Space / ↓ 开层, ↑↓ 换项, ←→ / Tab 切列, Esc 关闭; 页脚关闭项 / 双击同一项 / Enter 关闭弹层(不提交)", v18.Handle))

	xui.ItemFill(hint(v18.Handle, "悬停预览: 悬停列条目触发区淡色显示候选时间, 移出恢复且不写值"))
	tpPreview := ui.NewTimePicker(0, 0, 0, 0, v18.Handle,
		ui.WithTimePickerValue(9, 30),
		ui.WithTimePickerPreview(true))
	xui.ItemFill(tpPreview)
	tpPreviewVal := ui.NewLabel(0, 0, 0, 0, "当前: "+tpPreview.Text(), v18.Handle).SetMuted()
	xui.ItemFill(tpPreviewVal)
	tpPreview.OnChange(func(h, m int) {
		tpPreviewVal.SetText("当前: " + tpPreview.Text()).Redraw()
	})

	xui.ItemFill(hint(v18.Handle, "键盘 / 焦点: Tab 聚焦后 Enter 开层, ↑↓ 换项, ←→ / Tab 切列, Enter 关闭弹层, Esc 关闭并归还焦点"))
	tpKey := ui.NewTimePicker(0, 0, 0, 0, v18.Handle,
		ui.WithTimePickerValue(9, 30))
	xui.ItemFill(tpKey)
	tpKeyVal := ui.NewLabel(0, 0, 0, 0, "状态: 未聚焦", v18.Handle).SetMuted()
	xui.ItemFill(tpKeyVal)
	tpKey.OnFocus(func() { tpKeyVal.SetText("状态: 聚焦").Redraw() })
	tpKey.OnBlur(func() { tpKeyVal.SetText("状态: 失焦").Redraw() })
	tpKey.OnOpenChange(func(open bool) {
		state := "关闭"
		if open {
			state = "打开"
		}
		tpKeyVal.SetText("状态: " + state + " · " + tpKey.Text()).Redraw()
	})
	tpKey.OnChange(func(h, m int) {
		tpKeyVal.SetText(fmt.Sprintf("状态: 弹层打开 · %s (Hour=%d)", tpKey.Text(), tpKey.Hour())).Redraw()
	})

	xui.ItemFill(hint(v18.Handle, "页脚关闭按钮(closeButton): 点「关闭」/ 双击同一项 / Enter 关闭弹层(选值已即时生效, 按钮只关层不提交)"))
	tpClose := ui.NewTimePicker(0, 0, 0, 0, v18.Handle,
		ui.WithTimePickerValue(9, 30),
		ui.WithTimePickerCloseButton())
	xui.ItemFill(tpClose)
	tpCloseVal := ui.NewLabel(0, 0, 0, 0, "当前: "+tpClose.Text(), v18.Handle).SetMuted()
	xui.ItemFill(tpCloseVal)
	tpClose.OnChange(func(h, m int) {
		tpCloseVal.SetText("当前: " + tpClose.Text()).Redraw()
	})
	tpClose.OnOpenChange(func(open bool) {
		state := "关闭"
		if open {
			state = "打开"
		}
		tpCloseVal.SetText("当前: " + tpClose.Text() + " · " + state).Redraw()
	})

	// ---- 右列 1: 滚动即改变 / 默认打开值 ----
	_, v19 := autoCard(colR2.Handle, 10)
	xui.ItemFill(ui.NewCardTitle(0, 0, 0, "时间框: 滚动即改变 / 默认打开值", v19.Handle))
	xui.ItemFill(ui.NewCardDescription(0, 0, 0,
		"changeOnScroll 滚动落稳写值并保持弹层打开; defaultOpenValue 空态默认打开位置; side=top 顶部展开", v19.Handle))

	xui.ItemFill(hint(v19.Handle, "滚动即改变(changeOnScroll): 滚轮滚动列, 落稳后取视口首项(顶部第一行)写值并回调; 默认原生每格 3 行, 加 WithTimePickerWheelOneRow() 可逐行"))
	tpScroll := ui.NewTimePicker(0, 0, 0, 0, v19.Handle,
		ui.WithTimePickerValue(9, 30),
		ui.WithTimePickerChangeOnScroll())
	xui.ItemFill(tpScroll)
	tpScrollVal := ui.NewLabel(0, 0, 0, 0, "当前: "+tpScroll.Text(), v19.Handle).SetMuted()
	xui.ItemFill(tpScrollVal)
	tpScroll.OnChange(func(h, m int) {
		tpScrollVal.SetText("当前: " + tpScroll.Text()).Redraw()
	})

	xui.ItemFill(hint(v19.Handle, "默认打开值(defaultOpenValue) + 顶部展开(side=top): 空态打开定位 08:00"))
	tpOpen := ui.NewTimePicker(0, 0, 0, 0, v19.Handle,
		ui.WithTimePickerOpenValue(8, 0, 0),
		ui.WithTimePickerSide(ui.PopoverSideTop),
		ui.WithTimePickerPlaceholder("空态定位 08:00"))
	tpOpen.SetEmpty()
	xui.ItemFill(tpOpen)
	tpOpenVal := ui.NewLabel(0, 0, 0, 0, "当前: (空)", v19.Handle).SetMuted()
	xui.ItemFill(tpOpenVal)
	tpOpen.OnChange(func(h, m int) {
		tpOpenVal.SetText("当前: " + tpOpen.Text()).Redraw()
	})

	// ---- 第三行: 可输入形态 / 范围时间 ----
	r3 := row(body.Handle, 0, gap)
	colL3 := xui.VStack(r3.Handle, 1, gap)
	colR3 := xui.VStack(r3.Handle, 1, gap)

	// ---- 左列: 可输入形态 ----
	_, v20 := autoCard(colL3.Handle, 10)
	xui.ItemFill(ui.NewCardTitle(0, 0, 0, "时间框: 可输入形态", v20.Handle))
	xui.ItemFill(ui.NewCardDescription(0, 0, 0,
		"InputGroup 形态: 文字区是原生 Edit, 按 format 布局解析; 构成合法时间即回写并回调 OnChange; Enter / 失焦收尾, 解析失败恢复当前值; 清空文字走 SetEmpty + OnClear; 右侧时钟图标打开弹层", v20.Handle))

	xui.ItemFill(hint(v20.Handle, "可输入 + 默认布局 HH:mm: 键入 09:30 / 9:30 即回写; 清空文字失焦 → SetEmpty + OnClear"))
	tpEdit := ui.NewTimePicker(0, 0, 0, 0, v20.Handle,
		ui.WithTimePickerEditable(),
		ui.WithTimePickerValue(9, 30),
		ui.WithTimePickerPlaceholder("09:30"))
	xui.ItemFill(tpEdit)
	tpEditVal := ui.NewLabel(0, 0, 0, 0, "输入值: "+tpEdit.Text(), v20.Handle).SetMuted()
	xui.ItemFill(tpEditVal)
	tpEdit.OnChange(func(h, m int) {
		tpEditVal.SetText("输入值: " + tpEdit.Text()).Redraw()
	})
	tpEdit.OnClear(func() { tpEditVal.SetText("输入值: 已清空(OnClear)").Redraw() })

	xui.ItemFill(hint(v20.Handle, "12 小时制 + 多布局解析(\"PM 03:04\", \"03:04 pm\"): 键入「下午 03:04」或「3:04 PM」"))
	tpEdit12 := ui.NewTimePicker(0, 0, 0, 0, v20.Handle,
		ui.WithTimePickerEditable(),
		ui.WithTimePicker12Hours(),
		ui.WithTimePickerFormat("PM 03:04", "03:04 pm"),
		ui.WithTimePickerValue(15, 4),
		ui.WithTimePickerPlaceholder("下午 03:04"))
	xui.ItemFill(tpEdit12)
	tpEdit12Val := ui.NewLabel(0, 0, 0, 0, "输入值: "+tpEdit12.Text(), v20.Handle).SetMuted()
	xui.ItemFill(tpEdit12Val)
	tpEdit12.OnChange(func(h, m int) {
		tpEdit12Val.SetText(fmt.Sprintf("输入值: %s (Hour=%d)", tpEdit12.Text(), tpEdit12.Hour())).Redraw()
	})

	xui.ItemFill(hint(v20.Handle, "可输入 + 秒列(15:04:05) + sm(28 高): 键入 09:30:45 回写 Second"))
	tpEditSec := ui.NewTimePicker(0, 0, 0, 0, v20.Handle,
		ui.WithTimePickerEditable(),
		ui.WithTimePickerSize(ui.SelectSizeSm),
		ui.WithTimePickerFormat("15:04:05"),
		ui.WithTimePickerValue(9, 30),
		ui.WithTimePickerPlaceholder("09:30:45"))
	xui.ItemFill(tpEditSec)
	tpEditSecVal := ui.NewLabel(0, 0, 0, 0, "输入值: "+tpEditSec.Text(), v20.Handle).SetMuted()
	xui.ItemFill(tpEditSecVal)
	tpEditSec.OnChange(func(h, m int) {
		tpEditSecVal.SetText(fmt.Sprintf("输入值: %s (Second=%d)", tpEditSec.Text(), tpEditSec.Second())).Redraw()
	})

	// ---- 右列: 范围时间 ----
	_, v21 := autoCard(colR3.Handle, 10)
	xui.ItemFill(ui.NewCardTitle(0, 0, 0, "时间框: 范围时间", v21.Handle))
	xui.ItemFill(ui.NewCardDescription(0, 0, 0,
		"单触发区分段显示「起点 - 终点」, 弹层左右两组列(起点 | 终点)点选即时生效; order 默认 true 自动交换, false 不交换并夹取; 分端禁用; OnRangeChange / OnCalendarChange(带端别)", v21.Handle))

	xui.ItemFill(hint(v21.Handle, "范围 09:00 - 18:00: 点左组改起点、右组改终点; 起点超过终点时自动交换(order=true)"))
	var tpRange *ui.TimePicker
	var tpRangeVal *ui.Label
	tpRange = ui.NewTimePicker(0, 0, 0, 0, v21.Handle,
		ui.WithTimePickerRangeValue(9, 0, 18, 0),
		ui.WithTimePickerShowNow(),
		ui.WithTimePickerFooter(ui.CalendarFooterItem{Text: "重置", OnClick: func() {
			tpRange.SetRange(9, 0, 18, 0)
			tpRangeVal.SetText("范围: " + tpRange.Text()).Redraw()
		}}))
	xui.ItemFill(tpRange)
	tpRangeVal = ui.NewLabel(0, 0, 0, 0, "范围: "+tpRange.Text(), v21.Handle).SetMuted()
	xui.ItemFill(tpRangeVal)
	rangeEnd := -1
	refreshRange := func() {
		line := "范围: " + tpRange.Text()
		if rangeEnd >= 0 {
			line += fmt.Sprintf(" · 上次改动端: %d", rangeEnd)
		}
		tpRangeVal.SetText(line).Redraw()
	}
	tpRange.OnRangeChange(func(fh, fm, th, tm int) {
		refreshRange()
	})
	tpRange.OnCalendarChange(func(fh, fm, th, tm int, end int) {
		rangeEnd = end
		refreshRange()
	})
	tpRange.OnClear(func() {
		rangeEnd = -1
		refreshRange()
	})

	xui.ItemFill(hint(v21.Handle, "order=false(不交换, 改动的端夹到另一端) + 分端禁用(起点禁 00-07 点, 终点禁分钟 45)"))
	tpRangeClamp := ui.NewTimePicker(0, 0, 0, 0, v21.Handle,
		ui.WithTimePickerRangeValue(9, 30, 18, 0),
		ui.WithTimePickerRangeOrder(false),
		ui.WithTimePickerRangeDisabledTime(func(end, h, m, s int) ([]int, []int, []int) {
			if end == 0 {
				return []int{0, 1, 2, 3, 4, 5, 6, 7}, nil, nil
			}
			return nil, []int{45}, nil
		}))
	xui.ItemFill(tpRangeClamp)
	tpRangeClampVal := ui.NewLabel(0, 0, 0, 0, "范围: "+tpRangeClamp.Text(), v21.Handle).SetMuted()
	xui.ItemFill(tpRangeClampVal)
	tpRangeClamp.OnRangeChange(func(fh, fm, th, tm int) {
		tpRangeClampVal.SetText("范围: " + tpRangeClamp.Text()).Redraw()
	})

	xui.ItemFill(hint(v21.Handle, "空态占位词 + 秒列(15:04:05) + 默认打开值 09:30:00 + 悬停预览"))
	tpRangeSec := ui.NewTimePicker(0, 0, 0, 0, v21.Handle,
		ui.WithTimePickerRange(),
		ui.WithTimePickerOpenValue(9, 30, 0),
		ui.WithTimePickerFormat("15:04:05"),
		ui.WithTimePickerPreview(true))
	xui.ItemFill(tpRangeSec)
	tpRangeSecVal := ui.NewLabel(0, 0, 0, 0, "范围: (空态显示占位词)", v21.Handle).SetMuted()
	xui.ItemFill(tpRangeSecVal)
	tpRangeSec.OnRangeChange(func(fh, fm, th, tm int) {
		fs, ts := tpRangeSec.RangeSeconds()
		tpRangeSecVal.SetText(fmt.Sprintf("范围: %s (秒 %d / %d)", tpRangeSec.Text(), fs, ts)).Redraw()
	})
}
