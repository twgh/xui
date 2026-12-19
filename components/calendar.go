package ui

import (
	"fmt"
	"math"
	"strconv"
	"time"

	"github.com/twgh/xcgui/app"
	"github.com/twgh/xcgui/wapi"
	"github.com/twgh/xcgui/widget"
	"github.com/twgh/xcgui/window"
	"github.com/twgh/xcgui/xc"
	"github.com/twgh/xcgui/xcc"
	"github.com/twgh/xui"
	"github.com/twgh/xui/icons"
)

// Calendar 月历卡片: 完全自绘(shadcn calendar 语义), 无原生 MonthCal 载体 ——
// 原生月历的格子是 DLL 内绘制, 圆角/格子比例/标题位置全部不可控(探针实测:
// BkM 的 SetRectRoundAngle 对项背景无效, 选中格只能是直角大色块), 做不到
// rounded-md + 32×32 方格的视觉, 所以这里把日期计算、命中、hover 都自己做。
//
// 除日粒度外还支持 DatePickerType 指定的四种粒度(周 / 月 / 季 / 年), 由
// WithCalendarType 配置; 下方注释默认按日粒度描述, 粒度面板见各 paint* 函数。
//
// 与 shadcn calendar.tsx(react-day-picker v9 的 classNames)对齐:
//   - 卡片: bg-popover rounded-lg + ring-1 ring-foreground/10(popover 弹层同款皮肤);
//   - 标题行高 = 格高(32), 月份文字居中 font-medium text-sm, 左右各一个
//     ghost 翻页按钮(size-8 rounded-md, 悬停 bg-accent, chevron 图标);
//   - 星期行 text-[0.8rem] text-muted-foreground, 列宽 = 格宽;
//   - 日期格 32×32, 圆角 rounded-md(= 本主题 RadiusSm, 6), text-sm: 选中 bg-primary +
//     text-primary-foreground, 今天 bg-accent(WithCalendarTodayHighlight(false) 可关,
//     月 / 季 / 年网格默认关), 悬停 bg-accent(带 150ms 过渡),
//     非本月 text-muted-foreground;
//   - 固定 6 行: 月份切换时卡片高度不跳(弹层尺寸恒定), 越界日期按 outside 显示。
//   - **范围选择**(mode="range"): 两次点击落 from/to(第二次早于第一次时自动交换),
//     区间中段 bg-accent + 文字 accent-foreground, 两端实心 primary; 完整选中后再点
//     是"重新开始"。区间两端同一天时只画一个实心格(react-day-picker 的 addToRange 语义)。
//   - **多个月**(numberOfMonths): 1~4 个月并排(默认 1), 翻页按钮在整块左右两端,
//     每个月各有自己的年月下拉; 点击只改被点的那个月。
//   - **周数**(showWeekNumber): 每月左侧多一列 ISO 周数(周一为一周起点;
//     周日开头的行取该行里的周一算周数), 宽度 = 一个格子。
//   - **年月可选**: 标题行拆成 "2026年 ⌄" / "10月 ⌄" 两个热区, 点开是贴着标题的自绘
//     下拉列表(月 12 项, 年 = 视图年 ±50 可配), 滚轮滚动 + 2px 滚动条, 当前值右侧打勾;
//     改动只切显示月份, 不动选中日期(react-day-picker 的 captionLayout="dropdown" 语义);
//   - **纯文字标题**: WithCalendarCaptionLabel 把标题行改成单个"2026年10月"
//     (captionLayout="label", 上游默认), 无年月热区与 chevron; 不设置时仍是年月下拉。
//   - **隐藏越界日期**: WithCalendarHideOutsideDays 对应 showOutsideDays=false,
//     本月之外的格子留空、不可点、无悬停(6 行网格高度不变)。
//   - **禁用日期**: WithCalendarDisabled 传判定函数(内置禁用过去 / 未来 / 周末 / 日期数组 /
//     组合 helper), 禁用格 text-muted-foreground opacity-50, 不可点、无悬停、不参与选中;
//     预订日期这类"仍显示但划线"用 WithCalendarStrike(不参与命中判定)。
//   - **页脚 / 预设**: WithCalendarFooter / WithCalendarFooterToday / WithCalendarPresets;
//     页脚自动换行(按钮数多时高度跟着涨), 项自绘(幽灵按钮, 悬停 bg-accent)。
type Calendar struct {
	*widget.Element

	kind         DatePickerType // 选择粒度(日/周/月/季/年), 默认日
	view         time.Time      // 当前页锚点(日/周: 第一个可见月 1 号; 月/季: 年内 1 月 1 日; 年: 十年段首年 1 月 1 日)
	sel          time.Time      // 单选选中日期, 零值 = 未选择
	weekStart    time.Weekday   // 一周起始日, 默认周一(中文习惯)
	onSelect     func(time.Time)
	flat         bool                 // 不画卡片底/边框(由所在弹层负责), 供 popover 内嵌
	disabled     func(time.Time) bool // 禁用日期判定, nil = 全部可选
	minDate      time.Time            // 最小可选日期(同时限制面板切换范围)
	maxDate      time.Time            // 最大可选日期
	onViewChange func(time.Time)      // 用户翻页 / 下拉开合切换面板后的回调

	hideOutside  bool  // showOutsideDays=false: 不画/不响应本月之外的日期格
	hideToday    bool  // 不画"今天"或当前粒度单元高亮(网格默认关, 日/周默认开)
	todaySet     bool  // WithCalendarTodayHighlight 显式设置过
	captionLabel bool  // captionLayout="label": 标题只显示年月文字, 无下拉热区
	cellPx       int32 // 显式指定的格子像素(--cell-size), 0 = 按元素宽度等比缩放

	mode        int // calModeSingle / calModeRange
	months      int // 并排显示几个月(1~4)
	weekNums    bool
	weekNumsSet bool // WithCalendarWeekNumbers 显式设置过(周粒度就不再强制打开)
	rangeFrom   time.Time
	rangeTo     time.Time
	onRange     func(from, to time.Time)
	// 范围端点锁定(对应 antd RangePicker 的 disabled: [from, to]): 锁定端不可被面板
	// 点击改写, 只改另一端; 锁定端始终保留原值(不会因排序交换而改掉).
	lockFrom, lockTo bool
	// onRangeEdit 在面板点选(含键盘)改动范围端点后通知改动了哪一端: 0 = 起点, 1 = 终点.
	// 预设 / 今天页脚一次落两端, 不触发.
	onRangeEdit func(from, to time.Time, end int)
	strike      func(time.Time) bool // 划线日期(预订/占用), 不影响可点性

	// 悬停预览(对应 antd previewValue): 鼠标悬停日期格 / 粒度单元 / 预设时通知候选值,
	// 移出或打开下拉时通知 ok=false; onPreview 为 nil 时不做任何事.
	onPreview   func(from, to time.Time, ok bool)
	previewOn   bool
	previewFrom time.Time
	previewTo   time.Time
	footPreset  map[int]CalendarPreset // 页脚项索引 → 预设(悬停预览要解析预设区间)

	// ---- 页脚 ----
	footer      []CalendarFooterItem
	autoH       bool // 构造时未指定高度: 增删页脚项时元素自己长高 / 缩回
	syncPending bool // 已预约一次"按宽度重算高度"(尺寸事件里不能直接重入布局)

	// ---- 年月下拉 ----
	yearFrom, yearTo int     // 年份范围, 0/0 = 视图年 ±50
	dropKind         int     // calDropNone / calDropYear / calDropMonth
	dropMonth        int     // 下拉所属的月份块索引(多个月时只改这一块)
	dropVals         []int   // 下拉项的值(年份或 1..12 的月份)
	dropScroll       int32   // 滚动偏移(像素, 吸附到整行)
	dropRowH         int32   // 行高(按可用高度自适应, 保证 12 行放得下)
	dropViewH        int32   // 可视高度
	dropContentH     int32   // 内容总高
	dropRect         xc.RECT // 面板矩形(客户区坐标)
	dropPad          int32   // 面板内边距(随元素缩放)

	// 绘制时更新的热区几何(命中判定直接复用, 客户区坐标)
	hdrYear, hdrMonth []xc.RECT
	footRects         []xc.RECT

	hoverIdx  int32 // 悬停的格子索引(月份块*42 + 0..41), -1 = 无
	hoverBtn  int32 // 悬停的翻页按钮(0 上/1 下), -1 = 无
	hoverHead int32 // 悬停的标题热区(块*2 + 0 年/1 月), -1 = 无
	hoverDrop int32 // 悬停的下拉项索引, -1 = 无
	hoverFoot int32 // 悬停的页脚项索引, -1 = 无

	// ---- 键盘网格(react-day-picker 的 CalendarDayButton 键盘语义) ----
	hasFocus bool      // 本元素持有焦点
	focusDay time.Time // 键盘焦点落在哪一天(方向键移动它, Enter/空格才选中)
	hWindow  int       // 挂 KeyDown 的宿主窗口(见 installKeys)
	keyID    int
	ringRect xc.RECT // 焦点环矩形(绘制时由 paintDay 记下, paintMonth 末尾统一画)
	ringOn   bool
}

// 选择模式。
const (
	calModeSingle = iota
	calModeRange
)

// DatePickerType 是日期选择粒度（对应 antd DatePicker 的 picker）: 日 / 周 / 月 / 季 / 年。
// 定义在 calendar.go 是因为 calendar 组件单独安装时只带本文件。
type DatePickerType int

const (
	DatePickerDate    DatePickerType = iota // 日（默认月历）
	DatePickerWeek                          // 周（整行选择）
	DatePickerMonth                         // 月（12 月网格）
	DatePickerQuarter                       // 季度（4 格网格）
	DatePickerYear                          // 年（十年段 12 格网格）
)

func calNormKind(t DatePickerType) DatePickerType {
	if t < DatePickerDate || t > DatePickerYear {
		return DatePickerDate
	}
	return t
}

func calIsGridKind(t DatePickerType) bool {
	return t == DatePickerMonth || t == DatePickerQuarter || t == DatePickerYear
}

// calCanonical 把日期归一到粒度的规范值: 日 = 当天零点; 周 = 该周周一(ISO);
// 月 = 月首日; 季 = 季首日; 年 = 1 月 1 日。
func calCanonical(t time.Time, typ DatePickerType) time.Time {
	if t.IsZero() {
		return time.Time{}
	}
	d := calDay(t)
	switch typ {
	case DatePickerWeek:
		off := (int(d.Weekday()) + 6) % 7 // 周一 = 0
		return d.AddDate(0, 0, -off)
	case DatePickerMonth:
		return time.Date(d.Year(), d.Month(), 1, 0, 0, 0, 0, d.Location())
	case DatePickerQuarter:
		m := time.Month(((int(d.Month())-1)/3)*3 + 1)
		return time.Date(d.Year(), m, 1, 0, 0, 0, 0, d.Location())
	case DatePickerYear:
		return time.Date(d.Year(), time.January, 1, 0, 0, 0, 0, d.Location())
	default:
		return d
	}
}

// calSameUnit 报告两个日期是否属于同一个粒度单元。
func calSameUnit(a, b time.Time, typ DatePickerType) bool {
	if a.IsZero() || b.IsZero() {
		return false
	}
	if typ == DatePickerWeek || calIsGridKind(typ) {
		return calCanonical(a, typ).Equal(calCanonical(b, typ))
	}
	return calSameDay(a, b)
}

// calUnitSpan 返回日期所在粒度单元的首尾两天(日粒度同一天)。
func calUnitSpan(t time.Time, typ DatePickerType) (time.Time, time.Time) {
	c := calCanonical(t, typ)
	if c.IsZero() {
		return c, c
	}
	switch typ {
	case DatePickerWeek:
		return c, c.AddDate(0, 0, 6)
	case DatePickerMonth:
		return c, c.AddDate(0, 1, -1)
	case DatePickerQuarter:
		return c, c.AddDate(0, 3, -1)
	case DatePickerYear:
		return c, c.AddDate(1, 0, -1)
	default:
		return c, c
	}
}

// calPageAnchor 返回 t 所在面板页的锚点: 日 / 周 = 所在月 1 号; 月 / 季 = 所在年 1 月 1 日;
// 年 = 所在十年段首年 1 月 1 日。
func calPageAnchor(t time.Time, typ DatePickerType) time.Time {
	if t.IsZero() {
		return time.Time{}
	}
	d := calDay(t)
	switch typ {
	case DatePickerYear:
		y := (d.Year() / 10) * 10
		return time.Date(y, time.January, 1, 0, 0, 0, 0, d.Location())
	case DatePickerMonth, DatePickerQuarter:
		return time.Date(d.Year(), time.January, 1, 0, 0, 0, 0, d.Location())
	default:
		return time.Date(d.Year(), d.Month(), 1, 0, 0, 0, 0, d.Location())
	}
}

// calAddUnit 把日期按粒度平移 n 个单元(返回规范值)。
func calAddUnit(t time.Time, n int, typ DatePickerType) time.Time {
	c := calCanonical(t, typ)
	if c.IsZero() {
		c = calDay(time.Now())
	}
	switch typ {
	case DatePickerWeek:
		return c.AddDate(0, 0, 7*n)
	case DatePickerMonth:
		return c.AddDate(0, n, 0)
	case DatePickerQuarter:
		return c.AddDate(0, 3*n, 0)
	case DatePickerYear:
		return c.AddDate(n, 0, 0)
	default:
		return c.AddDate(0, 0, n)
	}
}

// 年月下拉面板类型。
const (
	calDropNone = iota
	calDropYear
	calDropMonth
)

// 月历几何(逻辑像素, 设计基准)。cell 取 28 = shadcn 默认 --cell-size: --spacing(7)。
//
// 真正落地的是 calGeom: 以宽度为缩放比把这里的每个值等比放大, 所以把元素拉大时
// 格子/内边距/字号一起变大, 不会只剩空白。默认就是基准的 1:1 尺寸(上游默认),
// 需要更大的格子用 WithCalendarCellSize 显式放大, 而不是抬默认缩放。
const (
	calCell     int32 = 28
	calPad      int32 = 8 // 卡片内边距 p-2
	calTitleH   int32 = 28
	calWeekH    int32 = 26
	calRowGap   int32 = 2 // 行间距 mt-2(元素偏高时按剩余空间均摊)
	calGapTitle int32 = 4 // 标题行 → 星期行
	calGapWeek  int32 = 4 // 星期行 → 日期区
	calRows     int   = 6

	calMonthGap  int32 = 16 // 多个月之间的 gap-4
	calMaxMonths int   = 4

	calFootH      int32 = 37 // 页脚: 1px 分隔线 + 上 6 + 按钮 24 + 下 6
	calFootGap    int32 = 8  // 页脚项间距
	calFootBtnH   int32 = 24 // 页脚按钮高(ghost size-sm)
	calFootPadTop int32 = 6
	calFootPadBot int32 = 6
	calFootRowGap int32 = 4
	calFootPadX   int32 = 8  // 页脚按钮左右内边距(px-2)
	calDropPad    int32 = 4  // 下拉面板内边距 p-1
	calDropGap    int32 = 2  // 标题 → 面板
	calDropRowMin int32 = 16 // 行高下限(再小就滚动)
	calDropRowMax int32 = 26 // 行高上限
	calDropMinW   int32 = 72 // 面板最小宽度
	calMonthInner int32 = 7 * calCell
	calBaseW      int32 = calPad*2 + calMonthInner // 单月基准宽 212
	calBaseH      int32 = calPad*2 + calTitleH + calGapTitle + calWeekH + calGapWeek +
		int32(calRows)*calCell + int32(calRows-1)*calRowGap // 256
	calDefaultScale = 1.0
)

// hover 过渡键: 日期格用 0..(months*42-1), 其余从 1000 起(不要互相撞车,
// 撞了会共用过渡值; 1000 以下留给最多 4 个月的 168 个格子)。
const (
	calHoverPrev int32 = 1000
	calHoverNext int32 = 1001
	calHoverHead int32 = 1010 // 1010 + 块*2 + 0 年/1 月
	calHoverFoot int32 = 1100 // 1100+i: 页脚项
	calHoverDrop int32 = 1200 // 1200+i: 下拉项(年份最多 100+ 项, 不会撞到页脚)
)

// calMetrics 是由宽度、月数、周数列决定的整套固定尺寸(不含高度相关的行距)。
type calMetrics struct {
	s      float64
	pad    int32
	cell   int32
	weekW  int32
	monthW int32

	titleH   int32
	weekH    int32
	rowGap   int32
	gapTitle int32
	gapWeek  int32
	monthGap int32

	footPadTop int32
	footPadX   int32
	footBtnH   int32
	footGap    int32
	footRowGap int32
	footPadBot int32
}

// calGeom 是一次布局算出的整套几何: 宽度决定缩放比(格子/内边距/字号), 高度决定
// 6 行日期的行距(多出来的空间均摊到行间, 于是整块日期区始终铺满到页脚之上)。
// 绘制与命中判定共用同一套值, 保证"看到哪就能点到哪"。
type calGeom struct {
	calMetrics

	foot       calFooterLayout
	footH      int32
	gridTop    int32
	monthsLeft int32
	monthsW    int32
	rowGap     int32
}

// calFooterLayout 是页脚换行后的布局(行号分组 + 每项宽度 + 总高)。
type calFooterLayout struct {
	widths []int32
	rows   [][]int32
	rowH   int32
	rowGap int32
	padTop int32
	padBot int32
	totalH int32
}

