package ui

import (
	"testing"
	"time"
)

func testDate(s string) time.Time {
	t, err := time.ParseInLocation("2006-01-02", s, time.Local)
	if err != nil {
		panic(err)
	}
	return t
}

func TestCalNormalizeRange(t *testing.T) {
	a, b := testDate("2026-01-20"), testDate("2026-02-09")
	if from, to := calNormalizeRange(a, b); !from.Equal(a) || !to.Equal(b) {
		t.Fatalf("forward range = %v..%v, want %v..%v", from, to, a, b)
	}
	if from, to := calNormalizeRange(b, a); !from.Equal(a) || !to.Equal(b) {
		t.Fatalf("reversed range = %v..%v, want %v..%v", from, to, a, b)
	}
	if from, to := calNormalizeRange(a, time.Time{}); !from.Equal(a) || !to.IsZero() {
		t.Fatalf("open range = %v..%v, want %v..zero", from, to, a)
	}
}

func TestCalRangeAfterClick(t *testing.T) {
	d1, d2, d0 := testDate("2026-01-10"), testDate("2026-01-20"), testDate("2026-01-01")

	from, to := calRangeAfterClick(time.Time{}, time.Time{}, d1)
	if !from.Equal(d1) || !to.IsZero() {
		t.Fatalf("first click = %v..%v, want %v..zero", from, to, d1)
	}

	from, to = calRangeAfterClick(from, to, d2)
	if !from.Equal(d1) || !to.Equal(d2) {
		t.Fatalf("second click = %v..%v, want %v..%v", from, to, d1, d2)
	}

	from, to = calRangeAfterClick(d1, time.Time{}, d0)
	if !from.Equal(d0) || !to.Equal(d1) {
		t.Fatalf("backward click = %v..%v, want %v..%v", from, to, d0, d1)
	}

	from, to = calRangeAfterClick(d1, d2, d0)
	if !from.Equal(d0) || !to.IsZero() {
		t.Fatalf("restart click = %v..%v, want %v..zero", from, to, d0)
	}
}

func TestCalWeekNumber(t *testing.T) {
	cases := []struct {
		day   time.Time
		start time.Weekday
		want  int
	}{
		{testDate("2025-12-29"), time.Monday, 1},  // 2026 第 1 个 ISO 周
		{testDate("2026-12-28"), time.Monday, 53}, // 2026 有 53 个 ISO 周
		{testDate("2026-01-04"), time.Sunday, 2},  // 周日开头的行含 1/5(周一, 第 2 周)
		{testDate("2026-10-19"), time.Monday, 43},
	}
	for _, c := range cases {
		if got := calWeekNumber(c.day, c.start); got != c.want {
			t.Errorf("calWeekNumber(%s, %v) = %d, want %d", c.day.Format("2006-01-02"), c.start, got, c.want)
		}
	}
}

func TestCalMetrics(t *testing.T) {
	// 默认几何 = 上游 1:1 基准: cell 28 / p-2 / 单月 212 宽、256 高。
	if got := CalWidthFor(1); got != 212 {
		t.Errorf("CalWidthFor(1) = %d, want 212", got)
	}
	if got := CalWidthFor(2); got != 424 {
		t.Errorf("CalWidthFor(2) = %d, want 424", got)
	}
	if got := CalHeightFor(CalWidth()); got != 256 {
		t.Errorf("CalHeightFor(212) = %d, want 256", got)
	}
	if got := CalHeightForMonths(CalWidthFor(2), 2); got != 256 {
		t.Errorf("CalHeightForMonths(424, 2) = %d, want 256", got)
	}
	single := calMetricsFor(CalWidth(), 1, false, 0)
	if single.cell != 28 {
		t.Errorf("single cell = %d, want 28", single.cell)
	}
	week := calMetricsFor(calDefaultWidth(1, true, 0), 1, true, 0)
	if week.weekW != week.cell || week.monthW != 8*week.cell {
		t.Errorf("week-number metrics = monthW %d / cell %d / weekW %d, want 8*cell / cell", week.monthW, week.cell, week.weekW)
	}
	// 显式格子尺寸: 缩放比固定为 px/28, 默认宽度跟着放大(36/28 ≈ 1.286 倍)。
	if got := calDefaultWidth(1, false, 36); got != 273 {
		t.Errorf("calDefaultWidth(cell 36) = %d, want 273", got)
	}
	if got := calMetricsFor(calDefaultWidth(1, true, 36), 1, true, 36); got.cell != 36 {
		t.Errorf("cell with WithCalendarCellSize(36) = %d, want 36", got.cell)
	}
}

func TestCalDateAtMonth(t *testing.T) {
	c := &Calendar{
		view:      time.Date(2026, time.February, 1, 0, 0, 0, 0, time.Local),
		weekStart: time.Monday,
		months:    2,
	}
	// 2026-02-01 是周日, 周一开头时网格起点回退到 1/26
	if got := c.dateAtMonth(0, 0); !got.Equal(testDate("2026-01-26")) {
		t.Errorf("first cell = %s, want 2026-01-26", got.Format("2006-01-02"))
	}
	if got := c.dateAtMonth(0, 6); !got.Equal(testDate("2026-02-01")) {
		t.Errorf("cell 6 = %s, want 2026-02-01", got.Format("2006-01-02"))
	}
	if got := c.monthAt(1); !got.Equal(time.Date(2026, time.March, 1, 0, 0, 0, 0, time.Local)) {
		t.Errorf("monthAt(1) = %s, want 2026-03", got.Format("2006-01"))
	}
}

