package ui

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/twgh/xcgui/app"
	"github.com/twgh/xcgui/widget"
	"github.com/twgh/xcgui/xc"
	"github.com/twgh/xcgui/xcc"
	"github.com/twgh/xui"
	"github.com/twgh/xui/icons"
)

// DatePicker 日期框: 自绘触发区 + 自建弹层(内含自绘 Calendar)。
//
// 与 shadcn date-picker 示例对齐(Button variant="outline" + Popover + Calendar):
//   - 触发区 = outline 按钮: h-8(sm h-7) rounded-lg border-input bg-background,
//     左侧 size-4 日历图标 + 文字, 悬停 bg-accent / 文字 accent-foreground;
//     键盘 focus-visible 画 ring-3 ring-ring/50; 校验失败态 destructive 边框 + 红环;
//   - 未选择时显示占位符(muted-foreground);
//   - 点击弹出面板卡片, 弹层与触发区水平左对齐、垂直相距 4px(sideOffset=4),
//     下方放不下时翻到上方, 并夹在显示器工作区内(可输入形态按上游示例改为右对齐、
//     间距 10、alignOffset -8);
//   - 选中日期即回写 + 关闭 + 回调; 点击外部(弹层失焦)或 ESC 关闭;
//   - **粒度**(WithDatePickerType): 日(默认)/周/月/季/年; 周按整行选周一, 月/季/年
//     使用网格面板, 单选选中即关、范围两次点击;
//   - **范围模式**(WithDatePickerRange): 弹层 = 两个并排月份(月/季/年粒度单面板) +
//     范围选择; 第一次点击落起点(弹层保持打开), 第二次补终点后关闭;
//     触发区显示 "起点 - 终点"(分隔符可用 WithDatePickerSeparator 换);
//   - **预设**(WithDatePickerPresets): 弹层底部一排预设按钮(相对今天 / 具体日期 /
//     函数式取值), 点击即选中并关闭, 与 shadcn 的 Calendar presets 一致; 另可经
//     WithDatePickerFooter 透传文本 / 按钮页脚项;
//   - **可输入形态**(WithDatePickerEditable): 触发区变成 InputGroup —— 文字区是原生
//     Edit(可键入日期文字, 格式跟 WithDatePickerFormat 与粒度走, 也支持今天/明天/N天后…),
//     右侧日历图标按钮打开弹层; ↑↓ 等编辑行为保持原生, 输入过程中一旦构成合法日期就
//     立即回写(OnChange 随之触发), Enter/失焦时再按解析结果收尾;
//   - **清除**(WithDatePickerClear, 默认开): 有值且悬停 / 可见焦点 / 弹层打开时右侧
//     显示 ×(普通触发区仅键盘焦点算可见焦点, 与焦点环同口径; 可输入形态聚焦即算),
//     点击清空不展开面板, 依次回调 OnChange(零值) 与 OnClear;
//   - **今天高亮**(WithDatePickerTodayHighlight): 日 / 周默认高亮今天, 月 / 季 / 年
//     网格默认不高亮当前单元(避免与选中 / 范围色带混淆);
//   - **边界**: WithDatePickerDisabledDate 禁用单格, WithDatePickerMinDate / MaxDate
//     同时限制选日与面板切换范围(翻页 / 年月下拉 / 键盘翻页都夹取);
//   - **面板控制**: WithDatePickerDefaultMonth 每次打开重置面板日期, SetPickerValue
//     受控面板日期, OnPanelChange 通知用户翻页 / 切换面板;
//   - **开合回调**(WithDatePickerOnOpenChange / OnOpenChange): 打开为 true,
//     选中 / ESC / 点击外部关闭为 false; WithDatePickerDefaultOpen 初始即展开;
//   - **状态 / 尺寸**(WithDatePickerDisabled / SetDisabled, WithDatePickerSize):
//     sm = 28 高, 其余默认 32; 可输入形态 Edit 内边距同步;
//   - **焦点**(OnFocus / OnBlur / Focus / Blur): 按形态落在触发区或原生 Edit 上;
//   - **范围空端 / 端点锁定**(WithDatePickerRangeEmpty / WithDatePickerRangeDisabled):
//     对应 antd allowEmpty 与 disabled: [from, to]; 允许留空的端点悬停触发区时在该端
//     文字后显示小 ×, 点击只清这一端(不打开弹层); 锁定的端点不可被面板点选改写,
//     只改另一端(锁定端为起点时, 早于起点的点选被忽略; 锁定端为终点时, 晚于终点的
//     点选被忽略); 开启后触发区按 "起点 分隔符 终点" 分段绘制, 空端显示淡色占位词;
//   - **端点回调**(OnCalendarChange): 面板点选 / 键盘选中 / 单端清除时回调, 带本次
//     改动的端别(0 起点 / 1 终点), 与 OnRangeChange 并存;
//   - **悬停预览**(WithDatePickerPreview): 鼠标悬停面板日期格 / 粒度单元 / 预设时,
//     触发区用淡色临时显示候选值(范围模式在选了起点后显示 "起点 - 悬停格"); 移出或
//     关闭恢复; 不写 Value / 不回调 / 不写可输入形态的原生 Edit(可输入形态不预览);
//   - **周数列**(WithDatePickerShowWeek): 弹层月历左侧显示 ISO 周数列(周一开头);
//     默认周粒度显示、其它粒度不显示, 传 false 可关掉周粒度的周数列.
//
// 为什么不用原生 DateTime 元素: 它的日期文本是 DLL 内绘制(格式固定为 yyyy/MM/dd、
// 右侧带两个无法移除的上下调节按钮), 也拿不到"选择日期"占位符与图标布局;
// 月历弹层则是原生 MonthCal, 格子直角、比例固定(探针实测: BkM 的圆角背景无效,
// 选中格只能是直角大色块)。这里触发区与月历全部自绘, 视觉与 shadcn 一致;
// 弹层骨架见 popup.go。
type DatePicker struct {
	*widget.Element

	kind          DatePickerType
	value         time.Time
	placeholder   string
	onChange      func(time.Time)
	onOpen        func(bool)
	onClear       func()
	onFocus       func()
	onBlur        func()
	onPanelChange func(month time.Time, t DatePickerType)
	invalid       bool
	disabled      bool
	size          SelectSize

	rangeMode    bool
	rangeFrom    time.Time
	rangeTo      time.Time
	rangeEmpty   [2]bool // [0]=起点 / [1]=终点 允许留空(对应 antd allowEmpty)
	rangeLock    [2]bool // [0]=起点 / [1]=终点 锁定不可被面板点选改写(对应 antd disabled)
	onRange      func(from, to time.Time)
	onCalendar   func(from, to time.Time, end int)
	yearFrom     int
	yearTo       int
	disabledDate func(time.Time) bool
	minDate      time.Time
	maxDate      time.Time
	presets      []CalendarPreset
	footer       []CalendarFooterItem
	cellPx       int32 // 弹层月历的格子边长(--cell-size), 0 = 默认 28

	showWeek      bool // 弹层月历显示 ISO 周数列(未设置时周粒度默认开, 其它粒度默认关)
	showWeekSet   bool
	preview       bool // 悬停预览开关(WithDatePickerPreview)
	previewOn     bool // 当前是否正在预览
	previewFrom   time.Time
	previewTo     time.Time
	hoverSegClear int // 悬停的单端清除钮: -1 无 / 0 起点 / 1 终点

	clear        bool
	hover        bool // 鼠标停留在触发区上(普通 Element 不维护 Stay 状态标志, 自己跟踪)
	hoverClear   bool
	hideToday    bool // 不画"今天"/当前粒度单元高亮(网格默认关, 日/周默认开)
	todaySet     bool // WithDatePickerTodayHighlight 显式设置过
	formats      []string
	formatFn     func(time.Time) string
	separator    string
	separatorSet bool

	defaultMonth time.Time
	pickerValue  time.Time
	defaultOpen  bool
	side         PopoverSide
	align        PopoverAlign
	sideSet      bool
	alignSet     bool

	editable      bool
	edit          *widget.Edit
	editEnabled   bool
	hoverIcon     bool
	editTextColor uint32

	panel *popoverPanel // 懒创建, 复用
	cal   *Calendar
}

// datePickerGap 是弹层与触发区的垂直间距(shadcn Popover sideOffset=4)。
const datePickerGap int32 = 4

// 可输入形态(InputGroup)的上游示例用 align="end" / alignOffset={-8} / sideOffset={10}:
// 弹层右缘与触发区右缘对齐, 再向左 8; 垂直间距 10。
const (
	datePickerInputGap         int32 = 10
	datePickerInputAlignOffset int32 = -8
)

// datePickerIconArea 是可输入形态右侧日历按钮的命中宽度(逻辑像素)。
const datePickerIconArea int32 = 32

// datePickerClearArea 是清除钮占用的横向宽度(24 按钮 + 4 间距)。
const datePickerClearArea int32 = 28

// datePickerBtnEdge / datePickerBtnGap / datePickerBtnRadius 对齐 Input 的内嵌
// ghost 按钮口径: 焦点环/校验环是画在元素内部 inset 3 的环带, 按钮悬停底色必须
// 再留出余量(见 DESIGN 第八节 85). 触发区高度不足 32 时按钮边长跟着缩小, 否则
// 24px 按钮在 sm(28 高) 下的上下边缘会直接压住焦点环.
const (
	datePickerBtnEdge   int32 = 6
	datePickerBtnGap    int32 = 4
	datePickerBtnMax    int32 = 24
	datePickerBtnMin    int32 = 16
	datePickerBtnRadius int32 = 5
)

// datePickerButtonSize 返回触发区内嵌按钮的边长: 32 高用 24, sm 28 高缩到 20,
// 上下各留 4px(环带 3px + 1px 余量).
func datePickerButtonSize(h int32) int32 {
	sz := h - 8
	if sz > datePickerBtnMax {
		sz = datePickerBtnMax
	}
	if sz < datePickerBtnMin {
		sz = datePickerBtnMin
	}
	return sz
}

// datePickerHoverIcon / datePickerHoverClear / datePickerHoverSegFromClear /
// datePickerHoverSegToClear 是触发区内嵌钮与单端清除钮的 hover 过渡键。
const (
	datePickerHoverIcon         int32 = 900
	datePickerHoverClear        int32 = 901
	datePickerHoverSegFromClear int32 = 902
	datePickerHoverSegToClear   int32 = 903
)

