package main

import (
	"fmt"
	"time"

	"github.com/twgh/xcgui/widget"
	"github.com/twgh/xui"
	ui "github.com/twgh/xui/components"
)

// ===== 页 8: 表单4(日期与时间 / 月历 / 范围与预设) =====

func buildForm4Page(body *widget.LayoutEle) {
	r := row(body.Handle, 0, gap)
	colL := xui.VStack(r.Handle, 1, gap)
	colR := xui.VStack(r.Handle, 1, gap)

	// ---- 左列 1: 日期与时间 ----
	_, v5 := autoCard(colL.Handle, 10)
	xui.ItemFill(ui.NewCardTitle(0, 0, 0, "日期与时间", v5.Handle))
	xui.ItemFill(ui.NewCardDescription(0, 0, 0, "触发区自绘(outline 按钮), 弹层是自建阴影窗: 月历全自绘, 时间框两列滚动列表", v5.Handle))

	xui.ItemFill(hint(v5.Handle, "日期框(点击弹出月历卡片)"))
	dp := ui.NewDatePicker(0, 0, 0, 0, v5.Handle, ui.WithDatePickerPlaceholder("选择日期"), ui.WithDatePickerCellSize(36))
	xui.ItemFill(dp)
	dpVal := ui.NewLabel(0, 0, 0, 0, "", v5.Handle).SetMuted()
	dpVal.SetText("未选择")
	xui.ItemFill(dpVal)
	dp.OnChange(func(t time.Time) {
		dpVal.SetText("选择: " + t.Format("2006年1月2日")).Redraw()
	})

	xui.ItemFill(hint(v5.Handle, "时间框(两列列表: 时 / 分)"))
	// 直接挂在卡片内容区, 不再套 HStack: 隐藏页首次显示时, 嵌套水平容器的
	// 元素矩形会停在旧位置, 时间框的命中区与画面错位(需滚一下滚轮才恢复)。
	tp := ui.NewTimePicker(0, 0, 0, 0, v5.Handle, ui.WithTimePickerValue(9, 30))
	xui.ItemFill(tp)
	xui.ItemFill(ui.NewLabel(0, 0, 0, 0, "时间框为两列滚动列表, 选择即生效", v5.Handle).SetMuted())

	// ---- 右列 1: 月历卡片 ----
	_, v6 := autoCard(colR.Handle, 10)
	xui.ItemFill(ui.NewCardTitle(0, 0, 0, "月历卡片", v6.Handle))
	xui.ItemFill(ui.NewCardDescription(0, 0, 0,
		"标题年月可下拉切换; 周末禁用(灰显不可点); 页脚 = 内置「今天」+ 自定义「清除」", v6.Handle))
	// 配了格子尺寸就是"定宽模式": 日历按格子 36 算出的自然尺寸摆着, 卡片再宽也不会
	// 横向拉伸(多出来的宽度是卡片自己的留白); 不配则按元素宽度等比缩放(格子/字号一起长)。
	var cal *ui.Calendar
	cal = ui.NewCalendar(0, 0, 0, 0, v6.Handle,
		ui.WithCalendarCellSize(36),
		ui.WithCalendarSelected(time.Now()),
		ui.WithCalendarDisabled(ui.CalendarDisableWeekend),
		ui.WithCalendarFooterToday(),
		ui.WithCalendarFooter(ui.CalendarFooterItem{Text: "清除", OnClick: func() {
			cal.SetSelected(time.Time{})
		}}))
	cal.OnSelect(func(t time.Time) { tip.Bind(cal.Handle, t.Format("2006年1月2日")) })

	// ---- 第二行: 月历 / 日期框的 shadcn 文档能力 ----
	r2 := row(body.Handle, 0, gap)
	colL2 := xui.VStack(r2.Handle, 1, gap)
	colR2 := xui.VStack(r2.Handle, 1, gap)

	// ---- 左列 1: 日期范围框 ----
	_, v7 := autoCard(colL2.Handle, 10)
	xui.ItemFill(ui.NewCardTitle(0, 0, 0, "日期范围框", v7.Handle))
	xui.ItemFill(ui.NewCardDescription(0, 0, 0,
		"两次点击落区间; 弹层并排两个月份 + 预设按钮; 起点未落终点时保持打开", v7.Handle))
	xui.ItemFill(hint(v7.Handle, "范围选择(预设: 今天 / 未来 7 天 / 未来 30 天)"))
	now := time.Now()
	rf := time.Date(now.Year(), time.January, 20, 0, 0, 0, 0, time.Local)
	rt := rf.AddDate(0, 0, 20)
	dr := ui.NewDatePicker(0, 0, 0, 0, v7.Handle,
		ui.WithDatePickerRangeValue(rf, rt), ui.WithDatePickerCellSize(36),
		ui.WithDatePickerYearRange(2000, now.Year()+1),
		ui.WithDatePickerPresets(
			ui.CalPreset("今天", 0, 0),
			ui.CalPreset("未来 7 天", 0, 7),
			ui.CalPreset("未来 30 天", 0, 30)))
	xui.ItemFill(dr)
	drVal := ui.NewLabel(0, 0, 0, 0, "范围: "+dr.Text(), v7.Handle).SetMuted()
	xui.ItemFill(drVal)
	dr.OnRangeChange(func(from, to time.Time) {
		if to.IsZero() {
			drVal.SetText("起点: " + from.Format("2006年1月2日") + " · 再选终点").Redraw()
			return
		}
		drVal.SetText("范围: " + from.Format("2006年1月2日") + " - " + to.Format("2006年1月2日")).Redraw()
	})

	// ---- 左列 2: 可输入日期框 ----
	_, v8 := autoCard(colL2.Handle, 10)
	xui.ItemFill(ui.NewCardTitle(0, 0, 0, "可输入日期框", v8.Handle))
	xui.ItemFill(ui.NewCardDescription(0, 0, 0,
		"InputGroup 形态: 键入 2026-10-22 / 2026年10月22日 / 明天 / 3天后, 构成合法日期即回写; 右侧日历图标打开弹层", v8.Handle))
	xui.ItemFill(hint(v8.Handle, "出生日期(年份范围 1900 - 今天, 弹层带年月下拉)"))
	dp2 := ui.NewDatePicker(0, 0, 0, 0, v8.Handle,
		ui.WithDatePickerEditable(), ui.WithDatePickerCellSize(36),
		ui.WithDatePickerYearRange(1900, now.Year()),
		ui.WithDatePickerPlaceholder("1990-01-01 或 明天"),
		ui.WithDatePickerValue(time.Date(1990, time.January, 1, 0, 0, 0, 0, time.Local)))
	xui.ItemFill(dp2)
	dp2Val := ui.NewLabel(0, 0, 0, 0, "输入值: "+dp2.Text(), v8.Handle).SetMuted()
	xui.ItemFill(dp2Val)
	dp2.OnChange(func(t time.Time) {
		if t.IsZero() {
			dp2Val.SetText("输入值: (空)").Redraw()
			return
		}
		dp2Val.SetText("输入值: " + t.Format("2006年1月2日")).Redraw()
	})

	// ---- 右列 1: 范围月历(宽度跟随列, 高度按宽度自动配平) ----
	_, v9 := autoCard(colR2.Handle, 10)
	xui.ItemFill(ui.NewCardTitle(0, 0, 0, "范围月历", v9.Handle))
	xui.ItemFill(ui.NewCardDescription(0, 0, 0,
		"两个并排月份 + 范围选择; 今天之后的日期禁用(CalendarDisableAfter)", v9.Handle))
	calRange := ui.NewCalendar(0, 0, 0, 0, v9.Handle,
		ui.WithCalendarMonths(2),
		ui.WithCalendarRange(),
		ui.WithCalendarSelectedRange(rf, rt),
		ui.WithCalendarDisabled(ui.CalendarDisableAfter(now)))
	xui.ItemFill(calRange)
	rangeInfo := ui.NewLabel(0, 0, 0, 0, "范围: "+dateRangeText(rf, rt), v9.Handle).SetMuted()
	xui.ItemFill(rangeInfo)
	calRange.OnRangeSelect(func(from, to time.Time) {
		rangeInfo.SetText("范围: " + dateRangeText(from, to)).Redraw()
	})

	// ---- 右列 2: 周数 / 预订日期 / 预设 ----
	_, v10 := autoCard(colR2.Handle, 10)
	xui.ItemFill(ui.NewCardTitle(0, 0, 0, "周数与预订日期", v10.Handle))
	xui.ItemFill(ui.NewCardDescription(0, 0, 0,
		"ISO 周数列(周一开头); 预订日期删除线 + 禁用不可点; 页脚预设按钮", v10.Handle))
	booked := make([]time.Time, 0, 5)
	for i := 0; i < 5; i++ {
		booked = append(booked, now.AddDate(0, 0, 3+i))
	}
	calWeek := ui.NewCalendar(0, 0, 0, 0, v10.Handle,
		ui.WithCalendarCellSize(36),
		ui.WithCalendarWeekNumbers(),
		ui.WithCalendarSelected(now),
		ui.WithCalendarDisabled(ui.CalendarDisableDates(booked...)),
		ui.WithCalendarStrike(ui.CalendarStrikeDates(booked...)),
		ui.WithCalendarPresets(
			ui.CalPreset("今天", 0, 0),
			ui.CalPreset("明天", 1, 0),
			ui.CalPreset("一周后", 7, 0)))
	// 和「月历卡片」同一个口径: 配了格子尺寸就按自然尺寸摆着(不铺满卡片), 卡片变宽也
	// 不会把日历横向拉伸。宽度用 NaturalWidth() 显式钉住 —— 包级的 CalWidthForWeekNumbers
	// 不知道这张卡配了多大的格子, 会把日历压回 28。
	xui.ItemWidth(calWeek, calWeek.NaturalWidth())

	// ---- 右列 3: base-nova 形态(纯文字标题 + 隐藏越界日期) ----
	_, v11 := autoCard(colR2.Handle, 10)
	xui.ItemFill(ui.NewCardTitle(0, 0, 0, "纯文字标题月历", v11.Handle))
	xui.ItemFill(ui.NewCardDescription(0, 0, 0,
		"标题只显示年月(无下拉); 本月之外的日期留空、不可点、无悬停", v11.Handle))
	calPlain := ui.NewCalendar(0, 0, 0, 0, v11.Handle,
		ui.WithCalendarCellSize(36),
		ui.WithCalendarCaptionLabel(),
		ui.WithCalendarHideOutsideDays(),
		ui.WithCalendarSelected(now))
	xui.ItemWidth(calPlain, calPlain.NaturalWidth())

	// ---- 第三行: 粒度 / 格式 / 边界 / 尺寸 / 页脚 / 定位 ----
	r3 := row(body.Handle, 0, gap)
	colL3 := xui.VStack(r3.Handle, 1, gap)
	colR3 := xui.VStack(r3.Handle, 1, gap)

	// ---- 左列: 粒度与格式 ----
	_, v12 := autoCard(colL3.Handle, 10)
	xui.ItemFill(ui.NewCardTitle(0, 0, 0, "粒度与格式", v12.Handle))
	xui.ItemFill(ui.NewCardDescription(0, 0, 0,
		"picker: 月 / 年 / 季度 / 周(整行选周一); 网格默认不高亮当前月; 自定义格式与范围分隔符", v12.Handle))
	xui.ItemFill(hint(v12.Handle, "月份选择(picker=month, 默认显示 2026年10月)"))
	dpMonth := ui.NewDatePicker(0, 0, 0, 0, v12.Handle,
		ui.WithDatePickerType(ui.DatePickerMonth), ui.WithDatePickerValue(now),
		ui.WithDatePickerPlaceholder("选择月份"))
	xui.ItemFill(dpMonth)
	dpMonthVal := ui.NewLabel(0, 0, 0, 0, "月份: "+dpMonth.Text(), v12.Handle).SetMuted()
	xui.ItemFill(dpMonthVal)
	dpMonth.OnChange(func(t time.Time) {
		if t.IsZero() {
			dpMonthVal.SetText("月份: (空)").Redraw()
			return
		}
		dpMonthVal.SetText("月份: " + t.Format("2006年1月")).Redraw()
	})

	xui.ItemFill(hint(v12.Handle, "年份选择(picker=year) 与季度选择(picker=quarter)"))
	dpYear := ui.NewDatePicker(0, 0, 0, 0, v12.Handle,
		ui.WithDatePickerType(ui.DatePickerYear), ui.WithDatePickerValue(now),
		ui.WithDatePickerPlaceholder("选择年份"))
	xui.ItemFill(dpYear)
	dpQuarter := ui.NewDatePicker(0, 0, 0, 0, v12.Handle,
		ui.WithDatePickerType(ui.DatePickerQuarter), ui.WithDatePickerValue(now),
		ui.WithDatePickerPlaceholder("选择季度"))
	xui.ItemFill(dpQuarter)

	xui.ItemFill(hint(v12.Handle, "周选择(picker=week, 整周可选, 带 ISO 周数列)"))
	dpWeek := ui.NewDatePicker(0, 0, 0, 0, v12.Handle,
		ui.WithDatePickerType(ui.DatePickerWeek), ui.WithDatePickerValue(now),
		ui.WithDatePickerPlaceholder("选择周"))
	xui.ItemFill(dpWeek)
	dpWeekVal := ui.NewLabel(0, 0, 0, 0, "周: "+dpWeek.Text(), v12.Handle).SetMuted()
	xui.ItemFill(dpWeekVal)
	dpWeek.OnChange(func(t time.Time) {
		if t.IsZero() {
			dpWeekVal.SetText("周: (空)").Redraw()
			return
		}
		y, w := t.ISOWeek()
		dpWeekVal.SetText(fmt.Sprintf("周: %d年第%d周(%s)", y, w, t.Format("2006-01-02"))).Redraw()
	})

	xui.ItemFill(hint(v12.Handle, "自定义格式与分隔符: 2006/01/02 ~ 2006/02/01; 预设支持具体日期 / 函数值"))
	dpFmt := ui.NewDatePicker(0, 0, 0, 0, v12.Handle,
		ui.WithDatePickerRangeValue(rf, rt),
		ui.WithDatePickerFormat("2006/01/02"),
		ui.WithDatePickerSeparator(" ~ "),
		ui.WithDatePickerPresets(
			ui.CalendarPreset{Label: "具体区间", At: rf, AtTo: rt},
			ui.CalendarPreset{Label: "动态一周", Fn: func() (time.Time, time.Time) {
				d := time.Now()
				return d, d.AddDate(0, 0, 6)
			}}))
	xui.ItemFill(dpFmt)
	dpFmtVal := ui.NewLabel(0, 0, 0, 0, "当前: "+dpFmt.Text(), v12.Handle).SetMuted()
	xui.ItemFill(dpFmtVal)
	refreshFmtVal := func() {
		txt := dpFmt.Text()
		if txt == "" {
			txt = "(空)"
		}
		dpFmtVal.SetText("当前: " + txt).Redraw()
	}
	dpFmt.OnRangeChange(func(from, to time.Time) { refreshFmtVal() })
	dpFmt.OnChange(func(time.Time) { refreshFmtVal() })
	dpFmt.OnClear(func() { refreshFmtVal() })

	xui.ItemFill(hint(v12.Handle, "月份范围(单网格两次点击, 默认不高亮当前月) + OnPanelChange 翻年回调; WithDatePickerTodayHighlight(true/false) 可开关高亮"))
	mrFrom := time.Date(now.Year(), time.March, 1, 0, 0, 0, 0, time.Local)
	mrTo := time.Date(now.Year(), time.September, 1, 0, 0, 0, 0, time.Local)
	dpMR := ui.NewDatePicker(0, 0, 0, 0, v12.Handle,
		ui.WithDatePickerType(ui.DatePickerMonth),
		ui.WithDatePickerRangeValue(mrFrom, mrTo),
		ui.WithDatePickerPlaceholder("选择月份区间"))
	xui.ItemFill(dpMR)
	dpMRVal := ui.NewLabel(0, 0, 0, 0, "区间: "+dpMR.Text(), v12.Handle).SetMuted()
	xui.ItemFill(dpMRVal)
	refreshMR := func(panel string) {
		txt := dpMR.Text()
		if txt == "" {
			txt = "(空)"
		}
		line := "区间: " + txt
		if panel != "" {
			line += " · 面板: " + panel
		}
		dpMRVal.SetText(line).Redraw()
	}
	dpMR.OnRangeChange(func(from, to time.Time) { refreshMR("") })
	dpMR.OnChange(func(time.Time) { refreshMR("") })
	dpMR.OnClear(func() { refreshMR("") })
	dpMR.OnPanelChange(func(month time.Time, t ui.DatePickerType) {
		refreshMR(month.Format("2006年"))
	})

	// ---- 右列: 边界 / 尺寸 / 页脚 / 定位 ----
	_, v13 := autoCard(colR3.Handle, 10)
	xui.ItemFill(ui.NewCardTitle(0, 0, 0, "边界 / 尺寸 / 页脚 / 定位", v13.Handle))
	xui.ItemFill(ui.NewCardDescription(0, 0, 0,
		"minDate/maxDate 夹取选日与翻页; sm 28 高; 整控件禁用; 页脚透传; 弹层上翻居中", v13.Handle))
	minD := time.Date(now.Year(), now.Month(), 10, 0, 0, 0, 0, time.Local)
	maxD := minD.AddDate(0, 1, 5)
	xui.ItemFill(hint(v13.Handle, "限定范围(min 10 号 / max 下月 15 号) + 预设 + 页脚项"))
	var dpBound *ui.DatePicker
	var dpBoundVal *ui.Label
	dpBound = ui.NewDatePicker(0, 0, 0, 0, v13.Handle,
		ui.WithDatePickerMinDate(minD),
		ui.WithDatePickerMaxDate(maxD),
		ui.WithDatePickerPresets(
			ui.CalPreset("今天", 0, 0),
			ui.CalendarPreset{Label: "限定起点", At: minD}),
		ui.WithDatePickerFooter(
			ui.CalendarFooterItem{Text: "范围: 本月 10 号 - 下月 15 号"},
			ui.CalendarFooterItem{Text: "点我设为本月 10 号", OnClick: func() {
				dpBound.SetValue(minD)
				dpBoundVal.SetText("当前: " + dpBound.Text()).Redraw()
			}}))
	xui.ItemFill(dpBound)
	dpBoundVal = ui.NewLabel(0, 0, 0, 0, "当前: "+dpBound.Text(), v13.Handle).SetMuted()
	xui.ItemFill(dpBoundVal)
	dpBound.OnChange(func(t time.Time) {
		if t.IsZero() {
			dpBoundVal.SetText("当前: (空)").Redraw()
			return
		}
		dpBoundVal.SetText("当前: " + t.Format("2006年1月2日")).Redraw()
	})

	xui.ItemFill(hint(v13.Handle, "sm 尺寸(28 高) 与整控件禁用"))
	dpSm := ui.NewDatePicker(0, 0, 0, 0, v13.Handle,
		ui.WithDatePickerSize(ui.SelectSizeSm), ui.WithDatePickerValue(now),
		ui.WithDatePickerPlaceholder("小尺寸日期框"))
	xui.ItemFill(dpSm)
	dpDis := ui.NewDatePicker(0, 0, 0, 0, v13.Handle,
		ui.WithDatePickerDisabled(), ui.WithDatePickerValue(now))
	xui.ItemFill(dpDis)

	xui.ItemFill(hint(v13.Handle, "可输入形态 + 自定义解析布局(02/01/2006) + sm"))
	dpEdit := ui.NewDatePicker(0, 0, 0, 0, v13.Handle,
		ui.WithDatePickerEditable(), ui.WithDatePickerSize(ui.SelectSizeSm),
		ui.WithDatePickerFormat("02/01/2006"),
		ui.WithDatePickerPlaceholder("22/10/2026"),
		ui.WithDatePickerValue(now))
	xui.ItemFill(dpEdit)

	xui.ItemFill(hint(v13.Handle, "弹层向上居中(side=top / align=center)"))
	dpTop := ui.NewDatePicker(0, 0, 0, 0, v13.Handle,
		ui.WithDatePickerSide(ui.PopoverSideTop),
		ui.WithDatePickerAlign(ui.PopoverAlignCenter),
		ui.WithDatePickerPlaceholder("向上弹出"))
	xui.ItemFill(dpTop)

	xui.ItemFill(hint(v13.Handle, "默认面板日期(defaultMonth): 每次打开回到 2025 年 6 月"))
	dpDefaultMonth := ui.NewDatePicker(0, 0, 0, 0, v13.Handle,
		ui.WithDatePickerDefaultMonth(time.Date(2025, time.June, 1, 0, 0, 0, 0, time.Local)),
		ui.WithDatePickerPlaceholder("打开看 2025年6月"))
	xui.ItemFill(dpDefaultMonth)

	// ---- 第四行: 范围空端 / 端点锁定 / 悬停预览 / 周数列 ----
	r4 := row(body.Handle, 0, gap)
	colL4 := xui.VStack(r4.Handle, 1, gap)
	colR4 := xui.VStack(r4.Handle, 1, gap)

	// ---- 左列: 范围空端 / 端点锁定 / 端点回调 ----
	_, v14 := autoCard(colL4.Handle, 10)
	xui.ItemFill(ui.NewCardTitle(0, 0, 0, "范围空端 / 端点锁定", v14.Handle))
	xui.ItemFill(ui.NewCardDescription(0, 0, 0,
		"allowEmpty: 悬停触发区在各端文字后显示小 ×, 点击只清该端; disabled: 锁定一端只改另一端; OnCalendarChange 带改动的端别", v14.Handle))

	xui.ItemFill(hint(v14.Handle, "两端可留空(allowEmpty: [true, true]): 悬停触发区点单端 × 分别清空起点 / 终点"))
	dpEmpty := ui.NewDatePicker(0, 0, 0, 0, v14.Handle,
		ui.WithDatePickerRangeValue(rf, rt),
		ui.WithDatePickerRangeEmpty(true, true),
		ui.WithDatePickerPlaceholder("选择日期区间"))
	xui.ItemFill(dpEmpty)
	endTxt := func(t time.Time) string {
		if t.IsZero() {
			return "(空)"
		}
		return t.Format("2006年1月2日")
	}
	dpEmptyVal := ui.NewLabel(0, 0, 0, 0, "起点: "+endTxt(rf)+" · 终点: "+endTxt(rt), v14.Handle).SetMuted()
	xui.ItemFill(dpEmptyVal)
	lastEnd := -1
	refreshEmpty := func(from, to time.Time) {
		line := "起点: " + endTxt(from) + " · 终点: " + endTxt(to)
		if lastEnd >= 0 {
			line += fmt.Sprintf(" · 上次改动: %d", lastEnd)
		}
		dpEmptyVal.SetText(line).Redraw()
	}
	dpEmpty.OnRangeChange(func(from, to time.Time) { refreshEmpty(from, to) })
	dpEmpty.OnCalendarChange(func(from, to time.Time, end int) {
		lastEnd = end
		refreshEmpty(from, to)
	})
	dpEmpty.OnClear(func() {
		lastEnd = -1
		refreshEmpty(time.Time{}, time.Time{})
	})

	xui.ItemFill(hint(v14.Handle, "锁定起点(disabled: [true, false]): 起点固定, 面板只能改终点(早于起点的点选不生效)"))
	dpLockFrom := ui.NewDatePicker(0, 0, 0, 0, v14.Handle,
		ui.WithDatePickerRangeValue(rf, time.Time{}),
		ui.WithDatePickerRangeDisabled(true, false),
		ui.WithDatePickerPlaceholder("选择日期区间"))
	xui.ItemFill(dpLockFrom)
	dpLockFromVal := ui.NewLabel(0, 0, 0, 0, "范围: "+dpLockFrom.Text(), v14.Handle).SetMuted()
	xui.ItemFill(dpLockFromVal)
	dpLockFrom.OnRangeChange(func(from, to time.Time) {
		dpLockFromVal.SetText("范围: " + dateRangeText(from, to)).Redraw()
	})
	dpLockFrom.OnClear(func() {
		dpLockFromVal.SetText("范围: 已清空").Redraw()
	})

	// ---- 右列: 悬停预览 / 周数列 ----
	_, v15 := autoCard(colR4.Handle, 10)
	xui.ItemFill(ui.NewCardTitle(0, 0, 0, "悬停预览 / 周数列", v15.Handle))
	xui.ItemFill(ui.NewCardDescription(0, 0, 0,
		"previewValue: 悬停日期格 / 预设时触发区淡色临时显示候选值, 移出恢复且不写值; showWeek: 月历左侧 ISO 周数列", v15.Handle))

	xui.ItemFill(hint(v15.Handle, "单选 + 悬停预览 + 周数列(showWeek: true): 悬停日期格触发区淡色预览, 下方当前值不变"))
	dpPreview := ui.NewDatePicker(0, 0, 0, 0, v15.Handle,
		ui.WithDatePickerValue(now),
		ui.WithDatePickerPreview(true),
		ui.WithDatePickerShowWeek(true),
		ui.WithDatePickerPlaceholder("悬停日期格预览"))
	xui.ItemFill(dpPreview)
	dpPreviewVal := ui.NewLabel(0, 0, 0, 0, "当前值: "+dpPreview.Text(), v15.Handle).SetMuted()
	xui.ItemFill(dpPreviewVal)
	dpPreview.OnChange(func(t time.Time) {
		dpPreviewVal.SetText("当前值: " + t.Format("2006年1月2日")).Redraw()
	})

	xui.ItemFill(hint(v15.Handle, "范围 + 悬停预览(已选起点时显示 起点 - 悬停格; 悬停预设显示预设区间)"))
	dpPreviewR := ui.NewDatePicker(0, 0, 0, 0, v15.Handle,
		ui.WithDatePickerRangeValue(rf, time.Time{}),
		ui.WithDatePickerPreview(true),
		ui.WithDatePickerPresets(
			ui.CalPreset("今天", 0, 0),
			ui.CalPreset("未来 7 天", 0, 7)))
	xui.ItemFill(dpPreviewR)
	dpPreviewRVal := ui.NewLabel(0, 0, 0, 0, "当前范围: "+dpPreviewR.Text(), v15.Handle).SetMuted()
	xui.ItemFill(dpPreviewRVal)
	dpPreviewR.OnRangeChange(func(from, to time.Time) {
		txt := dateRangeText(from, to)
		if txt == "未选择" {
			txt = "(空)"
		}
		dpPreviewRVal.SetText("当前范围: " + txt).Redraw()
	})

	xui.ItemFill(hint(v15.Handle, "周粒度默认显示周数列; showWeek: false 可关掉"))
	dpWeekOff := ui.NewDatePicker(0, 0, 0, 0, v15.Handle,
		ui.WithDatePickerType(ui.DatePickerWeek),
		ui.WithDatePickerValue(now),
		ui.WithDatePickerShowWeek(false),
		ui.WithDatePickerPlaceholder("周粒度关闭周数列"))
	xui.ItemFill(dpWeekOff)

	// ---- 第五行: 时间框(格式 / 步长 / 12 小时制 / 禁用 / 清除 / 页脚 / 预览 / 键盘) ----
	r5 := row(body.Handle, 0, gap)
	colL5 := xui.VStack(r5.Handle, 1, gap)
	colR5 := xui.VStack(r5.Handle, 1, gap)

	// ---- 左列 1: 格式 / 步长 / 12 小时制 / 尺寸 / 禁用 ----
	_, v16 := autoCard(colL5.Handle, 10)
	xui.ItemFill(ui.NewCardTitle(0, 0, 0, "时间框: 格式 / 步长 / 12 小时制", v16.Handle))
	xui.ItemFill(ui.NewCardDescription(0, 0, 0,
		"format 决定列(秒列 / 列显隐); 步长只列倍数; 12 小时制 = 12,01..11 + 上午 / 下午; 尺寸 default 32 / sm 28", v16.Handle))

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

	// ---- 左列 2: 禁用时间 / 清除 / 页脚 ----
	_, v17 := autoCard(colL5.Handle, 10)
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

	// ---- 右列: 悬停预览 / 键盘与焦点 / 滚动即改变 / 默认打开值 ----
	_, v18 := autoCard(colR5.Handle, 10)
	xui.ItemFill(ui.NewCardTitle(0, 0, 0, "时间框: 预览 / 键盘 / 滚动即改变", v18.Handle))
	xui.ItemFill(ui.NewCardDescription(0, 0, 0,
		"previewValue 悬停条目淡色预览; Enter / Space / ↓ 开层, ↑↓ 换项, ←→ / Tab 切列, Esc 关闭; changeOnScroll 滚动落稳写值", v18.Handle))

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

	xui.ItemFill(hint(v18.Handle, "滚动即改变(changeOnScroll): 滚轮滚动列落稳后取中心项写值并回调, 弹层保持打开"))
	tpScroll := ui.NewTimePicker(0, 0, 0, 0, v18.Handle,
		ui.WithTimePickerValue(9, 30),
		ui.WithTimePickerChangeOnScroll())
	xui.ItemFill(tpScroll)
	tpScrollVal := ui.NewLabel(0, 0, 0, 0, "当前: "+tpScroll.Text(), v18.Handle).SetMuted()
	xui.ItemFill(tpScrollVal)
	tpScroll.OnChange(func(h, m int) {
		tpScrollVal.SetText("当前: " + tpScroll.Text()).Redraw()
	})

	xui.ItemFill(hint(v18.Handle, "默认打开值(defaultOpenValue) + 顶部展开(side=top): 空态打开定位 08:00"))
	tpOpen := ui.NewTimePicker(0, 0, 0, 0, v18.Handle,
		ui.WithTimePickerOpenValue(8, 0, 0),
		ui.WithTimePickerSide(ui.PopoverSideTop),
		ui.WithTimePickerPlaceholder("空态定位 08:00"))
	tpOpen.SetEmpty()
	xui.ItemFill(tpOpen)
	tpOpenVal := ui.NewLabel(0, 0, 0, 0, "当前: (空)", v18.Handle).SetMuted()
	xui.ItemFill(tpOpenVal)
	tpOpen.OnChange(func(h, m int) {
		tpOpenVal.SetText("当前: " + tpOpen.Text()).Redraw()
	})
}

// dateRangeText 是 demo 里展示范围用的短文本。
func dateRangeText(from, to time.Time) string {
	if from.IsZero() {
		return "未选择"
	}
	if to.IsZero() {
		return from.Format("2006年1月2日") + " - 再选终点"
	}
	return from.Format("2006年1月2日") + " - " + to.Format("2006年1月2日")
}