func TestParseDateText(t *testing.T) {
	want := testDate("2026-10-22")
	for _, s := range []string{"2026-10-22", "2026/10/22", "2026.10.22", "2026年10月22日", " 2026年10月22日 "} {
		got, ok := ParseDateText(s)
		if !ok || !got.Equal(want) {
			t.Errorf("ParseDateText(%q) = %v, %v; want %v, true", s, got, ok, want)
		}
	}

	today := calDay(time.Now())
	cases := map[string]time.Time{
		"今天":  today,
		"明天":  today.AddDate(0, 0, 1),
		"后天":  today.AddDate(0, 0, 2),
		"大后天": today.AddDate(0, 0, 3),
		"3天后": today.AddDate(0, 0, 3),
		"2周后": today.AddDate(0, 0, 14),
	}
	for s, want := range cases {
		got, ok := ParseDateText(s)
		if !ok || !got.Equal(want) {
			t.Errorf("ParseDateText(%q) = %v, %v; want %v, true", s, got, ok, want)
		}
	}
	if _, ok := ParseDateText("not-a-date"); ok {
		t.Error("ParseDateText(not-a-date) should fail")
	}
}

func TestCalHeadKind(t *testing.T) {
	// headerHit 的编码是 块*2 + 0 年/1 月; 直接当 calDrop* 用会把"年"(0)当成
	// calDropNone(点年份无效)、把"月"(1)当成 calDropYear(点月份弹出年份)。
	if got := calHeadKind(0); got != calDropYear {
		t.Errorf("calHeadKind(0) = %d, want calDropYear(%d)", got, calDropYear)
	}
	if got := calHeadKind(1); got != calDropMonth {
		t.Errorf("calHeadKind(1) = %d, want calDropMonth(%d)", got, calDropMonth)
	}
	if got := calHeadKind(2); got != calDropYear {
		t.Errorf("calHeadKind(2) = %d, want calDropYear", got)
	}
	if got := calHeadKind(3); got != calDropMonth {
		t.Errorf("calHeadKind(3) = %d, want calDropMonth", got)
	}
}

func TestDatePickerText(t *testing.T) {
	d := &DatePicker{value: testDate("2026-10-22")}
	if got := d.Text(); got != "2026年10月22日" {
		t.Errorf("single text = %q", got)
	}
	d = &DatePicker{rangeMode: true, rangeFrom: testDate("2026-01-20"), rangeTo: testDate("2026-02-09")}
	if got := d.Text(); got != "2026年1月20日 - 2026年2月9日" {
		t.Errorf("range text = %q", got)
	}
	d.rangeTo = time.Time{}
	if got := d.Text(); got != "2026年1月20日" {
		t.Errorf("open range text = %q", got)
	}
	if got := (&DatePicker{}).Text(); got != "" {
		t.Errorf("empty text = %q", got)
	}
}

func TestCalCanonicalAndSpan(t *testing.T) {
	d := testDate("2026-10-22") // 周四
	cases := []struct {
		kind DatePickerType
		want string
	}{
		{DatePickerDate, "2026-10-22"},
		{DatePickerWeek, "2026-10-19"},
		{DatePickerMonth, "2026-10-01"},
		{DatePickerQuarter, "2026-10-01"},
		{DatePickerYear, "2026-01-01"},
	}
	for _, c := range cases {
		if got := calCanonical(d, c.kind); !got.Equal(testDate(c.want)) {
			t.Errorf("calCanonical(%v) = %s, want %s", c.kind, got.Format("2006-01-02"), c.want)
		}
	}
	spans := []struct {
		kind       DatePickerType
		start, end string
	}{
		{DatePickerWeek, "2026-10-19", "2026-10-25"},
		{DatePickerMonth, "2026-10-01", "2026-10-31"},
		{DatePickerQuarter, "2026-10-01", "2026-12-31"},
		{DatePickerYear, "2026-01-01", "2026-12-31"},
	}
	for _, c := range spans {
		from, to := calUnitSpan(d, c.kind)
		if !from.Equal(testDate(c.start)) || !to.Equal(testDate(c.end)) {
			t.Errorf("calUnitSpan(%v) = %s..%s, want %s..%s", c.kind, from.Format("2006-01-02"), to.Format("2006-01-02"), c.start, c.end)
		}
	}
	if got := calPageAnchor(d, DatePickerYear); !got.Equal(testDate("2020-01-01")) {
		t.Errorf("year page anchor = %s", got.Format("2006-01-02"))
	}
	if got := calPageAnchor(d, DatePickerMonth); !got.Equal(testDate("2026-01-01")) {
		t.Errorf("month page anchor = %s", got.Format("2006-01-02"))
	}
	if got := calPageAnchor(d, DatePickerWeek); !got.Equal(testDate("2026-10-01")) {
		t.Errorf("week page anchor = %s", got.Format("2006-01-02"))
	}
}

func TestCalISOWeekStart(t *testing.T) {
	got, ok := calISOWeekStart(2026, 43)
	if !ok || !got.Equal(testDate("2026-10-19")) {
		t.Fatalf("calISOWeekStart(2026,43) = %v, %v", got, ok)
	}
	got, ok = calISOWeekStart(2026, 1)
	if !ok || !got.Equal(testDate("2025-12-29")) {
		t.Fatalf("calISOWeekStart(2026,1) = %v, %v", got, ok)
	}
	if _, ok := calISOWeekStart(2026, 54); ok {
		t.Error("calISOWeekStart(2026,54) should fail")
	}
}