// 触发区分段绘制(范围空端 / 端点锁定)时单端清除钮的几何: 16px 图标块, 左侧 2px 间隙.
const (
	datePickerSegClearPx  int32 = 16
	datePickerSegClearGap int32 = 2
)

// DatePickerOption 日期框配置项。
type DatePickerOption func(*DatePicker)

// WithDatePickerPlaceholder 设置未选择时的占位文本。
func WithDatePickerPlaceholder(s string) DatePickerOption {
	return func(d *DatePicker) { d.placeholder = s }
}

// WithDatePickerValue 设置初始值(范围模式下作为起点)。
func WithDatePickerValue(t time.Time) DatePickerOption {
	return func(d *DatePicker) { d.value = t }
}

// WithDatePickerInvalid 设置校验失败态(边框/ring 同 Button 的 aria-invalid)。
func WithDatePickerInvalid() DatePickerOption {
	return func(d *DatePicker) { d.invalid = true }
}

// WithDatePickerRange 启用范围选择模式(日/周粒度为并排两个月, 月/季/年为单网格面板)。
func WithDatePickerRange() DatePickerOption {
	return func(d *DatePicker) { d.rangeMode = true }
}

// WithDatePickerRangeValue 启用范围模式并设置初始区间(只传 from 表示区间未完成)。
func WithDatePickerRangeValue(from, to time.Time) DatePickerOption {
	return func(d *DatePicker) {
		d.rangeMode = true
		d.rangeFrom, d.rangeTo = calNormalizeRange(from, to)
		d.value = d.rangeFrom
	}
}

// WithDatePickerOnRangeChange 注册范围变化回调(第一次点击起点也会回调, to 为零)。
func WithDatePickerOnRangeChange(fn func(from, to time.Time)) DatePickerOption {
	return func(d *DatePicker) { d.onRange = fn }
}

// WithDatePickerOnOpenChange 注册弹层开/关回调(shadcn Popover 的 onOpenChange):
// 打开(含代码调用 Open)为 true, 选中日期 / ESC / 点击外部关闭为 false。
func WithDatePickerOnOpenChange(fn func(open bool)) DatePickerOption {
	return func(d *DatePicker) { d.onOpen = fn }
}

// WithDatePickerYearRange 限定年月下拉里的年份范围(出生日期这类场景),
// 不设置时是"视图年 ±50"。
func WithDatePickerYearRange(from, to int) DatePickerOption {
	return func(d *DatePicker) {
		if from > to {
			from, to = to, from
		}
		d.yearFrom, d.yearTo = from, to
	}
}

// WithDatePickerDisabledDate 设置禁用日期判定(禁用格不可点、不可选).
// 月 / 季 / 年粒度要求整个单元首尾都被禁才算禁用(避免"禁用过去"误伤当前月 / 年).
// 旧名 WithDatePickerDisabled(fn) 已改为整控件禁用 WithDatePickerDisabled().
func WithDatePickerDisabledDate(fn func(time.Time) bool) DatePickerOption {
	return func(d *DatePicker) { d.disabledDate = fn }
}

// WithDatePickerDisabled 禁用整个日期框(触发区灰显、不可点、不可聚焦).
func WithDatePickerDisabled() DatePickerOption {
	return func(d *DatePicker) { d.disabled = true }
}

// WithDatePickerMinDate 设置最小可选日期: 越界日期禁选, 面板翻页 / 年月下拉 /
// 键盘翻页都被夹在该范围内(按天比较, 当天可用).
func WithDatePickerMinDate(t time.Time) DatePickerOption {
	return func(d *DatePicker) { d.minDate = t }
}

// WithDatePickerMaxDate 设置最大可选日期(规则同 WithDatePickerMinDate).
func WithDatePickerMaxDate(t time.Time) DatePickerOption {
	return func(d *DatePicker) { d.maxDate = t }
}

// WithDatePickerTodayHighlight 设置是否高亮"今天"/当前粒度单元. 默认日 / 周高亮
// 今天, 月 / 季 / 年网格不高亮当前单元(网格里再用浅灰标当前月, 容易和选中/范围
// 混淆); 传 false 可关闭日 / 周的今天高亮, 网格模式传 true 可重新打开.
func WithDatePickerTodayHighlight(on bool) DatePickerOption {
	return func(d *DatePicker) { d.hideToday = !on; d.todaySet = true }
}

// WithDatePickerPresets 在弹层底部放一组预设日期按钮。预设支持相对今天的天数、
// 具体日期(At/AtTo)与函数式取值(Fn); 范围模式下预设会一次给出完整区间;
// 单选模式点击预设即选中并关闭弹层; 落到禁用或越界日期时不提交。
func WithDatePickerPresets(presets ...CalendarPreset) DatePickerOption {
	return func(d *DatePicker) { d.presets = append(d.presets, presets...) }
}

// WithDatePickerFooter 在弹层底部追加页脚项(文本 / 按钮 / 禁用按钮, 与预设共用页脚,
// 一行放不下自动换行, 弹层高度跟着重算). 对应 antd 的 renderExtraFooter 语义;
// "今天"这类快捷动作可直接用 WithDatePickerPresets(CalPreset("今天", 0, 0)) 或页脚项.
func WithDatePickerFooter(items ...CalendarFooterItem) DatePickerOption {
	return func(d *DatePicker) { d.footer = append(d.footer, items...) }
}

// WithDatePickerCellSize 放大弹层里的月历(格子边长, 单位逻辑像素, 默认 28)。
//
// 弹层与月历的尺寸都由格子反算, 所以这一个值就把「弹层 + 月历 + 字号」整组放大:
// 36 ≈ 125% 观感, 42 ≈ 150%。范围模式(两个并排月份)一起放大, 宽度是单月的两倍多,
// 显示器窄时注意弹层可能贴边。
func WithDatePickerCellSize(px int32) DatePickerOption {
	return func(d *DatePicker) {
		if px < 0 {
			px = 0
		}
		d.cellPx = px
	}
}

// WithDatePickerEditable 把触发区换成可输入形态(InputGroup): 文字区是原生 Edit,
// 右侧日历图标打开弹层; Enter/失焦时解析输入(支持自定义格式、粒度默认中文格式、
// 2026-10-22 / 2026年10月22日 / 今天/明天/后天/大后天、N天后、N周后)。范围模式暂不支持可输入形态。
func WithDatePickerEditable() DatePickerOption {
	return func(d *DatePicker) { d.editable = true }
}

// WithDatePickerType 设置选择粒度(对应 antd picker): 日(默认)/周/月/季/年.
// 月 / 季 / 年使用网格面板; 周按整行选中 ISO 周一, 触发区显示 "2026年第43周".
func WithDatePickerType(t DatePickerType) DatePickerOption {
	return func(d *DatePicker) { d.kind = calNormKind(t) }
}

// WithDatePickerFormat 设置显示与解析的 Go 时间布局(可传多个): 第一个用于触发区
// 与 Text() 显示, 其余供可输入形态解析; 为空时按粒度用中文默认格式
// (2026年10月22日 / 2026年第43周 / 2026年10月 / 2026年第4季度 / 2026年).
func WithDatePickerFormat(layouts ...string) DatePickerOption {
	return func(d *DatePicker) {
		for _, s := range layouts {
			if s != "" {
				d.formats = append(d.formats, s)
			}
		}
	}
}

// WithDatePickerFormatFunc 自定义触发区显示文本(对应 antd format 传函数);
// 只影响显示, 可输入形态的解析仍按 WithDatePickerFormat 或粒度默认布局.
func WithDatePickerFormatFunc(fn func(time.Time) string) DatePickerOption {
	return func(d *DatePicker) { d.formatFn = fn }
}

// WithDatePickerSeparator 设置范围模式下起止之间的分隔文本(默认 " - ").
func WithDatePickerSeparator(s string) DatePickerOption {
	return func(d *DatePicker) { d.separator = s; d.separatorSet = true }
}

// WithDatePickerRangeEmpty 允许范围起点 / 终点单独留空(对应 antd allowEmpty):
// 被允许留空且当前有值的那一端, 在悬停 / 聚焦 / 弹层打开时于该端文字后显示一个小 ×,
// 点击只清这一端、不打开弹层; 面板点选时:
//   - 只有起点: 再点一格补终点(早于起点自动交换); 只有终点: 点一格补起点并归一到
//     (所点日期, 终点); 两端都有: 重新开始新起点.
//
// 清空后若两端都为空, 按整范围清除回调 OnChange(零值) / OnRangeChange(零值, 零值) / OnClear;
// 只清一端时回调 OnRangeChange(from, to)(单端为零值)与 OnCalendarChange(from, to, 端别).
// 范围文本只显示已填的一端(触发区分段绘制会给空端显示淡色占位词 "开始日期" / "结束日期").
func WithDatePickerRangeEmpty(from, to bool) DatePickerOption {
	return func(d *DatePicker) { d.rangeEmpty = [2]bool{from, to} }
}

// WithDatePickerRangeDisabled 锁定范围起点 / 终点(对应 antd RangePicker 的
// disabled: [from, to], true = 该端禁用): 锁定的端点不被面板点选改写, 只改另一端;
// 锁起点时早于起点的点选被忽略(不交换, 锁定端保持原值), 锁终点时晚于终点的点选被忽略;
// 两端都锁定时面板点选不生效. 预设 / 今天页脚一次给出完整区间, 不受锁定影响.
func WithDatePickerRangeDisabled(from, to bool) DatePickerOption {
	return func(d *DatePicker) { d.rangeLock = [2]bool{from, to} }
}

// WithDatePickerPreview 开启悬停预览(对应 antd previewValue, 默认关): 鼠标悬停面板的
// 日期格 / 粒度单元 / 预设页脚项时, 触发区用淡色临时显示候选值 —— 单选显示该日期; 范围
// 已选起点且终点未选时显示 "起点 - 悬停格"; 悬停预设显示预设区间. 移出面板 / 关闭弹层
// 恢复原值; 只改显示, 不写 Value()、不触发回调、不写可输入形态的原生 Edit(可输入形态不预览).
func WithDatePickerPreview(on bool) DatePickerOption {
	return func(d *DatePicker) { d.preview = on }
}

