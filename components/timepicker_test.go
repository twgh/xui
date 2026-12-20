package ui

import (
	"testing"
	"time"
)

func tpKindsEqual(a, b []tpColKind) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestTPLayoutInfo(t *testing.T) {
	cases := []struct {
		layout string
		twelve bool
		use12  bool
		kinds  []tpColKind
	}{
		{"15:04", false, false, []tpColKind{tpColHour, tpColMinute}},
		{"15:04:05", false, false, []tpColKind{tpColHour, tpColMinute, tpColSecond}},
		{"PM 03:04", false, true, []tpColKind{tpColHour, tpColMinute, tpColMeridiem}},
		{"03:04:05 pm", false, true, []tpColKind{tpColHour, tpColMinute, tpColSecond, tpColMeridiem}},
		{"04:05", false, false, []tpColKind{tpColMinute, tpColSecond}},
		{"15:04", true, true, []tpColKind{tpColHour, tpColMinute, tpColMeridiem}},
		{"abc", false, false, []tpColKind{tpColHour, tpColMinute}},
	}
	for _, c := range cases {
		use12, kinds := tpLayoutInfo(c.layout, c.twelve)
		if use12 != c.use12 || !tpKindsEqual(kinds, c.kinds) {
			t.Fatalf("tpLayoutInfo(%q, %v) = (%v, %v), want (%v, %v)", c.layout, c.twelve, use12, kinds, c.use12, c.kinds)
		}
	}
}

func TestTPBuildOptions(t *testing.T) {
	hour24 := tpBuildOptions(tpColHour, false, 1)
	if len(hour24) != 24 || hour24[0].Value != 0 || hour24[0].Label != "00" || hour24[23].Value != 23 || hour24[23].Label != "23" {
		t.Fatalf("hour24 = %v", hour24)
	}
	hourStep5 := tpBuildOptions(tpColHour, false, 5)
	if len(hourStep5) != 5 || hourStep5[0].Value != 0 || hourStep5[4].Value != 20 {
		t.Fatalf("hourStep5 = %v", hourStep5)
	}
	hour12 := tpBuildOptions(tpColHour, true, 1)
	if len(hour12) != 12 || hour12[0].Value != 12 || hour12[0].Label != "12" || hour12[1].Value != 1 || hour12[1].Label != "01" || hour12[11].Value != 11 {
		t.Fatalf("hour12 = %v", hour12)
	}
	hour12Step2 := tpBuildOptions(tpColHour, true, 2)
	want := []int{12, 2, 4, 6, 8, 10}
	if len(hour12Step2) != len(want) {
		t.Fatalf("hour12Step2 = %v", hour12Step2)
	}
	for i, v := range want {
		if hour12Step2[i].Value != v {
			t.Fatalf("hour12Step2[%d] = %d, want %d", i, hour12Step2[i].Value, v)
		}
	}
	minStep15 := tpBuildOptions(tpColMinute, false, 15)
	if len(minStep15) != 4 || minStep15[1].Value != 15 || minStep15[3].Label != "45" {
		t.Fatalf("minStep15 = %v", minStep15)
	}
	secStep20 := tpBuildOptions(tpColSecond, false, 20)
	if len(secStep20) != 3 || secStep20[2].Value != 40 {
		t.Fatalf("secStep20 = %v", secStep20)
	}
	mer := tpBuildOptions(tpColMeridiem, true, 1)
	if len(mer) != 2 || mer[0].Label != "上午" || mer[1].Label != "下午" {
		t.Fatalf("mer = %v", mer)
	}
}