func TestDatePickerTextKindsAndFormat(t *testing.T) {
	base := testDate("2026-10-22")
	cases := []struct {
		kind DatePickerType
		want string
	}{
		{DatePickerWeek, "2026年第43周"},
		{DatePickerMonth, "2026年10月"},
		{DatePickerQuarter, "2026年第4季度"},
		{DatePickerYear, "2026年"},
	}
	for _, c := range cases {
		d := &DatePicker{kind: c.kind, value: calCanonical(base, c.kind)}
		if got := d.Text(); got != c.want {
			t.Errorf("kind %d text = %q, want %q", c.kind, got, c.want)
		}
	}
	if got := (&DatePicker{kind: DatePickerWeek, value: testDate("2025-12-29")}).Text(); got != "2026年第1周" {
		t.Errorf("ISO week year text = %q", got)
	}
	df := &DatePicker{
		rangeMode:    true,
		rangeFrom:    testDate("2026-01-20"),
		rangeTo:      testDate("2026-02-09"),
		formats:      []string{"2006/01/02"},
		separator:    " ~ ",
		separatorSet: true,
	}
	if got := df.Text(); got != "2026/01/20 ~ 2026/02/09" {
		t.Errorf("formatted range text = %q", got)
	}
	dfn := &DatePicker{value: base, formatFn: func(t time.Time) string { return "custom:" + t.Format("01-02") }}
	if got := dfn.Text(); got != "custom:10-22" {
		t.Errorf("format func text = %q", got)
	}
}

func TestDatePickerParseKindText(t *testing.T) {
	cases := []struct {
		kind DatePickerType
		in   string
		want string
	}{
		{DatePickerWeek, "2026年第43周", "2026-10-19"},
		{DatePickerWeek, "2026-W43", "2026-10-19"},
		{DatePickerMonth, "2026年10月", "2026-10-01"},
		{DatePickerMonth, "2026-10", "2026-10-01"},
		{DatePickerQuarter, "2026年第4季度", "2026-10-01"},
		{DatePickerQuarter, "2026-Q4", "2026-10-01"},
		{DatePickerYear, "2026年", "2026-01-01"},
		{DatePickerYear, "2026", "2026-01-01"},
		{DatePickerWeek, "2026-10-22", "2026-10-19"},
		{DatePickerMonth, "2026-10-22", "2026-10-01"},
	}
	for _, c := range cases {
		d := &DatePicker{kind: c.kind}
		got, ok := d.parseText(c.in)
		if !ok || !got.Equal(testDate(c.want)) {
			t.Errorf("parseText(kind %d, %q) = %s, %v; want %s, true", c.kind, c.in, got.Format("2006-01-02"), ok, c.want)
		}
	}
	d := &DatePicker{kind: DatePickerMonth, formats: []string{"01/2006", "2006年01月"}}
	if got, ok := d.parseText("10/2026"); !ok || !got.Equal(testDate("2026-10-01")) {
		t.Errorf("custom layout parse = %v, %v", got, ok)
	}
	if got, ok := d.parseText("2026年10月"); !ok || !got.Equal(testDate("2026-10-01")) {
		t.Errorf("second layout parse = %v, %v", got, ok)
	}
}

func TestCalendarPresetResolve(t *testing.T) {
	now := testDate("2026-10-22")
	from, to, ok := (CalendarPreset{Label: "x", Days: 3, To: 10}).resolve(false, now)
	if !ok || !from.Equal(testDate("2026-10-25")) {
		t.Errorf("single relative preset = %v..%v, %v", from, to, ok)
	}
	from, to, ok = (CalendarPreset{Label: "x", Days: 3, To: 10}).resolve(true, now)
	if !ok || !from.Equal(testDate("2026-10-25")) || !to.Equal(testDate("2026-11-01")) {
		t.Errorf("range relative preset = %v..%v, %v", from, to, ok)
	}
	from, to, ok = (CalendarPreset{Label: "x", At: testDate("2026-05-01"), AtTo: testDate("2026-05-09")}).resolve(true, now)
	if !ok || !from.Equal(testDate("2026-05-01")) || !to.Equal(testDate("2026-05-09")) {
		t.Errorf("range absolute preset = %v..%v, %v", from, to, ok)
	}
	called := 0
	from, to, ok = (CalendarPreset{Label: "x", Fn: func() (time.Time, time.Time) {
		called++
		return testDate("2026-08-01"), testDate("2026-08-07")
	}}).resolve(true, now)
	if !ok || called != 1 || !from.Equal(testDate("2026-08-01")) || !to.Equal(testDate("2026-08-07")) {
		t.Errorf("fn preset = %v..%v, ok=%v called=%d", from, to, ok, called)
	}
}

