package ui

import (
	"strconv"
	"unicode/utf8"

	"github.com/twgh/xcgui/widget"
	"github.com/twgh/xcgui/xc"
	"github.com/twgh/xcgui/xcc"
	"github.com/twgh/xui"
)

// Indicator 的几何常量(逻辑像素), 对应 Ant Design Badge 的默认几何:
// 计数胶囊默认高 20 / 小号 14、单字最小宽 = 高、多字符左右各 8 内距;
// 圆点与状态点直径 6; 计数/圆点外有 1px 背景色环(隔离在图标之上);
// 状态点与右侧文字间距 8(文字 14 号, 行高 20); 状态点槽位 16 给 processing
// 的扩散环留出绘制空间。
const (
	indicatorCountH        int32 = 20
	indicatorCountHSm      int32 = 14
	indicatorPadInline     int32 = 8
	indicatorDotD          int32 = 6
	indicatorRing          int32 = 1
	indicatorStatusGap     int32 = 8
	indicatorStatusRowH    int32 = 20
	indicatorStatusSlotW   int32 = 16
	indicatorStatusTextGap int32 = 3 // 点槽 16: 点右缘在 11, 文字起点 19 → 与点间距 8
	// indicatorMinTarget 是估算包裹绘制带时假设的最小目标边长: 保证 16px 图标上的
	// 两三位数字也不被包裹层裁掉左/下边缘。
	indicatorMinTarget int32 = 16
)

// IndicatorStatus 状态点类型, 对应 Ant Design Badge 的 status。
type IndicatorStatus int

const (
	IndicatorStatusNone       IndicatorStatus = iota // 未设置状态点
	IndicatorStatusSuccess                           // 成功(绿)
	IndicatorStatusProcessing                        // 进行中(蓝, 带扩散环)
	IndicatorStatusDefault                           // 默认(弱化灰)
	IndicatorStatusError                             // 错误(破坏性色)
	IndicatorStatusWarning                           // 警告(琥珀)
)

// IndicatorSize 徽标尺寸档, 对应 Ant Design Badge 的 size(仅影响计数胶囊高度)。
type IndicatorSize int

const (
	IndicatorSizeMedium IndicatorSize = iota // 默认: 高 20
	IndicatorSizeSmall                       // 小号: 高 14
)

// IndicatorOption Indicator 配置项。
type IndicatorOption func(*Indicator)

// WithIndicatorCount 设置计数值(0 默认隐藏, 配 WithIndicatorShowZero 显示)。
func WithIndicatorCount(n int) IndicatorOption {
	return func(b *Indicator) { b.count, b.countSet, b.countText = n, true, "" }
}

// WithIndicatorCountText 用自定义文本代替数字计数(原样显示, 不参与封顶;
// 空串等于未设置; "0" 按 0 处理)。对应 count 传字符串的用法。
func WithIndicatorCountText(s string) IndicatorOption {
	return func(b *Indicator) { b.countText, b.countSet = s, false }
}

// WithIndicatorOverflowCount 设置封顶值(默认 99): count 大于它时显示为 "<n>+"。
func WithIndicatorOverflowCount(n int) IndicatorOption {
	return func(b *Indicator) { b.overflowCount = n }
}

// WithIndicatorShowZero 让 count 为 0 时也显示徽标(默认隐藏)。
func WithIndicatorShowZero() IndicatorOption {
	return func(b *Indicator) { b.showZero = true }
}

// WithIndicatorDot 只显示小圆点不显示数字; 与 count 同时给且 count 非 0 时点优先,
// count 为 0 时仍按 0 隐藏(除配 ShowZero)。
func WithIndicatorDot() IndicatorOption {
	return func(b *Indicator) { b.dot = true }
}

// WithIndicatorStatus 设置状态点类型(独立形态画点 + 可选文字, 包裹形态画在右上角)。
func WithIndicatorStatus(s IndicatorStatus) IndicatorOption {
	return func(b *Indicator) { b.status = s }
}

// WithIndicatorText 设置状态点右侧的文字(对应 text)。
func WithIndicatorText(s string) IndicatorOption {
	return func(b *Indicator) { b.text = s }
}

// WithIndicatorColor 自定义指示器颜色(计数/圆点底色或状态点色; 传 xui.None 恢复默认)。
func WithIndicatorColor(c xui.Color) IndicatorOption {
	return func(b *Indicator) { b.color, b.colorFunc = c, nil }
}