func TestTPApplyColumn(t *testing.T) {
	cases := []struct {
		kind       tpColKind
		val        int
		h, m, s    int
		use12      bool
		wh, wm, ws int
	}{
		{tpColHour, 3, 9, 10, 11, true, 3, 10, 11},
		{tpColHour, 3, 15, 10, 11, true, 15, 10, 11},
		{tpColHour, 12, 15, 0, 0, true, 12, 0, 0},
		{tpColHour, 12, 3, 0, 0, true, 0, 0, 0},
		{tpColHour, 23, 9, 0, 0, false, 23, 0, 0},
		{tpColMinute, 45, 9, 0, 0, false, 9, 45, 0},
		{tpColSecond, 30, 9, 0, 0, false, 9, 0, 30},
		{tpColMeridiem, 0, 15, 1, 2, true, 3, 1, 2},
		{tpColMeridiem, 1, 3, 1, 2, true, 15, 1, 2},
		{tpColMeridiem, 0, 0, 0, 0, true, 0, 0, 0},
		{tpColMeridiem, 1, 12, 0, 0, true, 12, 0, 0},
	}
	for _, c := range cases {
		h, m, s := tpApplyColumn(c.kind, c.val, c.h, c.m, c.s, c.use12)
		if h != c.wh || m != c.wm || s != c.ws {
			t.Fatalf("tpApplyColumn(%v, %d, %d:%d:%d, %v) = %d:%d:%d, want %d:%d:%d",
				c.kind, c.val, c.h, c.m, c.s, c.use12, h, m, s, c.wh, c.wm, c.ws)
		}
	}
}

func TestTPColumnValue(t *testing.T) {
	if got := tpColumnValue(tpColHour, 0, 0, 0, true); got != 12 {
		t.Fatalf("0 hour 12h = %d, want 12", got)
	}
	if got := tpColumnValue(tpColHour, 12, 0, 0, true); got != 12 {
		t.Fatalf("12 hour 12h = %d, want 12", got)
	}
	if got := tpColumnValue(tpColHour, 13, 0, 0, true); got != 1 {
		t.Fatalf("13 hour 12h = %d, want 1", got)
	}
	if got := tpColumnValue(tpColHour, 23, 0, 0, true); got != 11 {
		t.Fatalf("23 hour 12h = %d, want 11", got)
	}
	if got := tpColumnValue(tpColMeridiem, 11, 0, 0, true); got != 0 {
		t.Fatalf("11 meridiem = %d, want 0", got)
	}
	if got := tpColumnValue(tpColMeridiem, 12, 0, 0, true); got != 1 {
		t.Fatalf("12 meridiem = %d, want 1", got)
	}
}

func TestTPFormatHMS(t *testing.T) {
	cases := []struct {
		layout  string
		h, m, s int
		want    string
	}{
		{"15:04", 9, 30, 0, "09:30"},
		{"15:04:05", 9, 30, 45, "09:30:45"},
		{"PM 03:04", 15, 4, 0, "下午 03:04"},
		{"PM 03:04", 0, 4, 0, "上午 12:04"},
		{"03:04 PM", 9, 4, 0, "09:04 上午"},
		{"3:04 pm", 21, 4, 0, "9:04 下午"},
	}
	for _, c := range cases {
		if got := tpFormatHMS(c.layout, c.h, c.m, c.s); got != c.want {
			t.Fatalf("tpFormatHMS(%q, %d:%d:%d) = %q, want %q", c.layout, c.h, c.m, c.s, got, c.want)
		}
	}
}

func TestTPTopIndex(t *testing.T) {
	// 滚到顶时首项就是第 0 项; scrollTo 把第 idx 项对齐到首行(pos = idx*29).
	if got := tpTopIndex(0, 60); got != 0 {
		t.Fatalf("top(0) = %d, want 0", got)
	}
	if got := tpTopIndex(9*tpLineStep, 60); got != 9 {
		t.Fatalf("top(pos9) = %d, want 9", got)
	}
	if got := tpTopIndex(59*tpLineStep, 60); got != 59 {
		t.Fatalf("top(last) = %d, want 59", got)
	}
	if got := tpTopIndex(1<<20, 5); got != 4 {
		t.Fatalf("top(huge) = %d, want 4", got)
	}
}

