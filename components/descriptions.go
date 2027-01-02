package ui

import (
	"strings"

	"github.com/twgh/xcgui/app"
	"github.com/twgh/xcgui/widget"
	"github.com/twgh/xcgui/xc"
	"github.com/twgh/xcgui/xcc"
	"github.com/twgh/xui"
)

// Descriptions 几何常量(逻辑像素)。
//
// 借鉴 Ant Design Descriptions 的交互语义("只读字段组合": 标题 / 额外区 / 列数 /
// 跨列 / 水平·垂直 / 带边框 / 冒号 / 尺寸档), 视觉按 shadcn 令牌与间距口径重做:
//   - 正文 text-sm(14), 行高 20; 标签 muted-foreground, 内容 foreground;
//   - 标题 text-base(16, small 14), 额外区放在标题行右侧(槽位, 可放任意控件);
//   - 无边框: 标签与内容同一行(水平)或上下两行(垂直), 项与项之间留间距;
//   - 带边框: 圆角 1px 边框 + 标签格底色 muted + 网格分隔线, 单元格四边内边距;
//   - 冒号: 只在无边框形态显示(bordered 与 antd 一样不画冒号);
//   - 跨列 span / 铺满剩余列(filled)与 antd getCalcRows 同口径, 每行最后一项自动补满。
const (
	descriptionsTextSize    int32 = 14
	descriptionsLineH       int32 = 20
	descriptionsColonLeft   int32 = 2
	descriptionsColonRight  int32 = 8
	descriptionsLabelGap    int32 = 10 // 无冒号时标签与内容的间距(同 antd 空 ::after 的 2+8)
	descriptionsVerticalGap int32 = 4  // 垂直布局标签与内容的间距
)

// DescriptionsSize 尺寸档, 对应 antd Descriptions 的 size(large / medium / small)。
// 只影响留白与标题字号, 正文始终 text-sm(14)。
type DescriptionsSize int

const (
	DescriptionsSizeLarge  DescriptionsSize = iota // 默认: 表格单元格 12×16, 项间距 16
	DescriptionsSizeMedium                         // 表格单元格 8×16, 项间距 12
	DescriptionsSizeSmall                          // 表格单元格 6×12, 项间距 8, 标题 14
)

// DescriptionsLayout 布局方向, 对应 antd Descriptions 的 layout。
type DescriptionsLayout int

const (
	DescriptionsHorizontal DescriptionsLayout = iota // 默认: 标签在内容左侧(带边框时同一行)
	DescriptionsVertical                             // 标签在内容上方
)

// DescriptionsSpanFilled 是 DescriptionsItem.Span 的特殊值, 对应 antd span="filled":
// 该项铺满当前行剩余列并结束该行。
const DescriptionsSpanFilled = -1

// DescriptionsItem 描述列表的一项。
//
// Label / Content 都是纯文本(可含 \n, 按列宽自动折行); 需要按钮 / 徽标这类富内容时
// 请改用 Card / Item 组合或在 Extra() 槽位放控件, 不要把控件塞进条目值里。
type DescriptionsItem struct {
	Key     string // 可选, 仅作调用方标识, 本组件不按 Key 索引
	Label   string // 标签文字
	Content string // 内容文字(可含 \n; 空串不占文字高度, 带边框时仍保留格位)
	// Span 占用的列数: 0 或 1 = 单列; >1 = 跨列; DescriptionsSpanFilled(-1, 或任意负数)
	// = 铺满当前行剩余列。跨列总和超出 column 时会被夹到本行剩余列(不报错)。
	Span int
}

// DescriptionsBreakpoint 响应式列数的一条断点: 容器宽度 >= MinWidth 时使用 Column 列。
// 多条断点按 MinWidth 取命中的最大者; 都不命中时回落到 WithDescriptionsColumn。
type DescriptionsBreakpoint struct {
	MinWidth int32
	Column   int
}

// DescriptionsOption 描述列表配置项。
type DescriptionsOption func(*Descriptions)

// WithDescriptionsTitle 设置标题(顶部标题行左侧; 空串不显示标题)。
func WithDescriptionsTitle(s string) DescriptionsOption {
	return func(d *Descriptions) { d.title = s }
}

// WithDescriptionsBordered 是否显示边框与网格; 不传参数等价于 true。
func WithDescriptionsBordered(bordered ...bool) DescriptionsOption {
	return func(d *Descriptions) {
		on := true
		if len(bordered) > 0 {
			on = bordered[0]
		}
		d.bordered = on
	}
}

// WithDescriptionsColumn 设置每行项数(默认 3, 小于 1 按 1)。
func WithDescriptionsColumn(n int) DescriptionsOption {
	return func(d *Descriptions) {
		if n < 1 {
			n = 1
		}
		d.column = n
	}
}

// WithDescriptionsLayout 设置布局方向(默认水平)。
func WithDescriptionsLayout(l DescriptionsLayout) DescriptionsOption {
	return func(d *Descriptions) { d.layout = l }
}

// WithDescriptionsSize 设置尺寸档(默认 DescriptionsSizeLarge)。
func WithDescriptionsSize(s DescriptionsSize) DescriptionsOption {
	return func(d *Descriptions) { d.size = s }
}

// WithDescriptionsColon 是否在标签后显示冒号(默认 true; 带边框形态不显示冒号)。
func WithDescriptionsColon(colon bool) DescriptionsOption {
	return func(d *Descriptions) { d.colon = colon }
}

// WithDescriptionsItems 设置初始条目(等价于构造后 SetItems)。
func WithDescriptionsItems(items ...DescriptionsItem) DescriptionsOption {
	return func(d *Descriptions) { d.items = append([]DescriptionsItem(nil), items...) }
}

// WithDescriptionsResponsive 按容器宽度切换列数(替代 antd 的 column 响应式对象)。
// 传空等价于不启用; 未命中任何断点时使用 column(默认 3)。
func WithDescriptionsResponsive(bps ...DescriptionsBreakpoint) DescriptionsOption {
	return func(d *Descriptions) {
		d.responsive = append([]DescriptionsBreakpoint(nil), bps...)
	}
}

