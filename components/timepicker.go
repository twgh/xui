package ui

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/twgh/xcgui/app"
	"github.com/twgh/xcgui/widget"
	"github.com/twgh/xcgui/xc"
	"github.com/twgh/xcgui/xcc"
	"github.com/twgh/xui"
	"github.com/twgh/xui/icons"
)

// TimePicker 时间框: 自绘触发区 + 弹层里按格式排布的滚动列(时 / 分 / 秒 / 上午下午)。
//
// shadcn 没有官方 time-picker, 这里按社区通行形态实现(与 date-picker 同一套
// Popover 骨架):
//   - 触发区 = outline 按钮(与 DatePicker 完全同款): 时钟图标 + "09:30";
//     有值且悬停 / 键盘聚焦 / 弹层打开时右侧显示清除钮 ×;
//     键盘 focus-visible 画 ring-3 ring-ring/50; 校验失败态 destructive 边框 + 红环;
//   - 弹层 = 卡片, 每列 64 宽、8 项高(28×8), 列间 8px 间隙; 列由 format 决定:
//     "15"/"03" → 时列, "04" → 分列, "05" → 秒列, "PM"/"pm" 或 12 小时制 → 上午 / 下午列;
//     默认 "15:04" 两列, 未设置值时占位符 "选择时间";
//   - 列表载体是原生 ListBox(滚动、滚轮都是原生的), 条目背景与文字自绘: 选中
//     bg-primary + 文字 primary-foreground, 悬停 bg-accent(150ms 过渡), 禁用项置灰;
//     点击 / 键盘选中即回写触发区并回调 OnChange, 弹层保持打开(继续改另一列);
//     点外部 / ESC 关闭, ESC 关闭后焦点归还触发区;
//     双击同一选项 / Enter / 页脚可选「关闭」项关闭弹层并归还焦点;
//   - 步长(WithTimePickerHourStep / MinuteStep / SecondStep): 列只列步长的倍数;
//   - 禁用时间(WithTimePickerDisabledTime): 按当前时 / 分 / 秒动态返回各列禁用项,
//     默认置灰不可选、不高亮、键盘跳过; WithTimePickerHideDisabledOptions 直接从列中移除;
//   - 12 小时制(WithTimePicker12Hours): 小时列 12, 01..11 + 上午 / 下午列, 内部仍存 0-23;
//   - 页脚(WithTimePickerFooter / WithTimePickerShowNow / WithTimePickerClearable):
//     弹层底部一行幽灵按钮, 放不下自动换行, "此刻"把值设为当前系统时间;
//   - 悬停预览(WithTimePickerPreview): 悬停列条目时触发区淡色显示候选时间, 移出恢复;
//   - 滚动即改变(WithTimePickerChangeOnScroll): 列滚动落稳后取视口首项(顶部第一行)写值并回调;
//   - 滚轮逐行(WithTimePickerWheelOneRow): 默认原生每格 3 行, 开启后每格只走一行;
//   - 默认打开值(WithTimePickerOpenValue): 未选值时打开面板的列定位 / 高亮, 不写值;
//   - 开合 / 定位 / 焦点 / 禁用: Open / Close / IsOpen / OnOpenChange / DefaultOpen,
//     Side / Align, Focus / Blur / OnFocus / OnBlur, SetDisabled / Disabled;
//   - 清除: WithTimePickerClear 默认开, 触发区 × 清空不弹层、焦点留触发区并回调 OnClear;
//     旧 WithTimePickerClearable 保留为页脚"清空"按钮(点了清空并收起弹层).
//
// 为什么不做"确定按钮": shadcn 的 popover 语义是选择即生效, 选完继续留在弹层里改
// 更顺手; 需要确认交底时用 OnChange 回调即可.
//
// 页脚可选的「关闭」项不是确定按钮: 选值在点选时已生效, 它只关闭弹层、不提交不暂存值.
type TimePicker struct {
	*widget.Element

	hour, minute, second int
	placeholder          string
	empty                bool // 未设置: 触发区画占位符, 不画 00:00
	clearable            bool // 弹层页脚是否提供"清空"按钮
	clear                bool // 触发区清除钮(默认开)
	invalid              bool
	disabled             bool
	size                 SelectSize

	onChange        func(hour, minute int)
	onClear         func()
	onOpen          func(open bool)
	onFocus         func()
	onBlur          func()
	disabledTime    func(hour, minute, second int) (hours, minutes, seconds []int)
	formats         []string
	twelve          bool
	hourStep        int
	minuteStep      int
	secondStep      int
	hideDisabled    bool
	hasOpenValue    bool
	openValue       [3]int
	openBase        [3]int // 空态实际基准(默认打开值落进禁用集合时顺延后的可用时间)
	preview         bool
	previewOn       bool
	previewH        int
	previewM        int
	previewS        int
	footer          []CalendarFooterItem
	footerItems     []CalendarFooterItem
	footerEle       *widget.Element
	footHover       int
	showNow         bool
	showCloseButton bool
	changeOnScroll  bool
	wheelOneRow     bool // 滚轮每格只走一行(默认关: 原生每格 3 行)
	defaultOpen     bool
	side            PopoverSide
	align           PopoverAlign
	sideSet         bool
	alignSet        bool
	hover           bool
	hoverClear      bool

	layout   string // 显示布局(第一个 format, 空则按 12 小时制给默认)
	use12    bool   // 12 小时制显示(WithTimePicker12Hours 或布局里的 03 / PM token)
	colKinds []tpColKind

	columns   []*tpColumn
	activeCol int
	dis       tpDisabledSet
	syncing   bool       // 重建列 / 程序化滚动期间屏蔽点击与滚动回调
	lastClick tpClickRec // 双击关闭: 上一次点选的列 / 选项值 / 时间

	panel *popoverPanel
}

// 时间弹层几何(逻辑像素): 每列 64 宽、8 项可见(28×8), p-3 内边距、列间 8px.
const (
	tpColW     int32 = 64
	tpListH    int32 = 224
	tpPad      int32 = 12
	tpGap      int32 = 8
	tpItemH    int32 = 28
	tpItemTop  int32 = 7 // 首项顶部内缩 = 内边距 4 + 3(实测 ListBox)
	tpGapY     int32 = 4 // 弹层与触发区的垂直间距(sideOffset)
	tpLineStep int32 = tpItemH + 1
	// 选中项对齐首行后, 最后一项要能滚到首行需要尾部多出 (可见行数-1)=7 行滚动空间.
	// 实测 ListBox 内容高 = 项数*步进 + 10(顶缩 7 - 末行缝 1 + 底内边距 4), 上限 =
	// 内容高 - tpListH; 6 个空占位行(6*29) + 底内边距 15(比默认 4 多 11) 恰好让
	// 滚动上限 = (项数-1)*步进, 最后一项不会因上限多出十几像素而被顶边裁掉半截.
	tpTailRows int32 = 6
	tpTailPadB int32 = 15

	// 触发区内嵌按钮(清除钮, 口径同 DatePicker): 32 高用 24, sm 28 缩到 20,
	// 上下各留 4px(环带 3px + 1px 余量).
	tpBtnEdge     int32 = 6
	tpBtnGap      int32 = 4
	tpBtnMax      int32 = 24
	tpBtnMin      int32 = 16
	tpBtnRadius   int32 = 5
	tpClearIconPx int32 = 14

	// 页脚规格(与 Calendar 页脚同款): 1px 分隔线 + 上 6 + 按钮 24 + 下 6,
	// 按钮左右 px-2(8), 项间距 8, 行距 4.
	tpFootBtnH   int32 = 24
	tpFootPadX   int32 = 8
	tpFootPadTop int32 = 6
	tpFootPadBot int32 = 6
	tpFootGap    int32 = 8
	tpFootRowGap int32 = 4

	// 双击关闭窗口(与 Cascader changeOnSelect 父项双击同口径): 500ms 内再次点到
	// 同一列的同一项 = 关闭弹层(选值在第一次点击时已生效).
	tpDblClickWindow = 500 * time.Millisecond
)

// tpClickRec 记录列里上一次点选的项, 用来判断"双击同一项"关闭.
type tpClickRec struct {
	at  time.Time
	col int
	val int
}

// hit 记录本次点选并报告是否与上一次构成双击(同一列同一项且间隔不超过 tpDblClickWindow).
func (c *tpClickRec) hit(col, val int, now time.Time) bool {
	dbl := col == c.col && val == c.val && !c.at.IsZero() && now.Sub(c.at) <= tpDblClickWindow
	c.at, c.col, c.val = now, col, val
	return dbl
}

// reset 清掉上一次点选(关闭 / 重开弹层), 避免跨开合误判双击.
func (c *tpClickRec) reset() { *c = tpClickRec{col: -1} }

// hover 过渡键(按 owner 分组, 不与其它组件撞车).
const (
	tpHoverClear int32 = 900
	tpHoverFoot  int32 = 1000 // 1000+i: 页脚项
)

// tpColKind 是时间列的类型.
type tpColKind int

const (
	tpColHour tpColKind = iota
	tpColMinute
	tpColSecond
	tpColMeridiem
)

// tpOption 是某一列里的一个候选项.
//
// Value 的口径: 时列 24 小时制为 0-23、12 小时制为 1-12(12 表示 12 点);
// 分 / 秒为 0-59; 上午下午列 0 = 上午 / 1 = 下午.
type tpOption struct {
	Value int
	Label string
}

// tpColumn 是弹层里的一列.
type tpColumn struct {
	idx       int
	kind      tpColKind
	lb        *widget.ListBox
	opts      []tpOption // 按步长生成的全部候选
	shown     []tpOption // 当前 ListBox 里实际显示的项(隐藏禁用项时是 opts 的子集)
	x         int32
	progPos   int32 // 最近一次程序化滚动落点(区分用户滚动, 见 onColumnScroll)
	progValid bool
	hoverIdx  int   // 组件自己跟踪的悬停项(与预览同源, 不依赖原生条目的 Stay 状态)
	itemL     int32 // 条目矩形左右边界(ListBox 客户区坐标, 取自 DrawItem 的 RcItem)
	itemR     int32
	wheelAcc  int32 // 高精度滚轮增量累计(每满 120 走一行, 见 MouseWheel 拦截)
}

// tpDisabledSet 是缓存下来的当前禁用项集合.
type tpDisabledSet struct {
	hours   [24]bool
	minutes [60]bool
	seconds [60]bool
}