// fontPx 按缩放比换算字号(主题字号是 14px 档, 元素放大后文字跟着放大)。
func (m calMetrics) fontPx(base int32) int32 {
	v := int32(math.Round(float64(base) * m.s))
	if v < 6 {
		v = 6
	}
	return v
}

func calClampMonths(months int) int {
	if months < 1 {
		return 1
	}
	if months > calMaxMonths {
		return calMaxMonths
	}
	return months
}

// calBaseTotalWidth 返回指定月数/周数列的基准总宽(未缩放)。
func calBaseTotalWidth(months int, weekNumbers bool) int32 {
	months = calClampMonths(months)
	inner := calMonthInner
	if weekNumbers {
		inner += calCell
	}
	return calPad*2 + int32(months)*inner + int32(months-1)*calMonthGap
}

// calScaleFor 由元素宽度反推等比缩放比例; cellPx > 0 时直接用"指定格子像素 ÷ 基准格子"
// (WithCalendarCellSize), 不再跟随宽度。
func calScaleFor(width int32, months int, weekNumbers bool, cellPx int32) float64 {
	if cellPx > 0 {
		return float64(cellPx) / float64(calCell)
	}
	if width <= 0 {
		return calDefaultScale
	}
	s := float64(width) / float64(calBaseTotalWidth(months, weekNumbers))
	if s <= 0 {
		return calDefaultScale
	}
	return s
}

// calCellScaleFits 报告按缩放 s 算出来的格子能不能在 width 里排下(含内边距与月间距)。
func calCellScaleFits(width int32, months int, cols int32, s float64) bool {
	px := func(v int32) int32 { return int32(math.Round(float64(v) * s)) }
	need := px(calCell)*int32(months)*cols + 2*px(calPad) + int32(months-1)*px(calMonthGap)
	return need <= width
}

// calMetricsFor 算固定尺寸。实际月份内容宽度可能与设想的宽度差 1~2px(取整), 绘制时居中。
// cellPx > 0 表示格子尺寸被显式指定(见 WithCalendarCellSize), 0 = 按宽度等比缩放。
func calMetricsFor(width int32, months int, weekNumbers bool, cellPx int32) calMetrics {
	months = calClampMonths(months)
	cols := int32(7)
	if weekNumbers {
		cols = 8
	}
	s := calScaleFor(width, months, weekNumbers, cellPx)
	// 指定了格子尺寸(WithCalendarCellSize)但元素宽度放不下时**整块退回按宽度等比缩放**:
	// 只把格子退回去、内边距与字号仍按指定格子放大, 就又变回"只放大了字"。这条兜底是
	// 给"只加了格子尺寸、没把元素宽度一起放大"的调用方留的(硬按指定格子画会整块溢出)。
	if cellPx > 0 && !calCellScaleFits(width, months, cols, s) {
		s = calScaleFor(width, months, weekNumbers, 0)
	}
	px := func(v int32) int32 { return int32(math.Round(float64(v) * s)) }
	pad := px(calPad)
	monthGap := px(calMonthGap)
	// 格子宽: 固定格子放得下时就是它, 这时宽度只决定左右留白(见 calGeom.monthsLeft 的
	// 居中); 否则按"可用宽度均分"算 —— 先把四舍五入吃掉的零头留在两侧, 而不是从格子里
	// 扣, 否则默认宽(212 / 240)会从 28 掉到 27, 6 行下来整卡矮 6px。
	var cell int32
	avail := width - 2*pad - int32(months-1)*monthGap
	if avail <= 0 {
		avail = int32(months) * cols * px(calCell)
	}
	if cellPx > 0 {
		cell = px(calCell)
	} else {
		cell = avail / (int32(months) * cols)
	}
	if cell <= 0 {
		cell = px(calCell)
	}
	monthW := cols * cell
	weekW := int32(0)
	if weekNumbers {
		weekW = cell
	}
	return calMetrics{
		s:          s,
		pad:        pad,
		cell:       cell,
		weekW:      weekW,
		monthW:     monthW,
		titleH:     px(calTitleH),
		weekH:      px(calWeekH),
		rowGap:     px(calRowGap),
		gapTitle:   px(calGapTitle),
		gapWeek:    px(calGapWeek),
		monthGap:   monthGap,
		footPadTop: px(calFootPadTop),
		footPadX:   px(calFootPadX),
		footBtnH:   px(calFootBtnH),
		footGap:    px(calFootGap),
		footRowGap: px(calFootRowGap),
		footPadBot: px(calFootPadBot),
	}
}

// calBaseHeight 返回不含页脚的自然高度(6 行固定)。
func calBaseHeight(m calMetrics) int32 {
	return 2*m.pad + m.titleH + m.gapTitle + m.weekH + m.gapWeek +
		int32(calRows)*m.cell + int32(calRows-1)*m.rowGap
}

// NaturalWidth 返回**本元素**当前配置下的自然宽度(含 WithCalendarCellSize 与周数列)。
//
// 布局里要把日历宽度锁成默认值时用它, 别用包级的 `CalWidth()`: 那个不知道元素自己的
// 格子尺寸, 会把 WithCalendarCellSize 放大过的日历又压回默认宽度(格子被挤回原尺寸,
// 只有内边距与字号变大, 看起来像"只放大了字")。
func (c *Calendar) NaturalWidth() int32 {
	if c == nil {
		return 0
	}
	return calDefaultWidth(calClampMonths(c.months), c.weekNums, c.cellPx)
}

// NaturalHeight 返回本元素当前配置下的自然高度(按 NaturalWidth 换算, 含页脚)。
func (c *Calendar) NaturalHeight() int32 {
	if c == nil {
		return 0
	}
	return c.naturalHeightFor(c.NaturalWidth())
}

// CalWidth 返回单月、无周数列的默认宽度(逻辑像素, 212)。
func CalWidth() int32 { return CalWidthFor(1) }

// CalWidthFor 返回指定月数的默认宽度(不含周数列)。多个月时额外加月间距。
func CalWidthFor(months int) int32 {
	return int32(math.Round(float64(calBaseTotalWidth(months, false)) * calDefaultScale))
}

// CalWidthForWeekNumbers 返回启用周数列时的默认宽度(每月多占一格)。
// 外部布局要固定宽度时用它, 否则元素被拉伸后格子会跟着放大。
func CalWidthForWeekNumbers(months int) int32 {
	return int32(math.Round(float64(calBaseTotalWidth(months, true)) * calDefaultScale))
}

// CalHeight 返回单月默认高度(逻辑像素, 不含页脚; 256)。
func CalHeight() int32 { return CalHeightFor(CalWidth()) }

// CalHeightFor 返回指定宽度下、单月的自然高度(不含页脚)。
func CalHeightFor(width int32) int32 { return CalHeightForMonths(width, 1) }

// CalHeightForMonths 返回指定宽度与月数下的自然高度(不含页脚、不含周数列)。
// 多个月是并排的, 高度只跟单月宽度有关, 所以宽度要传整块宽度、月数传并排数量。
func CalHeightForMonths(width int32, months int) int32 {
	if width <= 0 {
		width = CalWidthFor(months)
	}
	return calBaseHeight(calMetricsFor(width, months, false, 0))
}

// calHeightForCell 是 CalHeightForMonths 的内部版本: cellPx > 0 时按显式格子尺寸算
// (DatePicker 弹层用它把弹层与月历一起放大)。
func calHeightForCell(width int32, months int, cellPx int32) int32 {
	if width <= 0 {
		width = calDefaultWidth(months, false, cellPx)
	}
	return calBaseHeight(calMetricsFor(width, months, false, cellPx))
}

// CalFooterHeightFor 返回指定宽度下页脚的高度(单行基准)。页脚按钮较多换行时,
// 实际高度以元素自撑(cy 传 0)为准。
func CalFooterHeightFor(width int32) int32 { return CalFooterHeightForMonths(width, 1) }

// CalFooterHeightForMonths 返回指定宽度与月数下的页脚高度(单行基准, 用于显式指定
// 元素高度时预留; 页脚会换行时请把 cy 传 0 让组件按内容自撑)。
func CalFooterHeightForMonths(width int32, months int) int32 {
	if width <= 0 {
		width = CalWidthFor(months)
	}
	m := calMetricsFor(width, months, false, 0)
	return int32(math.Round(float64(calFootH) * m.s))
}

// CalFooterHeight 返回默认宽度下启用页脚时卡片额外增加的高度(逻辑像素, 41)。
func CalFooterHeight() int32 {
	return int32(math.Round(float64(calFootH) * calDefaultScale))
}

// CalendarFooterItem 页脚项: Text 是显示文本; OnClick 非空时是可点按钮(悬停有底),
// 为空时是纯文本; Disabled 只对按钮生效。
type CalendarFooterItem struct {
	Text     string
	OnClick  func()
	Disabled bool
}

// CalendarPreset 是页脚预设按钮: 三种取值方式(按优先级):
//   - Fn != nil: 每次点击时求值, from 为单选/范围起点, to 为范围终点;
//   - At 非零: 具体日期; 范围模式用 AtTo(为 0 时按起止同一天处理);
//   - 否则按相对今天的天数: 单选模式只用 Days; 范围模式 from = 今天+Days, to = 今天+To。
type CalendarPreset struct {
	Label string
	Days  int
	To    int
	At    time.Time
	AtTo  time.Time
	Fn    func() (from, to time.Time)
}

// CalPreset 是 CalendarPreset 的简写构造。
func CalPreset(label string, days, to int) CalendarPreset {
	return CalendarPreset{Label: label, Days: days, To: to}
}

// CalendarOption 月历配置项。
type CalendarOption func(*Calendar)

// WithCalendarSelected 设置初始选中日期。
func WithCalendarSelected(t time.Time) CalendarOption {
	return func(c *Calendar) { c.sel = t }
}

// WithCalendarRange 启用范围选择模式(mode="range")。范围未选完时只高亮起点,
// 第二次点击补齐区间; 再点一次重新开始。
func WithCalendarRange() CalendarOption {
	return func(c *Calendar) { c.mode = calModeRange }
}

// WithCalendarSelectedRange 启用范围模式并设置初始区间(只传 from 时区间未完成)。
// to 早于 from 时自动交换。
func WithCalendarSelectedRange(from, to time.Time) CalendarOption {
	return func(c *Calendar) {
		c.mode = calModeRange
		c.rangeFrom, c.rangeTo = calNormalizeRange(from, to)
	}
}

// WithCalendarMonths 设置并排显示的月数(numberOfMonths, 1~4)。
func WithCalendarMonths(n int) CalendarOption {
	return func(c *Calendar) { c.months = calClampMonths(n) }
}

// WithCalendarHideOutsideDays 不显示本月之外的日期格(showOutsideDays=false):
// 格子位置仍然保留(6 行网格高度不变), 但不画数字、不可点、无悬停。
func WithCalendarHideOutsideDays() CalendarOption {
	return func(c *Calendar) { c.hideOutside = true }
}

// WithCalendarTodayHighlight 设置是否高亮"今天"(日 / 周)或当前粒度单元
// (月 / 季 / 年). 默认日 / 周高亮今天, 月 / 季 / 年网格不高亮当前单元(网格里
// 选中与范围已用主色 / 色带, 再标浅灰当前月容易混淆); 传 false 可关闭日 / 周的
// 今天高亮, 网格模式传 true 可重新打开.
func WithCalendarTodayHighlight(on bool) CalendarOption {
	return func(c *Calendar) { c.hideToday = !on; c.todaySet = true }
}

// WithCalendarCaptionLabel 标题行只显示年月文字(captionLayout="label", 上游默认):
// 不拆日期热区、没有下拉 chevron, 换月仍用左右箭头。
func WithCalendarCaptionLabel() CalendarOption {
	return func(c *Calendar) { c.captionLabel = true }
}

// WithCalendarWeekNumbers 在每月左侧显示 ISO 周数(showWeekNumber)。
// 不带参数或传 true 打开, 传 false 关闭(周粒度默认带周数列, 显式传 false 可关掉).
func WithCalendarWeekNumbers(on ...bool) CalendarOption {
	return func(c *Calendar) {
		c.weekNums = len(on) == 0 || on[0]
		c.weekNumsSet = true
	}
}

// WithCalendarOnPreview 注册悬停预览回调(对应 antd previewValue): 鼠标悬停可选日期格 /
// 粒度单元时传 (该单元日期, 零值, true); 悬停预设页脚时传 (预设起点, 预设终点, true;
// 单选模式终点为零值); 移出日历或打开年月下拉时传 (零, 零, false). 只读通知不写值.
func WithCalendarOnPreview(fn func(from, to time.Time, ok bool)) CalendarOption {
	return func(c *Calendar) { c.onPreview = fn }
}

// WithCalendarCellSize 固定日期格子的边长(对应 `--cell-size`, 默认 28)。
//
// 不设置时格子按元素宽度等比缩放(整卡拉宽时格子/字号一起变大); 设置后缩放比固定为
// px/28, 宽度仍由布局决定 —— 想「100% DPI 下更好读」就把 cx 与 cy 都传 0, 组件会按
// 这个格子算出配套的默认宽高。传 <= 0 恢复跟随宽度。
func WithCalendarCellSize(px int32) CalendarOption {
	return func(c *Calendar) {
		if px <= 0 {
			c.cellPx = 0
			return
		}
		c.cellPx = px
	}
}

// WithCalendarWeekStart 设置一周起始日(默认 time.Monday)。
func WithCalendarWeekStart(w time.Weekday) CalendarOption {
	return func(c *Calendar) { c.weekStart = w }
}

// WithCalendarOnSelect 注册单选日期选中回调(范围模式请用 WithCalendarOnRangeSelect)。
func WithCalendarOnSelect(fn func(time.Time)) CalendarOption {
	return func(c *Calendar) { c.onSelect = fn }
}

// WithCalendarOnRangeSelect 注册范围回调。第一次点击(from 落定、to 为零)也会回调,
// 第二次点击补上 to; 预设按钮一次给出完整区间。只会在范围模式下触发。
func WithCalendarOnRangeSelect(fn func(from, to time.Time)) CalendarOption {
	return func(c *Calendar) { c.onRange = fn }
}

// WithCalendarFlat 让月历不画自己的卡片底与边框 —— 内嵌在 popover 弹层里时用,
// 避免与弹层卡片画出双层边框(shadcn 的 calendar 放在 popover 里就是这样)。
func WithCalendarFlat() CalendarOption {
	return func(c *Calendar) { c.flat = true }
}

// WithCalendarDisabled 设置禁用日期判定: 返回 true 的日期灰显且不可选
// (react-day-picker 的 disabled matcher)。可直接用 CalendarDisable 系列 helper 组合。
func WithCalendarDisabled(fn func(time.Time) bool) CalendarOption {
	return func(c *Calendar) { c.disabled = fn }
}

// WithCalendarStrike 设置划线日期判定: 返回 true 的日期文字上画一条删除线(预订/占用).
// 与禁用是两回事 —— 只划线不影响可点性, 需要同时禁用请再传 WithCalendarDisabled。
func WithCalendarStrike(fn func(time.Time) bool) CalendarOption {
	return func(c *Calendar) { c.strike = fn }
}

// WithCalendarYearRange 限定年份下拉的范围(闭区间)。不设置时为"视图年 ±50",
// 列表打开时自动滚到当前年。
func WithCalendarYearRange(from, to int) CalendarOption {
	return func(c *Calendar) {
		if from > to {
			from, to = to, from
		}
		c.yearFrom, c.yearTo = from, to
	}
}

// WithCalendarType 设置选择粒度(日/周/月/季/年), 默认日。周粒度会自动显示周数列,
// 月 / 季 / 年粒度固定为单面板网格(忽略 WithCalendarMonths 的多月并排)。
func WithCalendarType(t DatePickerType) CalendarOption {
	return func(c *Calendar) { c.kind = calNormKind(t) }
}

// WithCalendarMinDate 设置最小可选日期(按天比较, 当天可用): 越界日期禁选, 面板
// 翻页 / 年下拉也被夹在该范围内。
func WithCalendarMinDate(t time.Time) CalendarOption {
	return func(c *Calendar) {
		if !t.IsZero() {
			c.minDate = calDay(t)
		}
	}
}

// WithCalendarMaxDate 设置最大可选日期(按天比较, 当天可用)。
func WithCalendarMaxDate(t time.Time) CalendarOption {
	return func(c *Calendar) {
		if !t.IsZero() {
			c.maxDate = calDay(t)
		}
	}
}

// WithCalendarFooter 启用页脚并追加页脚项(可传多组, 每次追加到已有项之后)。
// 页脚自带 1px 分隔线, 项在卡片底部水平居中(一行放不下自动换行); 元素未指定
// 高度时会自动长高。
func WithCalendarFooter(items ...CalendarFooterItem) CalendarOption {
	return func(c *Calendar) { c.footer = append(c.footer, items...) }
}

// WithCalendarFooterToday 启用页脚并放一个内置"今天"按钮: 切到今天所在月份,
// 今天未被禁用时同时选中并回调(与 shadcn calendar 的 footer Today 示例一致)。
func WithCalendarFooterToday() CalendarOption {
	return func(c *Calendar) {
		c.footer = append(c.footer, CalendarFooterItem{Text: "今天", OnClick: c.goToday})
	}
}