func TestCalendarBoundsAndUnits(t *testing.T) {
	c := &Calendar{kind: DatePickerDate, view: time.Date(2026, 6, 1, 0, 0, 0, 0, time.Local),
		minDate: testDate("2026-02-10"), maxDate: testDate("2026-11-20")}
	if !c.dateDisabled(testDate("2026-02-09")) || c.dateDisabled(testDate("2026-02-10")) {
		t.Error("date bounds lower edge wrong")
	}
	if !c.dateDisabled(testDate("2026-11-21")) || c.dateDisabled(testDate("2026-11-20")) {
		t.Error("date bounds upper edge wrong")
	}
	if !c.canPrev() || !c.canNext() {
		t.Error("june should have prev and next")
	}
	c.view = time.Date(2026, 2, 1, 0, 0, 0, 0, time.Local)
	if c.canPrev() || !c.canNext() {
		t.Error("february should be first page")
	}
	c.view = time.Date(2026, 11, 1, 0, 0, 0, 0, time.Local)
	if !c.canPrev() || c.canNext() {
		t.Error("november should be last page")
	}
	c.view = time.Date(2020, 1, 1, 0, 0, 0, 0, time.Local)
	c.clampView()
	if c.view.Month() != time.February || c.view.Year() != 2026 {
		t.Errorf("clamped view = %s", c.view.Format("2006-01"))
	}
	// 多月并排: 可见的最后一个月到达 max 页时不能再往后翻
	c.months = 2
	c.view = time.Date(2026, 10, 1, 0, 0, 0, 0, time.Local)
	if c.canNext() {
		t.Error("oct-nov page should not navigate next past max")
	}
	c.view = time.Date(2026, 9, 1, 0, 0, 0, 0, time.Local)
	if !c.canNext() {
		t.Error("sep-oct page should navigate next to oct-nov")
	}

	mc := &Calendar{kind: DatePickerMonth, view: time.Date(2026, 1, 1, 0, 0, 0, 0, time.Local),
		minDate: testDate("2026-03-15"), maxDate: testDate("2026-10-10")}
	if !mc.unitDisabled(testDate("2026-02-01")) || mc.unitDisabled(testDate("2026-03-01")) {
		t.Error("month bounds overlap rule wrong")
	}
	if mc.unitDisabled(testDate("2026-10-01")) || !mc.unitDisabled(testDate("2026-11-01")) {
		t.Error("month bounds upper rule wrong")
	}
	yc := &Calendar{kind: DatePickerYear, disabled: CalendarDisableBefore(testDate("2026-06-01"))}
	if yc.unitDisabled(testDate("2026-01-01")) {
		t.Error("current year should stay enabled when only past is disabled")
	}
	if !yc.unitDisabled(testDate("2025-01-01")) {
		t.Error("past year should be disabled")
	}
}

func TestCalGranLayoutAndUnits(t *testing.T) {
	loc := time.Local
	mc := &Calendar{kind: DatePickerMonth, view: time.Date(2026, 1, 1, 0, 0, 0, 0, loc), months: 1}
	g := mc.geom()
	if u := mc.granUnitAt(0); !u.Equal(time.Date(2026, 1, 1, 0, 0, 0, 0, loc)) {
		t.Errorf("month unit 0 = %v", u)
	}
	rc := mc.granRect(5, g)
	if mc.granCellAt((rc.Left+rc.Right)/2, (rc.Top+rc.Bottom)/2, g) != 5 {
		t.Error("granCellAt center of unit 5 should return 5")
	}
	if got := mc.granLabel(time.Date(2026, 10, 1, 0, 0, 0, 0, loc)); got != "10月" {
		t.Errorf("month label = %q", got)
	}
	qc := &Calendar{kind: DatePickerQuarter, view: time.Date(2026, 1, 1, 0, 0, 0, 0, loc), months: 1}
	if u := qc.granUnitAt(3); !u.Equal(time.Date(2026, 10, 1, 0, 0, 0, 0, loc)) {
		t.Errorf("quarter unit 3 = %v", u)
	}
	if got := qc.granLabel(time.Date(2026, 10, 1, 0, 0, 0, 0, loc)); got != "第4季度" {
		t.Errorf("quarter label = %q", got)
	}
	yc := &Calendar{kind: DatePickerYear, view: time.Date(2026, 1, 1, 0, 0, 0, 0, loc), months: 1}
	if u := yc.granUnitAt(0); u.Year() != 2019 {
		t.Errorf("year unit 0 = %v, want 2019", u)
	}
	if u := yc.granUnitAt(11); u.Year() != 2030 {
		t.Errorf("year unit 11 = %v, want 2030", u)
	}
	if !yc.granEdge(0) || !yc.granEdge(11) || yc.granEdge(1) {
		t.Error("year edge years wrong")
	}
}

func TestDatePickerButtonGeometry(t *testing.T) {
	// 按钮悬停底/命中块必须落在 3px 环带之内: 上下至少留 4px, 高 28 的 sm 也要缩到 20。
	cases := []struct{ h, want int32 }{
		{24, 16}, {28, 20}, {32, 24}, {36, 24}, {40, 24},
	}
	for _, c := range cases {
		got := datePickerButtonSize(c.h)
		if got != c.want {
			t.Errorf("datePickerButtonSize(%d) = %d, want %d", c.h, got, c.want)
		}
		if top := (c.h - got) / 2; top < 4 {
			t.Errorf("height %d button top inset = %d, want >= 4 (ring 3 + 1 gap)", c.h, top)
		}
	}
}

func TestTodayHighlightOptions(t *testing.T) {
	c := &Calendar{}
	WithCalendarTodayHighlight(false)(c)
	if !c.hideToday || !c.todaySet {
		t.Errorf("Calendar false = hide:%v set:%v", c.hideToday, c.todaySet)
	}
	c = &Calendar{}
	WithCalendarTodayHighlight(true)(c)
	if c.hideToday || !c.todaySet {
		t.Errorf("Calendar true = hide:%v set:%v", c.hideToday, c.todaySet)
	}
	d := &DatePicker{}
	WithDatePickerTodayHighlight(false)(d)
	if !d.hideToday || !d.todaySet {
		t.Errorf("DatePicker false = hide:%v set:%v", d.hideToday, d.todaySet)
	}
	d = &DatePicker{}
	WithDatePickerTodayHighlight(true)(d)
	if d.hideToday || !d.todaySet {
		t.Errorf("DatePicker true = hide:%v set:%v", d.hideToday, d.todaySet)
	}
	for _, tc := range []struct {
		kind DatePickerType
		grid bool
	}{
		{DatePickerDate, false}, {DatePickerWeek, false},
		{DatePickerMonth, true}, {DatePickerQuarter, true}, {DatePickerYear, true},
	} {
		if calIsGridKind(tc.kind) != tc.grid {
			t.Errorf("calIsGridKind(%v) = %v, want %v", tc.kind, !tc.grid, tc.grid)
		}
	}
}