// TimePickerWidth 返回默认两列弹层卡片的宽度.
func TimePickerWidth() int32 { return tpPad*2 + tpColW*2 + tpGap }

// TimePickerHeight 返回无页脚时弹层卡片的高度.
func TimePickerHeight() int32 { return tpPad*2 + tpListH }

// TimePickerOption 时间框配置项.
type TimePickerOption func(*TimePicker)

// WithTimePickerPlaceholder 设置未选择时的占位文本(默认"选择时间").
func WithTimePickerPlaceholder(s string) TimePickerOption {
	return func(t *TimePicker) { t.placeholder = s }
}

// WithTimePickerClearable 让弹层底部出现"清空": 点它把值清成未设置并关闭弹层,
// 触发区回到占位符(见 SetEmpty / OnClear).
func WithTimePickerClearable() TimePickerOption {
	return func(t *TimePicker) { t.clearable = true }
}

// WithTimePickerValue 设置初始时间(时 0-23, 分 0-59); 秒默认 0, 需要时用 SetHMS.
func WithTimePickerValue(hour, minute int) TimePickerOption {
	return func(t *TimePicker) { t.hour, t.minute = hour, minute }
}

// WithTimePickerInvalid 设置校验失败态(边框/ring 同 Button 的 aria-invalid).
func WithTimePickerInvalid() TimePickerOption {
	return func(t *TimePicker) { t.invalid = true }
}

// WithTimePickerFormat 设置显示格式与列集(Go 时间布局, 第一个用于显示,
// 其余留给可输入形态解析). layout 里的 "15" / "03" 决定时列, "04" 分列,
// "05" 秒列, "PM"/"pm" 与 12 小时制决定上午下午列; 省略的列不出现.
// 默认 "15:04" 两列(时 / 分).
func WithTimePickerFormat(layouts ...string) TimePickerOption {
	return func(t *TimePicker) {
		t.formats = append([]string(nil), layouts...)
	}
}

// WithTimePicker12Hours 启用 12 小时制: 小时列显示 12, 01..11 并增加
// 上午 / 下午列; 内部仍存 0-23, 文本默认显示 "下午 03:04" 口径(配 Format 时按布局输出).
func WithTimePicker12Hours() TimePickerOption {
	return func(t *TimePicker) { t.twelve = true }
}

// WithTimePickerHourStep 设置小时列步长(默认 1): 列只列步长的倍数.
func WithTimePickerHourStep(n int) TimePickerOption {
	return func(t *TimePicker) {
		if n >= 1 {
			t.hourStep = n
		}
	}
}

// WithTimePickerMinuteStep 设置分钟列步长(默认 1).
func WithTimePickerMinuteStep(n int) TimePickerOption {
	return func(t *TimePicker) {
		if n >= 1 {
			t.minuteStep = n
		}
	}
}

// WithTimePickerSecondStep 设置秒列步长(默认 1).
func WithTimePickerSecondStep(n int) TimePickerOption {
	return func(t *TimePicker) {
		if n >= 1 {
			t.secondStep = n
		}
	}
}

// WithTimePickerDisabledTime 设置禁用时间的回调: 按当前已选时 / 分 / 秒返回
// 各列禁用项(24 小时制下的时、分、秒; nil 表示该列不禁用).
func WithTimePickerDisabledTime(fn func(hour, minute, second int) (hours, minutes, seconds []int)) TimePickerOption {
	return func(t *TimePicker) { t.disabledTime = fn }
}

// WithTimePickerHideDisabledOptions 让禁用项直接从列里移除(默认 false: 置灰可见).
func WithTimePickerHideDisabledOptions(on ...bool) TimePickerOption {
	return func(t *TimePicker) {
		if len(on) == 0 {
			t.hideDisabled = true
			return
		}
		t.hideDisabled = on[0]
	}
}

// WithTimePickerClear 设置触发区清除钮(对应 allowClear, 默认 true; false 关闭).
// 有值时悬停 / 键盘聚焦 / 弹层打开显示 ×, 点击清空不展开弹层.
func WithTimePickerClear(on bool) TimePickerOption {
	return func(t *TimePicker) { t.clear = on }
}

// WithTimePickerSize 设置尺寸档: default 32 / sm 28.
func WithTimePickerSize(s SelectSize) TimePickerOption {
	return func(t *TimePicker) { t.size = s }
}

// WithTimePickerDisabled 设置整控件禁用.
func WithTimePickerDisabled() TimePickerOption {
	return func(t *TimePicker) { t.disabled = true }
}

// WithTimePickerDefaultOpen 初始即展开弹层(只展开一次).
func WithTimePickerDefaultOpen() TimePickerOption {
	return func(t *TimePicker) { t.defaultOpen = true }
}

// WithTimePickerSide 设置弹层相对触发区的方位(放不下自动翻转并夹进工作区).
func WithTimePickerSide(s PopoverSide) TimePickerOption {
	return func(t *TimePicker) { t.side, t.sideSet = s, true }
}

// WithTimePickerAlign 设置弹层与触发区在交叉轴上的对齐方式.
func WithTimePickerAlign(a PopoverAlign) TimePickerOption {
	return func(t *TimePicker) { t.align, t.alignSet = a, true }
}

// WithTimePickerPreview 开启悬停预览(默认关): 悬停列条目时触发区淡色显示
// 候选时间, 移出 / 关闭恢复; 不写值、不回调.
func WithTimePickerPreview(on bool) TimePickerOption {
	return func(t *TimePicker) { t.preview = on }
}

// WithTimePickerFooter 在弹层页脚追加内容(文本 / 按钮 / 禁用项, 与 DatePicker 同款),
// 与"此刻" / "清空"共用一行, 放不下自动换行.
func WithTimePickerFooter(items ...CalendarFooterItem) TimePickerOption {
	return func(t *TimePicker) { t.footer = append(t.footer, items...) }
}

// WithTimePickerShowNow 在页脚显示"此刻"按钮: 点击把值设为当前系统时间并回调
// OnChange(弹层保持打开).
func WithTimePickerShowNow() TimePickerOption {
	return func(t *TimePicker) { t.showNow = true }
}

// WithTimePickerCloseButton 在页脚显示「关闭」项(默认不显示, 与此刻 / 清空同样式).
// 选值在点选时已即时生效, 这一项本质是关闭弹层、焦点归还触发区, 并不提交或暂存值
// —— 所以文案用"关闭"而不用"确定", 避免被误解为"点了才算选中".
func WithTimePickerCloseButton(on ...bool) TimePickerOption {
	return func(t *TimePicker) {
		if len(on) == 0 {
			t.showCloseButton = true
			return
		}
		t.showCloseButton = on[0]
	}
}

// WithTimePickerOpenValue 设置未选值时打开面板的列定位 / 高亮(对应 defaultOpenValue):
// 只影响无值打开时的显示, 不写值、不回调; 有值时始终以当前值为准.
func WithTimePickerOpenValue(hour, minute, second int) TimePickerOption {
	return func(t *TimePicker) {
		t.openValue = [3]int{clampInt(hour, 0, 23), clampInt(minute, 0, 59), clampInt(second, 0, 59)}
		t.hasOpenValue = true
	}
}

// WithTimePickerChangeOnScroll 开启滚动即改变(默认关): 列滚动落稳后取视口首项
// (顶部第一行)写值并回调 OnChange; 程序化滚动(打开定位 / SetTime / 重建列)不触发.
func WithTimePickerChangeOnScroll() TimePickerOption {
	return func(t *TimePicker) { t.changeOnScroll = true }
}

// WithTimePickerWheelOneRow 让时间列的滚轮每格只走一行(默认关: 用原生滚轮步进,
// xcgui 每格滚 3 倍滚动单位 = 3 行). 开启后拦下原生滚动, 每 120 增量走一行,
// 高精度触摸板按增量累计满 120 才走一行; 适合需要逐项精确对准的场景.
func WithTimePickerWheelOneRow(on ...bool) TimePickerOption {
	return func(t *TimePicker) {
		if len(on) == 0 {
			t.wheelOneRow = true
			return
		}
		t.wheelOneRow = on[0]
	}
}

// NewTimePicker 创建时间框. cy 传 0 用尺寸档高度(默认 32 / sm 28), cx 传 0 用默认宽度 160.
func NewTimePicker(x, y, cx, cy int32, hParent int, opts ...TimePickerOption) *TimePicker {
	t := &TimePicker{
		placeholder: "选择时间",
		clear:       true,
		hourStep:    1,
		minuteStep:  1,
		secondStep:  1,
		activeCol:   -1,
		footHover:   -1,
	}
	t.lastClick.reset()
	for _, o := range opts {
		o(t)
	}
	t.hour = clampInt(t.hour, 0, 23)
	t.minute = clampInt(t.minute, 0, 59)
	t.second = clampInt(t.second, 0, 59)
	t.layout = t.displayLayout()
	if t.layout == "" || !tpLayoutHasTokens(t.layout) {
		t.layout = tpDefaultLayout(t.twelve)
	}
	t.use12, t.colKinds = tpLayoutInfo(t.layout, t.twelve)
	if cy <= 0 {
		if t.size == SelectSizeSm {
			cy = 28
		} else {
			cy = 32
		}
	}
	if cx <= 0 {
		cx = 160
	}
	e := widget.NewElement(x, y, cx, cy, hParent)
	if e == nil {
		return nil
	}
	t.Element = e
	e.EnableBkTransparent(true)
	e.EnableDrawBorder(false).EnableDrawFocus(false) // 原生焦点框灭掉, 开着/悬停/焦点环的观感自己画
	e.EnableFocus(true)
	e.EnableSwitchFocus(true)
	e.AddEvent_Paint(t.onPaint)
	e.AddEvent_LButtonDown(func(hEle int, nFlags int, pPt *xc.POINT, pbHandled *bool) int {
		if t.IsEnable() {
			xui.NotePointerPress()
		}
		return 0
	})
	e.AddEvent_LButtonUp(t.onLButtonUp)
	e.AddEvent_MouseStay(func(hEle int, pbHandled *bool) int {
		if !t.hover {
			t.hover = true
			t.Redraw(false)
		}
		return 0
	})
	e.AddEvent_MouseMove(t.onMouseMove)
	e.AddEvent_MouseLeave(t.onMouseLeave)
	e.AddEvent_KeyDown(t.onTriggerKeyDown)
	e.AddEvent_SetFocus(func(hEle int, pbHandled *bool) int {
		t.handleFocus()
		return 0
	})
	e.AddEvent_KillFocus(func(hEle int, pbHandled *bool) int {
		t.handleBlur()
		return 0
	})
	e.AddEvent_Destroy(func(hEle int, pbHandled *bool) int {
		if t.panel != nil {
			t.panel.Destroy()
		}
		t.panel, t.columns, t.footerEle = nil, nil, nil
		return 0
	})
	xui.AttachWindow(e.Handle, true)
	if t.disabled {
		t.SetDisabled(true)
	}
	if t.defaultOpen {
		app.AfterFunc(0, func() {
			if t.Element != nil && xc.XC_IsHXCGUI(t.Handle, xcc.XC_ELE) {
				t.Open()
			}
		})
	}
	return t
}