// descriptionsMetrics 是一套尺寸档下的留白与标题字号(布局与绘制共用)。
type descriptionsMetrics struct {
	titleSize  int32
	titleH     int32
	padV       int32 // 带边框单元格上下内边距
	padH       int32 // 带边框单元格左右内边距
	itemBottom int32 // 无边框时行与行的间距 / 带边框时无此值
	colGap     int32 // 无边框时同一行相邻项的右间距
	headerGap  int32 // 标题行与列表之间的下间距
}

func descriptionsMetricsFor(size DescriptionsSize) descriptionsMetrics {
	switch size {
	case DescriptionsSizeSmall:
		return descriptionsMetrics{titleSize: 14, titleH: 20, padV: 6, padH: 12, itemBottom: 8, colGap: 12, headerGap: 12}
	case DescriptionsSizeMedium:
		return descriptionsMetrics{titleSize: 16, titleH: 24, padV: 8, padH: 16, itemBottom: 12, colGap: 16, headerGap: 12}
	default:
		return descriptionsMetrics{titleSize: 16, titleH: 24, padV: 12, padH: 16, itemBottom: 16, colGap: 16, headerGap: 16}
	}
}

// Descriptions 描述列表: 只读字段组合(标签 + 内容), 流式排成多行,
// 支持跨列 / 铺满整行 / 水平·垂直 / 带边框 / 冒号 / 尺寸档 / 按容器宽度切换列数。
//
// 载体分两层: 根是 LayoutEle(竖排), 只放标题行(标题 Label + 右侧额外槽 Extra())与
// 一块自绘的列表体; 列表体按自身宽度量出折行后的总高度并写回高度、逐级重排祖先。
// 因此整体宽铺满父级、高按内容自撑, 放进 Card / ScrollArea 都随容器缩放自动折行。
//
//	d := ui.NewDescriptions(0, 0, 0, 0, stack.Handle,
//		ui.WithDescriptionsTitle("User Info"),
//		ui.WithDescriptionsColumn(3),
//		ui.WithDescriptionsItems(
//			ui.DescriptionsItem{Label: "UserName", Content: "Zhou Maomao"},
//			ui.DescriptionsItem{Label: "Telephone", Content: "1810000000"},
//			ui.DescriptionsItem{Label: "Live", Content: "Hangzhou, Zhejiang"},
//		))
//	xui.ItemFill(d)
//	edit := ui.NewButton(0, 0, 0, 0, "编辑", d.Extra().Handle, ui.WithSize(ui.ButtonSizeSm))
//	xui.ItemWidth(edit, 60)
type Descriptions struct {
	*widget.LayoutEle

	title      string
	bordered   bool
	column     int
	layout     DescriptionsLayout
	size       DescriptionsSize
	colon      bool
	items      []DescriptionsItem
	responsive []DescriptionsBreakpoint

	header      *widget.LayoutEle // 标题行: 标题 Label(Weight 1) + 额外槽(Auto 宽)
	titleLabel  *Label
	extra       *widget.LayoutEle // Extra() 返回的槽位, 首次调用才显示
	body        *descriptionsBody // 自绘列表体
	headerShown bool
	ready       bool // 构造期不触发祖先重排
}

// NewDescriptions 创建描述列表。cx 仅作初始宽度(0 按 360), 宽度由父布局决定;
// 高度始终按内容自撑, 不需要传 cy。
func NewDescriptions(x, y, cx, cy int32, hParent int, opts ...DescriptionsOption) *Descriptions {
	d := &Descriptions{column: 3, layout: DescriptionsHorizontal, size: DescriptionsSizeLarge, colon: true}
	for _, o := range opts {
		o(d)
	}
	if d.column < 1 {
		d.column = 1
	}
	if cx <= 0 {
		cx = 360
	}
	ele := widget.NewLayoutEle(x, y, cx, cy, hParent)
	if ele == nil {
		return nil
	}
	d.LayoutEle = ele
	ele.EnableHorizon(false)
	ele.EnableLayout(true)
	ele.EnableBkTransparent(true)
	ele.EnableAutoWrap(false)
	ele.SetSpace(0)
	ele.LayoutItem_SetWidth(xcc.Layout_Size_Fill, 0)
	ele.LayoutItem_SetHeight(xcc.Layout_Size_Auto, 0)
	ele.EnableFocus(false)
	ele.EnableSwitchFocus(false)
	ele.EnableDrawFocus(false)
	ele.EnableMouseThrough(true)

	m := descriptionsMetricsFor(d.size)

	// 标题行: 左标题(Weight 1, 空标题也占位以把额外区推到最右) + 右额外槽(按内容自撑宽)。
	hdr := widget.NewLayoutEle(0, 0, 0, 0, ele.Handle)
	hdr.EnableHorizon(true)
	hdr.EnableLayout(true)
	hdr.EnableBkTransparent(true)
	hdr.EnableAutoWrap(false)
	hdr.SetSpace(12)
	hdr.SetAlignV(xcc.Layout_Align_Center)
	hdr.EnableFocus(false)
	hdr.EnableSwitchFocus(false)
	hdr.EnableDrawFocus(false)
	hdr.EnableMouseThrough(true)
	d.header = hdr

	d.titleLabel = NewLabel(0, 0, 0, m.titleH, "", hdr.Handle)
	d.titleLabel.SetFontSize(m.titleSize)
	d.titleLabel.LayoutItem_SetWidth(xcc.Layout_Size_Weight, 1)
	d.titleLabel.LayoutItem_SetHeight(xcc.Layout_Size_Fixed, m.titleH)
	d.titleLabel.Show(false)

	ex := widget.NewLayoutEle(0, 0, 0, 0, hdr.Handle)
	ex.EnableHorizon(true)
	ex.EnableLayout(true)
	ex.EnableBkTransparent(true)
	ex.EnableAutoWrap(false)
	ex.SetSpace(8)
	ex.SetAlignV(xcc.Layout_Align_Center)
	ex.LayoutItem_SetWidth(xcc.Layout_Size_Auto, 0)
	ex.LayoutItem_SetHeight(xcc.Layout_Size_Auto, 0)
	ex.EnableFocus(false)
	ex.EnableSwitchFocus(false)
	ex.EnableDrawFocus(false)
	ex.EnableMouseThrough(true)
	ex.Show(false)
	d.extra = ex

	// 列表体(自绘): 宽度铺满, 高度由自己量出后写回 Fixed。
	d.body = newDescriptionsBody(d, cx, ele.Handle)
	if d.body == nil {
		return nil
	}
	if lay, ok := d.computeLayout(cx, xui.Current()); ok {
		d.body.lay = lay
		d.body.measuredW = cx
		d.body.valid = true
		d.body.appliedH = lay.height
		d.body.SetHeight(lay.height)
		d.body.LayoutItem_SetHeight(xcc.Layout_Size_Fixed, lay.height)
	}
	d.syncHeader()
	xui.AttachWindow(ele.Handle)
	d.ready = true
	return d
}