func TestCalRangeAfterClickEx(t *testing.T) {
	a, b, c := testDate("2026-01-10"), testDate("2026-01-20"), testDate("2026-01-25")
	early := testDate("2026-01-05")
	late := testDate("2026-02-01")

	nf, nt, end, ok := calRangeAfterClickEx(time.Time{}, time.Time{}, a, false, false)
	if !ok || !nf.Equal(a) || !nt.IsZero() || end != calEditFrom {
		t.Errorf("empty click = %v..%v end=%d ok=%v", nf, nt, end, ok)
	}
	nf, nt, end, ok = calRangeAfterClickEx(a, time.Time{}, b, false, false)
	if !ok || !nf.Equal(a) || !nt.Equal(b) || end != calEditTo {
		t.Errorf("complete click = %v..%v end=%d ok=%v", nf, nt, end, ok)
	}
	// 只有终点(allowEmpty 开区间): 点一格补起点并归一
	nf, nt, end, ok = calRangeAfterClickEx(time.Time{}, b, c, false, false)
	if !ok || !nf.Equal(b) || !nt.Equal(c) || end != calEditFrom {
		t.Errorf("open start click = %v..%v end=%d ok=%v", nf, nt, end, ok)
	}
	nf, nt, end, ok = calRangeAfterClickEx(time.Time{}, b, a, false, false)
	if !ok || !nf.Equal(a) || !nt.Equal(b) || end != calEditFrom {
		t.Errorf("open start backward click = %v..%v end=%d ok=%v", nf, nt, end, ok)
	}
	// 完整区间再点 → 重新开始新起点
	nf, nt, end, ok = calRangeAfterClickEx(a, b, c, false, false)
	if !ok || !nf.Equal(c) || !nt.IsZero() || end != calEditFrom {
		t.Errorf("restart click = %v..%v end=%d ok=%v", nf, nt, end, ok)
	}

	// 锁起点: 只改终点, 早于起点的点选被忽略(不交换)
	nf, nt, end, ok = calRangeAfterClickEx(a, time.Time{}, c, true, false)
	if !ok || !nf.Equal(a) || !nt.Equal(c) || end != calEditTo {
		t.Errorf("lockFrom click = %v..%v end=%d ok=%v", nf, nt, end, ok)
	}
	if nf2, nt2, _, ok2 := calRangeAfterClickEx(a, time.Time{}, early, true, false); ok2 || !nf2.Equal(a) || !nt2.IsZero() {
		t.Errorf("lockFrom early click should be ignored, got %v..%v ok=%v", nf2, nt2, ok2)
	}
	nf, nt, end, ok = calRangeAfterClickEx(time.Time{}, time.Time{}, c, true, false)
	if !ok || !nf.IsZero() || !nt.Equal(c) || end != calEditTo {
		t.Errorf("lockFrom empty start click = %v..%v end=%d ok=%v", nf, nt, end, ok)
	}

	// 锁终点: 只改起点, 晚于终点的点选被忽略
	nf, nt, end, ok = calRangeAfterClickEx(time.Time{}, b, a, false, true)
	if !ok || !nf.Equal(a) || !nt.Equal(b) || end != calEditFrom {
		t.Errorf("lockTo click = %v..%v end=%d ok=%v", nf, nt, end, ok)
	}
	if _, _, _, ok2 := calRangeAfterClickEx(a, b, late, false, true); ok2 {
		t.Error("lockTo late click should be ignored")
	}

	// 两端都锁定: 点选不生效
	if _, _, _, ok2 := calRangeAfterClickEx(a, b, c, true, true); ok2 {
		t.Error("fully locked range should ignore clicks")
	}
}

func TestDatePickerRangeOpenText(t *testing.T) {
	d := &DatePicker{rangeMode: true, rangeTo: testDate("2026-02-09")}
	if got := d.Text(); got != "2026年2月9日" {
		t.Errorf("only end text = %q", got)
	}
	d.rangeFrom = testDate("2026-01-20")
	if got := d.Text(); got != "2026年1月20日 - 2026年2月9日" {
		t.Errorf("full range text = %q", got)
	}
	d.rangeTo = time.Time{}
	if got := d.Text(); got != "2026年1月20日" {
		t.Errorf("only start text = %q", got)
	}
}