// Hour 返回当前小时(0-23).
func (t *TimePicker) Hour() int { return t.hour }

// Minute 返回当前分钟(0-59).
func (t *TimePicker) Minute() int { return t.minute }

// Second 返回当前秒(0-59).
func (t *TimePicker) Second() int { return t.second }

// SetTime 设置时间(会夹取到合法范围); 秒保持不变. 弹层打开时各列同步滚动到新值.
func (t *TimePicker) SetTime(hour, minute int) *TimePicker {
	t.hour = clampInt(hour, 0, 23)
	t.minute = clampInt(minute, 0, 59)
	t.empty = false
	t.refreshValueUI(true)
	return t
}

// SetHMS 设置时 / 分 / 秒(夹取到合法范围). 弹层打开时各列同步滚动到新值.
func (t *TimePicker) SetHMS(hour, minute, second int) *TimePicker {
	t.hour = clampInt(hour, 0, 23)
	t.minute = clampInt(minute, 0, 59)
	t.second = clampInt(second, 0, 59)
	t.empty = false
	t.refreshValueUI(true)
	return t
}

// SetEmpty 把值清成"未设置": 触发区显示占位符, 不回调(程序化写入不算用户操作).
func (t *TimePicker) SetEmpty() *TimePicker {
	if t.empty {
		return t
	}
	t.empty = true
	t.refreshValueUI(true)
	return t
}

// Empty 报告当前是否"未设置".
func (t *TimePicker) Empty() bool { return t.empty }

// OnClear 注册"清空"回调(点触发区 ×、页脚清空或调用 Clear 都会触发).
func (t *TimePicker) OnClear(fn func()) *TimePicker {
	t.onClear = fn
	return t
}

// Clear 以编程方式清空并回调 OnClear.
func (t *TimePicker) Clear() *TimePicker {
	t.SetEmpty()
	if t.panel != nil {
		t.panel.Hide()
	}
	if t.onClear != nil {
		t.onClear()
	}
	return t
}

// clearByUser 是用户点触发区清除钮的动作: 清空但不展开面板, 焦点留在触发区,
// 只回调 OnClear(时 / 分回调无法表达空值, 清空语义由 OnClear + Empty 承担).
func (t *TimePicker) clearByUser() {
	if t.empty {
		return
	}
	t.empty = true
	t.clearPreview()
	if t.panel != nil && t.panel.IsOpen() {
		t.panel.Hide()
	}
	xui.NotePointerPress()
	xui.FocusElement(t.Handle)
	if t.Element != nil {
		t.Redraw(false)
	}
	if t.onClear != nil {
		t.onClear()
	}
}

// Text 返回按当前格式渲染的当前值; 未设置时返回空串.
func (t *TimePicker) Text() string {
	if t.empty {
		return ""
	}
	return tpFormatHMS(t.layout, t.hour, t.minute, t.second)
}

// FieldValue 实现 FieldValueProvider: 返回按格式渲染的当前值文本.
func (t *TimePicker) FieldValue() string {
	if t == nil {
		return ""
	}
	return t.Text()
}

// OnChange 注册时间变化回调. 时 / 分 / 秒任一变化都会触发, 秒的值用 Second() 读取.
func (t *TimePicker) OnChange(fn func(hour, minute int)) *TimePicker {
	t.onChange = fn
	return t
}

// OnOpenChange 注册弹层开合回调(打开为 true; ESC / 失焦 / 主动关闭为 false).
func (t *TimePicker) OnOpenChange(fn func(open bool)) *TimePicker {
	t.onOpen = fn
	return t
}

// OnFocus 注册获得焦点回调(禁用不触发).
func (t *TimePicker) OnFocus(fn func()) *TimePicker {
	t.onFocus = fn
	return t
}

// OnBlur 注册失去焦点回调(禁用不触发).
func (t *TimePicker) OnBlur(fn func()) *TimePicker {
	t.onBlur = fn
	return t
}

// Focus 把键盘焦点移到触发区; 禁用时不动作.
func (t *TimePicker) Focus() *TimePicker {
	if t == nil || t.disabled || t.Element == nil || !t.IsEnable() {
		return t
	}
	xui.FocusElement(t.Handle)
	return t
}

// Blur 移除焦点(只在焦点位于本控件时归还宿主窗口).
func (t *TimePicker) Blur() *TimePicker {
	if t == nil || t.Element == nil {
		return t
	}
	hWin := xui.HostWindowOf(t.Handle)
	if hWin == 0 {
		return t
	}
	if xc.XWnd_GetFocusEle(hWin) == t.Handle {
		xc.XWnd_SetFocusEle(hWin, 0)
	}
	return t
}

// focusTrigger 把焦点还给触发区(ESC 关闭弹层后调用).
func (t *TimePicker) focusTrigger() {
	if t == nil || t.disabled || !t.IsEnable() {
		return
	}
	xui.FocusElement(t.Handle)
}

// SetInvalid 设置/清除校验失败态.
func (t *TimePicker) SetInvalid(v bool) *TimePicker {
	if t.invalid == v {
		return t
	}
	t.invalid = v
	t.Redraw(false)
	return t
}

// SetDisabled 禁用 / 启用整个时间框(开着时一并关闭弹层); 禁用后不可点、不可聚焦.
func (t *TimePicker) SetDisabled(v bool) *TimePicker {
	if t == nil {
		return nil
	}
	t.disabled = v
	if t.Element != nil {
		t.Enable(!v)
		t.EnableFocus(!v)
		t.EnableSwitchFocus(!v)
	}
	if v && t.panel != nil && t.panel.IsOpen() {
		t.panel.Hide()
	}
	t.Redraw(false)
	return t
}

// Disabled 报告是否处于禁用态.
func (t *TimePicker) Disabled() bool { return t != nil && t.disabled }

// SetFieldState 实现 FieldControl: 由 Field 级联校验失败/禁用态.
func (t *TimePicker) SetFieldState(invalid, disabled bool) {
	t.SetInvalid(invalid)
	t.SetDisabled(disabled)
}

// FieldDisabled 实现 FieldControl.
func (t *TimePicker) FieldDisabled() bool { return t == nil || t.disabled || !t.IsEnable() }

// Open 以编程方式打开弹层.
func (t *TimePicker) Open() *TimePicker {
	if t == nil || t.disabled || !t.IsEnable() {
		return t
	}
	if t.panel == nil && !t.ensurePopup() {
		return t
	}
	if t.panel.IsOpen() {
		return t
	}
	t.clearPreview()
	t.lastClick.reset()
	if len(t.columns) > 0 {
		t.activeCol = 0
	} else {
		t.activeCol = -1
	}
	t.rebuildDisabled()
	for _, col := range t.columns {
		t.syncColumnItems(col, false)
	}
	t.showPanel()
	t.Redraw(false)
	if t.onOpen != nil {
		t.onOpen(true)
	}
	return t
}

// Close 关闭弹层.
func (t *TimePicker) Close() *TimePicker {
	if t.panel != nil {
		t.panel.Hide()
	}
	return t
}

// IsOpen 报告弹层是否处于打开状态.
func (t *TimePicker) IsOpen() bool { return t != nil && t.panel != nil && t.panel.IsOpen() }

// showPanel 按显式 placement 显示弹层(默认下方左对齐, 间距 4).
func (t *TimePicker) showPanel() {
	if t.panel == nil {
		return
	}
	if t.sideSet || t.alignSet {
		side, align := t.side, t.align
		if !t.sideSet {
			side = PopoverSideBottom
		}
		if !t.alignSet {
			align = PopoverAlignStart
		}
		t.panel.ShowSide(t.Handle, side, align, tpGapY)
		return
	}
	t.panel.Show(t.Handle, tpGapY)
}

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// ===== 布局 / 格式化 / 列推导(纯逻辑, 便于单测) =====

func tpDefaultLayout(twelve bool) string {
	if twelve {
		return "PM 03:04"
	}
	return "15:04"
}

// displayLayout 返回显示布局: 第一个非空 format, 否则按 12 小时制 / 24 小时制默认.
func (t *TimePicker) displayLayout() string {
	for _, s := range t.formats {
		if s != "" {
			return s
		}
	}
	return tpDefaultLayout(t.twelve)
}

// tpScanLayout 扫描 Go 时间布局里与时间列相关的 token.
func tpScanLayout(layout string) (h24, h12, min, sec, mer bool) {
	for i := 0; i < len(layout); {
		rest := layout[i:]
		switch {
		case strings.HasPrefix(rest, "15"):
			h24, i = true, i+2
		case strings.HasPrefix(rest, "03"):
			h12, i = true, i+2
		case strings.HasPrefix(rest, "04"):
			min, i = true, i+2
		case strings.HasPrefix(rest, "05"):
			sec, i = true, i+2
		case strings.HasPrefix(rest, "PM"), strings.HasPrefix(rest, "pm"):
			mer, i = true, i+2
		case strings.HasPrefix(rest, "3"):
			h12, i = true, i+1
		case strings.HasPrefix(rest, "4"):
			min, i = true, i+1
		case strings.HasPrefix(rest, "5"):
			sec, i = true, i+1
		default:
			i++
		}
	}
	return
}

func tpLayoutHasTokens(layout string) bool {
	h24, h12, min, sec, mer := tpScanLayout(layout)
	return h24 || h12 || min || sec || mer
}