// WithDatePickerShowWeek 设置弹层月历是否显示 ISO 周数列(对应 antd showWeek):
// 显示时每月左侧多一列周数(周一开头, 与 Calendar 的 WithCalendarWeekNumbers 同款);
// 不调用时周粒度默认显示(关掉用 WithDatePickerShowWeek(false)), 其它粒度默认不显示.
func WithDatePickerShowWeek(on bool) DatePickerOption {
	return func(d *DatePicker) { d.showWeek = on; d.showWeekSet = true }
}

// WithDatePickerClear 控制是否显示清除钮(对齐 antd allowClear, 默认 true):
// 有值且悬停 / 聚焦时右侧出现 ×, 点击清空并依次回调 OnChange(零值) 与 OnClear,
// 不展开面板; 传 false 关闭.
func WithDatePickerClear(on bool) DatePickerOption {
	return func(d *DatePicker) { d.clear = on }
}

// WithDatePickerSize 设置触发区尺寸档: default 32 / sm 28(按本库输入类组件口径,
// 不提供 large); 可输入形态的 Edit 内边距同步缩放.
func WithDatePickerSize(s SelectSize) DatePickerOption {
	return func(d *DatePicker) { d.size = s }
}

// WithDatePickerDefaultMonth 设置默认面板日期(对应 antd defaultPickerValue):
// 每次打开弹层都会把面板重置到该日期, 不改变选中值.
func WithDatePickerDefaultMonth(t time.Time) DatePickerOption {
	return func(d *DatePicker) { d.defaultMonth = t }
}

// WithDatePickerDefaultOpen 创建后初始即展开弹层(对应 antd defaultOpen).
func WithDatePickerDefaultOpen() DatePickerOption {
	return func(d *DatePicker) { d.defaultOpen = true }
}

// WithDatePickerSide 设置弹层优先方位(对应 antd placement 的上下左右).
// 放不下时自动翻到对侧并夹进工作区; 不设置时普通形态下方左对齐,
// 可输入形态下方右对齐并带 -8 偏移.
func WithDatePickerSide(s PopoverSide) DatePickerOption {
	return func(d *DatePicker) { d.side = s; d.sideSet = true }
}

// WithDatePickerAlign 设置弹层在交叉轴上的对齐方式(起始 / 居中 / 结束).
func WithDatePickerAlign(a PopoverAlign) DatePickerOption {
	return func(d *DatePicker) { d.align = a; d.alignSet = true }
}

// NewDatePicker 创建日期框。cy 传 0 用尺寸档高度(default 32 / sm 28),
// cx 传 0 用默认宽度 200。
func NewDatePicker(x, y, cx, cy int32, hParent int, opts ...DatePickerOption) *DatePicker {
	d := &DatePicker{placeholder: "选择日期", editEnabled: true, clear: true, separator: " - ", hoverSegClear: -1}
	for _, o := range opts {
		o(d)
	}
	d.kind = calNormKind(d.kind)
	d.rangeFrom, d.rangeTo = calNormalizeRange(d.rangeFrom, d.rangeTo)
	if d.rangeMode && d.rangeFrom.IsZero() && !d.value.IsZero() {
		d.rangeFrom = d.value
	}
	if !d.value.IsZero() {
		d.value = calCanonical(d.value, d.kind)
	}
	if !d.rangeFrom.IsZero() {
		d.rangeFrom = calCanonical(d.rangeFrom, d.kind)
	}
	if !d.rangeTo.IsZero() {
		d.rangeTo = calCanonical(d.rangeTo, d.kind)
	}
	d.rangeFrom, d.rangeTo = calNormalizeRange(d.rangeFrom, d.rangeTo)
	if !d.minDate.IsZero() {
		d.minDate = calDay(d.minDate)
	}
	if !d.maxDate.IsZero() {
		d.maxDate = calDay(d.maxDate)
	}
	if d.rangeMode {
		d.editable = false // 范围文本无法用单个原生 Edit 表达, 退回普通触发区
	}
	if d.editable {
		d.preview = false // 可输入形态的文字由原生 Edit 绘制, 不参与悬停预览
	}
	if cy <= 0 {
		if d.size == SelectSizeSm {
			cy = 28
		} else {
			cy = 32
		}
	}
	if cx <= 0 {
		cx = 200
	}
	e := widget.NewElement(x, y, cx, cy, hParent)
	if e == nil {
		return nil
	}
	d.Element = e
	e.EnableBkTransparent(true)
	e.EnableDrawFocus(false)
	e.AddEvent_Paint(d.onPaint)
	e.AddEvent_LButtonDown(func(hEle int, nFlags int, pPt *xc.POINT, pbHandled *bool) int {
		if d.IsEnable() {
			xui.NotePointerPress()
		}
		return 0
	})
	e.AddEvent_LButtonUp(d.onLButtonUp)
	e.AddEvent_MouseStay(func(hEle int, pbHandled *bool) int {
		// 普通 Element 的悬停/离开不会自动重绘, 也不维护可用的 Stay 状态标记:
		// 悬停底色与清除钮显隐自己跟踪并重绘
		if !d.hover {
			d.hover = true
			d.Redraw(false)
		}
		return 0
	})
	e.AddEvent_MouseMove(d.onMouseMove)
	e.AddEvent_MouseLeave(d.onMouseLeave)
	e.AddEvent_Size(func(hEle int, nFlags xcc.AdjustLayout_, nAdjustNo uint32, pbHandled *bool) int {
		d.syncEditRect()
		return 0
	})
	e.AddEvent_Destroy(func(hEle int, pbHandled *bool) int {
		if d.panel != nil {
			d.panel.Destroy()
		}
		d.panel, d.cal, d.edit = nil, nil, nil
		return 0
	})
	if d.editable {
		// 可输入形态: Tab 站点是原生 Edit, 根元素不抢焦点
		e.EnableFocus(false)
		e.EnableSwitchFocus(false)
		d.createEdit(cx, cy)
	} else {
		e.EnableFocus(true)
		e.EnableSwitchFocus(true)
		e.AddEvent_KeyDown(d.onTriggerKeyDown)
		e.AddEvent_SetFocus(func(hEle int, pbHandled *bool) int {
			d.handleFocus()
			return 0
		})
		e.AddEvent_KillFocus(func(hEle int, pbHandled *bool) int {
			d.handleBlur()
			return 0
		})
	}
	xui.AttachWindow(e.Handle, !d.editable)
	if d.disabled {
		d.SetDisabled(true)
	}
	if d.defaultOpen {
		app.AfterFunc(0, func() {
			if d.Element != nil && xc.XC_IsHXCGUI(d.Handle, xcc.XC_ELE) {
				d.Open()
			}
		})
	}
	return d
}

// createEdit 建可输入形态的原生 Edit(壳体/图标仍由 DatePicker 自绘)。
func (d *DatePicker) createEdit(cx, cy int32) {
	t := xui.Current()
	e := widget.NewEdit(0, 0, cx-datePickerIconArea, cy, d.Handle)
	if e == nil {
		d.editable = false
		return
	}
	d.edit = e
	e.EnableBkTransparent(true)
	e.EnableDrawBorder(false).EnableDrawFocus(false)
	e.EnableAutoSelAll(false)
	// 与 Input 同口径: 左 12 / 上 7 / 右 4 / 下 5(原生 Edit 行盒居中, 下侧多留白会显上浮);
	// sm(28 高)收窄上下内边距, 文字不会顶到上沿.
	if d.size == SelectSizeSm {
		e.SetBorderSize(12, 4, 4, 3)
	} else {
		e.SetBorderSize(12, 7, 4, 5)
	}
	d.applyEditTheme(t)
	e.AddEvent_KeyDown(func(hEle int, wParam, lParam uintptr, pbHandled *bool) int {
		if d.disabled || !d.IsEnable() {
			return 0
		}
		switch wParam {
		case xcc.VK_Enter:
			d.commitEdit()
			*pbHandled = true
		case xcc.VK_Down:
			if d.panel == nil || !d.panel.IsOpen() {
				d.Open()
			}
			*pbHandled = true
		}
		return 0
	})
	e.AddEvent_LButtonDown(func(hEle int, nFlags int, pPt *xc.POINT, pbHandled *bool) int {
		xui.NotePointerPress()
		return 0
	})
	e.AddEvent_SetFocus(func(hEle int, pbHandled *bool) int {
		d.handleFocus()
		return 0
	})
	e.AddEvent_KillFocus(func(hEle int, pbHandled *bool) int {
		d.commitEdit()
		d.handleBlur()
		return 0
	})
	e.AddEvent_Edit_Changed(func(hEle int, pbHandled *bool) int {
		d.liveParse()
		d.Redraw(false)
		return 0
	})
	xui.OnThemeChangeFor(e.Handle, func(t *xui.Theme) {
		if d.edit != nil && xc.XC_IsHXCGUI(d.edit.Handle, xcc.XC_ELE) {
			d.applyEditTheme(t)
		}
	})
	d.syncEditText()
	d.syncEditRect()
}

// handleFocus / handleBlur 统一焦点回调: 重绘焦点态并各触发一次 OnFocus / OnBlur
// (禁用态不触发; 可输入形态由原生 Edit 的焦点事件转入).
func (d *DatePicker) handleFocus() {
	if d == nil || d.disabled || !d.IsEnable() {
		return
	}
	d.Redraw(false)
	if d.onFocus != nil {
		d.onFocus()
	}
}

func (d *DatePicker) handleBlur() {
	if d == nil {
		return
	}
	d.Redraw(false)
	if d.disabled || !d.IsEnable() {
		return
	}
	if d.onBlur != nil {
		d.onBlur()
	}
}

// syncEditRect 让原生 Edit 始终占满"清除钮 + 图标区之前"的宽度。构造时的宽度只是初始值,
// 元素被布局拉伸(Fill / Weight)后必须跟着改, 否则右侧一大段点不进输入区。
func (d *DatePicker) syncEditRect() {
	if d.edit == nil || d.Element == nil {
		return
	}
	w := d.GetWidth() - datePickerIconArea
	if d.clear {
		w -= datePickerClearArea
	}
	h := d.GetHeight()
	if w < 0 {
		w = 0
	}
	d.edit.SetWidth(w)
	d.edit.SetHeight(h)
}