func TestTPOptionDisabled(t *testing.T) {
	// 动态禁用: 13 点时分钟只允许 0-29; 12 小时制下按当前上午 / 下午映射.
	tp := &TimePicker{
		hour: 13, minute: 5, second: 0,
		use12: false,
		disabledTime: func(h, m, s int) ([]int, []int, []int) {
			if h == 13 {
				return []int{0, 13, 23}, []int{30, 45}, []int{5}
			}
			return nil, nil, nil
		},
	}
	tp.rebuildDisabled()
	if !tp.optionDisabled(0, tpColHour, 13) || tp.optionDisabled(0, tpColHour, 12) {
		t.Fatal("24h hour disable mismatch")
	}
	if !tp.optionDisabled(0, tpColMinute, 30) || tp.optionDisabled(0, tpColMinute, 15) {
		t.Fatal("minute disable mismatch")
	}
	if !tp.optionDisabled(0, tpColSecond, 5) || tp.optionDisabled(0, tpColSecond, 0) {
		t.Fatal("second disable mismatch")
	}

	// 12 小时制: 只禁 15 点(下午 3 点)时, 下午选中态下的 3 禁用、上午选中态下不禁用.
	tp.use12 = true
	tp.disabledTime = func(h, m, s int) ([]int, []int, []int) {
		return []int{15}, nil, nil
	}
	tp.hour = 15
	tp.rebuildDisabled()
	if !tp.optionDisabled(0, tpColHour, 3) {
		t.Fatal("12h PM 3 should be disabled")
	}
	tp.hour = 3
	tp.rebuildDisabled()
	if tp.optionDisabled(0, tpColHour, 3) {
		t.Fatal("12h AM 3 should not be disabled")
	}

	// 上午 / 下午列: 某半天 12 个小时全禁用时该项禁用.
	tp.disabledTime = func(h, m, s int) ([]int, []int, []int) {
		hs := make([]int, 0, 12)
		for x := 12; x < 24; x++ {
			hs = append(hs, x)
		}
		return hs, nil, nil
	}
	tp.rebuildDisabled()
	if !tp.optionDisabled(0, tpColMeridiem, 1) || tp.optionDisabled(0, tpColMeridiem, 0) {
		t.Fatal("meridiem disable mismatch")
	}
}

func TestTPApplyOption(t *testing.T) {
	var gotH, gotM, calls int
	tp := &TimePicker{
		layout:       "15:04:05",
		empty:        true,
		hasOpenValue: true,
		openValue:    [3]int{10, 20, 30},
		hourStep:     1, minuteStep: 1, secondStep: 1,
		onChange: func(h, m int) {
			calls++
			gotH, gotM = h, m
		},
	}
	col := &tpColumn{kind: tpColMinute, opts: tpBuildOptions(tpColMinute, false, 1)}
	col.shown = col.opts
	tp.columns = []*tpColumn{col}
	tp.rebuildDisabled() // 空态基准(openBase)在打开弹层 / 值变化时由 rebuildDisabled 算出
	tp.applyOption(col, col.shown[45], false)
	if tp.Empty() || tp.Hour() != 10 || tp.Minute() != 45 || tp.Second() != 30 {
		t.Fatalf("applied = %v %d:%d:%d, want false 10:45:30", tp.Empty(), tp.Hour(), tp.Minute(), tp.Second())
	}
	if calls != 1 || gotH != 10 || gotM != 45 {
		t.Fatalf("onChange calls=%d got=%d:%d", calls, gotH, gotM)
	}
	// 同值再点不重复回调.
	tp.applyOption(col, col.shown[45], false)
	if calls != 1 {
		t.Fatalf("same value should not callback again, calls=%d", calls)
	}
	// 禁用项点选无效.
	tp.disabledTime = func(h, m, s int) ([]int, []int, []int) { return nil, []int{50}, nil }
	tp.rebuildDisabled()
	tp.applyOption(col, col.shown[50], false)
	if tp.Minute() != 45 || calls != 1 {
		t.Fatalf("disabled option should be ignored: minute=%d calls=%d", tp.Minute(), calls)
	}
}