// WithIndicatorColorFunc 用主题函数给指示器上色(切主题实时重算)。
func WithIndicatorColorFunc(fn func(*xui.Theme) xui.Color) IndicatorOption {
	return func(b *Indicator) { b.colorFunc, b.color = fn, xui.None }
}

// WithIndicatorOffset 设置指示器相对默认右上角锚点的偏移(正 dx 向右, 正 dy 向下);
// 只作用于包裹形态, 独立形态没有锚点角, 忽略该值。
func WithIndicatorOffset(dx, dy int32) IndicatorOption {
	return func(b *Indicator) { b.dx, b.dy = dx, dy }
}

// WithIndicatorSize 设置计数徽标尺寸档(默认 IndicatorSizeMedium)。
func WithIndicatorSize(s IndicatorSize) IndicatorOption {
	return func(b *Indicator) { b.size = s }
}

// WithIndicatorTitle 设置原生悬停提示文字(空串 = 不显示)。未设置时计数形态默认
// 用原始计数文本作提示; 要彻底去掉提示用 WithIndicatorNoTitle。
func WithIndicatorTitle(s string) IndicatorOption {
	return func(b *Indicator) { b.title, b.titleSet, b.noTitle = s, true, false }
}

// WithIndicatorNoTitle 关闭原生悬停提示(对应 title={null} / title={false})。
func WithIndicatorNoTitle() IndicatorOption {
	return func(b *Indicator) { b.title, b.titleSet, b.noTitle = "", false, true }
}

// IndicatorPresetColor 返回 Ant Design 13 个预设色名(blue / purple / cyan / green /
// magenta / pink / red / orange / yellow / volcano / geekblue / lime / gold)对应的色值,
// 未知名字返回 xui.None。预设色是静态色板(不属于主题令牌), 亮/暗共用同一组 6 号色。
func IndicatorPresetColor(name string) xui.Color {
	switch name {
	case "red":
		return xui.RGBA(0xf5, 0x22, 0x2d, 255)
	case "volcano":
		return xui.RGBA(0xfa, 0x54, 0x1c, 255)
	case "orange":
		return xui.RGBA(0xfa, 0x8c, 0x16, 255)
	case "gold":
		return xui.RGBA(0xfa, 0xad, 0x14, 255)
	case "yellow":
		return xui.RGBA(0xfa, 0xdb, 0x14, 255)
	case "lime":
		return xui.RGBA(0xa0, 0xd9, 0x11, 255)
	case "green":
		return xui.RGBA(0x52, 0xc4, 0x1a, 255)
	case "cyan":
		return xui.RGBA(0x13, 0xc2, 0xc2, 255)
	case "blue":
		return xui.RGBA(0x16, 0x77, 0xff, 255)
	case "geekblue":
		return xui.RGBA(0x2f, 0x54, 0xeb, 255)
	case "purple":
		return xui.RGBA(0x72, 0x2e, 0xd1, 255)
	case "magenta", "pink":
		return xui.RGBA(0xeb, 0x2f, 0x96, 255)
	}
	return xui.None
}

// indicatorMode 是当前应绘制的内容形态。
type indicatorMode int

const (
	indicatorHidden indicatorMode = iota
	indicatorCount
	indicatorDot
	indicatorStatus
)

// Indicator 徽标数 / 状态点(桌面扩展, 借鉴 Ant Design Badge)。
//
// 两种形态:
//   - **包裹形态**: 先调 `Content()` 再把要挂徽标的元素建在 `Content().Handle` 里,
//     指示器画在包裹内容的右上角(中心对齐右上角);
//   - **独立形态**: 不调 `Content()` 也不加子元素, 元素自身按指示器量宽量高,
//     作为普通流式项放进布局(计数胶囊 / 圆点 / 状态点 + 文字)。
//
// 载体是 LayoutEle: 子元素按流式布局排在内容区, 指示器在 `Paint_End` 里画在子元素
// 之上(父元素 Paint 先于子元素, 必须在 Paint_End 画才不会被包裹内容盖住)。
// xcgui 会把绘制裁剪在元素自身矩形内, 所以包裹层要在右侧与上下留出绘制带
// (Auto 宽高 = 内容 + 绘制带); 这是与 antd 绝对定位溢出(不占位)的已知差异。
// 绘制带记在自己的 padding 上, 内容区始终是"去掉绘制带后的矩形"。
type Indicator struct {
	*widget.LayoutEle

	count         int
	countSet      bool
	countText     string
	overflowCount int
	showZero      bool
	dot           bool
	status        IndicatorStatus
	text          string
	color         xui.Color
	colorFunc     func(*xui.Theme) xui.Color
	dx, dy        int32
	size          IndicatorSize
	title         string
	titleSet      bool
	noTitle       bool

	wrapped bool // 调过 Content(): 走包裹形态
	spin    bool // 当前是否登记了 processing 扩散环的动画定时器

	padL, padT, padR, padB int32 // 当前 padding(= 独立形态的整块尺寸, 或包裹形态的绘制带)
}