// tpLayoutInfo 从布局推导是否 12 小时制与列集合(固定顺序: 时 / 分 / 秒 / 上午下午).
func tpLayoutInfo(layout string, twelve bool) (bool, []tpColKind) {
	h24, h12, min, sec, mer := tpScanLayout(layout)
	use12 := twelve || mer || (h12 && !h24)
	kinds := make([]tpColKind, 0, 4)
	if h24 || h12 || twelve {
		kinds = append(kinds, tpColHour)
	}
	if min {
		kinds = append(kinds, tpColMinute)
	}
	if sec {
		kinds = append(kinds, tpColSecond)
	}
	if use12 && (h24 || h12 || twelve || mer) {
		kinds = append(kinds, tpColMeridiem)
	}
	if len(kinds) == 0 {
		return false, []tpColKind{tpColHour, tpColMinute}
	}
	return use12, kinds
}

// tpFormatHMS 按 Go 布局渲染时间; 12 小时制的 AM/PM 在中文界面显示为 上午 / 下午.
func tpFormatHMS(layout string, h, m, s int) string {
	t := time.Date(2000, 1, 1, h, m, s, 0, time.UTC)
	str := t.Format(layout)
	str = strings.ReplaceAll(str, "AM", "上午")
	str = strings.ReplaceAll(str, "PM", "下午")
	str = strings.ReplaceAll(str, "am", "上午")
	str = strings.ReplaceAll(str, "pm", "下午")
	return str
}

// tpBuildOptions 按列类型 / 12 小时制 / 步长生成候选项.
func tpBuildOptions(kind tpColKind, use12 bool, step int) []tpOption {
	if step < 1 {
		step = 1
	}
	switch kind {
	case tpColHour:
		opts := make([]tpOption, 0, 24)
		if use12 {
			// 12 小时制列顺序: 12, 01..11; 步长按列内序号取.
			order := [12]int{12, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11}
			for i := 0; i < len(order); i += step {
				v := order[i]
				opts = append(opts, tpOption{Value: v, Label: fmt.Sprintf("%02d", v)})
			}
			return opts
		}
		for v := 0; v < 24; v += step {
			opts = append(opts, tpOption{Value: v, Label: fmt.Sprintf("%02d", v)})
		}
		return opts
	case tpColMinute, tpColSecond:
		opts := make([]tpOption, 0, 60)
		for v := 0; v < 60; v += step {
			opts = append(opts, tpOption{Value: v, Label: fmt.Sprintf("%02d", v)})
		}
		return opts
	case tpColMeridiem:
		return []tpOption{{Value: 0, Label: "上午"}, {Value: 1, Label: "下午"}}
	}
	return nil
}

// tpColumnValue 返回当前时间在某一列上的选中值.
func tpColumnValue(kind tpColKind, h, m, s int, use12 bool) int {
	switch kind {
	case tpColHour:
		if use12 {
			d := h % 12
			if d == 0 {
				d = 12
			}
			return d
		}
		return h
	case tpColMinute:
		return m
	case tpColSecond:
		return s
	case tpColMeridiem:
		if h >= 12 {
			return 1
		}
		return 0
	}
	return 0
}

// tpApplyColumn 把某一列的选中值写回时 / 分 / 秒(12 小时制保留当前上午 / 下午).
func tpApplyColumn(kind tpColKind, val, h, m, s int, use12 bool) (int, int, int) {
	switch kind {
	case tpColHour:
		if use12 {
			base := val % 12
			if h >= 12 {
				h = base + 12
			} else {
				h = base
			}
		} else {
			h = val
		}
	case tpColMinute:
		m = val
	case tpColSecond:
		s = val
	case tpColMeridiem:
		if val == 0 {
			if h >= 12 {
				h -= 12
			}
		} else if h < 12 {
			h += 12
		}
	}
	return h, m, s
}

// tpTopIndex 由 ListBox 滚动位置换算首项(视口顶部第一行)索引: scrollTo 把选中项
// 对齐到首行, 落点 = idx*步进(滚动单位即行步进, 首项内缩 7px 在滚动前后抵消).
func tpTopIndex(pos int32, n int) int {
	if n <= 0 {
		return -1
	}
	idx := int((pos + tpLineStep/2) / tpLineStep)
	if idx < 0 {
		idx = 0
	}
	if idx >= n {
		idx = n - 1
	}
	return idx
}

// tpItemAtY 把列表客户区 y 换算成条目索引; 条目之间 1px 的行缝与顶部内缩都归到
// 最近一项, 超出末项底边返回 -1(空白区不算悬停).
// 与月历格子 indexAt 的"间隙归到最近一格"同口径: 列表条目之间没有可停留的
// "死区", 否则鼠标上下移动落在行缝上时悬停预览会被清掉、移到下一行又亮起,
// 预览文字在黑 / 灰之间来回闪.
// 实测 ListBox: 首项 top = 内边距 4 + 3 = 7, 行步进 = 项高 + 1 = 29.
func tpItemAtY(y, scroll int32, n int) int {
	if n <= 0 {
		return -1
	}
	contentY := y + scroll
	top := tpItemTop
	bottom := top + int32(n)*tpLineStep - 1
	if contentY < 0 || contentY > bottom {
		return -1
	}
	row := int(math.Round((float64(contentY) - float64(top) - float64(tpItemH)/2) / float64(tpLineStep)))
	if row < 0 {
		row = 0
	}
	if row >= n {
		row = n - 1
	}
	return row
}

// updateColumnHover 按列局部坐标(x, y 为 ListBox 客户区坐标)刷新该列的悬停项与
// 悬停预览. 纵向沿用 tpItemAtY(行缝归到最近一项, 上下移动不闪); 横向只认
// DrawItem 记录的条目矩形(列内边距 / 滚动条 / 列间空隙都不算悬停 —— 否则光标
// 从格子横向移出一些后高亮还挂着). 不用 HitTestOffset 探横向: 它按整点重算条目,
// 会把行缝 / 滚动偏移的偶发 -1 带回来, 预览又会在黑灰之间闪.
func (t *TimePicker) updateColumnHover(col *tpColumn, x, y int32) {
	if col == nil || col.lb == nil {
		return
	}
	idx := -1
	if n := len(col.shown); n > 0 {
		idx = tpItemAtY(y, col.lb.GetViewPosV(), n)
		if idx >= 0 && (col.itemR <= col.itemL || x < col.itemL || x >= col.itemR) {
			idx = -1
		}
	}
	if idx != col.hoverIdx {
		col.hoverIdx = idx
		col.lb.Redraw(false)
	}
	if t.preview {
		if idx >= 0 && idx < len(col.shown) {
			opt := col.shown[idx]
			if !t.optionDisabled(col.kind, opt.Value) {
				t.setPreviewValue(col.kind, opt.Value)
				return
			}
		}
	}
	t.clearPreview()
}

// ===== 内部状态 =====

// effectiveHMS 返回列选中态 / 禁用计算使用的时间: 未设置时用空态基准(默认打开值,
// 缺省 00:00:00; 落进禁用集合时顺延到最近可选值, 见 rebuildDisabled).
func (t *TimePicker) effectiveHMS() (h, m, s int) {
	if t.empty {
		return t.openBase[0], t.openBase[1], t.openBase[2]
	}
	return t.hour, t.minute, t.second
}

// rebuildDisabled 按当前有效时间刷新禁用项缓存; 空态下同时算出 openBase ——
// 默认打开值(缺省 00:00:00)若落进 disabledTime 的禁用集合, 顺延到最近可选的时 / 分 / 秒:
// 否则空态打开会把禁用项画成选中, 点其他列时还会把这个禁用值当基准写进结果
// (例: 禁用 0-7 点, 清空后重开点分钟会得到 00:xx).
func (t *TimePicker) rebuildDisabled() {
	t.dis = tpDisabledSet{}
	if t.empty {
		h, m, s := 0, 0, 0
		if t.hasOpenValue {
			h, m, s = t.openValue[0], t.openValue[1], t.openValue[2]
		}
		if t.disabledTime != nil {
			var hs, ms, ss []int
			h, m, s, hs, ms, ss = tpSnapEnabled(t.disabledTime, h, m, s)
			t.fillDisabled(hs, ms, ss)
		}
		t.openBase = [3]int{h, m, s}
		return
	}
	if t.disabledTime == nil {
		return
	}
	hs, ms, ss := t.disabledTime(t.hour, t.minute, t.second)
	t.fillDisabled(hs, ms, ss)
}

func (t *TimePicker) fillDisabled(hs, ms, ss []int) {
	for _, v := range hs {
		if v >= 0 && v < 24 {
			t.dis.hours[v] = true
		}
	}
	for _, v := range ms {
		if v >= 0 && v < 60 {
			t.dis.minutes[v] = true
		}
	}
	for _, v := range ss {
		if v >= 0 && v < 60 {
			t.dis.seconds[v] = true
		}
	}
}

// tpNextEnabled 在 [0, limit) 里从 start 起顺延(到末尾回绕)找第一个未禁用的值;
// 全部被禁用时返回 start, 保持原值.
func tpNextEnabled(dis []int, start, limit int) int {
	for i := 0; i < limit; i++ {
		v := (start + i) % limit
		ok := true
		for _, d := range dis {
			if d == v {
				ok = false
				break
			}
		}
		if ok {
			return v
		}
	}
	return start
}

// tpSnapEnabled 把基准时间各分量顺延到未禁用值; 时变了要重问回调(disabledMinutes
// 依赖已选小时), 分变了同理; 返回顺延后的时间与最终对应的禁用列表.
func tpSnapEnabled(fn func(h, m, s int) (hours, minutes, seconds []int), h, m, s int) (int, int, int, []int, []int, []int) {
	hs, ms, ss := fn(h, m, s)
	if nh := tpNextEnabled(hs, h, 24); nh != h {
		h = nh
		hs, ms, ss = fn(h, m, s)
	}
	if nm := tpNextEnabled(ms, m, 60); nm != m {
		m = nm
		hs, ms, ss = fn(h, m, s)
	}
	if ns := tpNextEnabled(ss, s, 60); ns != s {
		s = ns
		hs, ms, ss = fn(h, m, s)
	}
	return h, m, s, hs, ms, ss
}