func TestTPItemAtY(t *testing.T) {
	// 60 项、未滚动: 首项从 y=7 起, 行步进 29(项高 28 + 1px 行缝);
	// 整个条目带内每一像素(含行缝)都归到合法项, 不出现 -1 的"死区".
	const n = 60
	lastBottom := int32(7 + n*tpLineStep - 1)
	for y := int32(7); y <= lastBottom && y < tpListH; y++ {
		if idx := tpItemAtY(y, 0, n); idx < 0 {
			t.Fatalf("tpItemAtY(y=%d, scroll=0, n=%d) = -1, 不应有死区", y, n)
		}
	}
	// 相邻两行之间的 1px 行缝归到上一项或下一项, 不返回 -1.
	for i := 0; i < n-1; i++ {
		gapY := 7 + int32(i)*tpLineStep + tpItemH
		got := tpItemAtY(gapY, 0, n)
		if got != i && got != i+1 {
			t.Fatalf("行缝 y=%d 归到 %d, 应在 %d / %d", gapY, got, i, i+1)
		}
	}
	// 滚动偏移参与换算: scroll=170 时视口顶部 contentY=170(第 5 项中段).
	if got := tpItemAtY(0, 170, n); got != 5 {
		t.Fatalf("scroll=170 y=0 -> %d, want 5", got)
	}
	// 末项底边之后是空白, 返回 -1; 不足一屏的短列表同样识别空白区.
	if got := tpItemAtY(lastBottom+1, 0, n); got != -1 {
		t.Fatalf("越过末项底边应为 -1, got %d", got)
	}
	shortBottom := int32(7 + 2*tpLineStep - 1)
	if got := tpItemAtY(shortBottom, 0, 2); got != 1 {
		t.Fatalf("短列表末项底边 -> %d, want 1", got)
	}
	if got := tpItemAtY(shortBottom+1, 0, 2); got != -1 {
		t.Fatalf("短列表空白区应为 -1, got %d", got)
	}
	if got := tpItemAtY(0, 0, 0); got != -1 {
		t.Fatalf("n=0 -> %d, want -1", got)
	}
}

func TestTPTextRight(t *testing.T) {
	// 表格单元格触发区宽 100、高 28(列宽 116 - 左右 cellPadX 16):
	// 清除钮隐藏时不预留它的位置, 文字区 60px 能放下占位符"选择时间"(56);
	// 显示时只留到按钮左边 4px, 文字区 38px 仍能放下 "03:00"(14px 雅黑约 35px).
	const w, h int32 = 100, 28
	if got := tpTextRight(w, h, false); got != 92 {
		t.Fatalf("hidden clear: right=%d, want 92", got)
	}
	if got := tpTextRight(w, h, true); got != 70 {
		t.Fatalf("shown clear: right=%d, want 70", got)
	}
	if avail := tpTextRight(w, h, false) - 32; avail < 56 {
		t.Fatalf("清除钮隐藏时文字区 %d, 放不下占位符 56", avail)
	}
	if avail := tpTextRight(w, h, true) - 32; avail < 35 {
		t.Fatalf("清除钮显示时文字区 %d, 放不下 03:00 的 35", avail)
	}
	// 32 高(按钮 24): 只扣 6+24+4, 不再叠加 8px 外边距的冗余.
	if got := tpTextRight(200, 32, true); got != 200-6-24-4 {
		t.Fatalf("h=32 shown clear right=%d", got)
	}
}