// NewIndicator 创建徽标。x/y/cx/cy 为初始位置占位; 宽高按内容自撑(Auto),
// 放进流式布局时无需声明尺寸(也不要声明 Fill —— 包裹层的宽度 = 子元素 + 绘制带)。
func NewIndicator(x, y, cx, cy int32, hParent int, opts ...IndicatorOption) *Indicator {
	b := &Indicator{overflowCount: 99}
	for _, o := range opts {
		o(b)
	}
	ele := widget.NewLayoutEle(x, y, cx, cy, hParent)
	if ele == nil {
		return nil
	}
	b.LayoutEle = ele
	ele.EnableLayout(true)
	ele.EnableBkTransparent(true)
	ele.EnableDrawBorder(false)
	ele.EnableHorizon(false)
	ele.EnableAutoWrap(false)
	// 纯布局 + 装饰元素: 关掉焦点三件套, 避免被点到时冒系统焦点框
	ele.EnableFocus(false)
	ele.EnableSwitchFocus(false)
	ele.EnableDrawFocus(false)
	ele.LayoutItem_SetWidth(xcc.Layout_Size_Auto, 0)
	ele.LayoutItem_SetHeight(xcc.Layout_Size_Auto, 0)
	ele.EnableEvent_XE_PAINT_END()
	ele.AddEvent_Paint_End(b.onPaint)
	b.applyLayout(xui.Current())
	b.applyTitle()
	xui.AttachWindow(ele.Handle)
	return b
}

// Content 进入包裹形态并返回承载子元素的布局容器(把要挂徽标的元素建在它的 Handle 里)。
// 包裹层高度/宽度随子元素自撑, 徽标绘制带记在包裹层的 padding 上。重复调用无副作用。
func (b *Indicator) Content() *widget.LayoutEle {
	if b == nil {
		return nil
	}
	if !b.wrapped {
		b.wrapped = true
		b.refresh()
	}
	return b.LayoutEle
}

// ----- 程序化写入(不触发任何回调; 改动计数/状态可能改变宽高, 会重排祖先) -----

// SetCount 设置计数值(0 默认隐藏, 配 SetShowZero(true) 显示)。
func (b *Indicator) SetCount(n int) *Indicator {
	if b == nil {
		return b
	}
	if b.countSet && b.count == n && b.countText == "" {
		return b
	}
	b.count, b.countSet, b.countText = n, true, ""
	b.refresh()
	return b
}

// SetCountText 用自定义文本代替数字计数(空串 = 未设置, "0" 按 0 处理)。
func (b *Indicator) SetCountText(s string) *Indicator {
	if b == nil {
		return b
	}
	if !b.countSet && b.countText == s {
		return b
	}
	b.countText, b.countSet = s, false
	b.refresh()
	return b
}

// SetOverflowCount 设置封顶值(默认 99)。
func (b *Indicator) SetOverflowCount(n int) *Indicator {
	if b == nil || b.overflowCount == n {
		return b
	}
	b.overflowCount = n
	b.refresh()
	return b
}

// SetShowZero 设置 count 为 0 时是否显示徽标。
func (b *Indicator) SetShowZero(v bool) *Indicator {
	if b == nil || b.showZero == v {
		return b
	}
	b.showZero = v
	b.refresh()
	return b
}

// SetDot 打开/关闭小红点(不显示数字)。
func (b *Indicator) SetDot(v bool) *Indicator {
	if b == nil || b.dot == v {
		return b
	}
	b.dot = v
	b.refresh()
	return b
}

// SetStatus 设置状态点类型(IndicatorStatusNone 关闭状态点)。
func (b *Indicator) SetStatus(s IndicatorStatus) *Indicator {
	if b == nil || b.status == s {
		return b
	}
	b.status = s
	b.refresh()
	return b
}

// SetText 设置状态点右侧文字。
func (b *Indicator) SetText(s string) *Indicator {
	if b == nil || b.text == s {
		return b
	}
	b.text = s
	b.refresh()
	return b
}