// optionDisabled 报告某列某个候选项当前是否被禁用.
func (t *TimePicker) optionDisabled(kind tpColKind, val int) bool {
	if t.disabledTime == nil {
		return false
	}
	switch kind {
	case tpColHour:
		if t.use12 {
			base := val % 12
			h, _, _ := t.effectiveHMS()
			if h >= 12 {
				base += 12
			}
			return t.dis.hours[base]
		}
		return t.dis.hours[val]
	case tpColMinute:
		return t.dis.minutes[val]
	case tpColSecond:
		return t.dis.seconds[val]
	case tpColMeridiem:
		if val == 0 {
			for h := 0; h < 12; h++ {
				if !t.dis.hours[h] {
					return false
				}
			}
			return true
		}
		for h := 12; h < 24; h++ {
			if !t.dis.hours[h] {
				return false
			}
		}
		return true
	}
	return false
}

func (t *TimePicker) stepFor(kind tpColKind) int {
	switch kind {
	case tpColHour:
		return t.hourStep
	case tpColMinute:
		return t.minuteStep
	case tpColSecond:
		return t.secondStep
	}
	return 1
}

// selectedIndex 返回当前值在某列 shown 里的索引, 没有则 -1.
func (t *TimePicker) selectedIndex(col *tpColumn) int {
	if col == nil {
		return -1
	}
	h, m, s := t.effectiveHMS()
	want := tpColumnValue(col.kind, h, m, s, t.use12)
	for i, opt := range col.shown {
		if opt.Value == want {
			return i
		}
	}
	return -1
}

// syncColumnItems 把某列当前可见项同步进 ListBox(隐藏禁用项时是 opts 的子集).
func (t *TimePicker) syncColumnItems(col *tpColumn, preserveScroll bool) {
	if col == nil || col.lb == nil {
		return
	}
	var saved int32
	if preserveScroll {
		saved = col.lb.GetViewPosV()
	}
	shown := col.opts
	if t.hideDisabled && t.disabledTime != nil {
		shown = make([]tpOption, 0, len(col.opts))
		for _, opt := range col.opts {
			if !t.optionDisabled(col.kind, opt.Value) {
				shown = append(shown, opt)
			}
		}
	}
	if len(shown) == len(col.shown) {
		same := true
		for i := range shown {
			if shown[i] != col.shown[i] {
				same = false
				break
			}
		}
		if same {
			return
		}
	}
	was := t.syncing
	t.syncing = true
	col.shown = shown
	col.hoverIdx = -1 // 列项重建后旧索引失效, 悬停态等下一次 MouseMove 重算
	col.lb.DeleteItemAll()
	for _, opt := range col.shown {
		col.lb.AddItemText(opt.Label)
	}
	// 末尾追加空白占位行 + 底内边距, 让最后一项也能滚到首行且停在首行位置
	// (tpTopIndex 与 scrollTo 都按真实项算, 占位行不参与悬停 / 点击 ——
	// DrawItem 与 LButtonUp 按 len(col.shown) 截断).
	for i := int32(0); i < tpTailRows; i++ {
		col.lb.AddItemText("")
	}
	if preserveScroll {
		col.progPos, col.progValid = saved, true
		col.lb.ScrollPosYV(saved)
	}
	col.lb.Redraw(false)
	t.syncing = was
}

// refreshValueUI 在值变化后刷新禁用缓存 / 隐藏禁用列 / 重绘; recenter 时各列滚到选中项.
func (t *TimePicker) refreshValueUI(recenter bool) {
	t.clearPreview()
	t.rebuildDisabled()
	if t.hideDisabled && t.disabledTime != nil {
		for _, col := range t.columns {
			t.syncColumnItems(col, !recenter)
		}
	}
	for _, col := range t.columns {
		if col.lb == nil {
			continue
		}
		if recenter {
			t.scrollToSelected(col)
		} else {
			col.lb.Redraw(false)
		}
	}
	if t.Element != nil {
		t.Redraw(false)
	}
}

// applyOption 应用用户点选 / 键盘选中的候选项; fromKeyboard 时把该列滚到选中项首行.
func (t *TimePicker) applyOption(col *tpColumn, opt tpOption, fromKeyboard bool) {
	if col == nil || t.optionDisabled(col.kind, opt.Value) {
		return
	}
	oldEmpty, oldH, oldM, oldS := t.empty, t.hour, t.minute, t.second
	h, m, s := t.effectiveHMS()
	h, m, s = tpApplyColumn(col.kind, opt.Value, h, m, s, t.use12)
	t.hour, t.minute, t.second = h, m, s
	t.empty = false
	changed := oldEmpty || oldH != h || oldM != m || oldS != s
	t.clearPreview()
	t.rebuildDisabled()
	if t.hideDisabled && t.disabledTime != nil {
		for _, c := range t.columns {
			t.syncColumnItems(c, true)
		}
	}
	if fromKeyboard {
		t.scrollToSelected(col)
	}
	for _, c := range t.columns {
		if c.lb != nil {
			c.lb.Redraw(false)
		}
	}
	if t.Element != nil {
		t.Redraw(false)
	}
	if changed && t.onChange != nil {
		t.onChange(t.hour, t.minute)
	}
}

// setNow 是页脚"此刻"按钮: 设为当前系统时间并回调 OnChange(弹层保持打开).
func (t *TimePicker) setNow() {
	now := time.Now()
	t.hour, t.minute, t.second = now.Clock()
	t.empty = false
	t.refreshValueUI(true)
	if t.onChange != nil {
		t.onChange(t.hour, t.minute)
	}
}

// closeByUser 是「关闭」按钮 / 双击同一项 / Enter 的关闭动作: 选值在点选时已即时
// 生效, 这里只关闭弹层并把焦点归还触发区.
func (t *TimePicker) closeByUser() {
	if t.panel != nil && t.panel.IsOpen() {
		t.panel.Hide()
	}
	t.focusTrigger()
}

// ===== 悬停预览 =====

func (t *TimePicker) setPreviewValue(kind tpColKind, val int) {
	if !t.preview {
		return
	}
	h, m, s := t.effectiveHMS()
	h, m, s = tpApplyColumn(kind, val, h, m, s, t.use12)
	if t.previewOn && t.previewH == h && t.previewM == m && t.previewS == s {
		return
	}
	t.previewOn = true
	t.previewH, t.previewM, t.previewS = h, m, s
	if t.Element != nil {
		t.Redraw(false)
	}
}

func (t *TimePicker) clearPreview() {
	if !t.previewOn {
		return
	}
	t.previewOn = false
	if t.Element != nil {
		t.Redraw(false)
	}
}

// previewText 返回预览时触发区应临时显示的文本; 未在预览返回空串.
func (t *TimePicker) previewText() string {
	if !t.previewOn {
		return ""
	}
	return tpFormatHMS(t.layout, t.previewH, t.previewM, t.previewS)
}

// ===== 弹层构建 =====

// ensurePopup 懒创建弹层与各列 / 页脚.
func (t *TimePicker) ensurePopup() bool {
	if t.panel != nil {
		return true
	}
	t.buildFooterItems()
	cols := make([]*tpColumn, len(t.colKinds))
	for i, kind := range t.colKinds {
		cols[i] = &tpColumn{
			idx:      i,
			kind:     kind,
			opts:     tpBuildOptions(kind, t.use12, t.stepFor(kind)),
			x:        tpPad + int32(i)*(tpColW+tpGap),
			hoverIdx: -1,
		}
	}
	cw := t.popupWidth(len(cols))
	footLay := tpLayoutFooter(cw, t.footerItems)
	ch := tpPad + tpListH + tpPad
	if footLay.totalH > 0 {
		ch = tpPad + tpListH + footLay.totalH
	}
	panel := newPopoverPanel(cw, ch, t.Handle)
	if panel == nil {
		return false
	}
	t.columns = cols
	t.rebuildDisabled()
	body := panel.Content()
	for _, col := range cols {
		col.lb = t.newList(body, col)
		if col.lb == nil {
			panel.Destroy()
			t.columns = nil
			return false
		}
		t.syncColumnItems(col, false)
	}
	// 原生 ListBox 的元素级 MouseLeave 不可靠(见 DESIGN 第八节 21): 光标从格子
	// 横向移出到列间空隙 / 弹层空白时可能收不到 MouseLeave, 悬停高亮和预览会残留.
	// 窗口级 MouseMove 只做"收口": 按停留元素判断是否还在任一列里(不含列滚动条),
	// 不在就清掉; 列内的刷新仍归 ListBox 自己的 MouseMove(用同一套客户区坐标),
	// 不要在窗口级用换算坐标再算一遍 —— 两边差 1px 会互相清/设, 预览就会闪.
	panel.win.AddEvent_MouseMove(func(hWindow int, nFlags uint, pPt *xc.POINT, pbHandled *bool) int {
		stay := xc.XWnd_GetStayEle(hWindow)
		onCol := false
		if stay > 0 {
			for _, col := range t.columns {
				if col == nil || col.lb == nil {
					continue
				}
				h := col.lb.Handle
				if stay != h && !xc.XEle_IsChildEle(h, stay) {
					continue
				}
				if sb := col.lb.GetScrollBarVObj(); sb != nil && sb.Handle > 0 &&
					(stay == sb.Handle || xc.XEle_IsChildEle(sb.Handle, stay)) {
					continue
				}
				onCol = true
				break
			}
		}
		if !onCol {
			t.resetColumnHover()
			t.clearPreview()
		}
		return 0
	})
	panel.win.AddEvent_MouseLeave(func(hWindow int, pbHandled *bool) int {
		t.resetColumnHover()
		t.clearPreview()
		return 0
	})
	if footLay.totalH > 0 {
		t.createFooter(body, cw, tpPad+tpListH, footLay.totalH)
	}
	// 首帧绘制前: 各列滚到当前值(布局已完成) + 滚动条隐藏(显隐归 showScrollBarOnHover 管).
	panel.OnFaded = func() {
		for _, col := range t.columns {
			if col == nil || col.lb == nil {
				continue
			}
			t.scrollToSelected(col)
			if sb := col.lb.GetScrollBarVObj(); sb != nil && sb.Handle > 0 {
				xui.SetSubtreeAlpha(0, sb.Handle)
			}
		}
	}
	// 弹层被关掉(点外部 / ESC / 点"清空" / 点"关闭"): 触发区的"打开中"底色要跟着褪回去.
	panel.OnHide = func() {
		t.clearPreview()
		t.resetColumnHover()
		t.lastClick.reset()
		t.footHover = -1
		t.activeCol = -1
		if t.Element != nil {
			t.Redraw(false)
		}
		if t.onOpen != nil {
			t.onOpen(false)
		}
	}
	panel.OnEsc = func() { t.focusTrigger() }
	panel.OnKeyDown = func(wParam uintptr) bool { return t.handleKey(wParam) }
	t.panel = panel
	return true
}