// WithCalendarPresets 启用页脚并追加一组预设日期按钮(shadcn calendar 的 Presets 示例):
// 单选模式跳到今天+N 天并选中; 范围模式一次选中 [今天+Days, 今天+To] 区间。
func WithCalendarPresets(presets ...CalendarPreset) CalendarOption {
	return func(c *Calendar) {
		for _, p := range presets {
			p := p // go 1.18: 循环变量共享, 必须拷一份
			idx := len(c.footer)
			c.footer = append(c.footer, CalendarFooterItem{
				Text:    p.Label,
				OnClick: func() { c.applyPreset(p) },
			})
			if c.footPreset == nil {
				c.footPreset = make(map[int]CalendarPreset)
			}
			c.footPreset[idx] = p
		}
	}
}

// CalendarDisableBefore 返回"禁用 t 之前(按天比较)"的判定函数 —— t 当天可用,
// 之前的日期全部灰显。
func CalendarDisableBefore(t time.Time) func(time.Time) bool {
	limit := calDay(t)
	return func(d time.Time) bool { return calDay(d).Before(limit) }
}

// CalendarDisableAfter 返回"禁用 t 之后(按天比较)"的判定函数 —— t 当天可用,
// 之后的日期全部灰显(日期范围选择里限制"不能选未来"常用)。
func CalendarDisableAfter(t time.Time) func(time.Time) bool {
	limit := calDay(t)
	return func(d time.Time) bool { return calDay(d).After(limit) }
}

// CalendarDisableWeekend 判定周六/周日(直接当判定函数用)。
func CalendarDisableWeekend(d time.Time) bool {
	wd := d.Weekday()
	return wd == time.Saturday || wd == time.Sunday
}

// CalendarDisableDates 返回"禁用 dates 里列出的这些天(按年月日比较)"的判定函数。
func CalendarDisableDates(dates ...time.Time) func(time.Time) bool {
	set := make(map[int]bool, len(dates))
	for _, d := range dates {
		set[calDayKey(d)] = true
	}
	return func(d time.Time) bool { return set[calDayKey(d)] }
}

// CalendarStrikeDates 返回"给 dates 里的日期画删除线"的判定函数(预订日期示例)。
func CalendarStrikeDates(dates ...time.Time) func(time.Time) bool {
	set := make(map[int]bool, len(dates))
	for _, d := range dates {
		set[calDayKey(d)] = true
	}
	return func(d time.Time) bool { return set[calDayKey(d)] }
}

// CalendarDisableAny 组合多个判定函数: 任一命中即禁用。
func CalendarDisableAny(fns ...func(time.Time) bool) func(time.Time) bool {
	return func(d time.Time) bool {
		for _, fn := range fns {
			if fn != nil && fn(d) {
				return true
			}
		}
		return false
	}
}

// calDay 抹掉时分秒(保留日期的日历日语义)。
func calDay(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
}

// calDayKey 把日期压成 y*10000+m*100+d, 便于做集合判定。
func calDayKey(t time.Time) int { return t.Year()*10000 + int(t.Month())*100 + t.Day() }

func calSameDay(a, b time.Time) bool {
	return a.Year() == b.Year() && a.Month() == b.Month() && a.Day() == b.Day()
}

// calNormalizeRange 处理"第二次点击早于第一次"的情况(react-day-picker 会交换两端)。
func calNormalizeRange(from, to time.Time) (time.Time, time.Time) {
	if !from.IsZero() && !to.IsZero() && calDay(to).Before(calDay(from)) {
		return to, from
	}
	return from, to
}

// calRangeAfterClick 是范围选择的单击状态机, 对齐 react-day-picker v9 的 addToRange:
//   - 没有起点, 或上一段区间已经完整 → 这次点击作为新起点;
//   - 只有起点 → 这次点击补终点(早于起点则交换)。
func calRangeAfterClick(from, to, d time.Time) (time.Time, time.Time) {
	if from.IsZero() || !to.IsZero() {
		return calDay(d), time.Time{}
	}
	return calNormalizeRange(from, d)
}

// 范围端点改动的端别(calRangeAfterClickEx 的第 3 个返回值)。
const (
	calEditNone = -1
	calEditFrom = 0
	calEditTo   = 1
)

// calRangeAfterClickEx 是带端点约束的范围单击状态机(对应 antd RangePicker 的
// allowEmpty 开区间与 disabled: [from, to] 端点锁定):
//   - lockFrom = 起点锁定: 只改终点, 起点保留原值; 点选日期早于起点时忽略(不交换,
//     避免改掉锁定端); 起点为空时结果仍是开区间 (零, d);
//   - lockTo = 终点锁定: 只改起点, 终点保留原值; 点选日期晚于终点时忽略;
//   - 两端都可改: 空区间 → 落起点; 只有起点 → 补终点(早于起点则交换); 只有终点
//     (allowEmpty 开区间) → 补起点并归一到 (d, 终点); 区间已完整 → 重新开始新起点。
//
// 返回改动后的起止日期、本次改动的端别(calEditFrom / calEditTo)与是否发生改动
// (两端都锁定, 或点选被锁定端约束拒绝时 ok=false, 原值不变)。
func calRangeAfterClickEx(from, to, d time.Time, lockFrom, lockTo bool) (time.Time, time.Time, int, bool) {
	d = calDay(d)
	if lockFrom && lockTo {
		return from, to, calEditNone, false
	}
	if lockFrom {
		if !from.IsZero() && d.Before(calDay(from)) {
			return from, to, calEditNone, false
		}
		return from, d, calEditTo, true
	}
	if lockTo {
		if !to.IsZero() && d.After(calDay(to)) {
			return from, to, calEditNone, false
		}
		return d, to, calEditFrom, true
	}
	switch {
	case from.IsZero() && to.IsZero():
		return d, time.Time{}, calEditFrom, true
	case from.IsZero():
		nf, nt := calNormalizeRange(d, to)
		return nf, nt, calEditFrom, true
	case to.IsZero():
		nf, nt := calNormalizeRange(from, d)
		return nf, nt, calEditTo, true
	default:
		return d, time.Time{}, calEditFrom, true
	}
}

// calWeekNumber 返回一行日期对应的 ISO 周数。ISO 周以周一为起点, 所以取该行里的
// 周一来算: 周一开头的行就是行首; 周日开头的行要 +1 天, 否则会把周日算进上一周。
func calWeekNumber(rowStart time.Time, weekStart time.Weekday) int {
	offset := (8 - int(weekStart)) % 7
	_, week := rowStart.AddDate(0, 0, offset).ISOWeek()
	return week
}

// NewCalendar 创建月历卡片。cx/cy 传 0 使用默认尺寸(单月 212×256, 多个月宽度按
// CalWidthFor(months) 加宽, 启用页脚时高度再加页脚高); 只想改宽度时 cy 也传 0 ——
// 高度按宽度自动配平, 内部格子/字号/页脚都会等比跟着宽度放大。
func NewCalendar(x, y, cx, cy int32, hParent int, opts ...CalendarOption) *Calendar {
	now := time.Now()
	c := &Calendar{
		view:      time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.Local),
		weekStart: time.Monday,
		months:    1,
		hoverIdx:  -1,
		hoverBtn:  -1,
		hoverHead: -1,
		hoverDrop: -1,
		hoverFoot: -1,
	}
	for _, o := range opts {
		o(c)
	}
	c.kind = calNormKind(c.kind)
	if !c.todaySet && calIsGridKind(c.kind) {
		c.hideToday = true // 月 / 季 / 年网格默认不标当前单元
	}
	if c.kind == DatePickerWeek && !c.weekNumsSet {
		c.weekNums = true // 周粒度天然带 ISO 周数列(可用 WithCalendarWeekNumbers(false) 关掉)
	}
	if calIsGridKind(c.kind) {
		c.months = 1 // 月 / 季 / 年网格是单面板, 不吃多月并排
	} else {
		c.months = calClampMonths(c.months)
	}
	// 选中值 / 范围按粒度归一(周 → 周一, 月 → 月首日, 季 → 季首日, 年 → 1 月 1 日)
	if !c.rangeFrom.IsZero() || !c.rangeTo.IsZero() {
		c.rangeFrom = calCanonical(c.rangeFrom, c.kind)
		c.rangeTo = calCanonical(c.rangeTo, c.kind)
	}
	c.rangeFrom, c.rangeTo = calNormalizeRange(c.rangeFrom, c.rangeTo)
	if !c.sel.IsZero() {
		c.sel = calCanonical(c.sel, c.kind)
	}
	switch {
	case !c.rangeFrom.IsZero():
		c.sel = c.rangeFrom
		c.view = calPageAnchor(c.rangeFrom, c.kind)
	case !c.sel.IsZero():
		c.view = calPageAnchor(c.sel, c.kind)
	default:
		c.view = calPageAnchor(c.view, c.kind)
	}
	c.clampView()
	if cx <= 0 {
		cx = calDefaultWidth(c.months, c.weekNums, c.cellPx)
	}
	c.autoH = cy <= 0
	if cy <= 0 {
		cy = c.naturalHeightFor(cx)
	}
	e := widget.NewElement(x, y, cx, cy, hParent)
	if e == nil {
		return nil
	}
	c.Element = e
	e.EnableBkTransparent(true)
	// 键盘网格: 整块日历是一个 Tab 站点, 进入后方向键在日期间移动(见 installKeys),
	// 原生高亮焦点框不用(自绘 focus-visible 环)。
	e.EnableFocus(true)
	e.EnableSwitchFocus(true)
	e.EnableDrawFocus(false)
	e.AddEvent_Paint(c.onPaint)
	e.AddEvent_SetFocus(func(hEle int, pbHandled *bool) int {
		c.hasFocus = true
		if c.focusDay.IsZero() {
			c.focusDay = c.defaultFocusDay()
		}
		c.Redraw(false)
		return 0
	})
	e.AddEvent_KillFocus(func(hEle int, pbHandled *bool) int {
		c.hasFocus = false
		c.Redraw(false)
		return 0
	})
	e.AddEvent_LButtonDown(func(hEle int, nFlags int, pPt *xc.POINT, pbHandled *bool) int {
		xui.NotePointerPress() // 鼠标点击拿到的焦点不画 focus-visible 环
		return 0
	})
	e.AddEvent_LButtonUp(c.onLButtonUp)
	e.AddEvent_MouseMove(c.onMouseMove)
	e.AddEvent_MouseLeave(c.onMouseLeave)
	e.AddEvent_MouseWheel(c.onMouseWheel)
	if c.autoH {
		// 宽度由布局拉伸时, 高度按新宽度重新配平(格子等比缩放 + 页脚可能换行)。
		// 没有这一条, Fill 宽的元素会保持构造时的固定高度, 宽高比走样。
		// 尺寸事件里不能直接改高度并重排(会重入布局), 推迟到下一轮消息。
		e.AddEvent_Size(func(hEle int, nFlags xcc.AdjustLayout_, nAdjustNo uint32, pbHandled *bool) int {
			c.scheduleSyncHeight()
			return 0
		})
	}
	c.installKeys()
	xui.AttachWindow(e.Handle, true)
	return c
}

// calDefaultWidth 按配置返回默认宽度(周数列会多占一格; cellPx > 0 时按指定格子放大)。
func calDefaultWidth(months int, weekNumbers bool, cellPx int32) int32 {
	s := calScaleFor(0, months, weekNumbers, cellPx)
	return int32(math.Round(float64(calBaseTotalWidth(months, weekNumbers)) * s))
}

// naturalHeightFor 返回当前配置在指定宽度下的自然高度(含页脚, 页脚多行时会加高)。
func (c *Calendar) naturalHeightFor(width int32) int32 {
	m := calMetricsFor(width, c.months, c.weekNums, c.cellPx)
	h := calBaseHeight(m)
	if len(c.footer) > 0 {
		h += calLayoutFooter(width, c.months, c.weekNums, c.cellPx, c.footer).totalH
	}
	return h
}

// calLayoutFooter 把页脚项按可用宽度换行, 返回每项宽度、行分组和总高。
func calLayoutFooter(width int32, months int, weekNumbers bool, cellPx int32, items []CalendarFooterItem) calFooterLayout {
	if len(items) == 0 {
		return calFooterLayout{}
	}
	m := calMetricsFor(width, months, weekNumbers, cellPx)
	lay := calFooterLayout{
		widths: make([]int32, len(items)),
		rowH:   m.footBtnH,
		rowGap: m.footRowGap,
		padTop: m.footPadTop,
		padBot: m.footPadBot,
	}
	t := xui.Current()
	f := xui.FontHandle(xui.FontSpec{Family: t.FontDefault.Family, Size: m.fontPx(t.FontDefault.Size)})
	for i, it := range items {
		w := int32(0)
		if f != 0 {
			w = xui.TextWidth(it.Text, f)
		} else {
			w = int32(len([]rune(it.Text))) * m.fontPx(t.FontDefault.Size)
		}
		if it.OnClick != nil {
			w += m.footPadX * 2
		}
		lay.widths[i] = w
	}
	avail := width - 2*m.pad
	var row []int32
	rowW := int32(0)
	for i, w := range lay.widths {
		add := w
		if len(row) > 0 {
			add += m.footGap
		}
		if len(row) > 0 && rowW+add > avail {
			lay.rows = append(lay.rows, row)
			row = nil
			rowW = 0
			add = w
		}
		row = append(row, int32(i))
		rowW += add
	}
	if len(row) > 0 {
		lay.rows = append(lay.rows, row)
	}
	lay.totalH = 1 + lay.padTop + int32(len(lay.rows))*lay.rowH +
		int32(len(lay.rows)-1)*lay.rowGap + lay.padBot
	return lay
}

// geom 按元素当前尺寸算几何(元素还没创建时退回默认尺寸)。
func (c *Calendar) geom() calGeom {
	months := calClampMonths(c.months)
	m := calMetricsFor(calDefaultWidth(months, c.weekNums, c.cellPx), months, c.weekNums, c.cellPx)
	w := calDefaultWidth(months, c.weekNums, c.cellPx)
	h := c.naturalHeightFor(w)
	if c.Element != nil {
		if v := c.GetWidth(); v > 0 {
			w = v
			m = calMetricsFor(w, months, c.weekNums, c.cellPx)
		}
		if v := c.GetHeight(); v > 0 {
			h = v
		} else {
			h = c.naturalHeightFor(w)
		}
	}
	lay := calLayoutFooter(w, months, c.weekNums, c.cellPx, c.footer)
	g := calGeom{
		calMetrics: m,
		foot:       lay,
		footH:      lay.totalH,
	}
	g.monthsW = int32(months)*m.monthW + int32(months-1)*m.monthGap
	g.monthsLeft = m.pad + (w-2*m.pad-g.monthsW)/2
	if g.monthsLeft < m.pad {
		g.monthsLeft = m.pad
	}
	g.gridTop = m.pad + m.titleH + m.gapTitle + m.weekH + m.gapWeek
	gridBottom := h - m.pad - g.footH
	leftover := gridBottom - g.gridTop - int32(calRows)*m.cell
	if leftover >= 0 {
		g.rowGap = leftover / int32(calRows-1)
	} else {
		g.rowGap = m.rowGap
	}
	return g
}

// fontPx 保留旧的调用方式(calGeom 内嵌 calMetrics, 已有同名方法)。
func (g calGeom) px(v int32) int32 { return int32(math.Round(float64(v) * g.s)) }

// Selected 返回当前选中日期(范围模式返回起点), 未选择时为零值。
func (c *Calendar) Selected() time.Time { return c.sel }

// SelectedRange 返回当前范围(单选模式时 from 为选中日期, to 为零值)。
func (c *Calendar) SelectedRange() (from, to time.Time) { return c.rangeFrom, c.rangeTo }

// RangeMode 报告是否处于范围选择模式。
func (c *Calendar) RangeMode() bool { return c.mode == calModeRange }

// OnViewChange 注册用户切换面板页后的回调(翻页按钮 / 下拉选年月 / 键盘跨页),
// 传当前页锚点(见 calPageAnchor); 程序化 SetSelected / SetRange / SetViewDate 不触发。
func (c *Calendar) OnViewChange(fn func(view time.Time)) *Calendar {
	c.onViewChange = fn
	return c
}

func (c *Calendar) notifyViewChange() {
	if c.onViewChange != nil {
		c.onViewChange(c.view)
	}
}

// ViewDate 返回当前面板页锚点(日/周 = 第一个可见月 1 号; 月/季 = 年 1 月 1 日;
// 年 = 十年段首年 1 月 1 日; 多月并排时只看第一块)。
func (c *Calendar) ViewDate() time.Time { return c.view }

// SetViewDate 程序化切换面板页锚点(不改选中值, 不触发 OnViewChange), 并夹进
// minDate / maxDate 允许的页范围。
func (c *Calendar) SetViewDate(t time.Time) *Calendar {
	if t.IsZero() {
		return c
	}
	c.view = calPageAnchor(t, c.kind)
	c.clampView()
	c.Redraw(false)
	return c
}

// SetSelected 设置选中日期, 同时把显示页切到该日期所在页。传零值 = 清除选择。
// 范围模式下会把起点设为 t 并清空终点。
func (c *Calendar) SetSelected(t time.Time) *Calendar {
	if !t.IsZero() {
		t = calCanonical(t, c.kind)
	}
	c.sel = t
	if c.mode == calModeRange {
		c.rangeFrom, c.rangeTo = t, time.Time{}
	}
	if !t.IsZero() {
		c.view = calPageAnchor(t, c.kind)
		c.clampView()
	}
	c.Redraw(false)
	return c
}