// SetColor 自定义指示器颜色(xui.None = 恢复默认; 会清掉 SetColorFunc)。
func (b *Indicator) SetColor(c xui.Color) *Indicator {
	if b == nil {
		return b
	}
	b.color, b.colorFunc = c, nil
	b.Redraw(false)
	return b
}

// SetColorFunc 用主题函数给指示器上色(传 nil = 恢复默认)。
func (b *Indicator) SetColorFunc(fn func(*xui.Theme) xui.Color) *Indicator {
	if b == nil {
		return b
	}
	b.colorFunc, b.color = fn, xui.None
	b.Redraw(false)
	return b
}

// SetOffset 设置包裹形态下的位置偏移(正 dx 向右, 正 dy 向下)。
func (b *Indicator) SetOffset(dx, dy int32) *Indicator {
	if b == nil || (b.dx == dx && b.dy == dy) {
		return b
	}
	b.dx, b.dy = dx, dy
	b.refresh()
	return b
}

// SetSize 设置计数徽标尺寸档。
func (b *Indicator) SetSize(s IndicatorSize) *Indicator {
	if b == nil || b.size == s {
		return b
	}
	b.size = s
	b.refresh()
	return b
}

// SetTitle 设置原生悬停提示文字(空串 = 不显示; 会取消 SetNoTitle)。
func (b *Indicator) SetTitle(s string) *Indicator {
	if b == nil {
		return b
	}
	b.title, b.titleSet, b.noTitle = s, true, false
	b.applyTitle()
	return b
}

// SetNoTitle 关闭原生悬停提示(对应 title={null} / title={false})。
func (b *Indicator) SetNoTitle() *Indicator {
	if b == nil {
		return b
	}
	b.title, b.titleSet, b.noTitle = "", false, true
	b.applyTitle()
	return b
}

// ----- 读取 -----

// Count 返回当前计数值(未设置时为 0); 自定义文本计数见 CountText。
func (b *Indicator) Count() int {
	if b == nil {
		return 0
	}
	return b.count
}

// CountText 返回自定义计数文本(空串 = 未用文本计数)。
func (b *Indicator) CountText() string {
	if b == nil {
		return ""
	}
	return b.countText
}

// OverflowCount 返回封顶值。
func (b *Indicator) OverflowCount() int {
	if b == nil {
		return 0
	}
	return b.overflowCount
}

// ShowZero 返回 count 为 0 时是否显示。
func (b *Indicator) ShowZero() bool { return b != nil && b.showZero }

// Dot 返回是否启用了小红点。
func (b *Indicator) Dot() bool { return b != nil && b.dot }

// Status 返回状态点类型。
func (b *Indicator) Status() IndicatorStatus {
	if b == nil {
		return IndicatorStatusNone
	}
	return b.status
}

// Text 返回状态点右侧文字。
func (b *Indicator) Text() string {
	if b == nil {
		return ""
	}
	return b.text
}

// Color 返回显式设置的指示器颜色(未设置或走主题函数时返回 xui.None)。
func (b *Indicator) Color() xui.Color {
	if b == nil {
		return xui.None
	}
	return b.color
}

// Offset 返回偏移量。
func (b *Indicator) Offset() (int32, int32) {
	if b == nil {
		return 0, 0
	}
	return b.dx, b.dy
}

// Size 返回计数徽标尺寸档。
func (b *Indicator) Size() IndicatorSize {
	if b == nil {
		return IndicatorSizeMedium
	}
	return b.size
}

// DisplayText 返回当前实际显示的计数文本(如 "99+", 自定义文本原样);
// 非计数形态(隐藏 / 小红点 / 状态点)返回空串。
func (b *Indicator) DisplayText() string {
	if b == nil {
		return ""
	}
	mode, text := b.evaluate()
	if mode == indicatorCount {
		return text
	}
	return ""
}

// ----- 状态判定与几何 -----