func TestTPClickRec(t *testing.T) {
	var c tpClickRec
	c.reset()
	t0 := time.Unix(1000, 0)
	if c.hit(0, 30, t0) {
		t.Fatal("首次点击不应算双击")
	}
	if !c.hit(0, 30, t0.Add(200*time.Millisecond)) {
		t.Fatal("同列同项 200ms 内应算双击")
	}
	if c.hit(0, 31, t0.Add(900*time.Millisecond)) {
		t.Fatal("切换到不同项不应算双击")
	}
	if c.hit(1, 31, t0.Add(950*time.Millisecond)) {
		t.Fatal("切到不同列不应算双击")
	}
	if c.hit(1, 31, t0.Add(1500*time.Millisecond)) {
		t.Fatal("超过 500ms 窗口不应算双击")
	}
	c.reset()
	if c.hit(1, 31, t0.Add(1550*time.Millisecond)) {
		t.Fatal("reset 后首次点击不应算双击")
	}
}

func TestTPSnapEnabled(t *testing.T) {
	// 禁用 00-07 与 19-23 点, 且 08 点的分钟 0/15/30/45 也禁: 默认 00:00 应顺延到 08:01.
	fn := func(h, m, s int) ([]int, []int, []int) {
		hours := []int{0, 1, 2, 3, 4, 5, 6, 7, 19, 20, 21, 22, 23}
		mins := []int{30, 45}
		if h == 8 {
			mins = []int{0, 15, 30, 45}
		}
		return hours, mins, nil
	}
	h, m, s, hs, ms, ss := tpSnapEnabled(fn, 0, 0, 0)
	if h != 8 || m != 1 || s != 0 {
		t.Fatalf("snap 00:00:00 -> %02d:%02d:%02d, want 08:01:00", h, m, s)
	}
	if len(hs) != 13 || len(ms) != 4 || len(ss) != 0 {
		t.Fatalf("返回禁用列表应来自最终基准 08:01, got h=%v m=%v s=%v", hs, ms, ss)
	}
	// 基准本身可用(09:15:00)时保持不动.
	if h, m, s, _, _, _ = tpSnapEnabled(fn, 9, 15, 0); h != 9 || m != 15 || s != 0 {
		t.Fatalf("enabled 09:15:00 不应顺延, got %02d:%02d:%02d", h, m, s)
	}
	// 全部小时都禁用时保持原值(列里无选中项, 也点不了任何小时).
	all := func(h, m, s int) ([]int, []int, []int) {
		hours := make([]int, 24)
		for i := range hours {
			hours[i] = i
		}
		return hours, nil, nil
	}
	if h, m, s, _, _, _ = tpSnapEnabled(all, 3, 20, 5); h != 3 || m != 20 || s != 5 {
		t.Fatalf("全禁用时应保持原值, got %02d:%02d:%02d", h, m, s)
	}
	// 秒禁用时顺延.
	secFn := func(h, m, s int) ([]int, []int, []int) { return nil, nil, []int{0, 1} }
	if h, m, s, _, _, _ = tpSnapEnabled(secFn, 10, 5, 0); h != 10 || m != 5 || s != 2 {
		t.Fatalf("秒 0/1 被禁应顺延到 2, got %02d:%02d:%02d", h, m, s)
	}
}