// popupWidth 按列数返回弹层宽度.
func (t *TimePicker) popupWidth(nCols int) int32 {
	if nCols <= 0 {
		return TimePickerWidth()
	}
	return tpPad*2 + int32(nCols)*tpColW + int32(nCols-1)*tpGap
}

// buildFooterItems 合成页脚项: 自定义项 + "此刻" + "清空"(旧 Clearable) + 可选"关闭".
func (t *TimePicker) buildFooterItems() {
	if len(t.footerItems) > 0 {
		return
	}
	items := make([]CalendarFooterItem, 0, len(t.footer)+3)
	items = append(items, t.footer...)
	if t.showNow {
		items = append(items, CalendarFooterItem{Text: "此刻", OnClick: func() { t.setNow() }})
	}
	if t.clearable {
		items = append(items, CalendarFooterItem{Text: "清空", OnClick: func() { t.Clear() }})
	}
	if t.showCloseButton {
		items = append(items, CalendarFooterItem{Text: "关闭", OnClick: func() { t.closeByUser() }})
	}
	t.footerItems = items
}

// tpFootLayout 是页脚换行后的布局(每项宽度 / 行分组 / 相对页脚元素的矩形 / 总高).
type tpFootLayout struct {
	widths []int32
	rows   [][]int32
	rects  []xc.RECT
	totalH int32
}