// evaluate 按 antd Badge 的优先级判定当前形态与计数文本:
// 计数被忽略(未设置 / 0 且不显示 0)且设置了 status 或 color 时走状态点;
// 否则 dot 且非 0 走小圆点; 否则有计数且非隐藏走计数; 其余隐藏。
func (b *Indicator) evaluate() (indicatorMode, string) {
	hasCount := b.countSet || b.countText != ""
	isZero := (b.countSet && b.count == 0) || b.countText == "0"
	ignoreCount := !hasCount || (isZero && !b.showZero)
	if ignoreCount && (b.status != IndicatorStatusNone || !b.color.IsNone()) {
		return indicatorStatus, b.text
	}
	if b.dot && !isZero {
		return indicatorDot, ""
	}
	if hasCount && (!isZero || b.showZero) {
		if !b.countSet {
			return indicatorCount, b.countText
		}
		if b.count > b.overflowCount {
			return indicatorCount, strconv.Itoa(b.overflowCount) + "+"
		}
		return indicatorCount, strconv.Itoa(b.count)
	}
	return indicatorHidden, ""
}

// indicatorMetrics 是一次量测的结果。
type indicatorMetrics struct {
	mode        indicatorMode
	text        string
	pillW       int32 // 计数胶囊宽(不含描边环)
	pillH       int32 // 计数胶囊高
	countFont   int
	statusFont  int
	statusTextW int32
}

// indicatorFont 徽标文字字体: 主题字号 - 2(与 Badge / Kbd 的 text-xs 同口径)。
func indicatorFont(t *xui.Theme) int {
	size := t.FontDefault.Size - 2
	if size < 1 {
		size = 1
	}
	return xui.FontHandle(xui.FontSpec{Family: t.FontDefault.Family, Size: size})
}

// indicatorPillWidth 计数胶囊宽: 单字符取高(圆形), 多字符按文字宽 + 左右 8 内距, 下限是高度。
func indicatorPillWidth(nRunes int, textW, h int32) int32 {
	w := h
	if nRunes > 1 {
		w = textW + 2*indicatorPadInline
		if w < h {
			w = h
		}
	}
	return w
}

// measure 按当前形态量出几何(需要主题取字体)。
func (b *Indicator) measure(t *xui.Theme) indicatorMetrics {
	mode, text := b.evaluate()
	m := indicatorMetrics{mode: mode, text: text}
	switch mode {
	case indicatorCount:
		m.countFont = indicatorFont(t)
		m.pillH = indicatorCountH
		if b.size == IndicatorSizeSmall {
			m.pillH = indicatorCountHSm
		}
		m.pillW = indicatorPillWidth(utf8.RuneCountInString(text), xui.TextWidth(text, m.countFont), m.pillH)
	case indicatorStatus:
		m.statusFont = xui.FontHandle(t.FontDefault)
		m.statusTextW = xui.TextWidth(text, m.statusFont)
	}
	return m
}

// indicatorBandV 返回包裹形态的上下对称绘制带: 指示器以内容区上缘为锚点上下展开,
// 上下留同样宽才能让内容在居中行里和未包裹兄弟对齐(行按包裹层整高居中)。
func indicatorBandV(half int32, dy int32) int32 {
	v := half - dy
	if v2 := half + dy - indicatorMinTarget; v2 > v {
		v = v2
	}
	if v < 0 {
		v = 0
	}
	return v
}

// wrappedBands 返回包裹形态四边需要的绘制带(左总是 0: 徽标在右上角)。
func (b *Indicator) wrappedBands(m indicatorMetrics) (l, t, r, bt int32) {
	switch m.mode {
	case indicatorCount:
		hw := (m.pillW+1)/2 + indicatorRing
		hh := (m.pillH+1)/2 + indicatorRing
		v := indicatorBandV(hh, b.dy)
		return 0, v, maxInt32(0, hw+b.dx), v
	case indicatorDot:
		hh := indicatorDotD/2 + indicatorRing
		v := indicatorBandV(hh, b.dy)
		return 0, v, maxInt32(0, hh+b.dx), v
	case indicatorStatus:
		// 与点同大的半宽 + 1px 平滑余量; processing 的扩散环最大半径 7.2, 槽位按 8 算
		hw := int32(indicatorDotD/2 + 1)
		if b.status == IndicatorStatusProcessing {
			hw = 8
		}
		v := indicatorBandV(hw, b.dy)
		rr := maxInt32(0, hw+b.dx)
		if m.text != "" {
			if need := indicatorStatusGap + m.statusTextW; need > rr {
				rr = need
			}
		}
		return 0, v, rr, v
	}
	return 0, 0, 0, 0
}