// SetRange 设置范围(传零值 = 清除)。to 早于 from 时自动交换; 只传 from 表示
// "范围尚未选完"。显示页对齐**起点**所在页 —— 与上游 defaultMonth={from} 一致。
func (c *Calendar) SetRange(from, to time.Time) *Calendar {
	c.mode = calModeRange
	if !from.IsZero() {
		from = calCanonical(from, c.kind)
	}
	if !to.IsZero() {
		to = calCanonical(to, c.kind)
	}
	c.rangeFrom, c.rangeTo = calNormalizeRange(from, to)
	c.sel = c.rangeFrom
	if !c.rangeFrom.IsZero() {
		c.SetViewDate(c.rangeFrom)
	} else if !c.rangeTo.IsZero() {
		c.SetViewDate(c.rangeTo) // 空端: 起点为空时对齐终点所在页
	}
	c.Redraw(false)
	return c
}

// SetMonth 切换第一个可见月份(不改选中日期); 月 / 季 / 年粒度切到所在年 / 十年段。
func (c *Calendar) SetMonth(year int, month time.Month) *Calendar {
	c.SetViewDate(time.Date(year, month, 1, 0, 0, 0, 0, time.Local))
	return c
}

// NextMonth 显示下一月(多月时整块一起前移一个月); 月 / 季 / 年粒度翻下一页。
func (c *Calendar) NextMonth() *Calendar {
	c.movePage(1, false)
	return c
}

// PrevMonth 显示上一月(多月时整块一起后移一个月); 月 / 季 / 年粒度翻上一页。
func (c *Calendar) PrevMonth() *Calendar {
	c.movePage(-1, false)
	return c
}

// movePage 按粒度翻一页(日 / 周 = 一个月; 月 / 季 = 一年; 年 = 十年),
// notify 为 true 时触发 OnViewChange(用户操作路径)。
func (c *Calendar) movePage(dir int, notify bool) bool {
	if dir < 0 && !c.canPrev() {
		return false
	}
	if dir > 0 && !c.canNext() {
		return false
	}
	old := c.view
	switch c.kind {
	case DatePickerYear:
		c.view = c.view.AddDate(dir*10, 0, 0)
	case DatePickerMonth, DatePickerQuarter:
		c.view = c.view.AddDate(dir, 0, 0)
	default:
		c.view = c.view.AddDate(0, dir, 0)
	}
	c.view = calPageAnchor(c.view, c.kind)
	c.clampView()
	if c.view.Equal(old) {
		return false
	}
	if notify {
		c.notifyViewChange()
	}
	c.Redraw(false)
	return true
}

// Today 切到今天所在页; 今天所在粒度单元未被禁用时同时选中并触发回调
// (范围模式下区间 = 今天单元 ~ 今天单元)。
func (c *Calendar) Today() *Calendar {
	now := time.Now()
	old := c.view
	c.SetViewDate(now)
	if !c.view.Equal(old) {
		c.notifyViewChange()
	}
	today := calCanonical(now, c.kind)
	if !c.unitDisabled(today) {
		c.sel = today
		if c.mode == calModeRange {
			c.rangeFrom, c.rangeTo = today, today
			c.Redraw(false)
			if c.onRange != nil {
				c.onRange(today, today)
			}
			return c
		}
		c.Redraw(false)
		if c.onSelect != nil {
			c.onSelect(today)
		}
		return c
	}
	c.Redraw(false)
	return c
}

// goToday 是内置"今天"页脚按钮的动作。
func (c *Calendar) goToday() { c.Today() }

// resolvePreset 把预设解析成起止日期(未按粒度归一)。
func (p CalendarPreset) resolve(rangeMode bool, now time.Time) (from, to time.Time, ok bool) {
	switch {
	case p.Fn != nil:
		from, to = p.Fn()
	case !p.At.IsZero():
		from = p.At
		to = p.AtTo
	default:
		base := calDay(now)
		from = base.AddDate(0, 0, p.Days)
		if rangeMode && p.To == 0 && p.Days != 0 {
			to = from
		} else {
			to = base.AddDate(0, 0, p.To)
		}
	}
	from = calDay(from)
	to = calDay(to)
	if from.IsZero() {
		ok = false
		return
	}
	ok = true
	return
}

// applyPreset 是预设按钮的动作: 解析成具体起止日期, 归一到当前粒度并选中
// (范围模式一次落两端); 落到禁用或越界日期时不提交。
func (c *Calendar) applyPreset(p CalendarPreset) {
	from, to, ok := p.resolve(c.mode == calModeRange, time.Now())
	if !ok {
		return
	}
	from = calCanonical(from, c.kind)
	if c.mode == calModeRange {
		if to.IsZero() {
			to = from
		}
		to = calCanonical(to, c.kind)
		if from.IsZero() || to.IsZero() || c.unitDisabled(from) || c.unitDisabled(to) {
			return
		}
		c.SetRange(from, to)
		c.sel = c.rangeFrom
		if c.onRange != nil {
			c.onRange(c.rangeFrom, c.rangeTo)
		}
		return
	}
	if c.unitDisabled(from) {
		return
	}
	c.SetSelected(from)
	if c.onSelect != nil {
		c.onSelect(from)
	}
}

// ViewMonth 返回第一个可见月份的年月。
func (c *Calendar) ViewMonth() (year int, month time.Month) {
	return c.view.Year(), c.view.Month()
}

// OnSelect 注册日期选中回调(选中的是本月还是 outside 日期都会回调;
// 禁用日期不会触发)。
func (c *Calendar) OnSelect(fn func(time.Time)) *Calendar {
	c.onSelect = fn
	return c
}

// OnRangeSelect 注册范围回调。
func (c *Calendar) OnRangeSelect(fn func(from, to time.Time)) *Calendar {
	c.onRange = fn
	return c
}

// SetDisabled 运行时替换禁用日期判定(传 nil = 全部可选)。
func (c *Calendar) SetDisabled(fn func(time.Time) bool) *Calendar {
	c.disabled = fn
	c.Redraw(false)
	return c
}

// SetStrike 运行时替换划线日期判定(传 nil = 不划线)。
func (c *Calendar) SetStrike(fn func(time.Time) bool) *Calendar {
	c.strike = fn
	c.Redraw(false)
	return c
}

// SetYearRange 运行时修改年份下拉范围(闭区间), 传 0/0 恢复"视图年 ±50"。
func (c *Calendar) SetYearRange(from, to int) *Calendar {
	if from > to {
		from, to = to, from
	}
	c.yearFrom, c.yearTo = from, to
	if c.dropKind == calDropYear { // 列表开着就按新范围重建
		c.rebuildDropVals()
		c.scrollDropToCurrent()
	}
	c.Redraw(false)
	return c
}

// ---- 页脚 ----

// AddFooterItem 追加一个页脚项(首次追加即启用页脚)。
func (c *Calendar) AddFooterItem(it CalendarFooterItem) *Calendar {
	c.footer = append(c.footer, it)
	c.syncHeight()
	c.Redraw(false)
	return c
}

// AddFooterButton 追加一个页脚按钮。
func (c *Calendar) AddFooterButton(text string, onClick func()) *Calendar {
	return c.AddFooterItem(CalendarFooterItem{Text: text, OnClick: onClick})
}

// AddFooterText 追加一段页脚静态文本。
func (c *Calendar) AddFooterText(text string) *Calendar {
	return c.AddFooterItem(CalendarFooterItem{Text: text})
}

// ClearFooter 清空页脚(自动长高的元素会缩回原高度)。
func (c *Calendar) ClearFooter() *Calendar {
	if len(c.footer) == 0 {
		return c
	}
	c.footer = nil
	c.footPreset = nil
	c.footRects = nil
	c.hoverFoot = -1
	c.syncHeight()
	c.Redraw(false)
	return c
}

// FooterRect 返回页脚内容区矩形(元素客户区坐标), 用于在页脚里摆**自定义原生控件**
// (作为月历的子元素创建, 盖在自绘内容之上, 点击不会穿透到月历)。
// 未启用页脚时返回零矩形。
func (c *Calendar) FooterRect() xc.RECT {
	if len(c.footer) == 0 || c.Element == nil {
		return xc.RECT{}
	}
	g := c.geom()
	top := c.GetHeight() - g.footH + 1 + g.footPadTop
	return xc.RECT{
		Left:   g.pad,
		Top:    top,
		Right:  c.GetWidth() - g.pad,
		Bottom: c.GetHeight() - g.footPadBot,
	}
}

// syncHeight 在页脚项增删后按需调整元素高度(仅构造时未指定高度的实例;
// 指定了高度的实例由调用方自己预留 CalFooterHeightFor、或把 cy 传 0)。
func (c *Calendar) syncHeight() {
	if !c.autoH || c.Element == nil {
		return
	}
	w := c.GetWidth()
	if w <= 0 {
		return
	}
	h := c.naturalHeightFor(w)
	if h == c.GetHeight() {
		return
	}
	c.SetHeight(h)
	// 高度变化后要逐级通知祖先重排: 只改自己时, Auto 高的卡片/行仍按旧高度排版,
	// ScrollArea 也不会重算滚动范围(同 Alert, 见 DESIGN 第八节 90)。
	c.adjustAncestors()
}

// scheduleSyncHeight 把尺寸事件里的高度重算推迟到下一轮 UI 消息(直接重入布局会乱)。
func (c *Calendar) scheduleSyncHeight() {
	if c == nil || c.syncPending {
		return
	}
	c.syncPending = true
	app.AfterFunc(0, func() {
		c.syncPending = false
		c.syncHeight()
	})
}

// adjustAncestors 从自己开始逐级对祖先调用 AdjustLayout。
func (c *Calendar) adjustAncestors() {
	if c.Element == nil {
		return
	}
	xc.XEle_AdjustLayout(c.Handle)
	for p := xc.XWidget_GetParentEle(c.Handle); p != 0; p = xc.XWidget_GetParentEle(p) {
		if xc.XC_IsHXCGUI(p, xcc.XC_LAYOUT_FRAME) {
			// ScrollArea 的框架自己会重排内容区并重算滚动范围。
			xc.XEle_AdjustLayout(p)
			break
		}
		if pp := xc.XWidget_GetParentEle(p); pp != 0 && xc.XC_IsHXCGUI(pp, xcc.XC_LAYOUT_FRAME) {
			// p 是框架的内容区: 直接对内容区 AdjustLayout 会把子项宽度打成 0(实测),
			// 必须交给框架排。
			xc.XEle_AdjustLayout(pp)
			break
		}
		if xc.XC_IsHXCGUI(p, xcc.XC_ELE) {
			xc.XEle_AdjustLayout(p)
			continue
		}
		if xc.XC_IsHXCGUI(p, xcc.XC_WINDOW) {
			xc.XWnd_AdjustLayout(p)
		}
		break
	}
}

// dateDisabled 报告某个日期是否被禁用(自定义判定 + min/max 边界, 按天比较)。
func (c *Calendar) dateDisabled(d time.Time) bool {
	if c.disabled != nil && c.disabled(d) {
		return true
	}
	day := calDay(d)
	if !c.minDate.IsZero() && day.Before(c.minDate) {
		return true
	}
	if !c.maxDate.IsZero() && day.After(c.maxDate) {
		return true
	}
	return false
}

// unitDisabled 报告当前粒度下的一个可选单元是否禁用:
//   - 边界(minDate/maxDate)按单元整段是否完全越界判断(部分重叠仍可选);
//   - 自定义 disabled 判定对周 / 月 / 季 / 年要求整段首尾都被禁才算禁用
//     (否则"禁用过去"会把包含今天的当前月 / 当前年整格禁掉)。
func (c *Calendar) unitDisabled(t time.Time) bool {
	u := calCanonical(t, c.kind)
	if u.IsZero() {
		return true
	}
	start, end := calUnitSpan(u, c.kind)
	if !c.minDate.IsZero() && end.Before(c.minDate) {
		return true
	}
	if !c.maxDate.IsZero() && start.After(c.maxDate) {
		return true
	}
	if c.disabled == nil {
		return false
	}
	if c.kind == DatePickerDate {
		return c.disabled(u)
	}
	return c.disabled(start) && c.disabled(end)
}

// clampView 把面板页锚点规范化并夹进 minDate / maxDate 允许的页范围。
func (c *Calendar) clampView() {
	if c.view.IsZero() {
		c.view = calPageAnchor(time.Now(), c.kind)
	}
	c.view = calPageAnchor(c.view, c.kind)
	if !c.minDate.IsZero() {
		if pm := calPageAnchor(c.minDate, c.kind); c.view.Before(pm) {
			c.view = pm
		}
	}
	if !c.maxDate.IsZero() {
		if pm := calPageAnchor(c.maxDate, c.kind); c.view.After(pm) {
			c.view = pm
		}
	}
	// min > max 这种非法组合时以 min 为准(前一步可能被 max 拉回去)
	if !c.minDate.IsZero() && !c.maxDate.IsZero() && c.minDate.After(c.maxDate) {
		c.view = calPageAnchor(c.minDate, c.kind)
	}
}

// canPrev / canNext 报告当前页之前 / 之后是否还有允许翻到的页(受 min/max 限制;
// 多月并排时按整块可见的最后一个月判断下一页)。
func (c *Calendar) canPrev() bool {
	if c.minDate.IsZero() {
		return true
	}
	return calPageAnchor(c.view, c.kind).After(calPageAnchor(c.minDate, c.kind))
}

func (c *Calendar) canNext() bool {
	if c.maxDate.IsZero() {
		return true
	}
	last := c.view
	if !calIsGridKind(c.kind) && c.months > 1 {
		last = c.view.AddDate(0, c.months-1, 0)
	}
	return calPageAnchor(last, c.kind).Before(calPageAnchor(c.maxDate, c.kind))
}

// inView 报告日期 / 粒度单元是否落在当前面板页(日/周: 可见月份块; 月/季: 可见年;
// 年: 可见十年段)。
func (c *Calendar) inView(d time.Time) bool {
	if d.IsZero() {
		return false
	}
	switch c.kind {
	case DatePickerMonth, DatePickerQuarter:
		return d.Year() == c.view.Year()
	case DatePickerYear:
		return calPageAnchor(d, DatePickerYear).Equal(c.view)
	default:
		return c.inViewMonths(d)
	}
}

// monthAt 返回第 i 个可见月份(取 1 号)。
func (c *Calendar) monthAt(i int) time.Time {
	return c.view.AddDate(0, i, 0)
}

// dateAtMonth 返回第 monthIdx 个月、第 idx 个格子(0..41)对应的日期。
//
// 网格起点 = 当月 1 号回退到"所在周的第一天"(weekStart 决定), 之后顺序排 42 天。
func (c *Calendar) dateAtMonth(monthIdx int, idx int32) time.Time {
	first := c.monthAt(monthIdx)
	offset := (int(first.Weekday()) - int(c.weekStart) + 7) % 7
	start := first.AddDate(0, 0, -offset)
	return start.AddDate(0, 0, int(idx))
}

// dateAt 返回第一个月第 idx 个格子对应的日期(保留旧接口)。
func (c *Calendar) dateAt(idx int32) time.Time { return c.dateAtMonth(0, idx) }

// indexAt 把元素客户区坐标换算成格子索引(块*42 + 0..41), 不在网格区域时返回 -1。
// 日期格之间没有可停留的"死区": 行间隙 / 月块间隙 / 周数列都归到最近的一格
// (antd 的日期表格子之间没有缝隙, 指针在格间移动时始终有一个格子处于悬停态),
// 否则悬停高亮与悬停预览会在两格之间反复熄灭, 表现为移动中闪烁.
func (c *Calendar) indexAt(x, y int32) int32 {
	g := c.geom()
	gridH := int32(calRows)*g.cell + int32(calRows-1)*g.rowGap
	if y < g.gridTop || y >= g.gridTop+gridH {
		return -1
	}
	if c.months <= 0 || g.monthsW <= 0 || x < g.monthsLeft || x >= g.monthsLeft+g.monthsW {
		return -1
	}
	row := int(math.Round((float64(y-g.gridTop) - float64(g.cell)/2) / float64(g.cell+g.rowGap)))
	if row < 0 {
		row = 0
	}
	if row >= calRows {
		row = calRows - 1
	}
	step := g.monthW + g.monthGap
	block := int((x - g.monthsLeft) / step)
	if block < 0 {
		block = 0
	}
	if block >= c.months {
		block = c.months - 1
	}
	mx := g.monthsLeft + int32(block)*step
	// 落在两个月块之间的 gap: 归到较近的那一块(等距归后一块)
	if x >= mx+g.monthW && block+1 < c.months {
		if x-(mx+g.monthW) >= (mx+g.monthW+g.monthGap)-x {
			block++
			mx = g.monthsLeft + int32(block)*step
		}
	}
	dx := x - mx - g.weekW
	if dx < 0 {
		dx = 0 // 周数列(或月块间隙一侧)归到第一列
	}
	col := dx / g.cell
	if col < 0 {
		col = 0
	}
	if col > 6 {
		col = 6
	}
	return int32(block)*int32(calRows*7) + int32(row)*7 + col
}