// ===== 访问器与运行时修改 =====

// Title 返回标题文字。
func (d *Descriptions) Title() string {
	if d == nil {
		return ""
	}
	return d.title
}

// SetTitle 设置标题; 空串隐藏标题(没有额外区时整行标题行也隐藏)。
func (d *Descriptions) SetTitle(s string) *Descriptions {
	if d == nil || d.LayoutEle == nil || d.title == s {
		return d
	}
	d.title = s
	if d.titleLabel != nil {
		d.titleLabel.SetText(s)
	}
	d.syncHeader()
	d.reflowRoot()
	return d
}

// Extra 返回标题行右侧的额外槽位(横向流式容器, 宽高按内容自撑)。
// 首次调用即显示该槽位并带出标题行; 可往里面放编辑按钮 / 链接等控件。
func (d *Descriptions) Extra() *widget.LayoutEle {
	if d == nil || d.extra == nil {
		return nil
	}
	if !d.extra.IsShow() {
		d.extra.Show(true)
		// Show(false) 会把布局项宽高重置成 Disable, 重新显示时写回声明(见 DESIGN 第八节 197/256)。
		d.extra.LayoutItem_SetWidth(xcc.Layout_Size_Auto, 0)
		d.extra.LayoutItem_SetHeight(xcc.Layout_Size_Auto, 0)
		d.syncHeader()
		d.reflowRoot()
	}
	return d.extra
}

// Bordered 报告是否带边框。
func (d *Descriptions) Bordered() bool { return d != nil && d.bordered }

// SetBordered 运行时开关边框网格。
func (d *Descriptions) SetBordered(on bool) *Descriptions {
	if d == nil || d.bordered == on {
		return d
	}
	d.bordered = on
	d.refreshBody()
	return d
}

// Column 返回基础列数(未启用响应式时的每行项数)。
func (d *Descriptions) Column() int {
	if d == nil || d.column < 1 {
		return 3
	}
	return d.column
}

// SetColumn 设置每行项数(小于 1 按 1)。
func (d *Descriptions) SetColumn(n int) *Descriptions {
	if d == nil {
		return d
	}
	if n < 1 {
		n = 1
	}
	if d.column == n {
		return d
	}
	d.column = n
	d.refreshBody()
	return d
}

// Layout 返回布局方向。
func (d *Descriptions) Layout() DescriptionsLayout {
	if d == nil {
		return DescriptionsHorizontal
	}
	return d.layout
}

// SetLayout 切换水平 / 垂直布局。
func (d *Descriptions) SetLayout(l DescriptionsLayout) *Descriptions {
	if d == nil || d.layout == l {
		return d
	}
	d.layout = l
	d.refreshBody()
	return d
}

// Size 返回尺寸档。
func (d *Descriptions) Size() DescriptionsSize {
	if d == nil {
		return DescriptionsSizeLarge
	}
	return d.size
}

// SetSize 切换尺寸档。标题字号 / 高度与留白一起更新并重排。
func (d *Descriptions) SetSize(s DescriptionsSize) *Descriptions {
	if d == nil || d.size == s {
		return d
	}
	d.size = s
	m := descriptionsMetricsFor(s)
	if d.titleLabel != nil {
		d.titleLabel.SetFontSize(m.titleSize)
		d.titleLabel.SetHeight(m.titleH)
		d.titleLabel.LayoutItem_SetHeight(xcc.Layout_Size_Fixed, m.titleH)
	}
	if d.header != nil && d.headerShown {
		d.header.LayoutItem_SetMargin(0, 0, 0, m.headerGap)
	}
	d.refreshBody()
	d.reflowRoot()
	return d
}

// Colon 报告是否显示冒号。
func (d *Descriptions) Colon() bool { return d != nil && d.colon }

// SetColon 开关无边框形态的标签冒号(带边框形态始终不画冒号)。
func (d *Descriptions) SetColon(on bool) *Descriptions {
	if d == nil || d.colon == on {
		return d
	}
	d.colon = on
	d.refreshBody()
	return d
}

// Items 返回条目副本。
func (d *Descriptions) Items() []DescriptionsItem {
	if d == nil {
		return nil
	}
	return append([]DescriptionsItem(nil), d.items...)
}

// SetItems 替换全部条目并重排。
func (d *Descriptions) SetItems(items ...DescriptionsItem) *Descriptions {
	if d == nil {
		return d
	}
	d.items = append([]DescriptionsItem(nil), items...)
	d.refreshBody()
	return d
}

// AddItem 追加一项并重排。
func (d *Descriptions) AddItem(item DescriptionsItem) *Descriptions {
	if d == nil {
		return d
	}
	d.items = append(d.items, item)
	d.refreshBody()
	return d
}

// SetItem 替换第 i 项(越界忽略)并重排。
func (d *Descriptions) SetItem(i int, item DescriptionsItem) *Descriptions {
	if d == nil || i < 0 || i >= len(d.items) {
		return d
	}
	d.items[i] = item
	d.refreshBody()
	return d
}