// standaloneSize 返回独立形态的元素尺寸(不含包裹层, 就是徽标自身占的盒子)。
func standaloneSize(m indicatorMetrics) (w, h int32) {
	switch m.mode {
	case indicatorCount:
		return m.pillW + 2*indicatorRing, m.pillH + 2*indicatorRing
	case indicatorDot:
		d := indicatorDotD + 2*indicatorRing
		return d, d
	case indicatorStatus:
		w = indicatorStatusSlotW
		if m.text != "" {
			w += indicatorStatusTextGap + m.statusTextW
		}
		return w, indicatorStatusRowH
	}
	return 0, 0
}

// applyLayout 按当前形态把 padding 写到元素上:
// 独立形态用"右/下 padding = 自身尺寸"让空 LayoutEle 的 Auto 外框等于徽标盒子
// (没有子元素时 Auto 尺寸 = 四边 padding 之和); 包裹形态用绘制带。
func (b *Indicator) applyLayout(t *xui.Theme) {
	if b == nil || b.LayoutEle == nil || b.Handle == 0 {
		return
	}
	m := b.measure(t)
	var l, tt, r, bt int32
	if b.wrapped {
		l, tt, r, bt = b.wrappedBands(m)
	} else if m.mode != indicatorHidden {
		r, bt = standaloneSize(m)
	}
	if l != b.padL || tt != b.padT || r != b.padR || bt != b.padB {
		b.padL, b.padT, b.padR, b.padB = l, tt, r, bt
		b.SetPadding(l, tt, r, bt)
	}
}

// refresh 重新量测 padding / 提示并重排祖先 + 重绘。
func (b *Indicator) refresh() {
	if b == nil || b.LayoutEle == nil || b.Handle == 0 || !xc.XC_IsHXCGUI(b.Handle, xcc.XC_ELE) {
		return
	}
	var old xc.RECT
	xc.XEle_GetWndClientRect(b.Handle, &old)
	b.applyLayout(xui.Current())
	b.applyTitle()
	reflowAfterResize(b.Handle, old)
	b.Redraw(false)
}

// tooltipText 返回原生悬停提示: 显式 title 优先; 未设置且未禁用时计数形态回落到
// 原始计数文本(antd 的 title 默认取 count); 其余为空。
func (b *Indicator) tooltipText() string {
	if b.noTitle {
		return ""
	}
	if b.titleSet {
		return b.title
	}
	mode, _ := b.evaluate()
	if mode != indicatorCount {
		return ""
	}
	if !b.countSet {
		return b.countText
	}
	return strconv.Itoa(b.count)
}

// applyTitle 把提示写到元素的原生 tooltip(等价 antd title 属性的原生悬停提示)。
func (b *Indicator) applyTitle() {
	if b == nil || b.LayoutEle == nil || b.Handle == 0 || !xc.XC_IsHXCGUI(b.Handle, xcc.XC_ELE) {
		return
	}
	b.SetToolTip(b.tooltipText())
}

// hasCustomColor 报告是否设置了自定义颜色。
func (b *Indicator) hasCustomColor() bool {
	return b.colorFunc != nil || !b.color.IsNone()
}

// indicatorDefaultColor 返回未自定义时的默认色: 状态点按语义色, 计数/圆点用破坏性色。
// 状态色不属于 shadcn 令牌(与 toast 的状态色同口径, 亮/暗各一套)。
func indicatorDefaultColor(t *xui.Theme, mode indicatorMode, st IndicatorStatus) xui.Color {
	if mode != indicatorStatus {
		return t.Destructive
	}
	dark := t.IsDark()
	switch st {
	case IndicatorStatusSuccess:
		if dark {
			return xui.RGBA(0x22, 0xc5, 0x5e, 255)
		}
		return xui.RGBA(0x16, 0xa3, 0x4a, 255)
	case IndicatorStatusProcessing:
		if dark {
			return xui.RGBA(0x60, 0xa5, 0xfa, 255)
		}
		return xui.RGBA(0x25, 0x63, 0xeb, 255)
	case IndicatorStatusWarning:
		if dark {
			return xui.RGBA(0xfb, 0xbf, 0x24, 255)
		}
		return xui.RGBA(0xd9, 0x77, 0x06, 255)
	case IndicatorStatusError:
		return t.Destructive
	}
	return t.MutedForeground
}

// resolveColor 解析本次绘制的指示器颜色。
func (b *Indicator) resolveColor(t *xui.Theme, mode indicatorMode) xui.Color {
	if b.colorFunc != nil {
		if c := b.colorFunc(t); !c.IsNone() {
			return c
		}
	}
	if !b.color.IsNone() {
		return b.color
	}
	return indicatorDefaultColor(t, mode, b.status)
}