// applyEditTheme 把字体/字色/占位符色同步给原生 Edit(它不继承窗口字体, 见 DESIGN 3.2)。
func (d *DatePicker) applyEditTheme(t *xui.Theme) {
	if d.edit == nil {
		return
	}
	if f := xui.FontHandle(t.FontDefault); f != 0 {
		d.edit.SetFont(f)
	}
	c := uint32(t.Foreground)
	if d.editTextColor != c {
		d.editTextColor = c
		d.edit.SetTextColor(c)
	}
	d.edit.SetDefaultText(d.placeholder)
	d.edit.SetDefaultTextColor(uint32(t.MutedForeground))
	d.edit.SetCaretColor(uint32(t.Primary))
}

// iconHit 判断 x 是否落在可输入形态右侧的日历图标区。
func (d *DatePicker) iconHit(x int32) bool {
	if d.Element == nil {
		return false
	}
	return x >= d.GetWidth()-datePickerIconArea
}

// iconButtonRect 返回可输入形态右侧日历图标钮的矩形(视觉与命中共用).
func (d *DatePicker) iconButtonRect() xc.RECT {
	w, h := d.GetWidth(), d.GetHeight()
	sz := datePickerButtonSize(h)
	right := w - datePickerBtnEdge
	top := (h - sz) / 2
	return xc.RECT{Left: right - sz, Top: top, Right: right, Bottom: top + sz}
}

// clearButtonRect 返回清除钮的矩形(普通形态在右侧, 可输入形态在日历图标钮左侧).
func (d *DatePicker) clearButtonRect() xc.RECT {
	if d.editable {
		ib := d.iconButtonRect()
		sz := ib.Right - ib.Left
		right := ib.Left - datePickerBtnGap
		return xc.RECT{Left: right - sz, Top: ib.Top, Right: right, Bottom: ib.Bottom}
	}
	w, h := d.GetWidth(), d.GetHeight()
	sz := datePickerButtonSize(h)
	right := w - datePickerBtnEdge
	top := (h - sz) / 2
	return xc.RECT{Left: right - sz, Top: top, Right: right, Bottom: top + sz}
}

// inClearRect 判断坐标是否落在清除钮矩形内。
func (d *DatePicker) inClearRect(x, y int32) bool {
	return calInRect(d.clearButtonRect(), x, y)
}

// hasValue 报告当前是否有值(范围模式只看起点).
func (d *DatePicker) hasValue() bool {
	if d.rangeMode {
		return !d.rangeFrom.IsZero() || !d.rangeTo.IsZero()
	}
	return !d.value.IsZero()
}

// onTriggerKeyDown 处理普通触发区的键盘开层: Enter / Space / ↓ 打开弹层
// (对应 Button 的键盘激活; 焦点来自键盘时显示 focus-visible 环).
func (d *DatePicker) onTriggerKeyDown(hEle int, wParam, lParam uintptr, pbHandled *bool) int {
	if d.disabled || !d.IsEnable() {
		return 0
	}
	switch wParam {
	case xcc.VK_Enter, xcc.VK_Space, xcc.VK_Down:
		if d.panel != nil && (d.panel.IsOpen() || d.panel.RecentlyClosed()) {
			return 0
		}
		xui.NoteKeyboard()
		d.Open()
		*pbHandled = true
	}
	return 0
}

// onLButtonUp 处理触发区点击: 清除钮优先(不展开弹层), 可输入形态只有右侧图标钮开层,
// 普通形态点任意处开层.
func (d *DatePicker) onLButtonUp(hEle int, nFlags int, pPt *xc.POINT, pbHandled *bool) int {
	if !d.IsEnable() {
		return 0
	}
	// 单端清除钮优先于整范围清除钮: 只清对应的一端, 不展开弹层
	if seg := d.segClearAt(pPt.X, pPt.Y); seg >= 0 {
		d.clearRangeEnd(seg)
		return 0
	}
	if d.clear && d.hasValue() && d.inClearRect(pPt.X, pPt.Y) {
		d.clearByUser()
		return 0
	}
	// 可输入形态: 文字区归原生 Edit, 只有右侧日历图标打开弹层
	if d.editable && !d.iconHit(pPt.X) {
		return 0
	}
	xui.NotePointerPress()
	// 弹层开着时点触发区: 弹层先因失焦关闭(更新了 lastClose), 这里不再重开 ——
	// 否则会出现"点两次才关掉"。
	if d.panel != nil && (d.panel.IsOpen() || d.panel.RecentlyClosed()) {
		return 0
	}
	d.Open()
	return 0
}

// onMouseMove 跟踪可输入形态的图标钮与清除钮悬停态。
func (d *DatePicker) onMouseMove(hEle int, nFlags int, pPt *xc.POINT, pbHandled *bool) int {
	changed := false
	if !d.hover {
		d.hover = true
		changed = true
	}
	if d.editable {
		hit := d.iconHit(pPt.X)
		if hit != d.hoverIcon {
			d.hoverIcon = hit
			changed = true
		}
	}
	chit := d.clear && d.hasValue() && d.inClearRect(pPt.X, pPt.Y)
	if chit != d.hoverClear {
		d.hoverClear = chit
		changed = true
	}
	seg := d.segClearAt(pPt.X, pPt.Y)
	if seg != d.hoverSegClear {
		d.hoverSegClear = seg
		changed = true
	}
	if changed {
		d.Redraw(false)
	}
	return 0
}

func (d *DatePicker) onMouseLeave(hEle int, hEleStay int, pbHandled *bool) int {
	d.hover = false
	d.hoverIcon, d.hoverClear = false, false
	d.hoverSegClear = -1
	d.Redraw(false) // 离开后撤掉悬停底色 / 清除钮
	return 0
}

// clearValueState 清空值与可选中的弹层状态, 不发回调(程序化路径共用).
func (d *DatePicker) clearValueState() {
	d.value = time.Time{}
	d.rangeFrom, d.rangeTo = time.Time{}, time.Time{}
	if d.cal != nil {
		if d.rangeMode {
			d.cal.SetRange(time.Time{}, time.Time{})
		} else {
			d.cal.SetSelected(time.Time{})
		}
	}
	d.syncEditText()
	d.Redraw(false)
}

// clearByUser 是用户点清除钮的动作: 清空但不展开面板, 焦点留在触发区(或可输入形态的 Edit),
// OnChange(零值) 与 OnClear 各触发一次.
func (d *DatePicker) clearByUser() {
	if !d.hasValue() {
		return
	}
	hadPanel := d.panel != nil && d.panel.IsOpen()
	d.clearValueState()
	if hadPanel {
		d.panel.Hide()
	}
	xui.NotePointerPress()
	if d.editable && d.edit != nil {
		xui.FocusElement(d.edit.Handle)
	} else {
		xui.FocusElement(d.Handle)
	}
	if d.onChange != nil {
		d.onChange(time.Time{})
	}
	if d.rangeMode && d.onRange != nil {
		d.onRange(time.Time{}, time.Time{})
	}
	if d.onClear != nil {
		d.onClear()
	}
}

// syncEditText 把当前值同步到可输入形态的文字区。
func (d *DatePicker) syncEditText() {
	if d.edit == nil {
		return
	}
	d.edit.SetText(d.Text())
}

// liveParse 在输入过程中同步已能解析的日期(对齐上游 DatePickerInput /
// NaturalLanguage 示例的 onChange: 文字一构成合法日期就更新选中值)。
// 解析失败保持原值; 只改选中值与月历, 不回写输入框, 否则会打断正在输入的文字。
func (d *DatePicker) liveParse() {
	if d.edit == nil {
		return
	}
	t, ok := d.parseText(d.edit.GetText())
	if !ok || calSameUnit(t, d.value, d.kind) {
		return
	}
	d.value = t
	if d.cal != nil {
		d.cal.SetSelected(t)
	}
	if d.onChange != nil {
		d.onChange(t)
	}
}

// commitEdit 解析输入框文字并回写; 解析失败时恢复成当前值(对应 preserveInvalidOnBlur=false)。
func (d *DatePicker) commitEdit() {
	if d.edit == nil {
		return
	}
	s := strings.TrimSpace(d.edit.GetText())
	if s == "" {
		if !d.value.IsZero() {
			d.SetValue(time.Time{})
			if d.onChange != nil {
				d.onChange(time.Time{})
			}
		}
		d.syncEditText()
		return
	}
	t, ok := d.parseText(s)
	if !ok {
		d.syncEditText()
		return
	}
	if calSameUnit(t, d.value, d.kind) {
		d.syncEditText()
		return
	}
	d.SetValue(t)
	d.syncEditText()
	if d.onChange != nil {
		d.onChange(d.value)
	}
}

var (
	dateAfterDaysRe  = regexp.MustCompile(`^(\d+)\s*天(?:以)?后$`)
	dateAfterWeeksRe = regexp.MustCompile(`^(\d+)\s*(?:周|个星期)(?:以)?后$`)
	dateWeekRe       = regexp.MustCompile(`^(\d{4})\s*年\s*第\s*(\d{1,2})\s*周$`)
	dateWeekISORe    = regexp.MustCompile(`^(\d{4})\s*-?\s*[Ww](\d{1,2})$`)
	dateMonthRe      = regexp.MustCompile(`^(\d{4})\s*年\s*(\d{1,2})\s*月$`)
	dateMonthISORe   = regexp.MustCompile(`^(\d{4})\s*[-/.]\s*(\d{1,2})$`)
	dateQuarterRe    = regexp.MustCompile(`^(\d{4})\s*年\s*第\s*([1-4])\s*季度$`)
	dateQuarterISORe = regexp.MustCompile(`^(\d{4})\s*-?\s*[Qq]([1-4])$`)
	dateYearRe       = regexp.MustCompile(`^(\d{4})\s*年$`)
	dateYearISORe    = regexp.MustCompile(`^\d{4}$`)
)

// dateInputLayouts 是可输入形态接受的具体日期格式。
var dateInputLayouts = []string{
	"2006年1月2日", "2006年01月02日",
	"2006-1-2", "2006-01-02",
	"2006/1/2", "2006/01/02",
	"2006.1.2", "2006.01.02",
}