// calGranSpec 返回月 / 季 / 年网格的列数、行数、单元数。
func calGranSpec(kind DatePickerType) (cols, rows, count int) {
	switch kind {
	case DatePickerQuarter:
		return 2, 2, 4
	case DatePickerYear:
		return 3, 4, 12 // 当前十年段 10 年 + 前后各 1 年(表头"上一十年 / 下一十年"的视觉过渡)
	default:
		return 4, 3, 12
	}
}

// granLayout 返回网格面板(月 / 季 / 年)的布局: 起始 x/y、单元宽高、间距与列行数。
// 面板高度沿用月历的固定基准(6 行格子高), 网格在标题下方垂直居中。
func (c *Calendar) granLayout(g calGeom) (x0, y0, cellW, cellH, gap int32, cols, rows, count int) {
	cols, rows, count = calGranSpec(c.kind)
	px := func(v int32) int32 { return int32(math.Round(float64(v) * g.s)) }
	areaTop := g.pad + g.titleH + g.gapTitle
	h := int32(0)
	if c.Element != nil {
		h = c.GetHeight()
	}
	if h <= 0 {
		h = c.naturalHeightFor(c.NaturalWidth())
	}
	areaBottom := h - g.pad - g.footH
	gap = px(4)
	cellH = px(40)
	if c.kind == DatePickerQuarter {
		gap = px(8)
		cellH = px(52)
	}
	cellW = (g.monthW - gap*int32(cols-1)) / int32(cols)
	if cellW < 12 {
		cellW = 12
	}
	totalH := int32(rows)*cellH + int32(rows-1)*gap
	y0 = areaTop + (areaBottom-areaTop-totalH)/2
	if y0 < areaTop {
		y0 = areaTop
	}
	x0 = g.monthsLeft
	return
}

// granRect 返回第 idx 个网格单元的矩形(元素客户区坐标)。
func (c *Calendar) granRect(idx int, g calGeom) xc.RECT {
	x0, y0, cellW, cellH, gap, cols, _, count := c.granLayout(g)
	if idx < 0 || idx >= count || cols <= 0 {
		return xc.RECT{}
	}
	col, row := idx%cols, idx/cols
	left := x0 + int32(col)*(cellW+gap)
	top := y0 + int32(row)*(cellH+gap)
	return xc.RECT{Left: left, Top: top, Right: left + cellW, Bottom: top + cellH}
}

// granCellAt 把坐标换算成网格单元索引, 不在网格区域返回 -1。
// 单元之间的间隙归到最近一格(与 indexAt 同口径, 指针在格间移动时不丢失悬停/预览).
func (c *Calendar) granCellAt(x, y int32, g calGeom) int {
	x0, y0, cellW, cellH, gap, cols, rows, count := c.granLayout(g)
	if cols <= 0 || rows <= 0 || cellW <= 0 || cellH <= 0 {
		return -1
	}
	totalW := int32(cols)*cellW + int32(cols-1)*gap
	totalH := int32(rows)*cellH + int32(rows-1)*gap
	if x < x0 || y < y0 || x >= x0+totalW || y >= y0+totalH {
		return -1
	}
	col := int(math.Round((float64(x-x0) - float64(cellW)/2) / float64(cellW+gap)))
	row := int(math.Round((float64(y-y0) - float64(cellH)/2) / float64(cellH+gap)))
	if col < 0 {
		col = 0
	}
	if col >= cols {
		col = cols - 1
	}
	if row < 0 {
		row = 0
	}
	if row >= rows {
		row = rows - 1
	}
	idx := row*cols + col
	if idx < 0 || idx >= count {
		return -1
	}
	return idx
}

// granUnitAt 返回网格第 idx 个单元对应的规范日期。
//
//	月: 当年 1..12 月 1 日; 季: 当年 Q1..Q4 首日;
//	年: 当前十年段前后各 1 年 + 段内 10 年(共 12 格, 归一为 1 月 1 日)。
func (c *Calendar) granUnitAt(idx int) time.Time {
	loc := c.view.Location()
	y := c.view.Year()
	switch c.kind {
	case DatePickerMonth:
		if idx >= 0 && idx < 12 {
			return time.Date(y, time.Month(idx+1), 1, 0, 0, 0, 0, loc)
		}
	case DatePickerQuarter:
		if idx >= 0 && idx < 4 {
			return time.Date(y, time.Month(idx*3+1), 1, 0, 0, 0, 0, loc)
		}
	case DatePickerYear:
		start := (y / 10) * 10
		if idx >= 0 && idx < 12 {
			return time.Date(start-1+idx, time.January, 1, 0, 0, 0, 0, loc)
		}
	}
	return time.Time{}
}

// granLabel 返回网格单元的文字。
func (c *Calendar) granLabel(d time.Time) string {
	switch c.kind {
	case DatePickerMonth:
		return fmt.Sprintf("%d月", int(d.Month()))
	case DatePickerQuarter:
		return fmt.Sprintf("第%d季度", (int(d.Month())-1)/3+1)
	case DatePickerYear:
		return fmt.Sprintf("%d年", d.Year())
	}
	return ""
}

// granEdge 报告年份网格里的边界年(前后各 1 年, 不属于当前十年段, 文字用 muted)。
func (c *Calendar) granEdge(idx int) bool {
	return c.kind == DatePickerYear && (idx == 0 || idx == 11)
}

// granFocusIndex 返回焦点单元在当前网格里的下标, 不在当前页返回 -1。
func (c *Calendar) granFocusIndex(d time.Time) int {
	if d.IsZero() {
		return -1
	}
	u := calCanonical(d, c.kind)
	_, _, count := calGranSpec(c.kind)
	for i := 0; i < count; i++ {
		if c.granUnitAt(i).Equal(u) {
			return i
		}
	}
	return -1
}

// hitButton 判断坐标是否落在翻页按钮上: 0 = 上一页, 1 = 下一页, -1 = 都不是。
// 到达 minDate / maxDate 边界时该方向返回 -1(按钮画成禁用态且不响应)。
func (c *Calendar) hitButton(x, y int32, width int32) int32 {
	g := c.geom()
	if y < g.pad || y > g.pad+g.titleH {
		return -1
	}
	if x >= g.pad && x < g.pad+g.cell {
		if !c.canPrev() {
			return -1
		}
		return 0
	}
	if x >= width-g.pad-g.cell && x < width-g.pad {
		if !c.canNext() {
			return -1
		}
		return 1
	}
	return -1
}

// headerHit 判断坐标是否落在某个月的年 / 月热区上:
// 返回值 = 块*2 + 0(年) / 1(月); -1 = 都不是。
func (c *Calendar) headerHit(x, y int32) int32 {
	for i, rc := range c.hdrYear {
		if calInRect(rc, x, y) {
			return int32(i * 2)
		}
	}
	for i, rc := range c.hdrMonth {
		if calInRect(rc, x, y) {
			return int32(i*2 + 1)
		}
	}
	return -1
}

// calHeadKind 把 headerHit 的编码(块*2 + 0 年/1 月)换算成 calDrop* 面板类型。
// ⚠️ 不能直接把编码当 calDrop* 用: calDropNone=0 恰好是"年"的编码, 直接传给
// toggleDrop 会变成"关面板"(实测: 点年份无效、点月份弹出年份列表)。
func calHeadKind(head int32) int {
	if head%2 == 0 {
		return calDropYear
	}
	return calDropMonth
}

// footHit 判断坐标是否落在某个页脚项上(纯文本项也返回索引, 由调用方决定是否响应)。
func (c *Calendar) footHit(x, y int32) int32 {
	for i, rc := range c.footRects {
		if calInRect(rc, x, y) {
			return int32(i)
		}
	}
	return -1
}

func calInRect(rc xc.RECT, x, y int32) bool {
	return x >= rc.Left && x < rc.Right && y >= rc.Top && y < rc.Bottom
}

func (c *Calendar) onLButtonUp(hEle int, nFlags int, pPt *xc.POINT, pbHandled *bool) int {
	x, y := pPt.X, pPt.Y

	// 下拉开着时它独占点击: 面板内 = 取值, 面板外 = 关闭(不穿透到日期/按钮)
	if c.dropKind != calDropNone {
		if idx := c.dropIndexAt(x, y); idx >= 0 {
			c.applyDrop(c.dropVals[idx])
			c.closeDrop()
			return 0
		}
		// 点标题热区: 同一个 = 收起, 另一个 = 直接切过去(与原生 select 一致)
		if head := c.headerHit(x, y); head >= 0 {
			block, kind := int(head/2), calHeadKind(head)
			if block == c.dropMonth && kind == c.dropKind {
				c.closeDrop()
			} else {
				c.toggleDrop(kind, block)
			}
			return 0
		}
		c.closeDrop()
		return 0
	}

	if !calIsGridKind(c.kind) {
		if head := c.headerHit(x, y); head >= 0 {
			c.toggleDrop(calHeadKind(head), int(head/2))
			return 0
		}
	}
	if b := c.hitButton(x, y, c.GetWidth()); b >= 0 {
		if b == 0 {
			c.movePage(-1, true)
		} else {
			c.movePage(1, true)
		}
		return 0
	}
	if fi := c.footHit(x, y); fi >= 0 {
		it := c.footer[fi]
		if it.OnClick != nil && !it.Disabled {
			it.OnClick()
		}
		return 0
	}
	if calIsGridKind(c.kind) {
		if idx := c.granCellAt(x, y, c.geom()); idx >= 0 {
			d := c.granUnitAt(idx)
			if !c.unitDisabled(d) {
				c.applySelect(d)
			}
		}
		return 0
	}
	idx := c.indexAt(x, y)
	if idx < 0 {
		return 0
	}
	block := int(idx / int32(calRows*7))
	cell := idx % int32(calRows*7)
	d := c.dateAtMonth(block, cell)
	if c.hideOutside {
		if m := c.monthAt(block); d.Month() != m.Month() || d.Year() != m.Year() {
			return 0 // 本月之外的格子已隐藏, 不参与点击
		}
	}
	if c.kind == DatePickerWeek {
		d = calCanonical(d, DatePickerWeek)
		if c.unitDisabled(d) {
			return 0
		}
		c.applySelect(d)
		return 0
	}
	if c.dateDisabled(d) {
		return 0
	}
	c.applySelect(d)
	return 0
}

// applySelect 把 d 落成选中(点击与键盘 Enter/空格共用一套): 先归一到当前粒度,
// 范围模式走 addToRange 状态机, 单选模式直接落值; 两种模式都让键盘焦点跟到该单元。
func (c *Calendar) applySelect(d time.Time) {
	d = calCanonical(d, c.kind)
	c.focusDay = d
	if c.mode == calModeRange {
		nf, nt, end, ok := calRangeAfterClickEx(c.rangeFrom, c.rangeTo, d, c.lockFrom, c.lockTo)
		if !ok {
			return
		}
		c.rangeFrom, c.rangeTo = nf, nt
		c.sel = c.rangeFrom
		c.followOutside(d)
		c.Redraw(false)
		if c.onRangeEdit != nil {
			c.onRangeEdit(c.rangeFrom, c.rangeTo, end)
		}
		if c.onRange != nil {
			c.onRange(c.rangeFrom, c.rangeTo)
		}
		return
	}
	c.sel = d
	c.followOutside(d)
	c.Redraw(false)
	if c.onSelect != nil {
		c.onSelect(d)
	}
}

// followOutside 让单月视图跟随点到/键盘落到"本月之外"的日期(shadcn 的行为);
// 多个月并排时不跳, 否则整块窗口会突然位移。月 / 季 / 年网格跳到单元所在页。
func (c *Calendar) followOutside(d time.Time) {
	if calIsGridKind(c.kind) {
		if !c.inView(d) {
			c.view = calPageAnchor(d, c.kind)
			c.clampView()
		}
		return
	}
	if c.months == 1 && (d.Month() != c.view.Month() || d.Year() != c.view.Year()) {
		c.view = calPageAnchor(d, c.kind)
		c.clampView()
	}
}

// ===== 键盘网格 =====

// installKeys 挂键盘网格。必须挂**窗口级**: 元素开了 EnableSwitchFocus 之后, xcgui
// 会把 ←/→ 当成"切换焦点"并在元素 KeyDown 之前执行(见 DESIGN 第八节 152), 元素自己
// 的 KeyDown 收不到方向键。
func (c *Calendar) installKeys() {
	c.hWindow = xui.HostWindowOf(c.Handle)
	if c.hWindow == 0 {
		return
	}
	w := window.NewByHandle(c.hWindow)
	if w == nil {
		return
	}
	// allowAddingMultiple: 同一个窗口里可能有多个日历(并排卡片), 不给这个开关时
	// 第二个注册会被事件总线丢掉, 那块日历就整块没键盘。
	c.keyID = w.AddEvent_KeyDown(func(hWin int, wParam, lParam uintptr, pbHandled *bool) int {
		if xc.XWnd_GetFocusEle(hWin) != c.Handle {
			return 0
		}
		return c.onKeyDown(wParam, pbHandled)
	}, true)
	c.Element.AddEvent_Destroy(func(hEle int, pbHandled *bool) int {
		if c.keyID > 0 {
			if xc.XC_IsHXCGUI(c.hWindow, xcc.XC_WINDOW) {
				w.RemoveEvent(xcc.WM_KEYDOWN, c.keyID)
			}
			c.keyID = 0
		}
		return 0
	})
}

// onKeyDown 处理键盘导航: 日粒度按 7 列移动(跨月自动翻页); 周粒度按整周移动;
// 月 / 季 / 年粒度按网格移动; PageUp/Down 翻页、Home/End 到行首尾、Enter/空格选中。
//
// 年/月下拉打开时方向键不抢 —— 下拉是自绘面板, 键盘留给日期网格反而会让面板卡在
// 半开状态; 这里只在没开面板时接管。
func (c *Calendar) onKeyDown(wParam uintptr, pbHandled *bool) int {
	if c.dropKind != calDropNone {
		return 0
	}
	shift := wapi.GetAsyncKeyState(int32(xcc.VK_Shift)) < 0
	oldView := c.view
	handled := false
	switch {
	case calIsGridKind(c.kind):
		handled = c.keyGrid(wParam)
	case c.kind == DatePickerWeek:
		handled = c.keyWeek(wParam, shift)
	default:
		handled = c.keyDate(wParam, shift)
	}
	if !handled {
		return 0
	}
	if !c.view.Equal(oldView) {
		c.notifyViewChange()
	}
	xui.NoteKeyboard() // 键盘操作后焦点环按 focus-visible 显示
	*pbHandled = true
	return 0
}

// keyDate 是日粒度的键盘网格(原有行为)。
func (c *Calendar) keyDate(wParam uintptr, shift bool) bool {
	switch wParam {
	case xcc.VK_Left:
		c.focusStep(-1)
	case xcc.VK_Right:
		c.focusStep(1)
	case xcc.VK_Up:
		c.focusStep(-7)
	case xcc.VK_Down:
		c.focusStep(7)
	case xcc.VK_Home:
		c.focusToEdge(false)
	case xcc.VK_End:
		c.focusToEdge(true)
	case xcc.VK_PageUp:
		if shift {
			c.focusMonths(-12)
		} else {
			c.focusMonths(-1)
		}
	case xcc.VK_PageDown:
		if shift {
			c.focusMonths(12)
		} else {
			c.focusMonths(1)
		}
	case xcc.VK_Enter, xcc.VK_Space:
		c.activateFocusDay()
	default:
		return false
	}
	return true
}

// keyWeek 是周粒度的键盘网格: 左右 / 上下按整周移动, Home/End 到周首 / 周末,
// PageUp/Down 换月(Shift 换年), Enter/空格选中整周。
func (c *Calendar) keyWeek(wParam uintptr, shift bool) bool {
	from := c.defaultFocusDay()
	var target time.Time
	switch wParam {
	case xcc.VK_Left, xcc.VK_Up:
		target = calAddUnit(from, -1, DatePickerWeek)
	case xcc.VK_Right, xcc.VK_Down:
		target = calAddUnit(from, 1, DatePickerWeek)
	case xcc.VK_Home:
		target = calCanonical(from, DatePickerWeek)
	case xcc.VK_End:
		target = calCanonical(from, DatePickerWeek).AddDate(0, 0, 6)
	case xcc.VK_PageUp:
		n := -1
		if shift {
			n = -12
		}
		target = calCanonical(calAddMonths(from, n), DatePickerWeek)
	case xcc.VK_PageDown:
		n := 1
		if shift {
			n = 12
		}
		target = calCanonical(calAddMonths(from, n), DatePickerWeek)
	case xcc.VK_Enter, xcc.VK_Space:
		c.activateFocusDay()
		return true
	default:
		return false
	}
	c.setFocusDay(c.clampFocusUnit(target))
	return true
}

// keyGrid 是月 / 季 / 年网格的键盘导航: 方向键按列 / 行移动, Home/End 行首尾,
// PageUp/Down 翻一页(月 / 季翻一年, 年翻十年), Enter/空格选中。
func (c *Calendar) keyGrid(wParam uintptr) bool {
	from := c.defaultFocusDay()
	cols, _, _ := calGranSpec(c.kind)
	idx := c.granFocusIndex(from)
	if idx < 0 {
		idx = 0
	}
	pageUnits := 12
	if c.kind == DatePickerQuarter {
		pageUnits = 4
	} else if c.kind == DatePickerYear {
		pageUnits = 10
	}
	var target time.Time
	switch wParam {
	case xcc.VK_Left:
		target = calAddUnit(from, -1, c.kind)
	case xcc.VK_Right:
		target = calAddUnit(from, 1, c.kind)
	case xcc.VK_Up:
		target = calAddUnit(from, -cols, c.kind)
	case xcc.VK_Down:
		target = calAddUnit(from, cols, c.kind)
	case xcc.VK_Home:
		target = calAddUnit(from, -(idx % cols), c.kind)
	case xcc.VK_End:
		target = calAddUnit(from, cols-1-(idx%cols), c.kind)
	case xcc.VK_PageUp:
		target = calAddUnit(from, -pageUnits, c.kind)
	case xcc.VK_PageDown:
		target = calAddUnit(from, pageUnits, c.kind)
	case xcc.VK_Enter, xcc.VK_Space:
		c.activateFocusDay()
		return true
	default:
		return false
	}
	c.setFocusDay(c.clampFocusUnit(target))
	return true
}