func TestTPParseTimeText(t *testing.T) {
	cases := []struct {
		name    string
		formats []string
		layout  string
		in      string
		h, m, s int
		ok      bool
	}{
		{"default hm", nil, "15:04", "09:30", 9, 30, 0, true},
		{"single digit hour", nil, "15:04", "9:30", 9, 30, 0, true},
		{"lone digit incomplete", nil, "15:04", "1", 0, 0, 0, false},
		{"full width colon", nil, "15:04", "09：30", 9, 30, 0, true},
		{"hms layout", []string{"15:04:05"}, "15:04:05", "09:30:45", 9, 30, 45, true},
		{"multiple layouts", []string{"15:04", "15:04:05"}, "15:04", "09:30:15", 9, 30, 15, true},
		{"12h chinese pm", []string{"PM 03:04"}, "PM 03:04", "下午 03:04", 15, 4, 0, true},
		{"12h chinese am 12", []string{"PM 03:04"}, "PM 03:04", "上午 12:04", 0, 4, 0, true},
		{"12h single digit hour", []string{"PM 03:04"}, "PM 03:04", "下午 1:04", 13, 4, 0, true},
		{"12h single digit hour lower", []string{"03:04 pm"}, "03:04 pm", "1:04 下午", 13, 4, 0, true},
		{"12h lower pm", []string{"3:04 pm"}, "3:04 pm", "9:04 下午", 21, 4, 0, true},
		{"12h ascii PM", []string{"PM 03:04"}, "PM 03:04", "PM 03:04", 15, 4, 0, true},
		{"invalid hour", nil, "15:04", "25:00", 0, 0, 0, false},
		{"invalid text", nil, "15:04", "abc", 0, 0, 0, false},
		{"empty", nil, "15:04", "  ", 0, 0, 0, false},
		{"no seconds layout rejects", []string{"15:04"}, "15:04", "09:30:15", 0, 0, 0, false},
	}
	for _, c := range cases {
		tp := &TimePicker{formats: c.formats, layout: c.layout}
		h, m, s, ok := tp.parseTimeText(c.in)
		if ok != c.ok || (ok && (h != c.h || m != c.m || s != c.s)) {
			t.Fatalf("%s: parseTimeText(%q) = %d:%d:%d %v, want %d:%d:%d %v", c.name, c.in, h, m, s, ok, c.h, c.m, c.s, c.ok)
		}
	}
}

func TestTPNormalizeRange(t *testing.T) {
	from := [3]int{18, 0, 0}
	to := [3]int{9, 0, 0}
	// order=true: 结束早于起点自动交换.
	f, tt := tpNormalizeRange(from, to, true, 0)
	if f != to || tt != from {
		t.Fatalf("order=true swap: %v %v", f, tt)
	}
	// order=false: 不交换, 改动的端夹到另一端.
	f, tt = tpNormalizeRange(from, to, false, 0)
	if f != to || tt != to {
		t.Fatalf("order=false end0 clamp: %v %v", f, tt)
	}
	f, tt = tpNormalizeRange(from, to, false, 1)
	if f != from || tt != from {
		t.Fatalf("order=false end1 clamp: %v %v", f, tt)
	}
	// 顺序正常时保持不动.
	f, tt = tpNormalizeRange([3]int{9, 0, 0}, [3]int{18, 0, 0}, false, 0)
	if f != [3]int{9, 0, 0} || tt != [3]int{18, 0, 0} {
		t.Fatalf("ordered preserve: %v %v", f, tt)
	}
}

func TestTPApplyRangeOption(t *testing.T) {
	var rangeCalls, calCalls, lastEnd int
	var fh, fm, th, tm int
	tp := &TimePicker{
		layout: "15:04", rangeMode: true, rangeOrder: true,
		rangeFrom: [3]int{9, 0, 0}, rangeTo: [3]int{18, 0, 0},
		hourStep: 1, minuteStep: 1, secondStep: 1,
		onRangeChange: func(a, b, c, d int) {
			rangeCalls++
			fh, fm, th, tm = a, b, c, d
		},
		onCalendarChange: func(a, b, c, d, e int) {
			calCalls++
			lastEnd = e
			fh, fm, th, tm = a, b, c, d
		},
	}
	colS := &tpColumn{idx: 0, kind: tpColHour, end: 0, opts: tpBuildOptions(tpColHour, false, 1)}
	colS.shown = colS.opts
	colE := &tpColumn{idx: 1, kind: tpColHour, end: 1, opts: tpBuildOptions(tpColHour, false, 1)}
	colE.shown = colE.opts
	tp.columns = []*tpColumn{colS, colE}
	tp.rebuildDisabled()
	// 改终点小时为 20: 范围 09:00 - 20:00, 回调带端别 1.
	tp.applyOption(colE, colE.shown[20], false)
	if rangeCalls != 1 || calCalls != 1 || lastEnd != 1 || fh != 9 || fm != 0 || th != 20 || tm != 0 {
		t.Fatalf("apply end hour 20: range=%d cal=%d end=%d %d:%d-%d:%d", rangeCalls, calCalls, lastEnd, fh, fm, th, tm)
	}
	// 改起点小时为 21, order=true 自动交换 → 20:00 - 21:00.
	tp.applyOption(colS, colS.shown[21], false)
	if rangeCalls != 2 || fh != 20 || th != 21 || lastEnd != 0 {
		t.Fatalf("order swap: range=%d %d:%d-%d:%d end=%d", rangeCalls, fh, fm, th, tm, lastEnd)
	}
	// 同值再点(当前起点 20 点)不重复回调.
	tp.applyOption(colS, colS.shown[20], false)
	if rangeCalls != 2 {
		t.Fatalf("same value should not callback again, range=%d", rangeCalls)
	}
}