func TestDatePickerPreviewDisplay(t *testing.T) {
	// 单选: 悬停显示该日期, 不改值
	d := &DatePicker{kind: DatePickerDate, preview: true}
	d.value = testDate("2026-10-01")
	d.setPreview(testDate("2026-10-22"), time.Time{}, true)
	if got := d.previewDisplay(); got != "2026年10月22日" {
		t.Errorf("single preview = %q", got)
	}
	if !d.Value().Equal(testDate("2026-10-01")) || d.previewOn != true {
		t.Errorf("single preview mutated value=%v on=%v", d.Value(), d.previewOn)
	}
	d.setPreview(time.Time{}, time.Time{}, false)
	if d.previewDisplay() != "" || d.previewOn {
		t.Error("single preview should clear on leave")
	}

	// 范围: 已选起点 → 悬停补终点(早晚归一), 值不变
	r := &DatePicker{rangeMode: true, preview: true, rangeFrom: testDate("2026-01-20")}
	r.setPreview(testDate("2026-01-25"), time.Time{}, true)
	if got := r.previewDisplay(); got != "2026年1月20日 - 2026年1月25日" {
		t.Errorf("range preview forward = %q", got)
	}
	r.setPreview(testDate("2026-01-10"), time.Time{}, true)
	if got := r.previewDisplay(); got != "2026年1月10日 - 2026年1月20日" {
		t.Errorf("range preview backward = %q", got)
	}
	if !r.rangeFrom.Equal(testDate("2026-01-20")) || !r.rangeTo.IsZero() {
		t.Errorf("range preview mutated state = %v..%v", r.rangeFrom, r.rangeTo)
	}
	if got := r.Text(); got != "2026年1月20日" {
		t.Errorf("range preview changed Text = %q", got)
	}

	// 范围: 完整区间再悬停 → 预览单个日期(点击会重新开始)
	r.rangeTo = testDate("2026-02-09")
	r.setPreview(testDate("2026-03-05"), time.Time{}, true)
	if got := r.previewDisplay(); got != "2026年3月5日" {
		t.Errorf("restart preview = %q", got)
	}

	// 范围: 只有终点(空端)→ 悬停补起点并归一
	o := &DatePicker{rangeMode: true, preview: true, rangeTo: testDate("2026-02-09")}
	o.setPreview(testDate("2026-01-10"), time.Time{}, true)
	if got := o.previewDisplay(); got != "2026年1月10日 - 2026年2月9日" {
		t.Errorf("open start preview = %q", got)
	}

	// 锁起点: 早于起点的点选会被忽略 → 不预览
	lf := &DatePicker{rangeMode: true, preview: true, rangeFrom: testDate("2026-01-20"), rangeLock: [2]bool{true, false}}
	lf.setPreview(testDate("2026-01-25"), time.Time{}, true)
	if got := lf.previewDisplay(); got != "2026年1月20日 - 2026年1月25日" {
		t.Errorf("lockFrom preview = %q", got)
	}
	lf.setPreview(testDate("2026-01-10"), time.Time{}, true)
	if got := lf.previewDisplay(); got != "" {
		t.Errorf("lockFrom early preview should be empty, got %q", got)
	}

	// 锁终点: 晚于终点的点选会被忽略 → 不预览
	lt := &DatePicker{rangeMode: true, preview: true, rangeTo: testDate("2026-02-09"), rangeLock: [2]bool{false, true}}
	lt.setPreview(testDate("2026-01-10"), time.Time{}, true)
	if got := lt.previewDisplay(); got != "2026年1月10日 - 2026年2月9日" {
		t.Errorf("lockTo preview = %q", got)
	}
	lt.setPreview(testDate("2026-02-20"), time.Time{}, true)
	if got := lt.previewDisplay(); got != "" {
		t.Errorf("lockTo late preview should be empty, got %q", got)
	}

	// 预设一次给出两端 → 直接显示区间
	p := &DatePicker{rangeMode: true, preview: true}
	p.setPreview(testDate("2026-02-01"), testDate("2026-02-07"), true)
	if got := p.previewDisplay(); got != "2026年2月1日 - 2026年2月7日" {
		t.Errorf("preset preview = %q", got)
	}

	// 可输入形态不预览
	ed := &DatePicker{preview: true, editable: true, previewOn: true, previewFrom: testDate("2026-10-22")}
	if got := ed.previewDisplay(); got != "" {
		t.Errorf("editable preview should be empty, got %q", got)
	}
}

func TestDatePickerShowWeekNumbers(t *testing.T) {
	d := &DatePicker{kind: DatePickerDate}
	if d.showWeekNumbers() {
		t.Error("date kind should hide week numbers by default")
	}
	d.kind = DatePickerWeek
	if !d.showWeekNumbers() {
		t.Error("week kind should show week numbers by default")
	}
	d2 := &DatePicker{kind: DatePickerDate}
	WithDatePickerShowWeek(true)(d2)
	if !d2.showWeekNumbers() {
		t.Error("WithDatePickerShowWeek(true) should enable")
	}
	d3 := &DatePicker{kind: DatePickerWeek}
	WithDatePickerShowWeek(false)(d3)
	if d3.showWeekNumbers() {
		t.Error("WithDatePickerShowWeek(false) should disable even for week kind")
	}

	c := &Calendar{}
	WithCalendarWeekNumbers(false)(c)
	if c.weekNums || !c.weekNumsSet {
		t.Errorf("Calendar week numbers false = nums:%v set:%v", c.weekNums, c.weekNumsSet)
	}
	c = &Calendar{}
	WithCalendarWeekNumbers()(c)
	if !c.weekNums || !c.weekNumsSet {
		t.Errorf("Calendar week numbers default = nums:%v set:%v", c.weekNums, c.weekNumsSet)
	}
}