// clampFocusUnit 把键盘焦点夹进 minDate / maxDate 允许的单元范围。
func (c *Calendar) clampFocusUnit(d time.Time) time.Time {
	d = calCanonical(d, c.kind)
	if !c.minDate.IsZero() {
		if minU := calCanonical(c.minDate, c.kind); d.Before(minU) {
			d = minU
		}
	}
	if !c.maxDate.IsZero() {
		if maxU := calCanonical(c.maxDate, c.kind); d.After(maxU) {
			d = maxU
		}
	}
	return d
}

// defaultFocusDay 返回首次进入网格的落点: 已选日期 → 今天(在当前页内时) → 页首单元。
func (c *Calendar) defaultFocusDay() time.Time {
	if !c.rangeFrom.IsZero() {
		return calCanonical(c.rangeFrom, c.kind)
	}
	if !c.sel.IsZero() {
		return calCanonical(c.sel, c.kind)
	}
	now := calCanonical(time.Now(), c.kind)
	if c.inView(now) {
		return now
	}
	if calIsGridKind(c.kind) {
		return c.view
	}
	first := c.firstViewMonth()
	if c.kind == DatePickerWeek {
		return calCanonical(first, DatePickerWeek)
	}
	return first
}

// inViewMonths 报告某天是否落在当前可见月份块里(多月并排算整块; 日 / 周粒度用)。
func (c *Calendar) inViewMonths(d time.Time) bool {
	first := c.firstViewMonth()
	last := first.AddDate(0, c.months, -1)
	d = calDay(d)
	return !d.Before(first) && !d.After(last)
}

// firstViewMonth 返回第一个可见月的 1 号。
func (c *Calendar) firstViewMonth() time.Time {
	return time.Date(c.view.Year(), c.view.Month(), 1, 0, 0, 0, 0, time.Local)
}

// focusStep 把焦点日按格子步长移动(steps 为"天"的增量: ±1 为一天的列移动, ±7 为一行)。
// hideOutside 时空格子没有可落点, 一直往前找到可见月份的日期为止。
func (c *Calendar) focusStep(steps int) {
	from := c.focusDay
	if from.IsZero() {
		from = c.defaultFocusDay()
	}
	d := calDay(from).AddDate(0, 0, steps)
	if c.hideOutside {
		dir := 1
		if steps < 0 {
			dir = -1
		}
		for i := 0; i < 42 && !c.inViewMonths(d); i++ {
			d = d.AddDate(0, 0, dir)
		}
	}
	c.setFocusDay(d)
}

// focusToEdge 把焦点移到行首(Home)/行尾(End): 一行 = 7 格, 起点由 weekStart 决定。
func (c *Calendar) focusToEdge(last bool) {
	from := c.focusDay
	if from.IsZero() {
		from = c.defaultFocusDay()
	}
	off := (int(from.Weekday()) - int(c.weekStart) + 7) % 7
	if last {
		c.focusStep(6 - off)
		return
	}
	c.focusStep(-off)
}

// focusMonths 把焦点日按整月前后移动, 目标月没有该日时收到月末(1/31 + 1 月 = 2/28,
// 而不是 Go AddDate 的 3/3)。
func (c *Calendar) focusMonths(n int) {
	from := c.focusDay
	if from.IsZero() {
		from = c.defaultFocusDay()
	}
	c.setFocusDay(calAddMonths(calDay(from), n))
}

// setFocusDay 落定焦点日并保证它所在页可见: 落在可见块之前就把视图前移,
// 落在之后就让它的月份成为最后一个可见月(多月并排时整块一起平移)。
func (c *Calendar) setFocusDay(d time.Time) {
	d = calCanonical(d, c.kind)
	d = c.clampFocusUnit(d)
	if !c.inView(d) {
		if calIsGridKind(c.kind) {
			c.view = calPageAnchor(d, c.kind)
		} else if d.Before(c.firstViewMonth()) {
			c.view = calPageAnchor(d, c.kind)
		} else {
			c.view = calPageAnchor(d, c.kind).AddDate(0, -(c.months - 1), 0)
		}
		c.clampView()
	}
	c.focusDay = d
	c.Redraw(false)
}

// activateFocusDay 在焦点单元上按一次"选中"(Enter/空格), 禁用单元不响应。
func (c *Calendar) activateFocusDay() {
	d := c.focusDay
	if d.IsZero() {
		d = c.defaultFocusDay()
	}
	d = calCanonical(d, c.kind)
	if c.unitDisabled(d) {
		return
	}
	c.applySelect(d)
}

// calAddMonths 按月平移并保留"日", 目标月天数不足时收到月末。
func calAddMonths(t time.Time, n int) time.Time {
	y, m, day := t.Date()
	first := time.Date(y, time.Month(int(m)+n), 1, 0, 0, 0, 0, t.Location())
	if last := first.AddDate(0, 1, -1).Day(); day > last {
		day = last
	}
	return time.Date(first.Year(), first.Month(), day, 0, 0, 0, 0, t.Location())
}

// previewInfo 计算当前鼠标悬停对应的预览目标: 悬停日期格 / 粒度单元时返回该单元日期
// (to 为零值); 悬停预设页脚项时解析预设, 范围模式返回起止两端、单选模式只返回起点。
func (c *Calendar) previewInfo(idx, foot int32) (from, to time.Time, ok bool) {
	if idx >= 0 {
		if calIsGridKind(c.kind) {
			u := c.granUnitAt(int(idx))
			if u.IsZero() || c.unitDisabled(u) {
				return time.Time{}, time.Time{}, false
			}
			return u, time.Time{}, true
		}
		block := int(idx / int32(calRows*7))
		cell := idx % int32(calRows*7)
		d := c.dateAtMonth(block, cell)
		if c.hideOutside {
			m := c.monthAt(block)
			if d.Month() != m.Month() || d.Year() != m.Year() {
				return time.Time{}, time.Time{}, false
			}
		}
		if c.kind == DatePickerWeek {
			u := calCanonical(d, DatePickerWeek)
			if c.unitDisabled(u) {
				return time.Time{}, time.Time{}, false
			}
			return u, time.Time{}, true
		}
		if c.dateDisabled(d) {
			return time.Time{}, time.Time{}, false
		}
		return calDay(d), time.Time{}, true
	}
	if foot >= 0 && c.footPreset != nil {
		if p, has := c.footPreset[int(foot)]; has {
			f, t, ok := p.resolve(c.mode == calModeRange, time.Now())
			if !ok {
				return time.Time{}, time.Time{}, false
			}
			f = calCanonical(f, c.kind)
			if c.mode == calModeRange {
				if t.IsZero() {
					t = f
				}
				t = calCanonical(t, c.kind)
				f, t = calNormalizeRange(f, t)
				if f.IsZero() || c.unitDisabled(f) || c.unitDisabled(t) {
					return time.Time{}, time.Time{}, false
				}
			} else {
				t = time.Time{}
				if f.IsZero() || c.unitDisabled(f) {
					return time.Time{}, time.Time{}, false
				}
			}
			return f, t, true
		}
	}
	return time.Time{}, time.Time{}, false
}

// notifyPreview 去重后把悬停预览变化转给 onPreview(只读通知, 不改选中值).
func (c *Calendar) notifyPreview(from, to time.Time, ok bool) {
	if !ok {
		from, to = time.Time{}, time.Time{}
	}
	if c.previewOn == ok && c.previewFrom.Equal(from) && c.previewTo.Equal(to) {
		return
	}
	c.previewOn = ok
	c.previewFrom, c.previewTo = from, to
	if c.onPreview != nil {
		c.onPreview(from, to, ok)
	}
}

func (c *Calendar) onMouseMove(hEle int, nFlags int, pPt *xc.POINT, pbHandled *bool) int {
	x, y := pPt.X, pPt.Y

	if c.dropKind != calDropNone {
		c.notifyPreview(time.Time{}, time.Time{}, false)
		idx := c.dropIndexAt(x, y)
		changed := idx != c.hoverDrop
		if c.hoverIdx != -1 || c.hoverBtn != -1 || c.hoverHead != -1 || c.hoverFoot != -1 {
			c.hoverIdx, c.hoverBtn, c.hoverHead, c.hoverFoot = -1, -1, -1, -1
			changed = true
		}
		if changed {
			c.hoverDrop = idx
			c.Redraw(false)
		}
		return 0
	}

	idx := int32(-1)
	if calIsGridKind(c.kind) {
		if gi := c.granCellAt(x, y, c.geom()); gi >= 0 {
			if !c.unitDisabled(c.granUnitAt(gi)) {
				idx = int32(gi)
			}
		}
	} else {
		idx = c.indexAt(x, y)
		if idx >= 0 {
			block := int(idx / int32(calRows*7))
			d := c.dateAtMonth(block, idx%int32(calRows*7))
			if c.kind == DatePickerWeek {
				if c.unitDisabled(calCanonical(d, DatePickerWeek)) {
					idx = -1
				}
			} else {
				m := c.monthAt(block)
				if c.dateDisabled(d) || (c.hideOutside && (d.Month() != m.Month() || d.Year() != m.Year())) {
					idx = -1 // 禁用格 / 已隐藏的 outside 格不高亮
				}
			}
		}
	}
	btn := c.hitButton(x, y, c.GetWidth())
	head := c.headerHit(x, y)
	if calIsGridKind(c.kind) {
		head = -1
	}
	foot := c.footHit(x, y)
	if foot >= 0 {
		it := c.footer[foot]
		if it.OnClick == nil || it.Disabled {
			foot = -1
		}
	}
	if c.onPreview != nil {
		pf, pt, pok := c.previewInfo(idx, foot)
		c.notifyPreview(pf, pt, pok)
	}
	if idx != c.hoverIdx || btn != c.hoverBtn || head != c.hoverHead || foot != c.hoverFoot {
		c.hoverIdx, c.hoverBtn, c.hoverHead, c.hoverFoot = idx, btn, head, foot
		c.Redraw(false)
	}
	return 0
}

func (c *Calendar) onMouseLeave(hEle int, hEleStay int, pbHandled *bool) int {
	c.notifyPreview(time.Time{}, time.Time{}, false)
	// 鼠标离开卡片 = 点了"外部": 收起年月下拉(自绘下拉没有原生弹层的失焦机制)
	if c.dropKind != calDropNone {
		c.closeDrop()
	}
	if c.hoverIdx != -1 || c.hoverBtn != -1 || c.hoverHead != -1 || c.hoverFoot != -1 || c.hoverDrop != -1 {
		c.hoverIdx, c.hoverBtn, c.hoverHead, c.hoverFoot, c.hoverDrop = -1, -1, -1, -1, -1
		c.Redraw(false)
	}
	return 0
}

// onMouseWheel 只在下拉打开时接管滚轮(关闭时会关掉元素的滚轮事件, 让滚轮
// 继续交给外层滚动容器, 见 DESIGN 8.66 的 ScrollArea)。
func (c *Calendar) onMouseWheel(hEle int, nFlags int, pPt *xc.POINT, pbHandled *bool) int {
	if c.dropKind == calDropNone || c.dropContentH <= c.dropViewH {
		return 0
	}
	delta := int32(int16(uint16(nFlags >> 16)))
	if delta == 0 {
		return 0
	}
	step := c.dropRowH * 3
	if delta > 0 {
		c.dropScroll -= step
	} else {
		c.dropScroll += step
	}
	c.clampDropScroll()
	c.hoverDrop = c.dropIndexAt(pPt.X, pPt.Y)
	c.Redraw(false)
	*pbHandled = true
	return 0
}

// ---- 年月下拉 ----

// toggleDrop 打开 / 收起某一类下拉(再点同一个热区就是收起)。
func (c *Calendar) toggleDrop(kind, monthIdx int) {
	if monthIdx < 0 || monthIdx >= c.months {
		monthIdx = 0
	}
	if c.dropKind == kind && c.dropMonth == monthIdx {
		c.closeDrop()
		return
	}
	c.dropKind = kind
	c.dropMonth = monthIdx
	c.rebuildDropVals()
	c.hoverDrop = -1
	c.EnableEvent_XE_MOUSEWHEEL(true)
	c.layoutDrop()
	c.scrollDropToCurrent()
	c.Redraw(false)
}

// closeDrop 收起下拉。
func (c *Calendar) closeDrop() {
	if c.dropKind == calDropNone {
		return
	}
	c.dropKind = calDropNone
	c.dropMonth = 0
	c.dropVals = nil
	c.dropScroll = 0
	c.hoverDrop = -1
	c.EnableEvent_XE_MOUSEWHEEL(false)
	c.Redraw(false)
}

// dropBase 返回下拉所属月份块当前显示的年月。
func (c *Calendar) dropBase() time.Time {
	if c.dropMonth < 0 || c.dropMonth >= c.months {
		return c.view
	}
	return c.monthAt(c.dropMonth)
}

// rebuildDropVals 按当前类型生成下拉项: 月 1..12(受 min/max 年月限制),
// 年 = 设定范围或视图年 ±50(同样被 min/max 夹住)。
func (c *Calendar) rebuildDropVals() {
	if c.dropKind == calDropMonth {
		base := c.dropBase()
		from, to := 1, 12
		if !c.minDate.IsZero() && base.Year() == c.minDate.Year() && int(c.minDate.Month()) > from {
			from = int(c.minDate.Month())
		}
		if !c.maxDate.IsZero() && base.Year() == c.maxDate.Year() && int(c.maxDate.Month()) < to {
			to = int(c.maxDate.Month())
		}
		c.dropVals = c.dropVals[:0]
		for m := from; m <= to; m++ {
			c.dropVals = append(c.dropVals, m)
		}
		return
	}
	base := c.dropBase()
	from, to := c.yearFrom, c.yearTo
	if c.yearFrom == 0 && c.yearTo == 0 {
		from, to = base.Year()-50, base.Year()+50
	}
	if !c.minDate.IsZero() && c.minDate.Year() > from {
		from = c.minDate.Year()
	}
	if !c.maxDate.IsZero() && c.maxDate.Year() < to {
		to = c.maxDate.Year()
	}
	c.dropVals = c.dropVals[:0]
	for y := from; y <= to; y++ {
		c.dropVals = append(c.dropVals, y)
	}
}

// applyDrop 把下拉的选中值落到"被点的那一块"的显示页上(不动选中日期),
// 并夹进 min/max 页范围; 页有实际变化时触发 OnViewChange。
func (c *Calendar) applyDrop(v int) {
	base := c.dropBase()
	var target time.Time
	if c.dropKind == calDropYear {
		target = time.Date(v, base.Month(), 1, 0, 0, 0, 0, time.Local)
	} else {
		target = time.Date(base.Year(), time.Month(v), 1, 0, 0, 0, 0, time.Local)
	}
	old := c.view
	c.view = calPageAnchor(target, c.kind).AddDate(0, -c.dropMonth, 0)
	c.clampView()
	if !c.view.Equal(old) {
		c.notifyViewChange()
	}
}

// dropText 返回下拉项显示文本。
func (c *Calendar) dropText(v int) string {
	if c.dropKind == calDropYear {
		return fmt.Sprintf("%d年", v)
	}
	return fmt.Sprintf("%d月", v)
}

// dropCurrent 报告下拉项是否为当前显示的年 / 月(右侧打勾)。
func (c *Calendar) dropCurrent(v int) bool {
	base := c.dropBase()
	if c.dropKind == calDropYear {
		return v == base.Year()
	}
	return v == int(base.Month())
}