// ParseDateText 解析日期输入: 具体日期(2026-10-22 / 2026年10月22日 / 2026/10/22 等)
// 与常用相对日期(今天/明天/后天/大后天、N天后、N周后)。解析结果按本地时区归一。
func ParseDateText(s string) (time.Time, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Time{}, false
	}
	now := calDay(time.Now())
	switch strings.ToLower(s) {
	case "今天", "今日", "today":
		return now, true
	case "明天", "明日", "tomorrow":
		return now.AddDate(0, 0, 1), true
	case "后天":
		return now.AddDate(0, 0, 2), true
	case "大后天":
		return now.AddDate(0, 0, 3), true
	}
	if m := dateAfterDaysRe.FindStringSubmatch(s); m != nil {
		if n, err := strconv.Atoi(m[1]); err == nil {
			return now.AddDate(0, 0, n), true
		}
	}
	if m := dateAfterWeeksRe.FindStringSubmatch(s); m != nil {
		if n, err := strconv.Atoi(m[1]); err == nil {
			return now.AddDate(0, 0, n*7), true
		}
	}
	for _, layout := range dateInputLayouts {
		if t, err := time.ParseInLocation(layout, s, time.Local); err == nil {
			return calDay(t), true
		}
	}
	return time.Time{}, false
}

// calISOWeekStart 返回 ISO 某年某周的周一(周一为一周起点); 越界周返回 false。
func calISOWeekStart(year, week int) (time.Time, bool) {
	if week < 1 || week > 53 {
		return time.Time{}, false
	}
	jan4 := time.Date(year, time.January, 4, 0, 0, 0, 0, time.Local)
	off := (int(jan4.Weekday()) + 6) % 7 // 周一 = 0
	monday := jan4.AddDate(0, 0, -off)
	d := monday.AddDate(0, 0, (week-1)*7)
	iy, iw := d.ISOWeek()
	if iy != year || iw != week {
		return time.Time{}, false
	}
	return d, true
}

// parseText 按当前粒度与自定义格式解析可输入形态的文字。
func (d *DatePicker) parseText(s string) (time.Time, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Time{}, false
	}
	// 自定义 Go 布局优先(第一个同时用于显示, 其余也参与解析)
	for _, layout := range d.formats {
		if t, err := time.ParseInLocation(layout, s, time.Local); err == nil {
			return calCanonical(t, d.kind), true
		}
	}
	switch d.kind {
	case DatePickerWeek:
		if m := dateWeekRe.FindStringSubmatch(s); m != nil {
			y, _ := strconv.Atoi(m[1])
			w, _ := strconv.Atoi(m[2])
			if t, ok := calISOWeekStart(y, w); ok {
				return t, true
			}
			return time.Time{}, false
		}
		if m := dateWeekISORe.FindStringSubmatch(s); m != nil {
			y, _ := strconv.Atoi(m[1])
			w, _ := strconv.Atoi(m[2])
			if t, ok := calISOWeekStart(y, w); ok {
				return t, true
			}
			return time.Time{}, false
		}
	case DatePickerMonth:
		if m := dateMonthRe.FindStringSubmatch(s); m != nil {
			y, _ := strconv.Atoi(m[1])
			mo, _ := strconv.Atoi(m[2])
			if mo >= 1 && mo <= 12 {
				return time.Date(y, time.Month(mo), 1, 0, 0, 0, 0, time.Local), true
			}
			return time.Time{}, false
		}
		if m := dateMonthISORe.FindStringSubmatch(s); m != nil {
			y, _ := strconv.Atoi(m[1])
			mo, _ := strconv.Atoi(m[2])
			if mo >= 1 && mo <= 12 {
				return time.Date(y, time.Month(mo), 1, 0, 0, 0, 0, time.Local), true
			}
			return time.Time{}, false
		}
	case DatePickerQuarter:
		if m := dateQuarterRe.FindStringSubmatch(s); m != nil {
			y, _ := strconv.Atoi(m[1])
			q, _ := strconv.Atoi(m[2])
			return time.Date(y, time.Month((q-1)*3+1), 1, 0, 0, 0, 0, time.Local), true
		}
		if m := dateQuarterISORe.FindStringSubmatch(s); m != nil {
			y, _ := strconv.Atoi(m[1])
			q, _ := strconv.Atoi(m[2])
			return time.Date(y, time.Month((q-1)*3+1), 1, 0, 0, 0, 0, time.Local), true
		}
	case DatePickerYear:
		if m := dateYearRe.FindStringSubmatch(s); m != nil {
			y, _ := strconv.Atoi(m[1])
			return time.Date(y, time.January, 1, 0, 0, 0, 0, time.Local), true
		}
		if dateYearISORe.MatchString(s) {
			y, _ := strconv.Atoi(s)
			return time.Date(y, time.January, 1, 0, 0, 0, 0, time.Local), true
		}
	}
	// 相对日期(今天/明天/N天后…)与标准日期文字: 解析后归一到当前粒度
	if t, ok := ParseDateText(s); ok {
		return calCanonical(t, d.kind), true
	}
	return time.Time{}, false
}

// formatValue 返回单个日期按当前格式 / 粒度默认中文格式的显示文本。
func (d *DatePicker) formatValue(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	if d.formatFn != nil {
		return d.formatFn(t)
	}
	if len(d.formats) > 0 {
		return t.Format(d.formats[0])
	}
	switch d.kind {
	case DatePickerWeek:
		y, w := t.ISOWeek()
		return fmt.Sprintf("%d年第%d周", y, w)
	case DatePickerMonth:
		return fmt.Sprintf("%d年%d月", t.Year(), int(t.Month()))
	case DatePickerQuarter:
		return fmt.Sprintf("%d年第%d季度", t.Year(), (int(t.Month())-1)/3+1)
	case DatePickerYear:
		return fmt.Sprintf("%d年", t.Year())
	default:
		return t.Format("2006年1月2日")
	}
}

// Value 返回当前值, 未选择时为零值。范围模式返回起点(终点用 Range)。
func (d *DatePicker) Value() time.Time { return d.value }

// Range 返回当前范围(单选模式时 to 为零值)。
func (d *DatePicker) Range() (from, to time.Time) { return d.rangeFrom, d.rangeTo }

// RangeMode 报告是否处于范围选择模式。
func (d *DatePicker) RangeMode() bool { return d.rangeMode }

// sepText 返回范围起止之间的分隔文本(默认 " - ").
func (d *DatePicker) sepText() string {
	if d.separatorSet || d.separator != "" {
		return d.separator
	}
	return " - "
}

// formatRange 把起止日期拼成范围显示文本.
func (d *DatePicker) formatRange(from, to time.Time) string {
	return d.formatValue(from) + d.sepText() + d.formatValue(to)
}

// Text 返回触发区显示的日期文本(未选择时为空串); 格式可按 WithDatePickerFormat /
// WithDatePickerFormatFunc 与粒度定制, 范围两段用 separator 连接; 空端开区间只显示
// 已填的一端. 悬停预览不改变这里(预览只影响绘制).
func (d *DatePicker) Text() string {
	if d.rangeMode {
		if d.rangeFrom.IsZero() && d.rangeTo.IsZero() {
			return ""
		}
		if d.rangeFrom.IsZero() {
			return d.formatValue(d.rangeTo)
		}
		if d.rangeTo.IsZero() {
			return d.formatValue(d.rangeFrom)
		}
		return d.formatRange(d.rangeFrom, d.rangeTo)
	}
	return d.formatValue(d.value)
}

// FieldValue 实现 FieldValueProvider: 返回触发区日期文本, 未选择为空串。
func (d *DatePicker) FieldValue() string {
	if d == nil {
		return ""
	}
	return d.Text()
}

// SetValue 设置日期, 传零值 = 清空选择。范围模式下会把起点设为该日期并清空终点。
func (d *DatePicker) SetValue(t time.Time) *DatePicker {
	if !t.IsZero() {
		t = calCanonical(t, d.kind)
	}
	d.value = t
	if d.rangeMode {
		d.rangeFrom, d.rangeTo = t, time.Time{}
	}
	if d.cal != nil {
		if d.rangeMode {
			d.cal.SetRange(t, time.Time{})
		} else {
			d.cal.SetSelected(t)
		}
	}
	d.syncEditText()
	d.Redraw(false)
	return d
}

// SetRange 设置范围(同时切到范围模式; 传零值 = 清除)。to 早于 from 时自动交换。
func (d *DatePicker) SetRange(from, to time.Time) *DatePicker {
	d.rangeMode = true
	if !from.IsZero() {
		from = calCanonical(from, d.kind)
	}
	if !to.IsZero() {
		to = calCanonical(to, d.kind)
	}
	d.rangeFrom, d.rangeTo = calNormalizeRange(from, to)
	d.value = d.rangeFrom
	if d.cal != nil {
		d.cal.SetRange(d.rangeFrom, d.rangeTo)
	}
	d.Redraw(false)
	return d
}

// Clear 程序化清空选择并触发 OnClear(不触发 OnChange, 与 TimePicker 一致)。
func (d *DatePicker) Clear() *DatePicker {
	if d == nil {
		return nil
	}
	d.clearValueState()
	if d.onClear != nil {
		d.onClear()
	}
	return d
}

// OnChange 注册选择变化回调。
func (d *DatePicker) OnChange(fn func(time.Time)) *DatePicker {
	d.onChange = fn
	return d
}

// OnRangeChange 注册范围变化回调。
func (d *DatePicker) OnRangeChange(fn func(from, to time.Time)) *DatePicker {
	d.onRange = fn
	return d
}

// OnCalendarChange 注册范围端点变化回调(对应 antd onCalendarChange): 面板点选 /
// 键盘选中 / 清除单端时触发, from/to 为当前范围(单端可能为零值), end 为本次改动的
// 端别(0 = 起点, 1 = 终点); 预设 / 今天页脚一次给出完整区间与程序化 SetRange 不触发.
func (d *DatePicker) OnCalendarChange(fn func(from, to time.Time, end int)) *DatePicker {
	d.onCalendar = fn
	return d
}

// OnOpenChange 注册弹层开/关回调。
func (d *DatePicker) OnOpenChange(fn func(open bool)) *DatePicker {
	d.onOpen = fn
	return d
}

// OnClear 注册清空回调(点击清除钮或调用 Clear 时触发).
func (d *DatePicker) OnClear(fn func()) *DatePicker {
	d.onClear = fn
	return d
}

// OnFocus 注册聚焦回调(禁用时不触发).
func (d *DatePicker) OnFocus(fn func()) *DatePicker {
	d.onFocus = fn
	return d
}