// RemoveItem 删除第 i 项(越界忽略)并重排。
func (d *Descriptions) RemoveItem(i int) *Descriptions {
	if d == nil || i < 0 || i >= len(d.items) {
		return d
	}
	d.items = append(d.items[:i], d.items[i+1:]...)
	d.refreshBody()
	return d
}

// Responsive 返回响应式列数断点副本。
func (d *Descriptions) Responsive() []DescriptionsBreakpoint {
	if d == nil {
		return nil
	}
	return append([]DescriptionsBreakpoint(nil), d.responsive...)
}

// SetResponsive 设置响应式列数断点(空 = 关闭, 只用 SetColumn 的固定列数)。
func (d *Descriptions) SetResponsive(bps ...DescriptionsBreakpoint) *Descriptions {
	if d == nil {
		return d
	}
	d.responsive = append([]DescriptionsBreakpoint(nil), bps...)
	d.refreshBody()
	return d
}

// Refresh 重新量高并重绘(外部改过主题/字体等之后调用; 主题切换会自动处理)。
func (d *Descriptions) Refresh() *Descriptions {
	if d == nil {
		return d
	}
	d.syncHeader()
	d.refreshBody()
	return d
}

// resolvedColumn 按容器宽度解析当前列数。
func (d *Descriptions) resolvedColumn(width int32) int {
	base := d.Column()
	if d == nil || len(d.responsive) == 0 {
		return base
	}
	col := base
	best := int32(-1)
	for _, bp := range d.responsive {
		if bp.Column < 1 || width < bp.MinWidth || bp.MinWidth <= best {
			continue
		}
		best = bp.MinWidth
		col = bp.Column
	}
	return col
}

// syncHeader 按标题/额外区状态显示或隐藏标题行, 并写回布局声明(隐藏会清掉声明)。
func (d *Descriptions) syncHeader() {
	if d == nil || d.header == nil {
		return
	}
	m := descriptionsMetricsFor(d.size)
	hasExtra := d.extra != nil && d.extra.IsShow()
	show := d.title != "" || hasExtra
	if show {
		if d.titleLabel != nil {
			d.titleLabel.Show(true)
			if d.titleLabel.GetText() != d.title {
				d.titleLabel.SetText(d.title)
			}
			d.titleLabel.LayoutItem_SetWidth(xcc.Layout_Size_Weight, 1)
			d.titleLabel.LayoutItem_SetHeight(xcc.Layout_Size_Fixed, m.titleH)
		}
		d.header.Show(true)
		d.header.LayoutItem_SetWidth(xcc.Layout_Size_Fill, 0)
		d.header.LayoutItem_SetHeight(xcc.Layout_Size_Auto, 0)
		d.header.LayoutItem_SetMargin(0, 0, 0, m.headerGap)
	} else {
		if d.titleLabel != nil {
			d.titleLabel.Show(false)
		}
		d.header.Show(false)
		d.header.LayoutItem_SetMargin(0, 0, 0, 0)
	}
	d.headerShown = show
}

// reflowRoot 在标题行显隐 / 标题字号变化后重排自身并通知祖先。
func (d *Descriptions) reflowRoot() {
	if d == nil || !d.ready || d.LayoutEle == nil || !xc.XC_IsHXCGUI(d.Handle, xcc.XC_ELE) {
		return
	}
	d.AdjustLayout()
	descriptionsAdjustAncestors(d.Handle)
	if hwnd := xc.XWidget_GetHWND(d.Handle); hwnd != 0 {
		if hw := xc.XC_hWindowFromHWnd(hwnd); hw != 0 {
			xc.XWnd_Redraw(hw, false)
		}
	}
	d.Redraw(false)
}

// refreshBody 让列表体失效并排队重算(条目 / 列数 / 边框 / 布局 / 字号变化)。
func (d *Descriptions) refreshBody() {
	if d == nil || d.body == nil {
		return
	}
	d.body.invalidate()
}

// descriptionsAdjustAncestors 从某元素向上找最近的 ScrollArea 框架(或窗口)重排一次。
// 不要沿父链逐级 AdjustLayout: 中间层 Weight 布局在量算趟里会改写宽度导致自激
// (同 AspectRatio / Timeline 的口径)。
func descriptionsAdjustAncestors(hEle int) {
	if hEle == 0 || !xc.XC_IsHXCGUI(hEle, xcc.XC_ELE) {
		return
	}
	for p := xc.XWidget_GetParentEle(hEle); p != 0; p = xc.XWidget_GetParentEle(p) {
		if xc.XC_IsHXCGUI(p, xcc.XC_LAYOUT_FRAME) {
			xc.XEle_AdjustLayout(p)
			return
		}
		if pp := xc.XWidget_GetParentEle(p); pp != 0 && xc.XC_IsHXCGUI(pp, xcc.XC_LAYOUT_FRAME) {
			xc.XEle_AdjustLayout(pp)
			return
		}
		if xc.XC_IsHXCGUI(p, xcc.XC_WINDOW) {
			xc.XWnd_AdjustLayout(p)
			return
		}
	}
}

// ===== 列表体(自绘元素) =====

// descriptionsBody 是 Descriptions 的自绘列表体: 按当前宽度把全部项排成行并绘制。
// 高度写回自己的元素矩形与布局项(Fixed), 再通知最近的可重排祖先。
type descriptionsBody struct {
	*widget.Element
	d         *Descriptions
	lay       descriptionsLayout
	valid     bool
	measuredW int32
	appliedH  int32
	queued    bool
}