// tpLayoutFooter 把页脚项按可用宽度换行, 计算总高与各项矩形.
func tpLayoutFooter(width int32, items []CalendarFooterItem) tpFootLayout {
	if len(items) == 0 {
		return tpFootLayout{}
	}
	t := xui.Current()
	f := xui.FontHandle(t.FontDefault)
	lay := tpFootLayout{
		widths: make([]int32, len(items)),
		rects:  make([]xc.RECT, len(items)),
	}
	for i, it := range items {
		var w int32
		if f != 0 {
			w = xui.TextWidth(it.Text, f)
		} else {
			w = int32(len([]rune(it.Text))) * 13
		}
		if it.OnClick != nil {
			w += tpFootPadX * 2
		}
		lay.widths[i] = w
	}
	avail := width - 2*tpPad
	if avail < 0 {
		avail = 0
	}
	var row []int32
	rowW := int32(0)
	for i, w := range lay.widths {
		add := w
		if len(row) > 0 {
			add += tpFootGap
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
	lay.totalH = 1 + tpFootPadTop + int32(len(lay.rows))*tpFootBtnH +
		int32(len(lay.rows)-1)*tpFootRowGap + tpFootPadBot
	top := 1 + tpFootPadTop
	for rowIdx, r := range lay.rows {
		total := int32(0)
		for k, idx := range r {
			if k > 0 {
				total += tpFootGap
			}
			total += lay.widths[idx]
		}
		x := (width - total) / 2
		if x < 0 {
			x = 0
		}
		y := top + int32(rowIdx)*(tpFootBtnH+tpFootRowGap)
		for _, idx := range r {
			rc := xc.RECT{Left: x, Top: y, Right: x + lay.widths[idx], Bottom: y + tpFootBtnH}
			lay.rects[idx] = rc
			x = rc.Right + tpFootGap
		}
	}
	return lay
}

// createFooter 创建页脚元素(自绘分隔线 + 幽灵按钮项, 命中与悬停自己跟踪).
func (t *TimePicker) createFooter(body int, cw, y, h int32) {
	ele := widget.NewElement(0, y, cw, h, body)
	if ele == nil {
		return
	}
	t.footerEle = ele
	ele.EnableBkTransparent(true)
	ele.EnableDrawBorder(false)
	ele.EnableDrawFocus(false)
	ele.EnableFocus(false)
	ele.EnableSwitchFocus(false)
	ele.AddEvent_Paint(t.onFooterPaint)
	ele.AddEvent_MouseMove(func(hEle int, nFlags int, pPt *xc.POINT, pbHandled *bool) int {
		t.setFooterHover(t.footerAt(pPt.X, pPt.Y))
		return 0
	})
	ele.AddEvent_MouseLeave(func(hEle int, hEleStay int, pbHandled *bool) int {
		t.setFooterHover(-1)
		return 0
	})
	ele.AddEvent_LButtonUp(func(hEle int, nFlags int, pPt *xc.POINT, pbHandled *bool) int {
		idx := t.footerAt(pPt.X, pPt.Y)
		if idx >= 0 && idx < len(t.footerItems) {
			it := t.footerItems[idx]
			if it.OnClick != nil && !it.Disabled {
				xui.NotePointerPress()
				it.OnClick()
			}
		}
		return 0
	})
}

func (t *TimePicker) setFooterHover(idx int) {
	if t.footHover == idx {
		return
	}
	t.footHover = idx
	if t.footerEle != nil {
		t.footerEle.Redraw(false)
	}
}

func (t *TimePicker) footerAt(x, y int32) int {
	if t.footerEle == nil || len(t.footerItems) == 0 {
		return -1
	}
	// 页脚元素宽度 = 弹层卡片宽(不是触发区宽度): 布局与命中必须用同一个宽度.
	lay := tpLayoutFooter(t.footerEle.GetWidth(), t.footerItems)
	for i, rc := range lay.rects {
		if it := t.footerItems[i]; it.OnClick == nil {
			continue
		}
		if x >= rc.Left && x < rc.Right && y >= rc.Top && y < rc.Bottom {
			return i
		}
	}
	return -1
}

func (t *TimePicker) onFooterPaint(hEle int, hDraw int, pbHandled *bool) int {
	p := xui.BeginPaint(hEle, hDraw)
	if p == nil {
		return 0
	}
	*pbHandled = true
	th := xui.Current()
	// 透明子元素重绘前先铺卡片底色, 否则悬停移走会留下旧像素(见 DESIGN 28).
	p.FillRound(&p.Rc, th.Popover, 0)
	p.Line(p.Rc.Left, p.Rc.Top, p.Rc.Right, p.Rc.Top, th.Border, 1)
	if f := xui.FontHandle(th.FontDefault); f != 0 {
		p.Draw.SetFont(f)
	}
	lay := tpLayoutFooter(p.W(), t.footerItems)
	for i, it := range t.footerItems {
		rc := lay.rects[i]
		rc.Left += p.Rc.Left
		rc.Right += p.Rc.Left
		rc.Top += p.Rc.Top
		rc.Bottom += p.Rc.Top
		if it.OnClick != nil {
			hv := xui.HoverItem(hEle, tpHoverFoot+int32(i), t.footHover == i && !it.Disabled)
			if hv > 0 {
				p.FillRound(&rc, th.Accent.ScaleAlpha(hv), th.RadiusSm())
			}
			fore := xui.Fade(th.MutedForeground, th.AccentForeground, hv)
			if it.Disabled {
				fore = th.MutedForeground.ScaleAlpha(0.5)
			}
			p.Text(it.Text, &rc, fore, xcc.TextAlignFlag_Center|xcc.TextAlignFlag_Vcenter)
		} else {
			p.Text(it.Text, &rc, th.MutedForeground, xcc.TextAlignFlag_Center|xcc.TextAlignFlag_Vcenter)
		}
	}
	return 0
}

// newList 建一列时间数值.
//
// ⚠️ 选中态**不用原生 Select**(SetSelectItem 会触发内建"选中项滚入视口"的异步滚动,
// 在布局完成后执行并覆盖我们的 ScrollPosYV, 各列内容高度不同被钳制的位置不同,
// 选中项错开一行) —— isSel 由列的当前值(组件自己的时分秒)在 DrawItem 里判定,
// 滚动完全由 scrollTo 控制; 点击也走元素 LButtonUp + HitTest, 不依赖原生选中项.
func (t *TimePicker) newList(parent int, col *tpColumn) *widget.ListBox {
	lb := widget.NewListBox(col.x, tpPad, tpColW, tpListH, parent)
	if lb == nil {
		return nil
	}
	// 原生 ListBox 必须先建数据适配器才能装数据(同 NativeComboBox)
	lb.CreateAdapter()
	lb.EnableBkTransparent(true)
	lb.EnableDrawBorder(false)
	lb.EnableDrawFocus(false)
	lb.EnableFocus(false)
	lb.EnableSwitchFocus(false)
	lb.SetPadding(4, 4, 4, tpTailPadB) // 左 / 上 / 右 p-1, 底边距把末尾滚动上限对齐行网格
	lb.SetItemHeightDefault(tpItemH, tpItemH)
	lb.SetDrawItemBkFlags(0) // 原生项背景全弃, 交给 DrawItem
	lb.SetScrollBarSize(scrollBarW)
	lb.EnableAutoShowScrollBar(true)
	// 滚动单位 = 行步进(项高+1): ScrollPosYV 的落点会被吸附到滚动单位网格(默认
	// 20px), 各列请求值的余量不同会错开最多 19px(表现为"两列选中项不在同一高度");
	// 单位 = 行步进后, 两列 pos(相差整行数)吸附后仍差整行, 选中项必然同高.
	lb.SetLineSize(20, tpLineStep)
	lb.SetFont(xui.FontHandle(xui.Current().FontDefault))
	styleScrollBar(lb.GetScrollBarVObj(), 0, embedScrollBarSkin(xui.Current()))
	showScrollBarOnHover(lb.Handle, lb.GetScrollBarVObj())

	lb.AddEvent_ListBox_DrawItem(func(hEle int, hDraw int, pItem *xc.ListBox_Item_, pbHandled *bool) int {
		p := xui.BeginPaint(hEle, hDraw)
		if p == nil {
			return 0
		}
		*pbHandled = true
		th := xui.Current()
		idx := int(pItem.Index)
		if idx < 0 || idx >= len(col.shown) {
			return 0
		}
		opt := col.shown[idx]
		col.itemL, col.itemR = pItem.RcItem.Left, pItem.RcItem.Right
		h, m, s := t.effectiveHMS()
		disabledOpt := t.optionDisabled(col.kind, opt.Value)
		// 禁用项不高亮(当前值本身是禁用项 / 空态基准落空时) —— 否则禁用行会画成深色选中.
		isSel := !disabledOpt && tpColumnValue(col.kind, h, m, s, t.use12) == opt.Value
		// 悬停高亮用组件自己跟踪的 hoverIdx(与预览同源), 不用原生 NState:
		// 原生条目高亮不含行缝, 指针落在两行之间的 1px 缝上时 NState 消失,
		// 而预览已按 tpItemAtY 换成相邻项, 会出现"预览变灰、却没有高亮"的错位.
		hover := !disabledOpt && idx == col.hoverIdx
		switch {
		case isSel:
			p.FillRound(&pItem.RcItem, th.Primary, th.RadiusSm())
		case hover:
			if hv := xui.HoverItem(hEle, pItem.Index, true); hv > 0 {
				p.FillRound(&pItem.RcItem, th.Accent.ScaleAlpha(hv), th.RadiusSm())
			}
		default:
			// 悬停刚移走: 透明度从 1 渐隐到 0
			if hv := xui.HoverItem(hEle, pItem.Index, false); hv > 0 {
				p.FillRound(&pItem.RcItem, th.Accent.ScaleAlpha(hv), th.RadiusSm())
			}
		}
		// 文字自己画: 项模板里的 shapeText 文字色只能整项静态设置, 选中项要反色时
		// 逐帧 SetTextColor 已经晚于原生绘制(实测黑底黑字)。项模板文字统一设成全
		// 透明(见 Temp_Create_End), 这里按状态取色居中绘制。
		col0 := th.Foreground
		switch {
		case isSel:
			col0 = th.PrimaryForeground
		case disabledOpt:
			col0 = th.Foreground.ScaleAlpha(0.5)
		}
		if f := xui.FontHandle(th.FontDefault); f != 0 {
			p.Draw.SetFont(f)
		}
		p.Text(opt.Label, &pItem.RcItem, col0,
			xcc.TextAlignFlag_Center|xcc.TextAlignFlag_Vcenter)
		return 0
	})
	lb.AddEvent_ListBox_Temp_Create_End(func(hEle int, pItem *xc.ListBox_Item_, nFlag int32, pbHandled *bool) int {
		if nFlag != 1 || pItem == nil {
			return 0
		}
		if h := lb.GetTemplateObject(pItem.Index, 1); h != 0 {
			xc.XShapeText_SetTextColor(h, 0) // 原生文字透明, 真正文字由 DrawItem 画
		}
		return 0
	})
	lb.AddEvent_LButtonUp(func(hEle int, nFlags int, pPt *xc.POINT, pbHandled *bool) int {
		if t.syncing {
			return 0
		}
		idx := int(lb.HitTestOffset(pPt))
		if idx < 0 || idx >= len(col.shown) {
			return 0
		}
		t.activeCol = col.idx
		opt := col.shown[idx]
		if t.optionDisabled(col.kind, opt.Value) {
			return 0
		}
		t.applyOption(col, opt, false)
		// 双击同一项关闭弹层: 两次单击都已即时生效(第二次值没变不重复回调 OnChange).
		if t.lastClick.hit(col.idx, opt.Value, time.Now()) {
			t.closeByUser()
		}
		return 0
	})
	lb.AddEvent_MouseMove(func(hEle int, nFlags int, pPt *xc.POINT, pbHandled *bool) int {
		if t.syncing {
			return 0
		}
		// 不用原生 NState: 原生条目高亮不含行缝, 指针落在两行之间 1px 的缝上时
		// NState 消失而预览已换成相邻项, 会出现"预览变灰、却没有高亮"的错位.
		// 统一由 updateColumnHover 计算悬停项, 预览与条目高亮同源.
		t.updateColumnHover(col, pPt.X, pPt.Y)
		return 0
	})
	lb.AddEvent_MouseLeave(func(hEle int, hEleStay int, pbHandled *bool) int {
		t.clearPreview()
		t.resetColumnHover()
		return 0
	})
	lb.AddEvent_ScrollView_Scroll_V(func(hEle int, pos int32, pbHandled *bool) int {
		t.onColumnScroll(col)
		return 0
	})
	// 原生滚轮每格滚动 3 倍滚动单位(Windows 默认行数) = 3 行. 开启 WithTimePickerWheelOneRow
	// 时拦下原生滚动, 每 120 增量只走一行; 高精度触摸板按增量累计, 满 120 才走一行.
	// 滚动本身仍交给 ScrollPosYV, 保持与滚动条 / changeOnScroll / 悬停清理同一套回调链路.
	if t.wheelOneRow {
		lb.AddEvent_MouseWheel(func(hEle int, nFlags int, pPt *xc.POINT, pbHandled *bool) int {
			delta := int32(int16(uint16(uint32(nFlags) >> 16)))
			if delta == 0 {
				return 0
			}
			*pbHandled = true
			if col.wheelAcc != 0 && (delta > 0) != (col.wheelAcc > 0) {
				col.wheelAcc = delta
			} else {
				col.wheelAcc += delta
			}
			rows := col.wheelAcc / 120
			if rows == 0 {
				return 0
			}
			col.wheelAcc -= rows * 120
			n := len(col.shown)
			if n <= 0 {
				return 0
			}
			cur := tpTopIndex(col.lb.GetViewPosV(), n)
			next := cur - int(rows) // 增量正 = 向上滚, 首项索引减小
			if next < 0 {
				next = 0
			}
			if next >= n {
				next = n - 1
			}
			if pos := int32(next) * tpLineStep; pos != col.lb.GetViewPosV() {
				col.lb.ScrollPosYV(pos)
			}
			return 0
		})
	}
	return lb
}

// ===== 滚动 =====

// scrollTo 让第 idx 项滚动到列首行(首项). 首项顶部固有内缩 7px(内边距 4 + 3),
// 滚到 pos = idx*步进 时第 idx 项正好落在首行位置; 滚动单位即行步进(见 newList),
// 落点天然对齐行网格, 各列一致. 列尾有 tpTailRows 行空占位兜底, 最后一项也能滚到首行.
func (t *TimePicker) scrollTo(col *tpColumn, idx int) {
	if col == nil || col.lb == nil {
		return
	}
	was := t.syncing
	t.syncing = true
	pos := int32(0)
	if idx >= 0 {
		pos = int32(idx) * tpLineStep
	}
	// 记录程序化落点: ScrollView_Scroll_V 事件里的 pos 参数不是像素滚动位置,
	// 且未必同步到达; 用落点比对屏蔽自己触发的滚动(见 onColumnScroll).
	col.progPos, col.progValid = pos, true
	col.lb.ScrollPosYV(pos)
	t.syncing = was
}

// scrollToSelected 把某列滚到当前选中项落在首行(无选中项滚到顶部).
func (t *TimePicker) scrollToSelected(col *tpColumn) {
	if col == nil || col.lb == nil {
		return
	}
	t.scrollTo(col, t.selectedIndex(col))
}

// resetColumnHover 清掉各列的悬停项高亮(鼠标移出列 / 关闭弹层 / 列表滚动时).
func (t *TimePicker) resetColumnHover() {
	for _, col := range t.columns {
		if col == nil || col.hoverIdx == -1 {
			continue
		}
		col.hoverIdx = -1
		if col.lb != nil {
			col.lb.Redraw(false)
		}
	}
}

// onColumnScroll 处理列滚动: 开启滚动即改变时, 落稳后把视口首项(顶部第一行)写为值并回调.
// 滚动位置取 GetViewPosV()(Scroll_V 回调的 pos 参数不是像素偏移); 程序化滚动
// 落点与记录的 progPos 相同则忽略, 避免打开定位 / SetTime / 重建列误改值.
func (t *TimePicker) onColumnScroll(col *tpColumn) {
	if col == nil || col.lb == nil {
		return
	}
	pos := col.lb.GetViewPosV()
	if col.progValid {
		col.progValid = false
		if pos == col.progPos {
			return
		}
	}
	// 滚动后光标下的条目已经变了, 悬停高亮 / 预览按旧索引会指错行: 清掉, 等鼠标再移动重算.
	if col.hoverIdx != -1 {
		col.hoverIdx = -1
		if col.lb != nil {
			col.lb.Redraw(false)
		}
		t.clearPreview()
	}
	if !t.changeOnScroll || t.syncing || t.panel == nil || !t.panel.IsOpen() {
		return
	}
	idx := tpTopIndex(pos, len(col.shown))
	if idx < 0 || idx >= len(col.shown) {
		return
	}
	opt := col.shown[idx]
	if t.optionDisabled(col.kind, opt.Value) {
		return
	}
	h, m, s := t.effectiveHMS()
	if tpColumnValue(col.kind, h, m, s, t.use12) == opt.Value {
		return
	}
	t.applyOption(col, opt, false)
}

// ===== 键盘 / 鼠标 =====

// onTriggerKeyDown 处理触发区键盘开层: Enter / Space / ↓ 打开弹层(对应 Button 键盘激活).
func (t *TimePicker) onTriggerKeyDown(hEle int, wParam, lParam uintptr, pbHandled *bool) int {
	if t.disabled || !t.IsEnable() {
		return 0
	}
	switch wParam {
	case xcc.VK_Enter, xcc.VK_Space, xcc.VK_Down:
		if t.panel != nil && (t.panel.IsOpen() || t.panel.RecentlyClosed()) {
			return 0
		}
		xui.NoteKeyboard()
		t.Open()
		*pbHandled = true
	}
	return 0
}

// handleKey 处理弹层打开时的键盘: 上下换项(跳过禁用)、左右 / Tab 列间移动、Enter 选中、Esc 关闭.
func (t *TimePicker) handleKey(wParam uintptr) bool {
	if len(t.columns) == 0 {
		return false
	}
	if t.activeCol < 0 || t.activeCol >= len(t.columns) {
		t.activeCol = 0
	}
	switch wParam {
	case xcc.VK_Up:
		t.moveActive(-1)
		return true
	case xcc.VK_Down:
		t.moveActive(1)
		return true
	case xcc.VK_Left:
		if t.activeCol > 0 {
			t.activeCol--
		}
		return true
	case xcc.VK_Right:
		if t.activeCol < len(t.columns)-1 {
			t.activeCol++
		}
		return true
	case xcc.VK_Tab:
		if t.activeCol < len(t.columns)-1 {
			t.activeCol++
		} else {
			t.Close()
			t.focusTrigger()
		}
		return true
	case xcc.VK_Home:
		t.moveEdge(false)
		return true
	case xcc.VK_End:
		t.moveEdge(true)
		return true
	case xcc.VK_Enter:
		// 选值已即时生效; Enter 关闭弹层, 焦点归还触发区.
		t.closeByUser()
		return true
	}
	return false
}

// moveActive 把当前活动列的选择向上 / 下移动一格(跳过禁用项).
func (t *TimePicker) moveActive(delta int) {
	col := t.columns[t.activeCol]
	if col == nil || len(col.shown) == 0 {
		return
	}
	idx := t.selectedIndex(col)
	if idx < 0 {
		if delta > 0 {
			for _, opt := range col.shown {
				if !t.optionDisabled(col.kind, opt.Value) {
					t.applyOption(col, opt, true)
					return
				}
			}
		} else {
			for i := len(col.shown) - 1; i >= 0; i-- {
				if opt := col.shown[i]; !t.optionDisabled(col.kind, opt.Value) {
					t.applyOption(col, opt, true)
					return
				}
			}
		}
		return
	}
	for i := idx + delta; i >= 0 && i < len(col.shown); i += delta {
		opt := col.shown[i]
		if t.optionDisabled(col.kind, opt.Value) {
			continue
		}
		t.applyOption(col, opt, true)
		return
	}
}

// moveEdge 把当前活动列的选择移到首项 / 末项(跳过禁用项).
func (t *TimePicker) moveEdge(last bool) {
	col := t.columns[t.activeCol]
	if col == nil || len(col.shown) == 0 {
		return
	}
	if !last {
		for _, opt := range col.shown {
			if !t.optionDisabled(col.kind, opt.Value) {
				t.applyOption(col, opt, true)
				return
			}
		}
		return
	}
	for i := len(col.shown) - 1; i >= 0; i-- {
		if opt := col.shown[i]; !t.optionDisabled(col.kind, opt.Value) {
			t.applyOption(col, opt, true)
			return
		}
	}
}

// onLButtonUp 处理触发区点击: 清除钮优先(不展开弹层), 否则开合弹层.
func (t *TimePicker) onLButtonUp(hEle int, nFlags int, pPt *xc.POINT, pbHandled *bool) int {
	if !t.IsEnable() || t.disabled {
		return 0
	}
	if t.clear && !t.empty && t.inClearRect(pPt.X, pPt.Y) {
		t.clearByUser()
		return 0
	}
	xui.NotePointerPress()
	// 弹层开着时点触发区: 弹层先因失焦关闭(更新了 lastClose), 这里不再重开.
	if t.panel != nil && (t.panel.IsOpen() || t.panel.RecentlyClosed()) {
		return 0
	}
	t.Open()
	return 0
}

func (t *TimePicker) onMouseMove(hEle int, nFlags int, pPt *xc.POINT, pbHandled *bool) int {
	changed := false
	if !t.hover {
		t.hover = true
		changed = true
	}
	hit := t.clear && !t.empty && t.inClearRect(pPt.X, pPt.Y)
	if hit != t.hoverClear {
		t.hoverClear = hit
		changed = true
	}
	if changed {
		t.Redraw(false)
	}
	return 0
}

func (t *TimePicker) onMouseLeave(hEle int, hEleStay int, pbHandled *bool) int {
	t.hover = false
	t.hoverClear = false
	t.Redraw(false)
	return 0
}

func (t *TimePicker) handleFocus() {
	if t == nil || t.disabled || !t.IsEnable() {
		return
	}
	t.Redraw(false)
	if t.onFocus != nil {
		t.onFocus()
	}
}

func (t *TimePicker) handleBlur() {
	if t == nil {
		return
	}
	t.Redraw(false)
	if t.disabled || !t.IsEnable() {
		return
	}
	if t.onBlur != nil {
		t.onBlur()
	}
}

// ===== 触发区绘制 =====

func tpButtonSize(h int32) int32 {
	sz := h - 8
	if sz > tpBtnMax {
		sz = tpBtnMax
	}
	if sz < tpBtnMin {
		sz = tpBtnMin
	}
	return sz
}

// tpTextRight 返回触发区文字右边界(元素局部坐标). 清除钮没画出来时不预留它的
// 位置; 画出来时只留到按钮左边 4px —— 表格单元格等窄触发区(宽 100)里, 原先恒扣
// 8+28px 只给文字 32px, "03:00" 要 35px 会截掉最后一位, 右侧却空着隐藏按钮的位置.
func tpTextRight(w, h int32, clearVisible bool) int32 {
	right := w - 8
	if clearVisible {
		right = w - tpBtnEdge - tpButtonSize(h) - 4
	}
	return right
}

// clearButtonRect 返回清除钮的矩形(视觉与命中共用).
func (t *TimePicker) clearButtonRect() xc.RECT {
	w, h := t.GetWidth(), t.GetHeight()
	sz := tpButtonSize(h)
	right := w - tpBtnEdge
	top := (h - sz) / 2
	return xc.RECT{Left: right - sz, Top: top, Right: right, Bottom: top + sz}
}

func (t *TimePicker) inClearRect(x, y int32) bool {
	rc := t.clearButtonRect()
	return x >= rc.Left && x < rc.Right && y >= rc.Top && y < rc.Bottom
}

// paintClearButton 画清除钮: 幽灵图标钮, 悬停底色同 Input 清除钮.
func (t *TimePicker) paintClearButton(p *xui.Painter, th *xui.Theme, hEle int, rc xc.RECT, disabled bool) {
	hv := xui.HoverItem(hEle, tpHoverClear, t.hoverClear && !disabled)
	if hv > 0 && !disabled {
		hover := th.Muted
		if th.IsDark() {
			hover = th.Muted.ScaleAlpha(0.5) // dark:hover:bg-muted/50(ghost 按钮)
		}
		p.FillRound(&rc, hover.ScaleAlpha(hv), tpBtnRadius)
	}
	col := xui.Fade(th.MutedForeground, th.Foreground, hv)
	ir := xc.RECT{
		Left:   rc.Left + (rc.Right-rc.Left-tpClearIconPx)/2,
		Top:    rc.Top + (rc.Bottom-rc.Top-tpClearIconPx)/2,
		Right:  rc.Left + (rc.Right-rc.Left+tpClearIconPx)/2,
		Bottom: rc.Top + (rc.Bottom-rc.Top+tpClearIconPx)/2,
	}
	p.Icon(icons.IconX, &ir, col, 2)
}

func (t *TimePicker) onPaint(hEle int, hDraw int, pbHandled *bool) int {
	p := xui.BeginPaint(hEle, hDraw)
	if p == nil {
		return 0
	}
	*pbHandled = true
	th := xui.Current()
	st := xui.StateOf(hEle)
	st.Hover = st.Hover || t.hover
	activeHover := st.Hover || st.Pressed || t.IsOpen() || t.hoverClear
	hv := xui.Hover(hEle, activeHover && !st.Disabled)

	bg := xui.Fade(th.Background, th.Accent, hv)
	border := th.Input
	fore := xui.Fade(th.Foreground, th.AccentForeground, hv)
	if st.Disabled {
		bg = th.Input.ScaleAlpha(0.5).ScaleAlpha(0.5)
		border = th.Input.ScaleAlpha(0.5)
		fore = th.Foreground.Mix(th.Background, 0.5)
	}
	radius := th.RadiusLg()
	if t.size == SelectSizeSm {
		// sm 档圆角 min(--radius-md, 10px), 与 Select / Combobox 同口径
		if md := th.RadiusMd(); md < 10 {
			radius = md
		} else {
			radius = 10
		}
	}

	const inset = int32(3)
	switch {
	case t.invalid && !st.Disabled:
		halo, borderColor := th.Destructive.WithAlpha(51), th.Destructive
		if th.IsDark() {
			halo, borderColor = th.Destructive.WithAlpha(102), th.Destructive.WithAlpha(128)
		}
		p.RingFrame(halo, bg, radius)
		inner := xc.RECT{
			Left:   p.Rc.Left + inset,
			Top:    p.Rc.Top + inset,
			Right:  p.Rc.Right - inset,
			Bottom: p.Rc.Bottom - inset,
		}
		if inner.Right-inner.Left > 4 && inner.Bottom-inner.Top > 4 {
			p.StrokeRound(&inner, borderColor, radius-inset, 1)
		}
	case st.Focused && !st.Disabled && xui.FocusedByKeyboard():
		p.FocusFrame(th.Ring, bg, radius)
	default:
		p.FillRound(&p.Rc, bg, radius)
		p.StrokeRound(&p.Rc, border, radius, 1)
	}

	iconSize := int32(16)
	icon := xc.RECT{
		Left:   p.Rc.Left + 10,
		Top:    p.Rc.Top + (p.H()-iconSize)/2,
		Right:  p.Rc.Left + 10 + iconSize,
		Bottom: p.Rc.Top + (p.H()+iconSize)/2,
	}
	p.Icon(icons.IconClock, &icon, fore, 2)

	if f := xui.FontHandle(th.FontDefault); f != 0 {
		p.Draw.SetFont(f)
	}
	text, col := t.Text(), fore
	focused := st.Focused && xui.FocusedByKeyboard()
	showClear := t.clear && !t.empty && !st.Disabled && (st.Hover || focused || t.IsOpen() || t.hoverClear)
	if t.empty {
		// 未设置: 占位符用 muted 前景, 与输入框的 placeholder 同口径.
		text, col = t.placeholder, th.MutedForeground
		if st.Disabled {
			col = fore
		}
	}
	if preview := t.previewText(); preview != "" && !st.Disabled {
		// 悬停预览: 淡色显示候选时间, 不写值
		text, col = preview, fore.Mix(bg, 0.55)
	}
	trc := xc.RECT{
		Left:   icon.Right + 6,
		Top:    p.Rc.Top,
		Right:  p.Rc.Left + tpTextRight(p.W(), p.H(), showClear),
		Bottom: p.Rc.Bottom,
	}
	// NoWrap + 裁剪: 窄列里时间 / 占位符只占一行, 放不下就截断 —— 折成两行会把
	// 28 高的触发区撑破(与 ColorPicker 触发区同一个处理).
	p.Draw.SetClipRect(&trc)
	p.Text(text, &trc, col, xcc.TextAlignFlag_Left|xcc.TextAlignFlag_Vcenter|xcc.TextFormatFlag_NoWrap)
	p.Draw.ClearClip()
	if showClear {
		t.paintClearButton(p, th, hEle, t.clearButtonRect(), st.Disabled)
	}
	return 0
}