// layoutDrop 计算下拉面板几何。面板贴着被点的标题热区下方, 左右夹在卡片内;
// 行高按"12 行正好塞满可用高度"自适应, 放不下就滚动。所有尺寸随元素缩放。
func (c *Calendar) layoutDrop() bool {
	if c.dropKind == calDropNone || c.Element == nil {
		return false
	}
	g := c.geom()
	px := func(v int32) int32 { return int32(math.Round(float64(v) * g.s)) }
	pad := px(calDropPad)
	rowMin, rowMax := px(calDropRowMin), px(calDropRowMax)
	minW := px(calDropMinW)

	w, h := c.GetWidth(), c.GetHeight()
	anchor := xc.RECT{}
	if c.dropMonth >= 0 && c.dropMonth < len(c.hdrMonth) {
		if c.dropKind == calDropYear {
			anchor = c.hdrYear[c.dropMonth]
		} else {
			anchor = c.hdrMonth[c.dropMonth]
		}
	}
	if anchor.Bottom == 0 { // 还没绘制过: 退化成标题行下沿
		blockX := g.monthsLeft + int32(c.dropMonth)*(g.monthW+g.monthGap)
		anchor = xc.RECT{Left: blockX, Top: g.pad + g.titleH, Right: blockX + g.monthW, Bottom: g.pad + g.titleH}
	}

	t := xui.Current()
	f := xui.FontHandle(xui.FontSpec{Family: t.FontDefault.Family, Size: g.fontPx(t.FontDefault.Size)})
	maxW := int32(0)
	for _, v := range c.dropVals {
		if tw := xui.TextWidth(c.dropText(v), f); tw > maxW {
			maxW = tw
		}
	}
	pw := maxW + px(6) + px(22) + px(12) // 左 6 + 右 22(勾选图标) + 左右内边距
	if pw < minW {
		pw = minW
	}
	left := anchor.Left
	if left+pw > w-px(8) {
		left = w - px(8) - pw
	}
	if left < px(8) {
		left = px(8)
	}
	top := anchor.Bottom + px(calDropGap)
	avail := h - px(4) - top
	if avail < rowMin+pad*2+px(4) { // 下方实在太窄: 贴顶铺开
		top = px(4)
		avail = h - px(8)
	}

	rowH := (avail - pad*2) / 12
	if rowH > rowMax {
		rowH = rowMax
	}
	if rowH < rowMin {
		rowH = rowMin
	}
	contentH := int32(len(c.dropVals))*rowH + pad*2
	viewH := contentH
	if viewH > avail {
		viewH = avail
	}
	if viewH < rowH+pad*2 {
		viewH = rowH + pad*2
	}
	c.dropRect = xc.RECT{Left: left, Top: top, Right: left + pw, Bottom: top + viewH}
	c.dropRowH, c.dropViewH, c.dropContentH = rowH, viewH, contentH
	c.dropPad = pad
	c.clampDropScroll()
	return true
}

// dropRowsVisible 返回可视区域里完整行数。
func (c *Calendar) dropRowsVisible() int32 {
	if c.dropRowH <= 0 {
		return 0
	}
	return (c.dropViewH - c.dropPad*2) / c.dropRowH
}

// clampDropScroll 把滚动偏移吸附到整行并夹在可达范围内。
func (c *Calendar) clampDropScroll() {
	if c.dropRowH <= 0 {
		c.dropScroll = 0
		return
	}
	maxScroll := (int32(len(c.dropVals)) - c.dropRowsVisible()) * c.dropRowH
	if maxScroll < 0 {
		maxScroll = 0
	}
	if c.dropScroll > maxScroll {
		c.dropScroll = maxScroll
	}
	if c.dropScroll < 0 {
		c.dropScroll = 0
	}
	c.dropScroll = c.dropScroll / c.dropRowH * c.dropRowH
	if c.dropScroll > maxScroll {
		c.dropScroll = maxScroll
	}
}

// scrollDropToCurrent 打开时把当前年 / 月滚到可视区中间。
func (c *Calendar) scrollDropToCurrent() {
	base := c.dropBase()
	cur := int(base.Month())
	if c.dropKind == calDropYear {
		cur = base.Year()
	}
	idx := -1
	for i, v := range c.dropVals {
		if v == cur {
			idx = i
			break
		}
	}
	if idx < 0 || c.dropContentH <= c.dropViewH {
		c.dropScroll = 0
		return
	}
	c.dropScroll = int32(idx)*c.dropRowH - (c.dropViewH-c.dropRowH)/2
	c.clampDropScroll()
}

// dropIndexAt 把坐标换算成下拉项索引, 不在完整可见的行上时返回 -1。
func (c *Calendar) dropIndexAt(x, y int32) int32 {
	if c.dropKind == calDropNone || c.dropRowH <= 0 || !calInRect(c.dropRect, x, y) {
		return -1
	}
	top := c.dropRect.Top + c.dropPad
	if y < top || y >= c.dropRect.Bottom-c.dropPad {
		return -1
	}
	idx := (y - top + c.dropScroll) / c.dropRowH
	if idx < 0 || idx >= int32(len(c.dropVals)) {
		return -1
	}
	// 只认完整可见的行(面板上下可能露半行, 半行不响应)
	y0 := top + idx*c.dropRowH - c.dropScroll
	if y0 < top || y0+c.dropRowH > c.dropRect.Bottom-c.dropPad {
		return -1
	}
	return idx
}

// weekNames 是星期缩写, 索引 0 = 周日。
var weekNames = [7]string{"日", "一", "二", "三", "四", "五", "六"}

func (c *Calendar) onPaint(hEle int, hDraw int, pbHandled *bool) int {
	p := xui.BeginPaint(hEle, hDraw)
	if p == nil {
		return 0
	}
	*pbHandled = true
	t := xui.Current()

	// 卡片: bg-background(上游 calendar 根就是 bg-background + p-2, 没有 popover 的
	// ring 皮肤), 圆角交给外层卡片/弹层。
	// flat 模式(内嵌在 popover 弹层里)由弹层负责画, 这里跳过, 免出双层底色。
	if !c.flat {
		p.FillRound(&p.Rc, t.Background, t.RadiusLg())
	}

	g := c.geom()
	titleTop := p.Rc.Top + g.pad
	c.ringOn = false // 焦点环由 paintDay / paintGranCell 记矩形、所在块末尾统一画

	// 翻页按钮位于整块日历的左右两端(shadcn 的 nav 横跨所有月份)。
	prevOn, nextOn := c.canPrev(), c.canNext()
	prev := xc.RECT{Left: p.Rc.Left + g.pad, Top: titleTop, Right: p.Rc.Left + g.pad + g.cell, Bottom: titleTop + g.titleH}
	next := xc.RECT{Left: p.Rc.Right - g.pad - g.cell, Top: titleTop, Right: p.Rc.Right - g.pad, Bottom: titleTop + g.titleH}
	c.paintNavButton(p, t, g, prev, calHoverPrev, c.hoverBtn == 0 && prevOn, prevOn, icons.IconChevronLeft)
	c.paintNavButton(p, t, g, next, calHoverNext, c.hoverBtn == 1 && nextOn, nextOn, icons.IconChevronRight)

	c.hdrYear = c.hdrYear[:0]
	c.hdrMonth = c.hdrMonth[:0]
	if calIsGridKind(c.kind) {
		c.paintGrid(p, t, g)
	} else {
		// 每个月块: 标题(年月下拉)+ 星期行 + 日期网格。
		for i := 0; i < c.months; i++ {
			c.paintMonth(p, t, g, i)
		}
	}

	// ---- 页脚 ----
	c.paintFooter(p, t, g)

	// ---- 年月下拉(最后画, 盖住日期与页脚) ----
	c.paintDrop(p, t, g)
	return 0
}

// paintNavButton 画标题行左右两端的翻页按钮(ghost size-8, 悬停 bg-accent);
// enabled=false 时按到界禁用画成半透明 muted 且不响应悬停。
func (c *Calendar) paintNavButton(p *xui.Painter, t *xui.Theme, g calGeom, rc xc.RECT, key int32, active, enabled bool, icon string) {
	if enabled {
		if hv := xui.HoverItem(c.Handle, key, active); hv > 0 {
			p.FillRound(&rc, t.Accent.ScaleAlpha(hv), t.RadiusSm())
		}
	}
	iconSize := int32(math.Round(16 * g.s))
	ir := xc.RECT{
		Left:   rc.Left + (rc.Right-rc.Left-iconSize)/2,
		Top:    rc.Top + (rc.Bottom-rc.Top-iconSize)/2,
		Right:  rc.Left + (rc.Right-rc.Left+iconSize)/2,
		Bottom: rc.Top + (rc.Bottom-rc.Top+iconSize)/2,
	}
	col := t.Foreground
	if !enabled {
		col = t.MutedForeground.ScaleAlpha(0.5)
	}
	p.Icon(icon, &ir, col, 2)
}

// paintMonth 画第 i 个月: 标题行(年月热区)、星期行、6×7 日期网格与周数列。
func (c *Calendar) paintMonth(p *xui.Painter, t *xui.Theme, g calGeom, i int) {
	blockX := p.Rc.Left + g.monthsLeft + int32(i)*(g.monthW+g.monthGap)
	month := c.monthAt(i)
	titleTop := p.Rc.Top + g.pad

	// 标题中部预留两个翻页按钮的宽度(与 shadcn month_caption 的 px-(--cell-size) 一致)
	capL := blockX + g.cell
	capR := blockX + g.monthW - g.cell
	c.paintMonthHeader(p, t, g, i, month, capL, capR, titleTop)

	// ---- 星期行 ----
	weekTop := titleTop + g.titleH + g.gapTitle
	fSmall := xui.FontHandle(xui.FontSpec{Family: t.FontDefault.Family, Size: g.fontPx(t.FontDefault.Size - 2)})
	if fSmall != 0 {
		p.Draw.SetFont(fSmall)
	}
	if c.weekNums {
		// 周数列表头留空(shadcn WeekNumber 的 header 也是空白)
	}
	for col := int32(0); col < 7; col++ {
		rc := xc.RECT{
			Left:   blockX + g.weekW + col*g.cell,
			Top:    weekTop,
			Right:  blockX + g.weekW + (col+1)*g.cell,
			Bottom: weekTop + g.weekH,
		}
		name := weekNames[(int(c.weekStart)+int(col))%7]
		p.Text(name, &rc, t.MutedForeground, xcc.TextAlignFlag_Center|xcc.TextAlignFlag_Vcenter)
	}

	// ---- 周数列(每月各一列, 行首日期计算 ISO 周数) ----
	if c.weekNums {
		if fSmall != 0 {
			p.Draw.SetFont(fSmall)
		}
		for row := int32(0); row < int32(calRows); row++ {
			top := g.gridTop + row*(g.cell+g.rowGap)
			wrc := xc.RECT{
				Left:   blockX,
				Top:    top + p.Rc.Top,
				Right:  blockX + g.weekW,
				Bottom: top + g.cell + p.Rc.Top,
			}
			week := calWeekNumber(c.dateAtMonth(i, row*7), c.weekStart)
			p.Text(strconv.Itoa(week), &wrc, t.MutedForeground, xcc.TextAlignFlag_Center|xcc.TextAlignFlag_Vcenter)
		}
	}

	// ---- 日期格 ----
	f := xui.FontHandle(xui.FontSpec{Family: t.FontDefault.Family, Size: g.fontPx(t.FontDefault.Size)})
	if f != 0 {
		p.Draw.SetFont(f)
	}
	now := time.Now()
	for idx := int32(0); idx < int32(calRows*7); idx++ {
		d := c.dateAtMonth(i, idx)
		row, col := idx/7, idx%7
		rc := xc.RECT{
			Left:   blockX + g.weekW + col*g.cell,
			Top:    g.gridTop + row*(g.cell+g.rowGap) + p.Rc.Top,
			Right:  blockX + g.weekW + (col+1)*g.cell,
			Bottom: g.gridTop + row*(g.cell+g.rowGap) + g.cell + p.Rc.Top,
		}
		key := int32(i)*int32(calRows*7) + idx
		if c.kind == DatePickerWeek {
			key = int32(i)*int32(calRows) + row // 整周共用一条 hover 过渡
		}
		c.paintDay(p, t, g, month, d, rc, key, now, int32(i), row, col)
	}

	// focus-visible:ring-3 ring-ring/50 —— 画在整块网格之后, 免得被后面的格子盖住。
	if c.ringOn {
		c.ringOn = false
		if xui.FocusedByKeyboard() {
			halo := xc.RECT{
				Left:   c.ringRect.Left - 2,
				Top:    c.ringRect.Top - 2,
				Right:  c.ringRect.Right + 2,
				Bottom: c.ringRect.Bottom + 2,
			}
			p.StrokeRound(&halo, t.Ring.WithAlpha(128), t.RadiusSm()+2, 3)
		}
	}
}

// paintMonthHeader 画一个月的 "2026年 ⌄ 10月 ⌄", 并记下热区供命中判定复用。
func (c *Calendar) paintMonthHeader(p *xui.Painter, t *xui.Theme, g calGeom, block int, month time.Time, left, right, titleTop int32) {
	f := xui.FontHandle(xui.FontSpec{Family: t.FontDefault.Family, Size: g.fontPx(t.FontDefault.Size), Bold: true})
	if f != 0 {
		p.Draw.SetFont(f)
	}
	yearText := fmt.Sprintf("%d年", month.Year())
	monthText := fmt.Sprintf("%d月", int(month.Month()))
	if c.captionLabel {
		label := fmt.Sprintf("%d年%d月", month.Year(), int(month.Month()))
		rc := xc.RECT{Left: left, Top: titleTop, Right: right, Bottom: titleTop + g.titleH}
		p.Text(label, &rc, t.Foreground, xcc.TextAlignFlag_Center|xcc.TextAlignFlag_Vcenter)
		return
	}
	padX := int32(math.Round(24 * g.s)) // 左右各 12(含 chevron)
	gap := int32(math.Round(2 * g.s))
	h := int32(math.Round(24 * g.s))
	yearW := xui.TextWidth(yearText, f) + padX
	monthW := xui.TextWidth(monthText, f) + padX

	x := left + (right-left-yearW-gap-monthW)/2
	y := titleTop + (g.titleH-h)/2
	yearRc := xc.RECT{Left: x, Top: y, Right: x + yearW, Bottom: y + h}
	monthRc := xc.RECT{Left: yearRc.Right + gap, Top: y, Right: yearRc.Right + gap + monthW, Bottom: y + h}
	c.hdrYear = append(c.hdrYear, yearRc)
	c.hdrMonth = append(c.hdrMonth, monthRc)

	c.paintHeadLabel(p, t, g, yearRc, yearText, int32(block*2), c.hoverHead == int32(block*2) || (c.dropKind == calDropYear && c.dropMonth == block))
	c.paintHeadLabel(p, t, g, monthRc, monthText, int32(block*2+1), c.hoverHead == int32(block*2+1) || (c.dropKind == calDropMonth && c.dropMonth == block))
}

// paintHeadLabel 画一个"文字 + chevron-down"的标题按钮(打开时保持 bg-accent)。
func (c *Calendar) paintHeadLabel(p *xui.Painter, t *xui.Theme, g calGeom, rc xc.RECT, text string, headKey int32, active bool) {
	hv := xui.HoverItem(c.Handle, calHoverHead+headKey, active)
	if hv > 0 {
		p.FillRound(&rc, t.Accent.ScaleAlpha(hv), t.RadiusSm())
	}
	fore := xui.Fade(t.Foreground, t.AccentForeground, hv)
	chev := xui.Fade(t.MutedForeground, t.AccentForeground, hv)

	padL := int32(math.Round(6 * g.s))
	chevSize := int32(math.Round(10 * g.s))
	tr := rc
	tr.Left += padL
	tr.Right -= padL + chevSize
	p.Text(text, &tr, fore, xcc.TextAlignFlag_Left|xcc.TextAlignFlag_Vcenter)

	ir := xc.RECT{
		Left:   rc.Right - padL - chevSize,
		Top:    rc.Top + (rc.Bottom-rc.Top-chevSize)/2,
		Right:  rc.Right - padL,
		Bottom: rc.Top + (rc.Bottom-rc.Top+chevSize)/2,
	}
	p.Icon(icons.IconChevronDown, &ir, chev, 2)
}