func newDescriptionsBody(d *Descriptions, w int32, hParent int) *descriptionsBody {
	ele := widget.NewElement(0, 0, w, 0, hParent)
	if ele == nil {
		return nil
	}
	b := &descriptionsBody{Element: ele, d: d}
	ele.EnableBkTransparent(true)
	ele.EnableDrawBorder(false)
	ele.EnableFocus(false)
	ele.EnableSwitchFocus(false)
	ele.EnableDrawFocus(false)
	// 纯展示元素: 不接鼠标, 点击穿透到父容器(可滚动区域 / 卡片)。
	ele.EnableMouseThrough(true)
	ele.LayoutItem_SetWidth(xcc.Layout_Size_Fill, 0)
	ele.LayoutItem_SetHeight(xcc.Layout_Size_Fixed, 0)
	ele.AddEvent_Paint(b.onPaint)
	ele.AddEvent_Size(func(hEle int, nFlags xcc.AdjustLayout_, nAdjustNo uint32, pbHandled *bool) int {
		if w := ele.GetWidth(); w > 0 && (!b.valid || b.measuredW != w) {
			b.schedule()
		}
		return 0
	})
	xui.OnThemeChangeFor(ele.Handle, func(t *xui.Theme) {
		// 主题可能改字体/字号, 布局要按新字体重量。
		b.valid = false
		b.measuredW = -1
		b.schedule()
		if xc.XC_IsHXCGUI(ele.Handle, xcc.XC_ELE) {
			ele.Redraw(false)
		}
	})
	return b
}

// invalidate 让布局失效并排队重算(条目 / 列数 / 布局 / 边框变化)。
func (b *descriptionsBody) invalidate() {
	if b == nil || b.Element == nil {
		return
	}
	b.valid = false
	b.measuredW = -1
	b.schedule()
	if xc.XC_IsHXCGUI(b.Handle, xcc.XC_ELE) {
		b.Redraw(false)
	}
}

func (b *descriptionsBody) schedule() {
	if b == nil || b.queued {
		return
	}
	b.queued = true
	app.AfterFunc(0, func() {
		b.queued = false
		b.reflow()
	})
}

// reflow 按当前宽度重算布局; 高度变化才写回并逐级重排。
func (b *descriptionsBody) reflow() {
	if b == nil || b.Element == nil || b.d == nil || !xc.XC_IsHXCGUI(b.Handle, xcc.XC_ELE) {
		return
	}
	w := b.GetWidth()
	if w <= 0 {
		return
	}
	lay, ok := b.d.computeLayout(w, xui.Current())
	if !ok {
		return
	}
	b.lay = lay
	b.measuredW = w
	b.valid = true
	if lay.height == b.appliedH {
		b.Redraw(false)
		return
	}
	b.appliedH = lay.height
	b.SetHeight(lay.height)
	b.LayoutItem_SetHeight(xcc.Layout_Size_Fixed, lay.height)
	if b.d != nil && b.d.LayoutEle != nil && xc.XC_IsHXCGUI(b.d.Handle, xcc.XC_ELE) {
		xc.XEle_AdjustLayout(b.d.Handle)
	}
	descriptionsAdjustAncestors(b.Handle)
	if hwnd := xc.XWidget_GetHWND(b.Handle); hwnd != 0 {
		if hw := xc.XC_hWindowFromHWnd(hwnd); hw != 0 {
			xc.XWnd_Redraw(hw, false)
		}
	}
	b.Redraw(false)
}

// onPaint 绘制整个列表; 宽度与已量测宽度不一致时先在绘制内算出当前布局,
// 高度同步交给下一轮消息(reflow), 避免首帧空白。
func (b *descriptionsBody) onPaint(hEle int, hDraw int, pbHandled *bool) int {
	p := xui.BeginPaint(hEle, hDraw)
	if p == nil {
		return 0
	}
	*pbHandled = true
	if b == nil || b.d == nil {
		return 0
	}
	w := p.W()
	if w <= 0 {
		return 0
	}
	t := xui.Current()
	if !b.valid || b.measuredW != w || b.lay.width != w {
		lay, ok := b.d.computeLayout(w, t)
		if !ok {
			return 0
		}
		b.lay = lay
		b.measuredW = w
		b.valid = true
		if lay.height != b.appliedH {
			b.schedule()
		}
	}
	b.lay.paint(p, t, b.d)
	return 0
}

// ===== 布局计算 =====

type descriptionsBlock struct {
	lines  []string
	x, y   int32
	width  int32
	height int32
}

type descriptionsCell struct {
	index       int
	startCol    int
	span        int
	cell        xc.RECT // 非带边框时的整格矩形(带边框时为标签格+内容格的外接)
	labelCell   xc.RECT
	contentCell xc.RECT
	label       descriptionsBlock
	content     descriptionsBlock
	colon       bool
}

type descriptionsRow struct {
	top, bottom int32
	labelRowH   int32 // 垂直带边框: 标签行高度
	cells       []descriptionsCell
}

type descriptionsLayout struct {
	width    int32
	height   int32
	column   int
	bordered bool
	vertical bool
	rows     []descriptionsRow
}

type descriptionsPlacement struct {
	index    int
	startCol int
	span     int
}

type descriptionsRowSpec struct {
	items []descriptionsPlacement
}

// descriptionsRows 按 antd getCalcRows 的口径把条目流式分成行:
//   - 跨列累加; 本行放不下时把当前项夹到剩余列并结束本行;
//   - Span = DescriptionsSpanFilled(负数) 铺满剩余列并结束本行;
//   - 每行最后一项自动补满行尾剩余列。
func descriptionsRows(items []DescriptionsItem, column int) []descriptionsRowSpec {
	if column < 1 {
		column = 1
	}
	var rows []descriptionsRowSpec
	var cur descriptionsRowSpec
	count := 0
	flush := func() {
		if len(cur.items) > 0 {
			rows = append(rows, cur)
			cur = descriptionsRowSpec{}
			count = 0
		}
	}
	for i, it := range items {
		span := it.Span
		if span < 0 {
			cur.items = append(cur.items, descriptionsPlacement{index: i, startCol: count, span: 1})
			flush()
			continue
		}
		if span == 0 {
			span = 1
		}
		if count+span >= column {
			eff := span
			if count+span > column {
				eff = column - count
			}
			cur.items = append(cur.items, descriptionsPlacement{index: i, startCol: count, span: eff})
			flush()
			continue
		}
		cur.items = append(cur.items, descriptionsPlacement{index: i, startCol: count, span: span})
		count += span
	}
	flush()
	for ri := range rows {
		sum := 0
		for _, p := range rows[ri].items {
			sum += p.span
		}
		if sum < column && len(rows[ri].items) > 0 {
			rows[ri].items[len(rows[ri].items)-1].span += column - sum
		}
	}
	return rows
}