func TestCalendarPreviewInfo(t *testing.T) {
	// 2026-02-01 是周日; 周一开头时网格首格 = 2026-01-26
	c := &Calendar{kind: DatePickerDate, view: time.Date(2026, 2, 1, 0, 0, 0, 0, time.Local), months: 1, weekStart: time.Monday}
	from, to, ok := c.previewInfo(0, -1)
	if !ok || !from.Equal(testDate("2026-01-26")) || !to.IsZero() {
		t.Errorf("date cell preview = %v..%v ok=%v", from, to, ok)
	}
	from, _, ok = c.previewInfo(7, -1)
	if !ok || !from.Equal(testDate("2026-02-02")) {
		t.Errorf("date cell 7 preview = %v ok=%v", from, ok)
	}

	// 周粒度: 归一到所在周周一
	wc := &Calendar{kind: DatePickerWeek, view: time.Date(2026, 2, 1, 0, 0, 0, 0, time.Local), months: 1, weekStart: time.Monday}
	from, to, ok = wc.previewInfo(0, -1)
	if !ok || !from.Equal(testDate("2026-01-26")) || !to.IsZero() {
		t.Errorf("week preview = %v..%v ok=%v", from, to, ok)
	}

	// 月网格: 第 9 格 = 10 月
	mc := &Calendar{kind: DatePickerMonth, view: time.Date(2026, 1, 1, 0, 0, 0, 0, time.Local), months: 1}
	from, _, ok = mc.previewInfo(9, -1)
	if !ok || !from.Equal(testDate("2026-10-01")) {
		t.Errorf("month grid preview = %v ok=%v", from, ok)
	}

	// 禁用格不预览
	dc := &Calendar{kind: DatePickerDate, view: time.Date(2026, 2, 1, 0, 0, 0, 0, time.Local), months: 1,
		weekStart: time.Monday, disabled: CalendarDisableBefore(testDate("2026-02-15"))}
	if _, _, ok := dc.previewInfo(0, -1); ok {
		t.Error("disabled cell should not preview")
	}

	// 预设页脚: 单选只给起点, 范围给两端
	pc := &Calendar{kind: DatePickerDate, view: time.Date(2026, 3, 1, 0, 0, 0, 0, time.Local), months: 1}
	WithCalendarPresets(CalendarPreset{Label: "x", At: testDate("2026-03-01"), AtTo: testDate("2026-03-07")})(pc)
	from, to, ok = pc.previewInfo(-1, 0)
	if !ok || !from.Equal(testDate("2026-03-01")) || !to.IsZero() {
		t.Errorf("single preset preview = %v..%v ok=%v", from, to, ok)
	}
	if _, _, ok := pc.previewInfo(-1, 1); ok {
		t.Error("non-preset footer index should not preview")
	}
	rc := &Calendar{kind: DatePickerDate, mode: calModeRange, view: time.Date(2026, 3, 1, 0, 0, 0, 0, time.Local), months: 1}
	WithCalendarPresets(CalendarPreset{Label: "x", At: testDate("2026-03-01"), AtTo: testDate("2026-03-07")})(rc)
	from, to, ok = rc.previewInfo(-1, 0)
	if !ok || !from.Equal(testDate("2026-03-01")) || !to.Equal(testDate("2026-03-07")) {
		t.Errorf("range preset preview = %v..%v ok=%v", from, to, ok)
	}
}

func TestDatePickerClearRangeEnd(t *testing.T) {
	var rangeCalls, calCalls, changeCalls, clearCalls, lastEnd int
	var lastFrom, lastTo time.Time
	d := &DatePicker{rangeMode: true, kind: DatePickerDate, rangeFrom: testDate("2026-01-20"), rangeTo: testDate("2026-02-09")}
	d.onRange = func(from, to time.Time) { rangeCalls++; lastFrom, lastTo = from, to }
	d.onCalendar = func(from, to time.Time, end int) { calCalls++; lastEnd = end }
	d.onChange = func(time.Time) { changeCalls++ }
	d.onClear = func() { clearCalls++ }

	// 只清起点
	d.clearRangeEnd(0)
	if !d.rangeFrom.IsZero() || !d.rangeTo.Equal(testDate("2026-02-09")) {
		t.Fatalf("after clear start = %v..%v", d.rangeFrom, d.rangeTo)
	}
	if rangeCalls != 1 || calCalls != 1 || lastEnd != 0 || changeCalls != 0 || clearCalls != 0 {
		t.Errorf("clear start callbacks: range=%d cal=%d end=%d change=%d clear=%d", rangeCalls, calCalls, lastEnd, changeCalls, clearCalls)
	}
	if lastTo.IsZero() || !lastFrom.IsZero() {
		t.Errorf("clear start onRange args = %v..%v", lastFrom, lastTo)
	}
	if got := d.Text(); got != "2026年2月9日" {
		t.Errorf("after clear start text = %q", got)
	}
	// 只剩终点再清终点 → 整范围清空(OnChange 零值 + OnRangeChange + OnClear)
	d.clearRangeEnd(1)
	if !d.rangeFrom.IsZero() || !d.rangeTo.IsZero() {
		t.Fatalf("after clear end = %v..%v", d.rangeFrom, d.rangeTo)
	}
	if rangeCalls != 2 || calCalls != 1 || changeCalls != 1 || clearCalls != 1 {
		t.Errorf("clear end callbacks: range=%d cal=%d change=%d clear=%d", rangeCalls, calCalls, changeCalls, clearCalls)
	}
	if d.Text() != "" {
		t.Errorf("after clear both text = %q", d.Text())
	}
}