// OnBlur 注册失焦回调(禁用时不触发).
func (d *DatePicker) OnBlur(fn func()) *DatePicker {
	d.onBlur = fn
	return d
}

// OnPanelChange 注册面板切换回调: 用户翻页 / 下拉换年月 / 换页时传入当前页锚点与粒度
// (程序化 SetValue / SetViewDate / SetPickerValue 不触发).
func (d *DatePicker) OnPanelChange(fn func(month time.Time, t DatePickerType)) *DatePicker {
	d.onPanelChange = fn
	return d
}

// PickerValue 返回当前面板日期(面板已创建时取实际可见页锚点, 否则按受控值 / 默认面板
// 日期 / 已选值 / 今天的顺序推算).
func (d *DatePicker) PickerValue() time.Time {
	if d == nil {
		return time.Time{}
	}
	if d.cal != nil {
		return d.cal.ViewDate()
	}
	if !d.pickerValue.IsZero() {
		return calPageAnchor(d.pickerValue, d.kind)
	}
	if !d.defaultMonth.IsZero() {
		return calPageAnchor(d.defaultMonth, d.kind)
	}
	if d.rangeMode && !d.rangeFrom.IsZero() {
		return calPageAnchor(d.rangeFrom, d.kind)
	}
	if !d.value.IsZero() {
		return calPageAnchor(d.value, d.kind)
	}
	return time.Time{}
}

// SetPickerValue 程序化设置面板日期(对应 antd pickerValue): 仅影响面板显示页,
// 不改选中值、不触发 OnPanelChange; 传零值取消该覆盖, 之后打开按已选值 / 今天定位.
func (d *DatePicker) SetPickerValue(t time.Time) *DatePicker {
	if d == nil {
		return nil
	}
	if t.IsZero() {
		d.pickerValue = time.Time{}
		return d
	}
	d.pickerValue = calDay(t)
	if d.cal != nil {
		d.cal.SetViewDate(d.pickerValue)
	}
	return d
}

// SetInvalid 设置/清除校验失败态。
func (d *DatePicker) SetInvalid(v bool) *DatePicker {
	if d.invalid == v {
		return d
	}
	d.invalid = v
	d.Redraw(false)
	return d
}

// SetDisabled 禁用/启用整个日期框(开着时一并关闭弹层); 禁用后不可点、不可聚焦.
func (d *DatePicker) SetDisabled(v bool) *DatePicker {
	if d == nil {
		return nil
	}
	d.disabled = v
	if d.Element != nil {
		d.Enable(!v)
		if !d.editable {
			d.EnableFocus(!v)
			d.EnableSwitchFocus(!v)
		}
	}
	if d.edit != nil {
		d.editEnabled = !v
		d.edit.Enable(!v)
		d.edit.EnableFocus(!v)
		d.edit.EnableSwitchFocus(!v)
	}
	if v && d.panel != nil && d.panel.IsOpen() {
		d.panel.Hide()
	}
	d.Redraw(false)
	return d
}

// Disabled 报告是否处于禁用态。
func (d *DatePicker) Disabled() bool { return d != nil && d.disabled }

// Focus 把键盘焦点移到触发区(可输入形态移到原生 Edit); 禁用时不动作.
func (d *DatePicker) Focus() *DatePicker {
	if d == nil || d.disabled || d.Element == nil || !d.IsEnable() {
		return d
	}
	if d.editable && d.edit != nil {
		xui.FocusElement(d.edit.Handle)
	} else {
		xui.FocusElement(d.Handle)
	}
	return d
}

// Blur 移除焦点(只在焦点位于本控件时归还宿主窗口).
func (d *DatePicker) Blur() *DatePicker {
	if d == nil || d.Element == nil {
		return d
	}
	hWin := xui.HostWindowOf(d.Handle)
	if hWin == 0 {
		return d
	}
	cur := xc.XWnd_GetFocusEle(hWin)
	if cur == d.Handle || (d.edit != nil && cur == d.edit.Handle) {
		xc.XWnd_SetFocusEle(hWin, 0)
	}
	return d
}

// focusTrigger 把焦点还给触发区(可输入形态交给 Edit), ESC 关闭弹层后调用.
func (d *DatePicker) focusTrigger() {
	if d == nil || d.disabled || !d.IsEnable() {
		return
	}
	if d.editable && d.edit != nil {
		xui.FocusElement(d.edit.Handle)
		return
	}
	xui.FocusElement(d.Handle)
}

// SetFieldState 实现 FieldControl: 由 Field 级联校验失败/禁用态。
func (d *DatePicker) SetFieldState(invalid, disabled bool) {
	d.SetInvalid(invalid)
	d.SetDisabled(disabled)
}

// FieldDisabled 实现 FieldControl。
func (d *DatePicker) FieldDisabled() bool { return d == nil || d.disabled || !d.IsEnable() }

// Open 以编程方式打开弹层(效果同点击触发区)。
func (d *DatePicker) Open() *DatePicker {
	if d == nil || d.disabled || !d.IsEnable() {
		return d
	}
	if d.panel == nil && !d.ensurePopup() {
		return d
	}
	if d.panel.IsOpen() {
		return d
	}
	d.clearPreview()
	if d.cal != nil {
		if d.rangeMode {
			d.cal.SetRange(d.rangeFrom, d.rangeTo)
		} else if !d.value.IsZero() {
			d.cal.SetSelected(d.value) // 顺带把显示页切到已选日期
		}
		if !d.pickerValue.IsZero() {
			d.cal.SetViewDate(d.pickerValue)
		} else if !d.defaultMonth.IsZero() {
			d.cal.SetViewDate(d.defaultMonth)
		}
	}
	d.showPanel()
	// 弹层打开后把键盘焦点交给内嵌月历: 方向键 / PageUp/Down / Enter 立即能用
	// (原先焦点元素为空, 日历窗口级键盘回调会直接跳过)
	if d.cal != nil {
		focusElement(d.cal.Handle)
	}
	d.Redraw(false)
	if d.onOpen != nil {
		d.onOpen(true)
	}
	return d
}

// showPanel 按当前形态 / 显式 placement 显示弹层。
func (d *DatePicker) showPanel() {
	if d.panel == nil {
		return
	}
	if d.sideSet || d.alignSet {
		side := d.side
		align := d.align
		if !d.sideSet {
			side = PopoverSideBottom
		}
		if !d.alignSet {
			if d.editable {
				align = PopoverAlignEnd
			} else {
				align = PopoverAlignStart
			}
		}
		gap := datePickerGap
		if d.editable {
			gap = datePickerInputGap
		}
		d.panel.ShowSide(d.Handle, side, align, gap)
		return
	}
	if d.editable {
		d.panel.ShowAligned(d.Handle, datePickerInputGap, PopoverAlignEnd, datePickerInputAlignOffset)
	} else {
		d.panel.Show(d.Handle, datePickerGap)
	}
}

// Close 关闭弹层。
func (d *DatePicker) Close() *DatePicker {
	if d.panel != nil {
		d.panel.Hide()
	}
	d.Redraw(false)
	return d
}

// IsOpen 报告弹层是否处于打开状态。
func (d *DatePicker) IsOpen() bool { return d.panel != nil && d.panel.IsOpen() }

// footerItems 返回弹层页脚的全部项(页脚项在前, 预设按钮在后), 供弹层高度计算与
// Calendar 的页脚列表保持同序。
func (d *DatePicker) footerItems() []CalendarFooterItem {
	if len(d.footer) == 0 && len(d.presets) == 0 {
		return nil
	}
	items := make([]CalendarFooterItem, 0, len(d.footer)+len(d.presets))
	items = append(items, d.footer...)
	for _, p := range d.presets {
		items = append(items, CalendarFooterItem{Text: p.Label, OnClick: func() {}})
	}
	return items
}

// ensurePopup 懒创建弹层与月历(日/周范围模式两个并排月份, 月/季/年单网格面板)。
func (d *DatePicker) ensurePopup() bool {
	if d.panel != nil {
		return true
	}
	months := 1
	weekNums := d.showWeekNumbers()
	if d.rangeMode && !calIsGridKind(d.kind) {
		months = 2
	}
	// 弹层尺寸跟着面板走: 格子尺寸(WithDatePickerCellSize)会同时改宽高与字号,
	// 周数列(showWeek / 周粒度)多占一列, 页脚项换行后的高度也要算进来.
	cw := calDefaultWidth(months, weekNums, d.cellPx)
	ch := calBaseHeight(calMetricsFor(cw, months, weekNums, d.cellPx))
	if items := d.footerItems(); len(items) > 0 {
		ch += calLayoutFooter(cw, months, weekNums, d.cellPx, items).totalH
	}
	panel := newPopoverPanel(cw, ch, d.Handle)
	if panel == nil {
		return false
	}
	panel.OnHide = func() {
		d.clearPreview()
		d.Redraw(false)
		if d.onOpen != nil {
			d.onOpen(false)
		}
	}
	panel.OnEsc = func() {
		d.focusTrigger()
	}
	opts := []CalendarOption{
		WithCalendarFlat(), WithCalendarMonths(months), WithCalendarType(d.kind),
		WithCalendarWeekNumbers(weekNums),
	}
	if d.todaySet {
		opts = append(opts, WithCalendarTodayHighlight(!d.hideToday))
	}
	if d.cellPx > 0 {
		opts = append(opts, WithCalendarCellSize(d.cellPx))
	}
	if d.preview && !d.editable {
		opts = append(opts, WithCalendarOnPreview(d.setPreview))
	}
	if d.rangeMode {
		opts = append(opts,
			WithCalendarRange(),
			WithCalendarSelectedRange(d.rangeFrom, d.rangeTo),
			WithCalendarOnRangeSelect(func(from, to time.Time) {
				d.rangeFrom, d.rangeTo = from, to
				d.value = from
				d.Redraw(false)
				if d.onRange != nil {
					d.onRange(from, to)
				}
				if d.rangeDone(from, to) {
					panel.Hide()
				}
			}))
	} else {
		opts = append(opts,
			WithCalendarSelected(d.value),
			WithCalendarOnSelect(func(v time.Time) {
				d.value = calCanonical(v, d.kind)
				d.syncEditText()
				d.Redraw(false)
				panel.Hide()
				if d.onChange != nil {
					d.onChange(d.value)
				}
			}))
	}
	if d.yearFrom != 0 || d.yearTo != 0 {
		opts = append(opts, WithCalendarYearRange(d.yearFrom, d.yearTo))
	}
	if d.disabledDate != nil {
		opts = append(opts, WithCalendarDisabled(d.disabledDate))
	}
	if !d.minDate.IsZero() {
		opts = append(opts, WithCalendarMinDate(d.minDate))
	}
	if !d.maxDate.IsZero() {
		opts = append(opts, WithCalendarMaxDate(d.maxDate))
	}
	if len(d.footer) > 0 {
		opts = append(opts, WithCalendarFooter(d.footer...))
	}
	if len(d.presets) > 0 {
		opts = append(opts, WithCalendarPresets(d.presets...))
	}
	cal := NewCalendar(0, 0, cw, ch, panel.Content(), opts...)
	if cal == nil {
		panel.Destroy()
		return false
	}
	cal.OnViewChange(func(view time.Time) {
		if d.onPanelChange != nil {
			d.onPanelChange(view, d.kind)
		}
	})
	if d.rangeMode {
		// 端点锁定与"改动了哪一端"的通知直接挂在月历实例上(同包内部字段)
		cal.lockFrom, cal.lockTo = d.rangeLock[0], d.rangeLock[1]
		cal.onRangeEdit = func(from, to time.Time, end int) {
			if d.onCalendar != nil {
				d.onCalendar(from, to, end)
			}
		}
	}
	d.panel, d.cal = panel, cal
	return true
}