// indicatorContrastText 按底色亮度挑一个对比文字色(自定义底色时用, 避免亮色预设
// 上白字看不清)。
func indicatorContrastText(bg xui.Color) xui.Color {
	r, g, b, _ := bg.RGBA()
	lum := (0.2126*float64(r) + 0.7152*float64(g) + 0.0722*float64(b)) / 255
	if lum > 0.6 {
		return xui.RGBA(0x0a, 0x0a, 0x0a, 255)
	}
	return xui.RGBA(0xfa, 0xfa, 0xfa, 255)
}

// indicatorDrawText 绘制单行文字; 含中日韩字符时上移半像素对齐基线(同 Sidebar)。
func indicatorDrawText(p *xui.Painter, text string, rc xc.RECT, color xui.Color, font int, align xcc.TextFormatFlag_) {
	if text == "" || color.IsNone() {
		return
	}
	if font != 0 {
		p.Draw.SetFont(font)
	}
	dy := textVDy(text)
	if dy == 0 {
		p.Text(text, &rc, color, align)
		return
	}
	rcf := xc.RECTF{
		Left:   float32(rc.Left),
		Top:    float32(rc.Top) - dy,
		Right:  float32(rc.Right),
		Bottom: float32(rc.Bottom) - dy,
	}
	p.Draw.SetBrushColor(uint32(color))
	p.Draw.SetTextAlign(align)
	p.Draw.DrawTextF(text, &rcf)
}

// paintPill 画计数胶囊: 先画外扩 1px 的背景色环, 再画面色胶囊与居中文字。
func (b *Indicator) paintPill(p *xui.Painter, t *xui.Theme, box xc.RECT, text string, font int, bg, fg xui.Color) {
	if indicatorRing > 0 {
		ring := xc.RECT{
			Left:   box.Left - indicatorRing,
			Top:    box.Top - indicatorRing,
			Right:  box.Right + indicatorRing,
			Bottom: box.Bottom + indicatorRing,
		}
		p.FillRound(&ring, t.Background, (ring.Bottom-ring.Top)/2)
	}
	p.FillRound(&box, bg, (box.Bottom-box.Top)/2)
	if font != 0 {
		p.Draw.SetFont(font)
	}
	p.Text(text, &box, fg, xcc.TextAlignFlag_Center|xcc.TextAlignFlag_Vcenter|xcc.TextFormatFlag_NoWrap)
}

// paintDot 画小圆点(带 1px 背景色环)。
func (b *Indicator) paintDot(p *xui.Painter, t *xui.Theme, cx, cy int32, color xui.Color) {
	ro := indicatorDotD/2 + indicatorRing
	ring := xc.RECTF{Left: float32(cx - ro), Top: float32(cy - ro), Right: float32(cx + ro), Bottom: float32(cy + ro)}
	p.Draw.SetBrushColor(uint32(t.Background))
	p.Draw.FillEllipseF(&ring)
	r := float32(indicatorDotD) / 2
	dot := xc.RECTF{Left: float32(cx) - r, Top: float32(cy) - r, Right: float32(cx) + r, Bottom: float32(cy) + r}
	p.Draw.SetBrushColor(uint32(color))
	p.Draw.FillEllipseF(&dot)
}

// paintStatusDot 画状态点; processing 时用运行时 Spin(1s/圈) 驱动 0.8→2.4 倍扩散环
// (antd 是 1.2s ease-in-out, 这里共用运行时的 1s 相位定时器, 不另起组件定时器)。
func (b *Indicator) paintStatusDot(p *xui.Painter, hEle int, color xui.Color, cx, cy float32) {
	if b.status == IndicatorStatusProcessing {
		phase := xui.Spin(hEle, true)
		scale := 0.8 + phase*1.6
		rad := float32(indicatorDotD) / 2 * float32(scale)
		alpha := byte(255 * 0.5 * (1 - phase))
		p.Draw.SetBrushColor(uint32(color.WithAlpha(alpha)))
		halo := xc.RECTF{Left: cx - rad, Top: cy - rad, Right: cx + rad, Bottom: cy + rad}
		p.Draw.FillEllipseF(&halo)
	}
	r := float32(indicatorDotD) / 2
	dot := xc.RECTF{Left: cx - r, Top: cy - r, Right: cx + r, Bottom: cy + r}
	p.Draw.SetBrushColor(uint32(color))
	p.Draw.FillEllipseF(&dot)
}