// paintDay 画一个日期格: 范围色带 / 选中实心 / 今天 / 悬停 / 禁用 / 删除线。
// month 是格子所属的月份块(多个月时 outside 判定必须按各自的块来)。
// 周粒度走 paintWeekDay(整行选择 / 悬停)。
func (c *Calendar) paintDay(p *xui.Painter, t *xui.Theme, g calGeom, month time.Time, d time.Time, rc xc.RECT, key int32, now time.Time, block, row, col int32) {
	if c.kind == DatePickerWeek {
		c.paintWeekDay(p, t, g, month, d, rc, key, now, block, row, col)
		return
	}
	inMonth := d.Month() == month.Month() && d.Year() == month.Year()
	if c.hideOutside && !inMonth {
		return
	}
	dis := c.dateDisabled(d)
	struck := c.strike != nil && c.strike(d)
	isToday := !c.hideToday && calSameDay(d, now)
	// 键盘焦点格: 记下矩形, 由所在月份块画完网格后统一画环(见 paintMonth)。
	if inMonth && c.hasFocus && !c.focusDay.IsZero() && calSameDay(d, c.focusDay) {
		c.ringRect, c.ringOn = rc, true
	}
	// 选中/范围标识只画在"本月"格上: 多月并排时同一天会同时出现在相邻块的
	// outside 区(如 9 月块的拖尾就是 10 月上旬), 按日期判定会让端点/色带在
	// 隔壁块重复出现(实测: 范围端点同时高亮两处 + 隔壁块一份, 共 3 个"选中")。
	isSel := !c.sel.IsZero() && calSameDay(d, c.sel) && c.mode == calModeSingle && inMonth
	isStart := !c.rangeFrom.IsZero() && calSameDay(d, c.rangeFrom) && inMonth
	isEnd := !c.rangeTo.IsZero() && calSameDay(d, c.rangeTo) && inMonth
	inRange := c.mode == calModeRange && inMonth && !c.rangeFrom.IsZero() && !c.rangeTo.IsZero() &&
		!calDay(d).Before(calDay(c.rangeFrom)) && !calDay(d).After(calDay(c.rangeTo))
	endpoint := isSel || ((isStart || isEnd) && c.mode == calModeRange)
	sameEnds := inRange && calSameDay(c.rangeFrom, c.rangeTo)
	band := inRange && !sameEnds

	half := func(c0 xui.Color) xui.Color { return c0.ScaleAlpha(0.5) }

	// 范围中段: 铺满格子的 muted 色带, 两端做单侧圆角(react-day-picker 的
	// range_start / range_middle / range_end); 端点再用 primary 实心盖上去。
	// 上游用的是 bg-muted(不是 hover/today 的 accent), 文字保持 foreground。
	if band {
		bandColor := t.Muted
		if dis {
			bandColor = half(t.Muted)
		}
		corners := xui.Corners{}
		if isStart {
			corners.TopLeft, corners.BottomLeft = t.RadiusSm(), t.RadiusSm()
		}
		if isEnd {
			corners.TopRight, corners.BottomRight = t.RadiusSm(), t.RadiusSm()
		}
		p.FillRoundCorners(&rc, bandColor, corners)
	}

	switch {
	case endpoint && dis:
		p.FillRound(&rc, half(t.Primary), t.RadiusSm())
	case endpoint:
		p.FillRound(&rc, t.Primary, t.RadiusSm())
	case isToday && !band && dis:
		p.FillRound(&rc, half(t.Accent), t.RadiusSm())
	case isToday && !band:
		p.FillRound(&rc, t.Accent, t.RadiusSm())
	case !dis && !band:
		if hv := xui.HoverItem(c.Handle, key, c.hoverIdx == key); hv > 0 {
			p.FillRound(&rc, t.Accent.ScaleAlpha(hv), t.RadiusSm())
		}
	}

	// 预订日期(shadcn booked-dates 示例)= disabled + `opacity-100` 的 line-through:
	// 划线本身就把"不可用"说清楚了, 所以被划线的格子不再叠 50% 变淡, 否则一条
	// 半透明灰线压在半透明灰字上等于什么都没画(实测不可见)。
	fore := t.Foreground
	switch {
	case dis && struck && endpoint:
		fore = t.PrimaryForeground
	case dis && struck:
		fore = t.MutedForeground
	case dis && endpoint:
		fore = half(t.PrimaryForeground)
	case dis:
		fore = half(t.MutedForeground)
	case endpoint:
		fore = t.PrimaryForeground
	case inRange:
		fore = t.Foreground
	case isToday:
		fore = t.AccentForeground
	case !inMonth:
		fore = t.MutedForeground
	}
	p.Text(strconv.Itoa(d.Day()), &rc, fore, xcc.TextAlignFlag_Center|xcc.TextAlignFlag_Vcenter)

	// 预订日期: 文字上画一条删除线(react-day-picker 的 modifiersClassNames line-through)。
	if struck {
		padding := g.cell / 4
		if padding < 2 {
			padding = 2
		}
		midY := rc.Top + (rc.Bottom-rc.Top)/2
		p.Line(rc.Left+padding, midY, rc.Right-padding, midY, fore, 1)
	}
}

// paintWeekDay 画周粒度下的一个日期格: 选中 / 范围 / 悬停 / 焦点环都按整行(一周).
// 单格只负责铺整周填充的一段(行首 / 行尾取外圆角), 于是整行看起来是一条圆角条。
func (c *Calendar) paintWeekDay(p *xui.Painter, t *xui.Theme, g calGeom, month time.Time, d time.Time, rc xc.RECT, key int32, now time.Time, block, row, col int32) {
	inMonth := d.Month() == month.Month() && d.Year() == month.Year()
	if c.hideOutside && !inMonth {
		return
	}
	wk := calCanonical(d, DatePickerWeek)
	dis := c.unitDisabled(wk)
	isToday := !c.hideToday && calSameDay(d, calDay(now))
	if c.hasFocus && !c.focusDay.IsZero() && calSameUnit(c.focusDay, wk, DatePickerWeek) {
		if !c.ringOn {
			c.ringRect, c.ringOn = rc, true
		} else {
			if rc.Left < c.ringRect.Left {
				c.ringRect.Left = rc.Left
			}
			if rc.Right > c.ringRect.Right {
				c.ringRect.Right = rc.Right
			}
			if rc.Top < c.ringRect.Top {
				c.ringRect.Top = rc.Top
			}
			if rc.Bottom > c.ringRect.Bottom {
				c.ringRect.Bottom = rc.Bottom
			}
		}
	}
	half := func(c0 xui.Color) xui.Color { return c0.ScaleAlpha(0.5) }
	isSel, isStart, isEnd, inRange := false, false, false, false
	if c.mode == calModeRange {
		from := calCanonical(c.rangeFrom, DatePickerWeek)
		to := calCanonical(c.rangeTo, DatePickerWeek)
		isStart = !c.rangeFrom.IsZero() && wk.Equal(from)
		isEnd = !c.rangeTo.IsZero() && wk.Equal(to)
		inRange = !c.rangeFrom.IsZero() && !c.rangeTo.IsZero() && !wk.Before(from) && !wk.After(to)
	} else {
		isSel = !c.sel.IsZero() && calSameUnit(wk, c.sel, DatePickerWeek)
	}
	endpoint := isSel || isStart || isEnd
	corners := xui.Corners{}
	if col == 0 {
		corners.TopLeft, corners.BottomLeft = t.RadiusSm(), t.RadiusSm()
	}
	if col == 6 {
		corners.TopRight, corners.BottomRight = t.RadiusSm(), t.RadiusSm()
	}
	// 范围中段整行铺 muted 色带; 端点 / 选中整行铺 primary
	if inRange && !endpoint {
		band := t.Muted
		if dis {
			band = half(t.Muted)
		}
		p.FillRoundCorners(&rc, band, corners)
	}
	hoverRow := -1
	if c.hoverIdx >= 0 {
		hb := int(c.hoverIdx) / int(calRows*7)
		hr := (int(c.hoverIdx) % int(calRows*7)) / 7
		if hb == int(block) {
			hoverRow = hr
		}
	}
	hv := xui.HoverItem(c.Handle, key, hoverRow == int(row) && !dis)
	switch {
	case endpoint && dis:
		p.FillRoundCorners(&rc, half(t.Primary), corners)
	case endpoint:
		p.FillRoundCorners(&rc, t.Primary, corners)
	case inRange:
		// 中段色带上面不再叠悬停 / 今天
	case isToday && dis:
		p.FillRound(&rc, half(t.Accent), t.RadiusSm())
	case isToday:
		p.FillRound(&rc, t.Accent, t.RadiusSm())
	case !dis && hv > 0:
		p.FillRoundCorners(&rc, t.Accent.ScaleAlpha(hv), corners)
	}
	fore := t.Foreground
	switch {
	case dis && endpoint:
		fore = half(t.PrimaryForeground)
	case endpoint:
		fore = t.PrimaryForeground
	case dis:
		fore = half(t.MutedForeground)
	case inRange:
		fore = t.Foreground
	case isToday:
		fore = t.AccentForeground
	case !inMonth:
		fore = t.MutedForeground
	}
	p.Text(strconv.Itoa(d.Day()), &rc, fore, xcc.TextAlignFlag_Center|xcc.TextAlignFlag_Vcenter)
}

// paintGrid 画月 / 季 / 年粒度的网格面板: 居中标题 + 3×4 / 2×2 单元网格,
// 选中 / 今天 / 悬停 / 禁用沿用日期格同一套令牌与圆角。
func (c *Calendar) paintGrid(p *xui.Painter, t *xui.Theme, g calGeom) {
	// 标题: 年月粒度显示年份, 年粒度显示十年段
	title := fmt.Sprintf("%d年", c.view.Year())
	if c.kind == DatePickerYear {
		start := (c.view.Year() / 10) * 10
		title = fmt.Sprintf("%d年 - %d年", start, start+9)
	}
	fBold := xui.FontHandle(xui.FontSpec{Family: t.FontDefault.Family, Size: g.fontPx(t.FontDefault.Size), Bold: true})
	if fBold != 0 {
		p.Draw.SetFont(fBold)
	}
	capL := p.Rc.Left + g.pad + g.cell
	capR := p.Rc.Right - g.pad - g.cell
	if capR > capL {
		trc := xc.RECT{Left: capL, Top: p.Rc.Top + g.pad, Right: capR, Bottom: p.Rc.Top + g.pad + g.titleH}
		p.Text(title, &trc, t.Foreground, xcc.TextAlignFlag_Center|xcc.TextAlignFlag_Vcenter)
	}

	f := xui.FontHandle(xui.FontSpec{Family: t.FontDefault.Family, Size: g.fontPx(t.FontDefault.Size)})
	if f != 0 {
		p.Draw.SetFont(f)
	}
	_, _, count := calGranSpec(c.kind)
	for i := 0; i < count; i++ {
		d := c.granUnitAt(i)
		rc := c.granRect(i, g)
		rc.Left += p.Rc.Left
		rc.Right += p.Rc.Left
		rc.Top += p.Rc.Top
		rc.Bottom += p.Rc.Top
		c.paintGranCell(p, t, d, rc, int32(i), i)
	}
	if c.ringOn {
		c.ringOn = false
		if xui.FocusedByKeyboard() {
			halo := xc.RECT{
				Left:   c.ringRect.Left - 2,
				Top:    c.ringRect.Top - 2,
				Right:  c.ringRect.Right + 2,
				Bottom: c.ringRect.Bottom + 2,
			}
			p.StrokeRound(&halo, t.Ring.WithAlpha(128), t.RadiusSm()+2, 3)
		}
	}
}

// paintGranCell 画月 / 季 / 年网格里的一个单元。
func (c *Calendar) paintGranCell(p *xui.Painter, t *xui.Theme, d time.Time, rc xc.RECT, key int32, idx int) {
	dis := c.unitDisabled(d)
	isToday := !c.hideToday && calSameUnit(d, time.Now(), c.kind)
	isSel, isStart, isEnd, inRange := false, false, false, false
	if c.mode == calModeRange {
		from := calCanonical(c.rangeFrom, c.kind)
		to := calCanonical(c.rangeTo, c.kind)
		isStart = !c.rangeFrom.IsZero() && calSameUnit(d, from, c.kind)
		isEnd = !c.rangeTo.IsZero() && calSameUnit(d, to, c.kind)
		u := calCanonical(d, c.kind)
		inRange = !c.rangeFrom.IsZero() && !c.rangeTo.IsZero() && !u.Before(from) && !u.After(to)
	} else {
		isSel = !c.sel.IsZero() && calSameUnit(d, c.sel, c.kind)
	}
	endpoint := isSel || isStart || isEnd
	half := func(c0 xui.Color) xui.Color { return c0.ScaleAlpha(0.5) }
	if c.hasFocus && !c.focusDay.IsZero() && calSameUnit(c.focusDay, d, c.kind) {
		c.ringRect, c.ringOn = rc, true
	}
	if inRange && !endpoint {
		band := t.Muted
		if dis {
			band = half(t.Muted)
		}
		p.FillRound(&rc, band, t.RadiusSm())
	}
	hv := xui.HoverItem(c.Handle, key, c.hoverIdx == key && !dis)
	switch {
	case endpoint && dis:
		p.FillRound(&rc, half(t.Primary), t.RadiusSm())
	case endpoint:
		p.FillRound(&rc, t.Primary, t.RadiusSm())
	case inRange:
		// 中段 muted 底
	case isToday && dis:
		p.FillRound(&rc, half(t.Accent), t.RadiusSm())
	case isToday:
		p.FillRound(&rc, t.Accent, t.RadiusSm())
	case !dis && hv > 0:
		p.FillRound(&rc, t.Accent.ScaleAlpha(hv), t.RadiusSm())
	}
	fore := t.Foreground
	switch {
	case dis && endpoint:
		fore = half(t.PrimaryForeground)
	case endpoint:
		fore = t.PrimaryForeground
	case dis:
		fore = half(t.MutedForeground)
	case inRange:
		fore = t.Foreground
	case isToday:
		fore = t.AccentForeground
	case c.granEdge(idx):
		fore = t.MutedForeground
	}
	p.Text(c.granLabel(d), &rc, fore, xcc.TextAlignFlag_Center|xcc.TextAlignFlag_Vcenter)
}

// paintFooter 画页脚: 1px 分隔线(卡片全宽) + 水平居中、可换行的一组项。
func (c *Calendar) paintFooter(p *xui.Painter, t *xui.Theme, g calGeom) {
	if len(c.footer) == 0 {
		return
	}
	footerTop := p.Rc.Bottom - g.footH
	p.Line(p.Rc.Left, footerTop, p.Rc.Right, footerTop, t.Border, 1)

	f := xui.FontHandle(xui.FontSpec{Family: t.FontDefault.Family, Size: g.fontPx(t.FontDefault.Size)})
	if f != 0 {
		p.Draw.SetFont(f)
	}
	contentTop := footerTop + 1 + g.foot.padTop

	c.footRects = c.footRects[:0]
	for rowIdx, row := range g.foot.rows {
		total := int32(0)
		for k, idx := range row {
			if k > 0 {
				total += g.footGap
			}
			total += g.foot.widths[idx]
		}
		x := p.Rc.Left + (p.W()-total)/2
		y := contentTop + int32(rowIdx)*(g.foot.rowH+g.foot.rowGap)
		for _, idx := range row {
			it := c.footer[idx]
			rc := xc.RECT{Left: x, Top: y, Right: x + g.foot.widths[idx], Bottom: y + g.foot.rowH}
			c.footRects = append(c.footRects, rc)
			if it.OnClick != nil {
				hv := xui.HoverItem(c.Handle, calHoverFoot+idx, c.hoverFoot == idx && !it.Disabled)
				if hv > 0 {
					p.FillRound(&rc, t.Accent.ScaleAlpha(hv), t.RadiusSm())
				}
				fore := xui.Fade(t.MutedForeground, t.AccentForeground, hv)
				if it.Disabled {
					fore = t.MutedForeground.ScaleAlpha(0.5)
				}
				p.Text(it.Text, &rc, fore, xcc.TextAlignFlag_Center|xcc.TextAlignFlag_Vcenter)
			} else {
				p.Text(it.Text, &rc, t.MutedForeground, xcc.TextAlignFlag_Center|xcc.TextAlignFlag_Vcenter)
			}
			x = rc.Right + g.footGap
		}
	}
}

// paintDrop 画年月下拉面板: bg-popover rounded-md + ring, 悬停 bg-accent,
// 当前值右侧打勾; 内容超出可视高度时右侧画 2px 滚动条(滚轮滚动)。
func (c *Calendar) paintDrop(p *xui.Painter, t *xui.Theme, g calGeom) {
	if !c.layoutDrop() {
		return
	}
	rc := c.dropRect
	p.FillRound(&rc, t.Popover, t.RadiusMd())
	p.StrokeRound(&rc, t.Foreground.WithAlpha(26), t.RadiusMd(), 1)

	viewTop := rc.Top + c.dropPad
	viewBottom := rc.Bottom - c.dropPad
	scrollable := c.dropContentH > c.dropViewH
	s := g.s
	if s <= 0 {
		s = calDefaultScale
	}
	padX := func(v int32) int32 { return int32(math.Round(float64(v) * s)) }

	if f := xui.FontHandle(xui.FontSpec{Family: t.FontDefault.Family, Size: g.fontPx(t.FontDefault.Size)}); f != 0 {
		p.Draw.SetFont(f)
	}
	for i, v := range c.dropVals {
		y0 := viewTop + int32(i)*c.dropRowH - c.dropScroll
		y1 := y0 + c.dropRowH
		if y0 < viewTop || y1 > viewBottom {
			continue // 半行不画: 面板自带底色, 不会露出破绽
		}
		item := xc.RECT{Left: rc.Left + c.dropPad, Top: y0, Right: rc.Right - c.dropPad, Bottom: y1}
		if scrollable {
			item.Right -= padX(4)
		}
		hv := xui.HoverItem(c.Handle, calHoverDrop+int32(i), c.hoverDrop == int32(i))
		fore := t.PopoverForeground
		if hv > 0 {
			p.FillRound(&item, t.Accent.ScaleAlpha(hv), t.RadiusSm())
			fore = xui.Fade(fore, t.AccentForeground, hv)
		}
		tr := item
		tr.Left += padX(6)
		tr.Right -= padX(22)
		p.Text(c.dropText(v), &tr, fore, xcc.TextAlignFlag_Left|xcc.TextAlignFlag_Vcenter)

		if c.dropCurrent(v) {
			cs := padX(14)
			ir := xc.RECT{
				Left:   item.Right - padX(6) - cs,
				Top:    item.Top + (item.Bottom-item.Top-cs)/2,
				Right:  item.Right - padX(6),
				Bottom: item.Top + (item.Bottom-item.Top+cs)/2,
			}
			p.Icon(icons.IconCheck, &ir, fore, 2)
		}
	}

	if scrollable {
		trackH := viewBottom - viewTop
		thumbH := trackH * c.dropViewH / c.dropContentH
		if min := padX(16); thumbH < min {
			thumbH = min
		}
		maxScroll := c.dropContentH - c.dropViewH
		y := viewTop
		if maxScroll > 0 {
			y += (trackH - thumbH) * c.dropScroll / maxScroll
		}
		barW := padX(2)
		if barW < 2 {
			barW = 2
		}
		bar := xc.RECT{Left: rc.Right - padX(5), Top: y, Right: rc.Right - padX(5) + barW, Bottom: y + thumbH}
		p.FillRound(&bar, t.Foreground.WithAlpha(38), 1)
	}
}