func TestTPApplyRangeOptionClamp(t *testing.T) {
	tp := &TimePicker{
		layout: "15:04", rangeMode: true, rangeOrder: false,
		rangeFrom: [3]int{9, 0, 0}, rangeTo: [3]int{18, 0, 0},
		hourStep: 1, minuteStep: 1, secondStep: 1,
	}
	colS := &tpColumn{idx: 0, kind: tpColHour, end: 0, opts: tpBuildOptions(tpColHour, false, 1)}
	colS.shown = colS.opts
	tp.columns = []*tpColumn{colS}
	tp.rebuildDisabled()
	// order=false: 起点改到 21 点不交换, 夹到终点 18 点.
	tp.applyOption(colS, colS.shown[21], false)
	fh, fm, th, tm := tp.Range()
	if fh != 18 || fm != 0 || th != 18 || tm != 0 {
		t.Fatalf("clamp start to end: %d:%d-%d:%d, want 18:00-18:00", fh, fm, th, tm)
	}
}

func TestTPApplyRangeEmptyBase(t *testing.T) {
	var fh, fm, th, tm int
	tp := &TimePicker{
		layout: "15:04", empty: true, rangeMode: true, rangeOrder: true,
		hasOpenValue: true, openValue: [3]int{10, 20, 0},
		hourStep: 1, minuteStep: 1, secondStep: 1,
		onRangeChange: func(a, b, c, d int) { fh, fm, th, tm = a, b, c, d },
	}
	colE := &tpColumn{idx: 1, kind: tpColMinute, end: 1, opts: tpBuildOptions(tpColMinute, false, 1)}
	colE.shown = colE.opts
	tp.columns = []*tpColumn{colE}
	tp.rebuildDisabled()
	tp.applyOption(colE, colE.shown[45], false)
	// 空态基准 10:20 铺满两端, 终点分钟改 45 → 起点 10:20 - 终点 10:45.
	if tp.Empty() || fh != 10 || fm != 20 || th != 10 || tm != 45 {
		t.Fatalf("empty base apply: empty=%v %d:%d-%d:%d", tp.Empty(), fh, fm, th, tm)
	}
}

func TestTPRangeDisabledByEnd(t *testing.T) {
	tp := &TimePicker{
		rangeMode: true, rangeFrom: [3]int{9, 0, 0}, rangeTo: [3]int{18, 0, 0},
		rangeDisabledTime: func(end, h, m, s int) ([]int, []int, []int) {
			if end == 0 {
				return []int{9}, []int{30}, nil
			}
			return []int{18}, []int{45}, nil
		},
	}
	tp.rebuildDisabled()
	if !tp.optionDisabled(0, tpColHour, 9) || tp.optionDisabled(0, tpColHour, 18) {
		t.Fatal("end 0 hour disable mismatch")
	}
	if tp.optionDisabled(1, tpColHour, 9) || !tp.optionDisabled(1, tpColHour, 18) {
		t.Fatal("end 1 hour disable mismatch")
	}
	if !tp.optionDisabled(0, tpColMinute, 30) || tp.optionDisabled(1, tpColMinute, 30) {
		t.Fatal("end 0 minute disable mismatch")
	}
	if tp.optionDisabled(0, tpColMinute, 45) || !tp.optionDisabled(1, tpColMinute, 45) {
		t.Fatal("end 1 minute disable mismatch")
	}
}