// showWeekNumbers 报告弹层月历是否显示 ISO 周数列: 显式设置优先, 否则周粒度显示.
func (d *DatePicker) showWeekNumbers() bool {
	if d.showWeekSet {
		return d.showWeek
	}
	return d.kind == DatePickerWeek
}

// rangeDone 判定本次面板点选后范围是否算完成(可以关闭弹层):
// 只改起点(终点锁定)时看起点; 其余看终点(起点锁定且为空时由终点收尾).
func (d *DatePicker) rangeDone(from, to time.Time) bool {
	if d.rangeLock[0] && d.rangeLock[1] {
		return true
	}
	if d.rangeLock[1] {
		return !from.IsZero()
	}
	return !to.IsZero()
}

// rangeEndpointActive 报告范围模式是否启用了空端 / 端点锁定(触发区改成分段绘制).
func (d *DatePicker) rangeEndpointActive() bool {
	return d.rangeMode && (d.rangeEmpty[0] || d.rangeEmpty[1] || d.rangeLock[0] || d.rangeLock[1])
}

// datePickerSegLayout 是触发区分段绘制的几何(元素客户区坐标): 绘制与命中共用同一套计算.
type datePickerSegLayout struct {
	fromText, toText   string
	fromSet, toSet     bool
	fromMuted, toMuted bool
	sepText            string
	fromRect, sepRect  xc.RECT
	toRect             xc.RECT
	clearRect          [2]xc.RECT
	hasClear           [2]bool
}

// segLayout 计算 "起点 分隔符 终点" 各段与单端清除钮的矩形; 未启用或两端都空时返回零值.
// 空端显示淡色占位词(开始日期 / 结束日期); 允许留空的已填端在文字后预留 16px 清除钮位.
func (d *DatePicker) segLayout() (lay datePickerSegLayout) {
	if d.Element == nil || !d.rangeEndpointActive() {
		return lay
	}
	fromSet, toSet := !d.rangeFrom.IsZero(), !d.rangeTo.IsZero()
	if !fromSet && !toSet {
		return lay
	}
	w, h := d.GetWidth(), d.GetHeight()
	left := int32(32) // 日历图标 10 + 16 + 与文字间距 6
	right := w - 8
	if d.clear {
		right -= datePickerClearArea
	}
	t := xui.Current()
	f := xui.FontHandle(t.FontDefault)
	textW := func(s string) int32 {
		if f != 0 {
			return xui.TextWidth(s, f)
		}
		return int32(len([]rune(s))) * 13
	}
	lay.fromSet, lay.toSet = fromSet, toSet
	lay.fromMuted, lay.toMuted = true, true
	lay.fromText, lay.toText = "开始日期", "结束日期"
	if fromSet {
		lay.fromText, lay.fromMuted = d.formatValue(d.rangeFrom), false
	}
	if toSet {
		lay.toText, lay.toMuted = d.formatValue(d.rangeTo), false
	}
	lay.sepText = d.sepText()
	clamp := func(rc xc.RECT) xc.RECT {
		if rc.Left > right {
			rc.Left = right
		}
		if rc.Right > right {
			rc.Right = right
		}
		if rc.Right < rc.Left {
			rc.Right = rc.Left
		}
		return rc
	}
	x := left
	fw := textW(lay.fromText)
	lay.fromRect = clamp(xc.RECT{Left: x, Top: 0, Right: x + fw + 2, Bottom: h})
	x += fw
	addSlot := func(idx int) {
		x += datePickerSegClearGap
		top := (h - datePickerSegClearPx) / 2
		lay.clearRect[idx] = xc.RECT{Left: x, Top: top, Right: x + datePickerSegClearPx, Bottom: top + datePickerSegClearPx}
		lay.hasClear[idx] = true
		x += datePickerSegClearPx
	}
	if d.clear && d.rangeEmpty[0] && !d.rangeLock[0] && fromSet {
		addSlot(0)
	}
	x += 4
	sw := textW(lay.sepText)
	lay.sepRect = clamp(xc.RECT{Left: x, Top: 0, Right: x + sw + 2, Bottom: h})
	x += sw + 4
	tw := textW(lay.toText)
	lay.toRect = clamp(xc.RECT{Left: x, Top: 0, Right: x + tw + 2, Bottom: h})
	x += tw
	if d.clear && d.rangeEmpty[1] && !d.rangeLock[1] && toSet {
		addSlot(1)
	}
	return lay
}

// segClearAt 判断坐标是否落在某个单端清除钮上(0 起点 / 1 终点 / -1 无).
func (d *DatePicker) segClearAt(x, y int32) int {
	if !d.rangeEndpointActive() {
		return -1
	}
	lay := d.segLayout()
	for i := 0; i < 2; i++ {
		if lay.hasClear[i] && calInRect(lay.clearRect[i], x, y) {
			return i
		}
	}
	return -1
}

// paintSegClear 画单端清除钮(比主清除钮小一档的幽灵图标钮).
func (d *DatePicker) paintSegClear(p *xui.Painter, t *xui.Theme, hEle int, idx int, rc xc.RECT) {
	key := datePickerHoverSegFromClear
	if idx == 1 {
		key = datePickerHoverSegToClear
	}
	hv := xui.HoverItem(hEle, key, d.hoverSegClear == idx)
	if hv > 0 {
		hover := t.Accent
		if t.IsDark() {
			hover = t.Accent.ScaleAlpha(0.5)
		}
		p.FillRound(&rc, hover.ScaleAlpha(hv), 4)
	}
	col := xui.Fade(t.MutedForeground, t.Foreground, hv)
	const gs = int32(10)
	ir := xc.RECT{
		Left:   rc.Left + (rc.Right-rc.Left-gs)/2,
		Top:    rc.Top + (rc.Bottom-rc.Top-gs)/2,
		Right:  rc.Left + (rc.Right-rc.Left+gs)/2,
		Bottom: rc.Top + (rc.Bottom-rc.Top+gs)/2,
	}
	p.Icon(icons.IconX, &ir, col, 2)
}

// clearRangeEnd 清除范围的单端(end: 0 起点 / 1 终点): 只清该端并回调 OnRangeChange /
// OnCalendarChange; 两端都变空时按整范围清除处理(隐藏弹层, 回调 OnChange(零值) / OnRangeChange /
// OnClear). 不打开弹层.
func (d *DatePicker) clearRangeEnd(end int) {
	if !d.rangeMode || (end != 0 && end != 1) {
		return
	}
	if end == 0 {
		if d.rangeFrom.IsZero() {
			return
		}
		d.rangeFrom = time.Time{}
	} else {
		if d.rangeTo.IsZero() {
			return
		}
		d.rangeTo = time.Time{}
	}
	d.value = d.rangeFrom
	if d.cal != nil {
		d.cal.SetRange(d.rangeFrom, d.rangeTo)
	}
	if d.Element != nil {
		d.Redraw(false)
	}
	bothEmpty := d.rangeFrom.IsZero() && d.rangeTo.IsZero()
	if bothEmpty && d.panel != nil && d.panel.IsOpen() {
		d.panel.Hide()
	}
	if d.Element != nil && !d.disabled && d.IsEnable() {
		xui.NotePointerPress()
		if d.editable && d.edit != nil {
			xui.FocusElement(d.edit.Handle)
		} else {
			xui.FocusElement(d.Handle)
		}
	}
	if bothEmpty {
		if d.onChange != nil {
			d.onChange(time.Time{})
		}
		if d.onRange != nil {
			d.onRange(time.Time{}, time.Time{})
		}
		if d.onClear != nil {
			d.onClear()
		}
		return
	}
	if d.onCalendar != nil {
		d.onCalendar(d.rangeFrom, d.rangeTo, end)
	}
	if d.onRange != nil {
		d.onRange(d.rangeFrom, d.rangeTo)
	}
}

// setPreview 接收月历的悬停预览通知(WithCalendarOnPreview); 只改显示状态并重绘,
// 不写 Value / Edit、不触发回调.
func (d *DatePicker) setPreview(from, to time.Time, ok bool) {
	if !d.preview || d.editable {
		return
	}
	if !ok {
		from, to = time.Time{}, time.Time{}
	}
	active := !from.IsZero() || !to.IsZero()
	if active == d.previewOn && from.Equal(d.previewFrom) && to.Equal(d.previewTo) {
		return
	}
	d.previewOn = active
	d.previewFrom, d.previewTo = from, to
	if !active {
		d.previewFrom, d.previewTo = time.Time{}, time.Time{}
	}
	if d.Element != nil {
		d.Redraw(false)
	}
}

// clearPreview 结束当前悬停预览(关闭弹层 / 打开 / 程序化切换时调用).
func (d *DatePicker) clearPreview() {
	if !d.previewOn {
		return
	}
	d.previewOn = false
	d.previewFrom, d.previewTo = time.Time{}, time.Time{}
}