// descriptionsFont 返回正文字体(标签与内容同字号 14, 常规字重)。
func descriptionsFont(t *xui.Theme) int {
	if t == nil {
		return 0
	}
	spec := t.FontDefault
	spec.Size = descriptionsTextSize
	spec.Bold = false
	return xui.FontHandle(spec)
}

// descriptionsMaxLineWidth 返回多行文本中最长一行的单行宽度。
func descriptionsMaxLineWidth(text string, font int) int32 {
	if text == "" || font == 0 {
		return 0
	}
	w := int32(0)
	for _, para := range strings.Split(text, "\n") {
		if pw := xui.TextWidth(para, font); pw > w {
			w = pw
		}
	}
	return w
}

// descriptionsWrapLines 按词折行: 先按显式 \n 分段, 再按空格贪心装行, 单词超宽时按字符硬切。
// 空串或无可用宽度返回 nil(不占行高)。不用 DrawText 自带换行: 它按字符切, 英文单词会被拦腰断开。
func descriptionsWrapLines(text string, font int, width int32) []string {
	if text == "" || font == 0 || width <= 0 {
		return nil
	}
	var out []string
	for _, para := range strings.Split(text, "\n") {
		words := strings.Split(para, " ")
		cur := ""
		for _, word := range words {
			cand := word
			if cur != "" {
				cand = cur + " " + word
			}
			if xui.TextWidth(cand, font) <= width {
				cur = cand
				continue
			}
			if cur != "" {
				out = append(out, cur)
			}
			if xui.TextWidth(word, font) <= width {
				cur = word
				continue
			}
			cur = ""
			for _, r := range word {
				next := cur + string(r)
				if cur != "" && xui.TextWidth(next, font) > width {
					out = append(out, cur)
					cur = string(r)
				} else {
					cur = next
				}
			}
		}
		out = append(out, cur)
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// computeLayout 按当前宽度与主题算出全部条目几何与总高度。
func (d *Descriptions) computeLayout(width int32, t *xui.Theme) (descriptionsLayout, bool) {
	lay := descriptionsLayout{
		width:    width,
		column:   d.resolvedColumn(width),
		bordered: d.bordered,
		vertical: d.layout == DescriptionsVertical,
	}
	if width <= 0 {
		return lay, false
	}
	n := lay.column
	if n < 1 {
		n = 1
		lay.column = 1
	}
	m := descriptionsMetricsFor(d.size)
	font := descriptionsFont(t)
	colonW := int32(0)
	if font != 0 {
		colonW = xui.TextWidth(":", font)
	}
	lineH := descriptionsLineH
	rowsSpec := descriptionsRows(d.items, n)

	// 列边界(非带边框: n 列; 带边框水平: 2n 个子列; 带边框垂直: n 列)。
	edges := func(k int32) int32 { return int32(int64(width) * int64(k) / int64(n)) }
	var edges2 []int32
	if lay.bordered && !lay.vertical {
		edges2 = make([]int32, 2*n+1)
		for i := 0; i <= 2*n; i++ {
			edges2[i] = int32(int64(width) * int64(i) / int64(2*n))
		}
	}

	switch {
	case lay.bordered && !lay.vertical:
		// 水平带边框: 每项占 标签格(1 子列) + 内容格(2*span-1 子列)。
		y := int32(0)
		for _, spec := range rowsSpec {
			cells := make([]descriptionsCell, len(spec.items))
			maxTextH := int32(0)
			for ci, pl := range spec.items {
				item := d.items[pl.index]
				lx0, lx1 := edges2[pl.startCol*2], edges2[pl.startCol*2+1]
				cx0, cx1 := edges2[pl.startCol*2+1], edges2[(pl.startCol+pl.span)*2]
				lw := lx1 - lx0 - 2*m.padH
				cw := cx1 - cx0 - 2*m.padH
				ll := descriptionsWrapLines(item.Label, font, lw)
				cl := descriptionsWrapLines(item.Content, font, cw)
				lh := int32(len(ll)) * lineH
				ch := int32(len(cl)) * lineH
				if lh > maxTextH {
					maxTextH = lh
				}
				if ch > maxTextH {
					maxTextH = ch
				}
				cells[ci] = descriptionsCell{
					index:       pl.index,
					startCol:    pl.startCol,
					span:        pl.span,
					labelCell:   xc.RECT{Left: lx0, Right: lx1},
					contentCell: xc.RECT{Left: cx0, Right: cx1},
					label:       descriptionsBlock{lines: ll, width: lw, height: lh},
					content:     descriptionsBlock{lines: cl, width: cw, height: ch},
				}
			}
			rowH := maxTextH + 2*m.padV
			row := descriptionsRow{top: y, bottom: y + rowH, cells: cells}
			for ci := range row.cells {
				c := &row.cells[ci]
				c.labelCell.Top, c.labelCell.Bottom = row.top, row.bottom
				c.contentCell.Top, c.contentCell.Bottom = row.top, row.bottom
				c.label.x = c.labelCell.Left + m.padH
				c.label.y = row.top + m.padV + (maxTextH-c.label.height)/2
				c.content.x = c.contentCell.Left + m.padH
				c.content.y = row.top + m.padV + (maxTextH-c.content.height)/2
				c.cell = xc.RECT{Left: c.labelCell.Left, Top: row.top, Right: c.contentCell.Right, Bottom: row.bottom}
			}
			lay.rows = append(lay.rows, row)
			y += rowH
		}
		lay.height = y

	case lay.bordered && lay.vertical:
		// 垂直带边框: 每行先标签行再内容行, 同列宽的标签/内容各自垂直居中。
		y := int32(0)
		for _, spec := range rowsSpec {
			cells := make([]descriptionsCell, len(spec.items))
			maxLabelH, maxContentH := int32(0), int32(0)
			for ci, pl := range spec.items {
				item := d.items[pl.index]
				x0, x1 := edges(int32(pl.startCol)), edges(int32(pl.startCol+pl.span))
				iw := x1 - x0 - 2*m.padH
				ll := descriptionsWrapLines(item.Label, font, iw)
				cl := descriptionsWrapLines(item.Content, font, iw)
				lh := int32(len(ll)) * lineH
				ch := int32(len(cl)) * lineH
				if lh > maxLabelH {
					maxLabelH = lh
				}
				if ch > maxContentH {
					maxContentH = ch
				}
				cells[ci] = descriptionsCell{
					index:       pl.index,
					startCol:    pl.startCol,
					span:        pl.span,
					labelCell:   xc.RECT{Left: x0, Right: x1},
					contentCell: xc.RECT{Left: x0, Right: x1},
					label:       descriptionsBlock{lines: ll, width: iw, height: lh},
					content:     descriptionsBlock{lines: cl, width: iw, height: ch},
				}
			}
			labelRowH := maxLabelH + 2*m.padV
			contentRowH := maxContentH + 2*m.padV
			row := descriptionsRow{top: y, bottom: y + labelRowH + contentRowH, labelRowH: labelRowH, cells: cells}
			for ci := range row.cells {
				c := &row.cells[ci]
				c.labelCell.Top, c.labelCell.Bottom = row.top, row.top+labelRowH
				c.contentCell.Top, c.contentCell.Bottom = row.top+labelRowH, row.bottom
				c.label.x = c.labelCell.Left + m.padH
				c.label.y = row.top + m.padV + (maxLabelH-c.label.height)/2
				c.content.x = c.contentCell.Left + m.padH
				c.content.y = row.top + labelRowH + m.padV + (maxContentH-c.content.height)/2
				c.cell = xc.RECT{Left: c.labelCell.Left, Top: row.top, Right: c.labelCell.Right, Bottom: row.bottom}
			}
			lay.rows = append(lay.rows, row)
			y = row.bottom
		}
		lay.height = y

	case !lay.bordered && !lay.vertical:
		// 无边框水平: 标签与内容同一行, 单元格宽 = 跨列宽 - 行内右间距(本行末项不留)。
		y := int32(0)
		for ri, spec := range rowsSpec {
			cells := make([]descriptionsCell, len(spec.items))
			rowTop := y
			maxH := int32(0)
			for ci, pl := range spec.items {
				item := d.items[pl.index]
				cellX := edges(int32(pl.startCol))
				cellW := edges(int32(pl.startCol+pl.span)) - cellX
				if ci < len(spec.items)-1 {
					cellW -= m.colGap
				}
				if cellW < 1 {
					cellW = 1
				}
				innerW := cellW
				colonOn := d.colon && item.Label != ""
				var lb, cb descriptionsBlock
				if item.Label == "" {
					cb = descriptionsBlock{
						lines: descriptionsWrapLines(item.Content, font, innerW),
						x:     cellX, y: rowTop, width: innerW,
					}
					cb.height = int32(len(cb.lines)) * lineH
				} else {
					reserve := descriptionsLabelGap
					if colonOn {
						reserve = descriptionsColonLeft + colonW + descriptionsColonRight
					}
					natural := descriptionsMaxLineWidth(item.Label, font) + reserve
					maxLabel := innerW * 6 / 10
					if maxLabel < 24 && innerW > 0 {
						maxLabel = innerW
					}
					labelColW := natural
					if labelColW > maxLabel {
						labelColW = maxLabel
					}
					if labelColW > innerW {
						labelColW = innerW
					}
					if labelColW < 1 {
						labelColW = 1
					}
					labelWrap := labelColW - reserve
					if labelWrap < 1 {
						labelWrap = 1
					}
					lb = descriptionsBlock{
						lines: descriptionsWrapLines(item.Label, font, labelWrap),
						x:     cellX, y: rowTop, width: labelWrap,
					}
					lb.height = int32(len(lb.lines)) * lineH
					contentX := cellX + labelColW
					contentW := innerW - labelColW
					cb = descriptionsBlock{
						lines: descriptionsWrapLines(item.Content, font, contentW),
						x:     contentX, y: rowTop, width: contentW,
					}
					cb.height = int32(len(cb.lines)) * lineH
				}
				itemH := lb.height
				if cb.height > itemH {
					itemH = cb.height
				}
				if itemH > maxH {
					maxH = itemH
				}
				cells[ci] = descriptionsCell{
					index:    pl.index,
					startCol: pl.startCol,
					span:     pl.span,
					cell:     xc.RECT{Left: cellX, Top: rowTop, Right: cellX + cellW, Bottom: rowTop + itemH},
					label:    lb,
					content:  cb,
					colon:    colonOn,
				}
			}
			row := descriptionsRow{top: rowTop, bottom: rowTop + maxH, cells: cells}
			for ci := range row.cells {
				row.cells[ci].cell.Bottom = row.bottom
			}
			lay.rows = append(lay.rows, row)
			y = row.bottom
			if ri < len(rowsSpec)-1 {
				y += m.itemBottom
			}
		}
		lay.height = y

	default:
		// 无边框垂直: 每行标签在上、内容在下; 同行内容按最高标签对齐。
		y := int32(0)
		for ri, spec := range rowsSpec {
			cells := make([]descriptionsCell, len(spec.items))
			rowTop := y
			maxLabelH, maxContentH := int32(0), int32(0)
			type raw struct {
				lb, cb       descriptionsBlock
				cellX, cellW int32
				colon        bool
			}
			raws := make([]raw, len(spec.items))
			for ci, pl := range spec.items {
				item := d.items[pl.index]
				cellX := edges(int32(pl.startCol))
				cellW := edges(int32(pl.startCol+pl.span)) - cellX
				if ci < len(spec.items)-1 {
					cellW -= m.colGap
				}
				if cellW < 1 {
					cellW = 1
				}
				colonOn := d.colon && item.Label != ""
				labelWrap := cellW
				if colonOn {
					labelWrap -= descriptionsColonLeft + colonW
				}
				ll := descriptionsWrapLines(item.Label, font, labelWrap)
				cl := descriptionsWrapLines(item.Content, font, cellW)
				lh := int32(len(ll)) * lineH
				ch := int32(len(cl)) * lineH
				if lh > maxLabelH {
					maxLabelH = lh
				}
				if ch > maxContentH {
					maxContentH = ch
				}
				raws[ci] = raw{
					lb:    descriptionsBlock{lines: ll, x: cellX, y: rowTop, width: labelWrap, height: lh},
					cb:    descriptionsBlock{lines: cl, x: cellX, width: cellW, height: ch},
					cellX: cellX, cellW: cellW, colon: colonOn,
				}
			}
			gap := int32(0)
			if maxLabelH > 0 && maxContentH > 0 {
				gap = descriptionsVerticalGap
			}
			rowH := maxLabelH + gap + maxContentH
			for ci := range raws {
				r := raws[ci]
				r.cb.y = rowTop + maxLabelH + gap
				cells[ci] = descriptionsCell{
					index:    spec.items[ci].index,
					startCol: spec.items[ci].startCol,
					span:     spec.items[ci].span,
					cell:     xc.RECT{Left: r.cellX, Top: rowTop, Right: r.cellX + r.cellW, Bottom: rowTop + rowH},
					label:    r.lb,
					content:  r.cb,
					colon:    r.colon,
				}
			}
			row := descriptionsRow{top: rowTop, bottom: rowTop + rowH, cells: cells}
			lay.rows = append(lay.rows, row)
			y = row.bottom
			if ri < len(rowsSpec)-1 {
				y += m.itemBottom
			}
		}
		lay.height = y
	}
	return lay, true
}

// ===== 绘制 =====

func descriptionsDrawBlock(p *xui.Painter, blk descriptionsBlock, font int, color xui.Color) {
	if font == 0 || len(blk.lines) == 0 {
		return
	}
	p.Draw.SetFont(font)
	y := blk.y
	for _, line := range blk.lines {
		if line != "" {
			rc := xc.RECT{Left: blk.x, Top: y, Right: blk.x + blk.width, Bottom: y + descriptionsLineH}
			p.Text(line, &rc, color, xcc.TextAlignFlag_Left|xcc.TextAlignFlag_Vcenter|xcc.TextFormatFlag_NoWrap)
		}
		y += descriptionsLineH
	}
}

// paint 按算好的几何绘制列表(无边框只画文字; 带边框先铺标签底再画网格与文字)。
func (lay *descriptionsLayout) paint(p *xui.Painter, t *xui.Theme, d *Descriptions) {
	if len(lay.rows) == 0 || lay.width <= 0 || lay.height <= 0 {
		return
	}
	font := descriptionsFont(t)
	labelColor := t.MutedForeground
	contentColor := t.Foreground

	if lay.bordered {
		radius := t.RadiusLg()
		border := t.Border
		labelBg := t.Muted
		lastRow := len(lay.rows) - 1

		// 1. 标签格底色(只有贴着表格外缘的角收圆角)。
		for ri := range lay.rows {
			row := &lay.rows[ri]
			for ci := range row.cells {
				c := &row.cells[ci]
				var corners xui.Corners
				if !lay.vertical {
					if ri == 0 && c.startCol == 0 {
						corners.TopLeft = radius
					}
					if ri == lastRow && c.startCol == 0 {
						corners.BottomLeft = radius
					}
				} else if ri == 0 {
					if c.startCol == 0 {
						corners.TopLeft = radius
					}
					if c.startCol+c.span == lay.column {
						corners.TopRight = radius
					}
				}
				p.FillRoundCorners(&c.labelCell, labelBg, corners)
			}
		}

		// 2. 网格线(画在底色之上、文字之下)。
		for ri := range lay.rows {
			row := &lay.rows[ri]
			if !lay.vertical {
				// 水平带边框: 每项 标签格与内容格之间的竖线 + 内容格右缘竖线(表格最右不画)。
				for ci := range row.cells {
					c := &row.cells[ci]
					p.Line(c.labelCell.Right, row.top, c.labelCell.Right, row.bottom, border, 1)
					if c.contentCell.Right < lay.width {
						p.Line(c.contentCell.Right, row.top, c.contentCell.Right, row.bottom, border, 1)
					}
				}
			} else {
				// 垂直带边框: 标签行与内容行之间的横线 + 项与项之间的竖线。
				sepY := row.top + row.labelRowH
				p.Line(0, sepY, lay.width, sepY, border, 1)
				for ci := 1; ci < len(row.cells); ci++ {
					x := row.cells[ci].labelCell.Left
					p.Line(x, row.top, x, row.bottom, border, 1)
				}
			}
			if ri < lastRow {
				p.Line(0, row.bottom, lay.width, row.bottom, border, 1)
			}
		}

		// 3. 外边框(圆角)。
		p.StrokeRound(&p.Rc, border, radius, 1)
	}

	// 4. 文字(冒号只出现在无边框形态, 画在最后一行标签文字之后)。
	colonFont := font
	for ri := range lay.rows {
		row := &lay.rows[ri]
		for ci := range row.cells {
			c := &row.cells[ci]
			descriptionsDrawBlock(p, c.label, font, labelColor)
			if c.colon && len(c.label.lines) > 0 {
				last := c.label.lines[len(c.label.lines)-1]
				lw := xui.TextWidth(last, colonFont)
				y := c.label.y + int32(len(c.label.lines)-1)*descriptionsLineH
				rc := xc.RECT{
					Left: c.label.x + lw + descriptionsColonLeft, Top: y,
					Right: c.label.x + lw + descriptionsColonLeft + descriptionsColonWidth(colonFont), Bottom: y + descriptionsLineH,
				}
				p.Draw.SetFont(font)
				p.Text(":", &rc, labelColor, xcc.TextAlignFlag_Left|xcc.TextAlignFlag_Vcenter|xcc.TextFormatFlag_NoWrap)
			}
			descriptionsDrawBlock(p, c.content, font, contentColor)
		}
	}
}

// descriptionsColonWidth 返回冒号字符串的宽度(量不到时给一个保守值)。
func descriptionsColonWidth(font int) int32 {
	if w := xui.TextWidth(":", font); w > 0 {
		return w
	}
	return 4
}