func TestTPRangeValueText(t *testing.T) {
	tp := &TimePicker{layout: "15:04", rangeMode: true, rangeOrder: true,
		rangeFrom: [3]int{9, 30, 0}, rangeTo: [3]int{18, 45, 0}}
	if got := tp.Text(); got != "09:30 - 18:45" {
		t.Fatalf("Text() = %q, want 09:30 - 18:45", got)
	}
	fh, fm, th, tm := tp.Range()
	if fh != 9 || fm != 30 || th != 18 || tm != 45 {
		t.Fatalf("Range() = %d:%d-%d:%d", fh, fm, th, tm)
	}
	tp.empty = true
	if tp.Text() != "" {
		t.Fatalf("empty Text() = %q, want empty", tp.Text())
	}
	// 程序化 SetRange: order=true 时结束早于起点自动交换.
	tp.empty = false
	tp.SetRange(18, 0, 9, 0)
	fh, fm, th, tm = tp.Range()
	if fh != 9 || fm != 0 || th != 18 || tm != 0 {
		t.Fatalf("SetRange swap = %d:%d-%d:%d, want 09:00-18:00", fh, fm, th, tm)
	}
	if got := tp.Text(); got != "09:00 - 18:00" {
		t.Fatalf("Text() after SetRange = %q", got)
	}
}

func TestTPClearRange(t *testing.T) {
	var clearCalls, rangeCalls, rfh int
	tp := &TimePicker{rangeMode: true, rangeFrom: [3]int{9, 0, 0}, rangeTo: [3]int{18, 0, 0}}
	tp.OnClear(func() { clearCalls++ })
	tp.OnRangeChange(func(a, b, c, d int) { rangeCalls++; rfh = a })
	tp.Clear()
	if clearCalls != 1 || rangeCalls != 1 || rfh != 0 || !tp.Empty() {
		t.Fatalf("Clear range: clear=%d range=%d first=%d empty=%v", clearCalls, rangeCalls, rfh, tp.Empty())
	}
	if fh, fm, th, tm := tp.Range(); fh != 0 || fm != 0 || th != 0 || tm != 0 {
		t.Fatalf("Range() after Clear = %d:%d-%d:%d, want zeros", fh, fm, th, tm)
	}
}

func TestTPRangePreview(t *testing.T) {
	tp := &TimePicker{layout: "15:04", rangeMode: true, rangeOrder: true, preview: true,
		rangeFrom: [3]int{9, 0, 0}, rangeTo: [3]int{18, 0, 0}}
	colS := &tpColumn{end: 0, kind: tpColHour}
	tp.setPreviewValue(colS, 20)
	// 悬停起点 20 点 → 预览按 order 归一到 18:00 - 20:00.
	if got := tp.previewText(); got != "18:00 - 20:00" {
		t.Fatalf("preview start 20 = %q, want 18:00 - 20:00", got)
	}
	colE := &tpColumn{end: 1, kind: tpColHour}
	tp.setPreviewValue(colE, 7)
	if got := tp.previewText(); got != "07:00 - 09:00" {
		t.Fatalf("preview end 7 = %q, want 07:00 - 09:00", got)
	}
	if tp.Empty() || tp.Text() != "09:00 - 18:00" {
		t.Fatalf("preview must not change value: empty=%v text=%q", tp.Empty(), tp.Text())
	}
}