func TestDatePickerRangeDone(t *testing.T) {
	a, b := testDate("2026-01-10"), testDate("2026-01-20")
	d := &DatePicker{rangeMode: true}
	if d.rangeDone(a, time.Time{}) || !d.rangeDone(a, b) {
		t.Error("default rangeDone should depend on end")
	}
	d.rangeLock = [2]bool{true, false}
	if d.rangeDone(a, time.Time{}) || d.rangeDone(time.Time{}, time.Time{}) || !d.rangeDone(time.Time{}, b) {
		t.Error("lockFrom rangeDone should depend on end (start locked)")
	}
	d.rangeLock = [2]bool{false, true}
	if d.rangeDone(time.Time{}, b) || !d.rangeDone(a, time.Time{}) || d.rangeDone(time.Time{}, time.Time{}) {
		t.Error("lockTo rangeDone should depend on start")
	}
}

func TestCalIndexAtGapSnap(t *testing.T) {
	loc := time.Local
	c := &Calendar{kind: DatePickerDate, view: time.Date(2026, 2, 1, 0, 0, 0, 0, loc), months: 1, weekStart: time.Monday}
	g := c.geom()
	mx := g.monthsLeft
	row0Y := g.gridTop + g.cell/2
	x3 := mx + g.weekW + 3*g.cell + g.cell/2
	if got := c.indexAt(x3, row0Y); got != 3 {
		t.Errorf("cell (row0,col3) = %d, want 3", got)
	}
	// 行间隙中点 → 归下一行(等距归后一行), 不返回 -1
	if g.rowGap > 0 {
		yMid := g.gridTop + g.cell + g.rowGap/2
		if got := c.indexAt(x3, yMid); got != 7+3 {
			t.Errorf("row gap = %d, want %d", got, 7+3)
		}
		if got := c.indexAt(x3, g.gridTop+g.cell); got != 3 {
			t.Errorf("row0 bottom edge = %d, want 3", got)
		}
	}
	// 网格上下边界之外 → -1
	if got := c.indexAt(x3, g.gridTop-1); got != -1 {
		t.Errorf("above grid = %d, want -1", got)
	}
	gridH := int32(calRows)*g.cell + int32(calRows-1)*g.rowGap
	if got := c.indexAt(x3, g.gridTop+gridH); got != -1 {
		t.Errorf("below grid = %d, want -1", got)
	}
	if got := c.indexAt(mx-1, row0Y); got != -1 {
		t.Errorf("left of grid = %d, want -1", got)
	}
	if got := c.indexAt(mx+g.monthW, row0Y); got != -1 {
		t.Errorf("right of single month = %d, want -1", got)
	}

	// 周数列列内归到当天第一列(不出现死区)
	w := &Calendar{kind: DatePickerWeek, view: time.Date(2026, 2, 1, 0, 0, 0, 0, loc), months: 1, weekStart: time.Monday, weekNums: true}
	wg := w.geom()
	if got := w.indexAt(wg.monthsLeft+1, wg.gridTop+wg.cell/2); got != 0 {
		t.Errorf("week number column = %d, want 0", got)
	}

	// 两个月并排: 月间 gap 归到较近的月块(等距归后一块)
	m2 := &Calendar{kind: DatePickerDate, view: time.Date(2026, 2, 1, 0, 0, 0, 0, loc), months: 2, weekStart: time.Monday}
	mg := m2.geom()
	gapY := mg.gridTop + mg.cell/2
	if got := m2.indexAt(mg.monthsLeft+mg.monthW+mg.monthGap/2, gapY); got != int32(calRows*7) {
		t.Errorf("month gap near left = %d, want %d", got, calRows*7)
	}
	if got := m2.indexAt(mg.monthsLeft+mg.monthW+mg.monthGap/2-1, gapY); got != 6 {
		t.Errorf("month gap near left block = %d, want 6", got)
	}
}

func TestCalGranCellAtGapSnap(t *testing.T) {
	loc := time.Local
	c := &Calendar{kind: DatePickerMonth, view: time.Date(2026, 1, 1, 0, 0, 0, 0, loc), months: 1}
	g := c.geom()
	x0, y0, cellW, cellH, gap, cols, rows, _ := c.granLayout(g)
	cx := x0 + cellW/2 + 2*(cellW+gap)
	cy := y0 + cellH/2
	if got := c.granCellAt(cx, cy, g); got != 2 {
		t.Errorf("grid cell 2 center = %d, want 2", got)
	}
	if gap > 0 {
		if got := c.granCellAt(x0+cellW+gap/2, cy, g); got != 1 {
			t.Errorf("grid column gap = %d, want 1", got)
		}
		if got := c.granCellAt(x0+cellW/2, y0+cellH+gap/2, g); got != cols {
			t.Errorf("grid row gap = %d, want %d", got, cols)
		}
	}
	totalH := int32(rows)*cellH + int32(rows-1)*gap
	if got := c.granCellAt(x0-1, cy, g); got != -1 {
		t.Errorf("left of grid = %d, want -1", got)
	}
	if got := c.granCellAt(cx, y0+totalH, g); got != -1 {
		t.Errorf("below grid = %d, want -1", got)
	}

	qc := &Calendar{kind: DatePickerQuarter, view: time.Date(2026, 1, 1, 0, 0, 0, 0, loc), months: 1}
	qg := qc.geom()
	qx0, qy0, qcw, qch, qgap, _, _, _ := qc.granLayout(qg)
	if qgap > 0 {
		if got := qc.granCellAt(qx0+qcw+qgap/2, qy0+qch/2, qg); got != 1 {
			t.Errorf("quarter col gap = %d, want 1", got)
		}
	}
}