// previewDisplay 返回预览时触发区应临时显示的文本; 未在预览 / 可输入形态返回空串.
// 单选: 悬停单元日期; 范围: 预设一次给出两端直接显示区间, 日期格按当前范围状态推演
// 点下去会得到的结果(已选起点显示 "起点 - 悬停格" 并按先后归一; 完整区间 / 空范围
// 显示悬停的单个日期); 锁定端约束拒绝的点选不预览.
func (d *DatePicker) previewDisplay() string {
	if !d.previewOn || d.editable {
		return ""
	}
	from, to := d.previewFrom, d.previewTo
	if !d.rangeMode {
		if from.IsZero() {
			return ""
		}
		return d.formatValue(calCanonical(from, d.kind))
	}
	if !from.IsZero() && !to.IsZero() {
		from = calCanonical(from, d.kind)
		to = calCanonical(to, d.kind)
		from, to = calNormalizeRange(from, to)
		return d.formatRange(from, to)
	}
	if from.IsZero() {
		return ""
	}
	d0 := calCanonical(from, d.kind)
	cf, ct, end, ok := calRangeAfterClickEx(d.rangeFrom, d.rangeTo, d0, d.rangeLock[0], d.rangeLock[1])
	if !ok {
		return ""
	}
	if end == calEditTo && !cf.IsZero() {
		return d.formatRange(cf, ct)
	}
	if end == calEditFrom && !ct.IsZero() {
		return d.formatRange(cf, ct)
	}
	return d.formatValue(d0)
}

// paintClearButton 画清除钮: 幽灵图标钮, 悬停底色同 Input 清除钮.
func (d *DatePicker) paintClearButton(p *xui.Painter, t *xui.Theme, hEle int, rc xc.RECT, disabled bool) {
	hv := xui.HoverItem(hEle, datePickerHoverClear, d.hoverClear && !disabled)
	if hv > 0 && !disabled {
		hover := t.Muted
		if t.IsDark() {
			hover = t.Muted.ScaleAlpha(0.5) // dark:hover:bg-muted/50(ghost 按钮)
		}
		p.FillRound(&rc, hover.ScaleAlpha(hv), datePickerBtnRadius)
	}
	col := xui.Fade(t.MutedForeground, t.Foreground, hv)
	const gs = int32(14)
	ir := xc.RECT{
		Left:   rc.Left + (rc.Right-rc.Left-gs)/2,
		Top:    rc.Top + (rc.Bottom-rc.Top-gs)/2,
		Right:  rc.Left + (rc.Right-rc.Left+gs)/2,
		Bottom: rc.Top + (rc.Bottom-rc.Top+gs)/2,
	}
	p.Icon(icons.IconX, &ir, col, 2)
}

func (d *DatePicker) onPaint(hEle int, hDraw int, pbHandled *bool) int {
	p := xui.BeginPaint(hEle, hDraw)
	if p == nil {
		return 0
	}
	*pbHandled = true
	t := xui.Current()
	st := xui.StateOf(hEle)
	st.Hover = st.Hover || d.hover
	if d.edit != nil {
		// 可输入形态的悬停 / 焦点发生在原生 Edit 上, 合并过来驱动壳体的环与清除钮显隐
		es := xui.StateOf(d.edit.Handle)
		st.Focused = st.Focused || es.Focused
		st.Hover = st.Hover || es.Hover
		st.Pressed = st.Pressed || es.Pressed
		st.Disabled = st.Disabled || !d.IsEnable()
	}
	if d.edit != nil {
		enabled := !st.Disabled
		if d.editEnabled != enabled {
			d.editEnabled = enabled
			d.edit.Enable(enabled)
		}
	}
	activeHover := st.Hover || st.Pressed || d.IsOpen() || (d.editable && d.hoverIcon)
	hv := xui.Hover(hEle, activeHover && !st.Disabled)

	// outline 按钮: bg-background + border-input, hover:bg-accent / text-accent-foreground
	bg := xui.Fade(t.Background, t.Accent, hv)
	border := t.Input
	fore := xui.Fade(t.Foreground, t.AccentForeground, hv)
	if st.Disabled {
		bg = t.Input.ScaleAlpha(0.5).ScaleAlpha(0.5)
		border = t.Input.ScaleAlpha(0.5)
		fore = t.Foreground.Mix(t.Background, 0.5)
	}
	radius := t.RadiusLg()
	if d.size == SelectSizeSm {
		// sm 档圆角 min(--radius-md, 10px), 与 Select / Combobox 同口径
		if md := t.RadiusMd(); md < 10 {
			radius = md
		} else {
			radius = 10
		}
	}

	const inset = int32(3)
	switch {
	case d.invalid && !st.Disabled:
		halo, borderColor := t.Destructive.WithAlpha(51), t.Destructive
		if t.IsDark() {
			halo, borderColor = t.Destructive.WithAlpha(102), t.Destructive.WithAlpha(128)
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
	case st.Focused && !st.Disabled && (d.editable || xui.FocusedByKeyboard()):
		// focus-visible: border-ring + ring-3 ring-ring/50
		p.FocusFrame(t.Ring, bg, radius)
	default:
		p.FillRound(&p.Rc, bg, radius)
		p.StrokeRound(&p.Rc, border, radius, 1)
	}

	iconSize := int32(16)
	// 清除钮跟焦点环共用同一套"可见焦点"口径: 可输入形态的 Edit 聚焦即画环;
	// 普通触发区只有键盘聚焦才画. 鼠标点选日期关闭弹层后触发区仍保留系统焦点,
	// 若只看 st.Focused, × 会一直挂到点击其它元素 —— 鼠标来源的焦点不算可见焦点.
	focused := st.Focused && (d.editable || xui.FocusedByKeyboard())
	showClear := d.clear && d.hasValue() && !st.Disabled && (st.Hover || focused || d.IsOpen() || d.hoverClear)
	if d.editable {
		if showClear {
			d.paintClearButton(p, t, hEle, d.clearButtonRect(), st.Disabled)
		}
		// InputGroup 形态: 右侧幽灵图标钮; 几何按环宽内缩并随高度缩(见 datePickerButtonSize)
		btn := d.iconButtonRect()
		ihv := xui.HoverItem(hEle, datePickerHoverIcon, (d.hoverIcon || d.IsOpen()) && !st.Disabled)
		if ihv > 0 {
			p.FillRound(&btn, t.Accent.ScaleAlpha(ihv), datePickerBtnRadius)
		}
		iconColor := xui.Fade(t.MutedForeground, t.AccentForeground, ihv)
		if st.Disabled {
			iconColor = t.MutedForeground.ScaleAlpha(0.5)
		}
		icon := xc.RECT{
			Left:   btn.Left + (btn.Right-btn.Left-iconSize)/2,
			Top:    btn.Top + (btn.Bottom-btn.Top-iconSize)/2,
			Right:  btn.Left + (btn.Right-btn.Left+iconSize)/2,
			Bottom: btn.Top + (btn.Bottom-btn.Top+iconSize)/2,
		}
		p.Icon(icons.IconCalendar, &icon, iconColor, 2)
		return 0
	}

	// 左侧日历图标(size-4)
	icon := xc.RECT{
		Left:   p.Rc.Left + 10,
		Top:    p.Rc.Top + (p.H()-iconSize)/2,
		Right:  p.Rc.Left + 10 + iconSize,
		Bottom: p.Rc.Top + (p.H()+iconSize)/2,
	}
	p.Icon(icons.IconCalendar, &icon, fore, 2)

	textCol := fore
	if f := xui.FontHandle(t.FontDefault); f != 0 {
		p.Draw.SetFont(f)
	}
	right := p.Rc.Right - 8
	if d.clear {
		right -= datePickerClearArea // 预留清除钮区域, 文字不压在 × 下面
	}
	if preview := d.previewDisplay(); preview != "" && !st.Disabled {
		// 悬停预览: 淡色显示候选值, 不写 Value / Edit
		trc := xc.RECT{Left: icon.Right + 6, Top: p.Rc.Top, Right: right, Bottom: p.Rc.Bottom}
		p.Text(preview, &trc, fore.Mix(bg, 0.55), xcc.TextAlignFlag_Left|xcc.TextAlignFlag_Vcenter|xcc.TextFormatFlag_NoWrap)
	} else if lay := d.segLayout(); lay.fromSet || lay.toSet {
		// 范围空端 / 端点锁定: 分段绘制, 空端用淡色占位词, 允许留空的已填端带小 ×
		showSeg := d.clear && !st.Disabled && (st.Hover || focused || d.IsOpen() || d.hoverSegClear >= 0)
		drawSeg := func(s string, rc xc.RECT, muted bool) {
			if s == "" || rc.Right <= rc.Left {
				return
			}
			c2 := textCol
			if muted {
				c2 = t.MutedForeground
			}
			rc.Right += p.Rc.Left
			rc.Left += p.Rc.Left
			rc.Top, rc.Bottom = p.Rc.Top, p.Rc.Bottom
			p.Text(s, &rc, c2, xcc.TextAlignFlag_Left|xcc.TextAlignFlag_Vcenter|xcc.TextFormatFlag_NoWrap)
		}
		drawSeg(lay.fromText, lay.fromRect, lay.fromMuted)
		drawSeg(lay.sepText, lay.sepRect, false)
		drawSeg(lay.toText, lay.toRect, lay.toMuted)
		if showSeg {
			for i := 0; i < 2; i++ {
				if !lay.hasClear[i] {
					continue
				}
				rc := lay.clearRect[i]
				rc.Left += p.Rc.Left
				rc.Right += p.Rc.Left
				rc.Top += p.Rc.Top
				rc.Bottom += p.Rc.Top
				d.paintSegClear(p, t, hEle, i, rc)
			}
		}
	} else {
		text := d.Text()
		col := textCol
		if text == "" {
			text = d.placeholder
			col = t.MutedForeground
		}
		trc := xc.RECT{
			Left:   icon.Right + 6,
			Top:    p.Rc.Top,
			Right:  right,
			Bottom: p.Rc.Bottom,
		}
		p.Text(text, &trc, col, xcc.TextAlignFlag_Left|xcc.TextAlignFlag_Vcenter|xcc.TextFormatFlag_NoWrap)
	}
	if showClear {
		d.paintClearButton(p, t, hEle, d.clearButtonRect(), st.Disabled)
	}
	return 0
}