// onPaint(Paint_End) 画包裹/独立形态的指示器。绘制坐标是元素客户区局部坐标。
func (b *Indicator) onPaint(hEle int, hDraw int, pbHandled *bool) int {
	p := xui.BeginPaint(hEle, hDraw)
	if p == nil {
		return 0
	}
	*pbHandled = true
	t := xui.Current()
	m := b.measure(t)

	// processing 扩散环的定时器管理: 不在 processing 状态点形态时显式停表
	if m.mode == indicatorStatus && b.status == IndicatorStatusProcessing {
		b.spin = true
	} else if b.spin {
		xui.Spin(hEle, false)
		b.spin = false
	}
	if m.mode == indicatorHidden {
		return 0
	}

	if !b.wrapped {
		b.paintStandalone(p, hEle, t, m)
		return 0
	}
	content := xc.RECT{
		Left:   p.Rc.Left + b.padL,
		Top:    p.Rc.Top + b.padT,
		Right:  p.Rc.Right - b.padR,
		Bottom: p.Rc.Bottom - b.padB,
	}
	b.paintAtCorner(p, hEle, t, m, content)
	return 0
}

// indicatorInset 把矩形四边各内缩 n。
func indicatorInset(rc xc.RECT, n int32) xc.RECT {
	return xc.RECT{Left: rc.Left + n, Top: rc.Top + n, Right: rc.Right - n, Bottom: rc.Bottom - n}
}

// paintStandalone 画独立形态(元素盒子就是徽标自身)。
func (b *Indicator) paintStandalone(p *xui.Painter, hEle int, t *xui.Theme, m indicatorMetrics) {
	color := b.resolveColor(t, m.mode)
	switch m.mode {
	case indicatorCount:
		fg := t.DestructiveForeground
		if b.hasCustomColor() {
			fg = indicatorContrastText(color)
		}
		box := indicatorInset(p.Rc, indicatorRing)
		b.paintPill(p, t, box, m.text, m.countFont, color, fg)
	case indicatorDot:
		cy := (p.Rc.Top + p.Rc.Bottom) / 2
		b.paintDot(p, t, p.Rc.Left+indicatorDotD/2+indicatorRing, cy, color)
	case indicatorStatus:
		cy := float32(p.Rc.Top+p.Rc.Bottom) / 2
		cx := float32(p.Rc.Left + indicatorStatusSlotW/2)
		b.paintStatusDot(p, hEle, color, cx, cy)
		if m.text != "" {
			tx := p.Rc.Left + indicatorStatusSlotW + indicatorStatusTextGap
			rc := xc.RECT{Left: tx, Top: p.Rc.Top, Right: p.Rc.Right, Bottom: p.Rc.Bottom}
			indicatorDrawText(p, m.text, rc, t.Foreground, m.statusFont,
				xcc.TextAlignFlag_Left|xcc.TextAlignFlag_Vcenter|xcc.TextFormatFlag_NoWrap)
		}
	}
}

// paintAtCorner 画包裹形态: 锚点是内容区右上角, 加 offset 后绘制指示器;
// 状态点文字画在内容区右侧。
func (b *Indicator) paintAtCorner(p *xui.Painter, hEle int, t *xui.Theme, m indicatorMetrics, content xc.RECT) {
	ax, ay := content.Right+b.dx, content.Top+b.dy
	color := b.resolveColor(t, m.mode)
	switch m.mode {
	case indicatorCount:
		fg := t.DestructiveForeground
		if b.hasCustomColor() {
			fg = indicatorContrastText(color)
		}
		box := xc.RECT{
			Left:   ax - m.pillW/2,
			Top:    ay - m.pillH/2,
			Right:  ax - m.pillW/2 + m.pillW,
			Bottom: ay - m.pillH/2 + m.pillH,
		}
		b.paintPill(p, t, box, m.text, m.countFont, color, fg)
	case indicatorDot:
		b.paintDot(p, t, ax, ay, color)
	case indicatorStatus:
		b.paintStatusDot(p, hEle, color, float32(ax), float32(ay))
		if m.text != "" {
			tx := content.Right + indicatorStatusGap
			rc := xc.RECT{Left: tx, Top: content.Top, Right: p.Rc.Right, Bottom: content.Bottom}
			indicatorDrawText(p, m.text, rc, t.Foreground, m.statusFont,
				xcc.TextAlignFlag_Left|xcc.TextAlignFlag_Vcenter|xcc.TextFormatFlag_NoWrap)
		}
	}
}
