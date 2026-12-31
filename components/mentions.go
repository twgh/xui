package ui

import (
	"math"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/twgh/xcgui/app"
	"github.com/twgh/xcgui/widget"
	"github.com/twgh/xcgui/window"
	"github.com/twgh/xcgui/xc"
	"github.com/twgh/xcgui/xcc"
	"github.com/twgh/xui"
	"github.com/twgh/xui/icons"
)

// 提及(Mentions)几何(逻辑像素), 对齐 shadcn 弹层 / ComboboxItem 口径:
// 条目 h-7(28)、内容四周 p-1(4)、列表高上限 250(antd dropdownHeight)、空态高 40。
const (
	mentionsPad     int32 = 4
	mentionsRowH    int32 = 28
	mentionsEmptyH  int32 = 40
	mentionsMaxList int32 = 250
	mentionsMinW    int32 = 180
	mentionsGap     int32 = 4
	mentionsRowPadX int32 = 8
	// mentionsPadY 是多行文本框的上下内边距: 5 + 行高 22 + 5 = 32, 单行默认高刚好装下,
	// 不会因多出 1~2px 让原生滚动条常驻(默认 6 时内容高 34 > 32, 空文本也出滚动条)。
	mentionsPadY     = 5
	mentionsEmptyMsg = "没有找到结果。"
	mentionsLoadMsg  = "加载中..."
)

// MentionsItem 是一条可提及的候选项。Value 是选中后插入 prefix 后面的值(默认过滤匹配它),
// Label 是下拉显示文字(空则回落 Value), Disabled 条目可见但不可选 / 不可高亮。
type MentionsItem struct {
	Value    string
	Label    string
	Disabled bool
}

func (it MentionsItem) label() string {
	if it.Label != "" {
		return it.Label
	}
	return it.Value
}

// MentionsPlacement 是提及弹层的展开方位(对应 antd placement)。
type MentionsPlacement int

const (
	MentionsPlacementBottom MentionsPlacement = iota // 默认: 锚定前缀所在行下方
	MentionsPlacementTop                             // 锚定前缀所在行上方
)

// MentionsEntity 是 ParseMentions 解析出的一条提及(对应 antd Mentions.getMentions 的返回值)。
type MentionsEntity struct {
	Prefix string
	Value  string
}

// Mentions 提及输入框 —— 多行文本输入中按前缀(默认 "@")触发候选列表, 选中后把触发词
// 整段替换为 prefix+Value+split, 光标落在分隔符之后。
//
// 载体是 Input 的多行原生 Edit(输入法 / 选区 / 右键全原生), 壳体 / 焦点环 / 校验环 /
// 禁用态全部复用 Input; 弹层复用 popoverPanel(非激活, 不抢文本框焦点) + ScrollArea。
// 视觉对齐 shadcn Textarea 壳体 + Popover 卡片 + ComboboxItem 条目, 交互语义取自 antd
// mentions(prefix / split / filterOption / validateSearch / onSearch / onSelect / placement
// / autoSize / allowClear / getMentions)。
//
// 事件契约:
//   - 键入: OnChange(text) → 按光标前触发词测量 → 有效且搜索词 / 前缀变化时 OnSearch(search, prefix);
//   - 选中条目: 替换 [前缀, 光标) → OnChange(新文本)(文本变化时) → OnSelect(item, prefix),
//     不触发 OnSearch;
//   - 清除钮: OnChange("") → OnClear();
//   - SetValue / SetItems / SetLoading 程序化调用不触发回调。
type Mentions struct {
	*Input

	// 配置(选项在构造时写入, 之后通过方法修改)
	items        []MentionsItem
	prefixes     []string
	split        string
	filter       func(input string, item MentionsItem) bool
	filterOff    bool
	validate     func(search, split string) bool
	placeholder  string
	emptyText    string
	placement    MentionsPlacement
	clear        bool
	loading      bool
	autoSize     bool
	minRows      int32
	maxRows      int32
	initialText  string
	autoFocus    bool
	initDisable  bool
	initInvalid  bool
	initReadOnly bool

	changes  []func(string)
	searches []func(string, string)
	selects  []func(MentionsItem, string)
	clears   []func()
	opens    []func(bool)
	focuses  []func()
	blurs    []func()
	enters   []func()

	// 触发测量状态
	measuring         bool
	measureText       string
	measurePrefix     string
	measureLocation   int // 前缀在文本里的 rune 下标
	active            int32
	escDismissed      bool
	hasLastSearch     bool
	lastSearchText    string
	lastSearchPrefix  string
	suppress          bool
	measurePending    bool
	suppressEnterChar bool // 弹层打开时 Enter 已被消费: 吞掉紧随其后的 WM_CHAR 换行

	// 弹层
	built      bool
	dying      bool
	panel      *popoverPanel
	scroll     *ScrollArea
	stack      *widget.LayoutEle
	rows       []*mentionsRow
	empty      *widget.Element
	loadingRow *widget.Element
	lastAbove  bool
	popupW     int32

	// 自动高度
	fitPending bool
	fitting    bool
	minH       int32

	// 宿主窗口监听
	hostWatched bool
	hostWindow  int
	hostWheelID int
}

type mentionsRow struct {
	item   MentionsItem
	ele    *widget.Element
	shown  bool
	active bool
}

// MentionsOption 提及配置项。
type MentionsOption func(*Mentions)

// WithMentionsItems 设置候选项列表。
func WithMentionsItems(items []MentionsItem) MentionsOption {
	return func(m *Mentions) { m.items = append([]MentionsItem(nil), items...) }
}

// WithMentionsValue 设置初始文本(对应 defaultValue)。
func WithMentionsValue(s string) MentionsOption {
	return func(m *Mentions) { m.initialText = s }
}

// WithMentionsPlaceholder 设置占位文本。
func WithMentionsPlaceholder(s string) MentionsOption {
	return func(m *Mentions) { m.placeholder = s }
}

// WithMentionsNotFound 设置无匹配候选时的空态文案(对应 notFoundContent), 默认 "没有找到结果。"。
func WithMentionsNotFound(s string) MentionsOption {
	return func(m *Mentions) { m.emptyText = s }
}

// WithMentionsPrefix 设置触发前缀(对应 prefix), 默认 "@"; 可传多个, 触发时取光标前最靠后的一个。
func WithMentionsPrefix(prefixes ...string) MentionsOption {
	return func(m *Mentions) { m.prefixes = mentionsNormalizePrefixes(prefixes) }
}

// WithMentionsSplit 设置选中项前后分隔符(对应 split), 默认 " "(选中后带一个空格);
// 传空串关闭分隔符。
func WithMentionsSplit(sep string) MentionsOption {
	return func(m *Mentions) { m.split = sep }
}

// WithMentionsFilter 自定义过滤规则(对应 filterOption 函数): input 是前缀后的搜索词,
// item 是候选; 返回 true 保留。未设置时默认按 Value 不区分大小写包含匹配。
func WithMentionsFilter(fn func(input string, item MentionsItem) bool) MentionsOption {
	return func(m *Mentions) {
		m.filter = fn
		m.filterOff = false
	}
}

// WithMentionsFilterOff 关闭内置过滤(对应 filterOption=false): 显示全部候选,
// 由 OnSearch / SetItems 决定列表。
func WithMentionsFilterOff() MentionsOption {
	return func(m *Mentions) {
		m.filterOff = true
		m.filter = nil
	}
}

// WithMentionsValidateSearch 自定义触发校验(对应 validateSearch(text, split)): 返回 true
// 表示该搜索词有效(弹层保持打开); 默认校验搜索词不包含 split。
func WithMentionsValidateSearch(fn func(search, split string) bool) MentionsOption {
	return func(m *Mentions) { m.validate = fn }
}

// WithMentionsPlacement 设置弹层展开方位(对应 placement): 默认锚定前缀所在行下方。
func WithMentionsPlacement(p MentionsPlacement) MentionsOption {
	return func(m *Mentions) { m.placement = p }
}

// WithMentionsAutoSize 开启 / 关闭随内容自动长高(对应 autoSize), 默认关; 不传参数 = 开启。
func WithMentionsAutoSize(on ...bool) MentionsOption {
	return func(m *Mentions) { m.autoSize = boolArg(on, true) }
}

// WithMentionsRows 设置最小显示行数(autoSize 时的 minRows; 也可单独用于抬高最小高度)。
func WithMentionsRows(n int32) MentionsOption {
	return func(m *Mentions) {
		if n > 0 {
			m.minRows = n
		}
	}
}

// WithMentionsMaxRows 设置最大显示行数(autoSize 时的 maxRows; 超过后封顶并恢复滚动)。
func WithMentionsMaxRows(n int32) MentionsOption {
	return func(m *Mentions) {
		if n > 0 {
			m.maxRows = n
		}
	}
}

// WithMentionsAutoFocus 创建后首帧聚焦文本框(对应 autoFocus)。
func WithMentionsAutoFocus() MentionsOption {
	return func(m *Mentions) { m.autoFocus = true }
}

// WithMentionsClear 显示清除钮(对应 allowClear, 默认 false; 不传参数 = 开启):
// 多行形态画在右上角首行位置, 有文本且悬停 / 聚焦显示, 点击清空并关闭弹层。
func WithMentionsClear(on ...bool) MentionsOption {
	return func(m *Mentions) { m.clear = boolArg(on, true) }
}

// WithMentionsLoading 切换加载态(对应 loading): 弹层只显示一条禁用的"加载中..."行,
// 不可选 / 不可高亮, Enter 被吞掉不换行; 不传参数 = 开启。
func WithMentionsLoading(on ...bool) MentionsOption {
	return func(m *Mentions) { m.loading = boolArg(on, true) }
}

// WithMentionsInvalid 初始即校验失败态(destructive 边框 + 红环)。
func WithMentionsInvalid() MentionsOption {
	return func(m *Mentions) { m.initInvalid = true }
}

// WithMentionsDisabled 初始即禁用。
func WithMentionsDisabled() MentionsOption {
	return func(m *Mentions) { m.initDisable = true }
}

// WithMentionsReadOnly 初始即只读(可聚焦 / 选中复制, 但不触发提及、不可选条目、不可编辑)。
func WithMentionsReadOnly() MentionsOption {
	return func(m *Mentions) { m.initReadOnly = true }
}

// WithMentionsOnChange 注册文本变化回调(键入 / 选中回填 / 清除导致文本变化时)。
func WithMentionsOnChange(fn func(text string)) MentionsOption {
	return func(m *Mentions) {
		if fn != nil {
			m.changes = append(m.changes, fn)
		}
	}
}

// WithMentionsOnSearch 注册搜索回调(对应 onSearch): 有效触发且搜索词 / 前缀变化时触发,
// 可用于异步更新候选(回调里 SetLoading / SetItems)。
func WithMentionsOnSearch(fn func(text, prefix string)) MentionsOption {
	return func(m *Mentions) {
		if fn != nil {
			m.searches = append(m.searches, fn)
		}
	}
}

// WithMentionsOnSelect 注册选中候选回调(对应 onSelect)。
func WithMentionsOnSelect(fn func(item MentionsItem, prefix string)) MentionsOption {
	return func(m *Mentions) {
		if fn != nil {
			m.selects = append(m.selects, fn)
		}
	}
}

// WithMentionsOnClear 注册清除钮回调(对应 onClear)。
func WithMentionsOnClear(fn func()) MentionsOption {
	return func(m *Mentions) {
		if fn != nil {
			m.clears = append(m.clears, fn)
		}
	}
}

// WithMentionsOnFocus 注册获得焦点回调。
func WithMentionsOnFocus(fn func()) MentionsOption {
	return func(m *Mentions) {
		if fn != nil {
			m.focuses = append(m.focuses, fn)
		}
	}
}

// WithMentionsOnBlur 注册失去焦点回调。
func WithMentionsOnBlur(fn func()) MentionsOption {
	return func(m *Mentions) {
		if fn != nil {
			m.blurs = append(m.blurs, fn)
		}
	}
}

// WithMentionsOnOpenChange 注册弹层开合回调(只在状态真实变化时触发)。
func WithMentionsOnOpenChange(fn func(open bool)) MentionsOption {
	return func(m *Mentions) {
		if fn != nil {
			m.opens = append(m.opens, fn)
		}
	}
}

// WithMentionsOnPressEnter 注册回车回调(弹层未打开时按 Enter 触发, 原生换行照常;
// 对应 antd 透传的 onPressEnter)。
func WithMentionsOnPressEnter(fn func()) MentionsOption {
	return func(m *Mentions) {
		if fn != nil {
			m.enters = append(m.enters, fn)
		}
	}
}

func boolArg(on []bool, def bool) bool {
	if len(on) == 0 {
		return def
	}
	return on[0]
}

func mentionsNormalizePrefixes(prefixes []string) []string {
	out := make([]string, 0, len(prefixes))
	for _, p := range prefixes {
		if p != "" {
			out = append(out, p)
		}
	}
	if len(out) == 0 {
		out = append(out, "@")
	}
	return out
}

// NewMentions 创建提及输入框。cy <= 0 时默认高 32(单行高); 开启 WithMentionsAutoSize 后
// 按内容自动长高。cx 传 0 时按父级 Fill(放卡片里通常配 xui.ItemFill)。
func NewMentions(x, y, cx, cy int32, hParent int, opts ...MentionsOption) *Mentions {
	if cy <= 0 {
		cy = 32
	}
	m := &Mentions{
		prefixes:  []string{"@"},
		split:     " ",
		emptyText: mentionsEmptyMsg,
		active:    -1,
		minH:      cy,
	}
	for _, o := range opts {
		if o != nil {
			o(m)
		}
	}
	if len(m.prefixes) == 0 {
		m.prefixes = []string{"@"}
	}
	if m.emptyText == "" {
		m.emptyText = mentionsEmptyMsg
	}

	inOpts := []InputOption{
		WithMultiline(),
		WithPlaceholder(m.placeholder),
		func(in *Input) { in.padY = mentionsPadY },
	}
	if m.initInvalid {
		inOpts = append(inOpts, WithInputInvalid())
	}
	if m.initReadOnly {
		inOpts = append(inOpts, WithInputReadOnly())
	}
	if m.clear {
		inOpts = append(inOpts, WithClearButton())
	}
	in := NewInput(x, y, cx, cy, hParent, inOpts...)
	if in == nil {
		return nil
	}
	m.Input = in

	// 文本变化: 先广播 OnChange, 再按光标前触发词重测(同步一次 + 延迟兜底光标位置)。
	in.OnChange(func(text string) {
		if m.suppress {
			return
		}
		m.escDismissed = false
		m.emitChange(text)
		m.scheduleFit()
		m.syncMeasure()
		m.scheduleMeasure()
	})
	m.AddEvent_Edit_Pos_Changed(func(hEle int, iPos int32, pbHandled *bool) int {
		if m.suppress {
			return 0
		}
		m.scheduleMeasure()
		return 0
	})
	m.AddEvent_KeyDown(m.onKeyDown)
	m.AddEvent_Char(func(hEle int, wParam, lParam uintptr, pbHandled *bool) int {
		// 多行 Edit 的 Enter 在 KeyDown 之后还会翻译出 WM_CHAR('\r'); 弹层打开时
		// KeyDown 已吞掉 Enter, 这里把随后的换行字符也吞掉(否则选中回填后文本末尾多一个换行)。
		if m.suppressEnterChar && (wParam == '\r' || wParam == '\n') {
			m.suppressEnterChar = false
			if pbHandled != nil {
				*pbHandled = true
			}
		}
		return 0
	})
	m.AddEvent_LButtonUp(func(hEle int, nFlags int, pPt *xc.POINT, pbHandled *bool) int {
		if !m.suppress {
			m.scheduleMeasure()
		}
		return 0
	})
	m.AddEvent_SetFocus(func(hEle int, pbHandled *bool) int {
		m.emitFocus()
		return 0
	})
	m.AddEvent_KillFocus(func(hEle int, pbHandled *bool) int {
		m.escDismissed = false
		if m.measuring || m.IsOpen() {
			m.stopMeasure()
		}
		m.emitBlur()
		return 0
	})
	m.AddEvent_Size(func(hEle int, nFlags xcc.AdjustLayout_, nAdjustNo uint32, pbHandled *bool) int {
		if m.autoSize {
			m.scheduleFit()
		}
		return 0
	})
	m.AddEvent_Destroy(func(hEle int, pbHandled *bool) int {
		m.dying = true
		if m.hostWheelID != 0 && m.hostWindow != 0 && xc.XC_IsHXCGUI(m.hostWindow, xcc.XC_WINDOW) {
			if w := window.NewByHandle(m.hostWindow); w != nil {
				w.RemoveEvent(xcc.WM_MOUSEWHEEL, m.hostWheelID)
			}
		}
		m.hostWheelID, m.hostWindow = 0, 0
		if m.loadingRow != nil {
			xui.Spin(m.loadingRow.Handle, false)
		}
		if m.panel != nil {
			m.panel.Destroy()
		}
		m.panel, m.scroll, m.stack, m.rows, m.empty, m.loadingRow = nil, nil, nil, nil, nil, nil
		return 0
	})
	xui.OnThemeChangeFor(m.Handle, func(t *xui.Theme) {
		if m.autoSize {
			m.scheduleFit()
		}
	})
	if m.clear {
		in.onClearClick = func() { m.emitClear() }
	}
	m.watchHost()
	if m.autoSize && m.maxRows <= 0 {
		// 自动长高且无上限时内容永远装得下: 关掉原生滚动条(同 Textarea, 避免长高那一帧闪现)。
		in.EnableAutoShowScrollBar(false)
		if h := in.GetScrollBarHObj(); h != nil {
			h.Show(false)
		}
		if v := in.GetScrollBarVObj(); v != nil {
			v.Show(false)
		}
	}
	if m.initialText != "" {
		m.suppress = true
		in.SetText(m.initialText)
		m.suppress = false
	}
	if m.initDisable {
		in.SetDisabled(true)
	}
	if m.autoSize {
		m.scheduleFit()
	}
	if m.autoFocus {
		app.AfterFunc(0, func() {
			if m != nil && !m.dying && xc.XC_IsHXCGUI(m.Handle, xcc.XC_ELE) && !m.Disabled() {
				m.Focus()
			}
		})
	}
	return m
}

// ===== 回调广播 =====

func (m *Mentions) emitChange(text string) {
	if m == nil {
		return
	}
	for _, fn := range m.changes {
		fn(text)
	}
}

func (m *Mentions) emitSearch(text, prefix string) {
	if m == nil {
		return
	}
	for _, fn := range m.searches {
		fn(text, prefix)
	}
}

func (m *Mentions) emitSelect(item MentionsItem, prefix string) {
	if m == nil {
		return
	}
	for _, fn := range m.selects {
		fn(item, prefix)
	}
}

func (m *Mentions) emitClear() {
	if m == nil {
		return
	}
	for _, fn := range m.clears {
		fn()
	}
}

func (m *Mentions) emitOpenChange(open bool) {
	if m == nil {
		return
	}
	for _, fn := range m.opens {
		fn(open)
	}
}

func (m *Mentions) emitFocus() {
	if m == nil {
		return
	}
	for _, fn := range m.focuses {
		fn()
	}
}

func (m *Mentions) emitBlur() {
	if m == nil {
		return
	}
	for _, fn := range m.blurs {
		fn()
	}
}

func (m *Mentions) emitPressEnter() {
	if m == nil {
		return
	}
	for _, fn := range m.enters {
		fn()
	}
}

// ===== 运行时 API =====

// Value 返回当前文本。
func (m *Mentions) Value() string {
	if m == nil || m.Input == nil {
		return ""
	}
	return m.Input.Value()
}

// SetValue 程序化设置文本(不触发 OnChange / OnSearch / OnSelect; 关闭弹层并重算自动高度)。
func (m *Mentions) SetValue(s string) *Mentions {
	if m == nil || m.Input == nil {
		return m
	}
	m.suppress = true
	m.Input.SetValue(s)
	m.suppress = false
	m.escDismissed = false
	m.stopMeasure()
	m.scheduleFit()
	m.Redraw(false)
	return m
}

// Items 返回当前候选列表的副本。
func (m *Mentions) Items() []MentionsItem {
	if m == nil {
		return nil
	}
	return append([]MentionsItem(nil), m.items...)
}

// SetItems 替换候选列表(异步搜索用)。弹层已建时原地重建行并保持当前搜索词,
// 开着时重算尺寸并贴回锚点; 程序化调用不触发回调。
func (m *Mentions) SetItems(items []MentionsItem) *Mentions {
	if m == nil {
		return m
	}
	m.items = append([]MentionsItem(nil), items...)
	if m.built && m.panel != nil {
		m.createRows()
		m.applyFilter()
		m.layoutContent()
		if m.panel.IsOpen() {
			m.relocatePopup()
		}
	}
	return m
}

// SetLoading 切换加载态: 弹层只显示禁用的加载行, 不可选; 程序化调用不触发回调。
func (m *Mentions) SetLoading(v bool) *Mentions {
	if m == nil {
		return m
	}
	m.loading = v
	if !v && m.loadingRow != nil {
		xui.Spin(m.loadingRow.Handle, false)
	}
	if m.built && m.panel != nil {
		m.applyFilter()
		m.layoutContent()
		if m.panel.IsOpen() {
			m.relocatePopup()
		}
	}
	return m
}

// Open 按当前光标位置重新测量并尝试打开弹层(没有有效前缀时无操作)。
func (m *Mentions) Open() *Mentions {
	if m == nil || m.Input == nil || m.Disabled() || m.ReadOnly() {
		return m
	}
	m.escDismissed = false
	m.syncMeasure()
	return m
}

// Close 关闭弹层并清空本次触发测量(保留文本与光标)。
func (m *Mentions) Close() *Mentions {
	if m == nil {
		return m
	}
	m.stopMeasure()
	return m
}

// IsOpen 返回提及弹层是否打开。
func (m *Mentions) IsOpen() bool {
	return m != nil && m.panel != nil && m.panel.IsOpen()
}

// SetPlaceholder 设置占位文本。
func (m *Mentions) SetPlaceholder(s string) *Mentions {
	if m == nil || m.Input == nil {
		return m
	}
	m.placeholder = s
	m.Input.placeholder = s
	m.Input.SetDefaultText(s)
	m.Redraw(false)
	return m
}

// SetInvalid 设置 / 清除校验失败态(destructive 边框 + 红环)。
func (m *Mentions) SetInvalid(v bool) *Mentions {
	if m != nil && m.Input != nil {
		m.Input.SetInvalid(v)
	}
	return m
}

// Invalid 返回当前是否处于校验失败态。
func (m *Mentions) Invalid() bool {
	return m != nil && m.Input != nil && m.Input.Invalid()
}

// SetDisabled 禁用 / 启用(禁用时关闭弹层、不可聚焦)。
func (m *Mentions) SetDisabled(v bool) *Mentions {
	if m == nil || m.Input == nil {
		return m
	}
	if v {
		m.stopMeasure()
	}
	m.Input.SetDisabled(v)
	return m
}

// Disabled 返回是否禁用。
func (m *Mentions) Disabled() bool {
	return m == nil || m.Input == nil || m.Input.Disabled()
}

// SetReadOnly 切换只读(只读时可聚焦 / 选中复制, 但不触发提及、不可选条目、不可编辑)。
func (m *Mentions) SetReadOnly(v bool) *Mentions {
	if m == nil || m.Input == nil {
		return m
	}
	if v {
		m.stopMeasure()
	}
	m.Input.SetReadOnly(v)
	return m
}

// ReadOnly 返回是否只读。
func (m *Mentions) ReadOnly() bool {
	return m != nil && m.Input != nil && m.Input.ReadOnly()
}

// Focus 把焦点放到文本框(禁用时不动作)。
func (m *Mentions) Focus() *Mentions {
	if m == nil || m.Input == nil || m.Disabled() {
		return m
	}
	xui.FocusElement(m.Handle)
	return m
}

// Blur 移除焦点(只在焦点位于本控件时归还宿主窗口)。
func (m *Mentions) Blur() *Mentions {
	if m == nil || m.Input == nil {
		return m
	}
	hWin := xui.HostWindowOf(m.Handle)
	if hWin == 0 {
		return m
	}
	if xc.XWnd_GetFocusEle(hWin) == m.Handle {
		xc.XWnd_SetFocusEle(hWin, 0)
	}
	return m
}

// OnChange 注册文本变化回调。
func (m *Mentions) OnChange(fn func(text string)) *Mentions {
	if m != nil && fn != nil {
		m.changes = append(m.changes, fn)
	}
	return m
}

// OnSearch 注册搜索回调(有效触发且搜索词 / 前缀变化时)。
func (m *Mentions) OnSearch(fn func(text, prefix string)) *Mentions {
	if m != nil && fn != nil {
		m.searches = append(m.searches, fn)
	}
	return m
}

// OnSelect 注册选中候选回调。
func (m *Mentions) OnSelect(fn func(item MentionsItem, prefix string)) *Mentions {
	if m != nil && fn != nil {
		m.selects = append(m.selects, fn)
	}
	return m
}

// OnClear 注册清除钮回调。
func (m *Mentions) OnClear(fn func()) *Mentions {
	if m != nil && fn != nil {
		m.clears = append(m.clears, fn)
	}
	return m
}

// OnFocus 注册获得焦点回调。
func (m *Mentions) OnFocus(fn func()) *Mentions {
	if m != nil && fn != nil {
		m.focuses = append(m.focuses, fn)
	}
	return m
}

// OnBlur 注册失去焦点回调。
func (m *Mentions) OnBlur(fn func()) *Mentions {
	if m != nil && fn != nil {
		m.blurs = append(m.blurs, fn)
	}
	return m
}

// OnOpenChange 注册弹层开合回调。
func (m *Mentions) OnOpenChange(fn func(open bool)) *Mentions {
	if m != nil && fn != nil {
		m.opens = append(m.opens, fn)
	}
	return m
}

// OnPressEnter 注册回车回调(弹层未打开时触发, 原生换行照常)。
func (m *Mentions) OnPressEnter(fn func()) *Mentions {
	if m != nil && fn != nil {
		m.enters = append(m.enters, fn)
	}
	return m
}

// FieldValue 实现 FieldValueProvider: 必填校验读取当前文本(空串判空)。
func (m *Mentions) FieldValue() string { return m.Value() }

// SetFieldState 实现 FieldControl: 由 Field 级联校验失败 / 禁用态。
func (m *Mentions) SetFieldState(invalid, disabled bool) {
	if m == nil {
		return
	}
	m.SetInvalid(invalid)
	m.SetDisabled(disabled)
}

// FieldDisabled 实现 FieldControl。
func (m *Mentions) FieldDisabled() bool { return m.Disabled() }

// ===== 触发测量 =====

func (m *Mentions) scheduleMeasure() {
	if m == nil || m.measurePending {
		return
	}
	m.measurePending = true
	app.AfterFunc(0, func() {
		if m == nil {
			return
		}
		m.measurePending = false
		if !m.suppress {
			m.syncMeasure()
		}
	})
}

// syncMeasure 按当前文本与光标位置重新测量触发词: 有效则更新状态并打开 / 过滤弹层,
// 无效则关闭弹层。
func (m *Mentions) syncMeasure() {
	if m == nil || m.Input == nil || m.dying {
		return
	}
	if m.Disabled() || m.ReadOnly() || !xc.XC_IsHXCGUI(m.Handle, xcc.XC_ELE) {
		if m.measuring {
			m.stopMeasure()
		}
		return
	}
	text := m.GetText()
	runes := []rune(text)
	cur := int(m.GetCurPos())
	if cur < 0 {
		cur = 0
	}
	if cur > len(runes) {
		cur = len(runes)
	}
	before := string(runes[:cur])
	loc, prefix, search, ok := mentionsResolveMeasure(before, m.prefixes, m.measuring,
		m.measureLocation, m.measurePrefix, m.split, m.validate)
	if !ok {
		m.stopMeasure()
		return
	}
	if m.escDismissed {
		return
	}
	m.measuring = true
	m.measureText = search
	m.measurePrefix = prefix
	m.measureLocation = loc
	if !m.hasLastSearch || m.lastSearchText != search || m.lastSearchPrefix != prefix {
		m.lastSearchText, m.lastSearchPrefix, m.hasLastSearch = search, prefix, true
		m.emitSearch(search, prefix)
	}
	if m.dying || !m.measuring || m.Disabled() || m.ReadOnly() {
		return
	}
	if m.IsOpen() {
		m.applyFilter()
		m.layoutContent()
		if m.panel != nil && m.panel.IsOpen() {
			m.relocatePopup()
		}
	} else {
		m.openPopup()
	}
}

// stopMeasure 清空触发测量并关闭弹层(保留文本)。
func (m *Mentions) stopMeasure() {
	if m == nil {
		return
	}
	m.measuring = false
	m.measureText = ""
	m.measurePrefix = ""
	m.measureLocation = 0
	m.hasLastSearch = false
	m.lastSearchText, m.lastSearchPrefix = "", ""
	m.clearActive()
	m.closePopup()
}

// ===== 弹层 =====

func (m *Mentions) openPopup() {
	if m == nil || m.dying || m.Disabled() || m.ReadOnly() {
		return
	}
	if m.panel != nil && m.panel.IsOpen() {
		return
	}
	if !m.built {
		m.build()
	}
	if m.panel == nil {
		return
	}
	m.applyFilter()
	m.layoutContent()
	x, y := m.initialPopupPos()
	m.panel.ShowAt(m.Handle, x, y)
	m.emitOpenChange(true)
}

func (m *Mentions) closePopup() {
	if m == nil || m.panel == nil || !m.panel.IsOpen() {
		return
	}
	if m.loadingRow != nil {
		xui.Spin(m.loadingRow.Handle, false)
	}
	m.panel.Hide()
	m.emitOpenChange(false)
}

// dialogWidth 计算弹层宽度: 不低于 180, 随最长条目 / 加载行文字加宽。
func (m *Mentions) dialogWidth() int32 {
	t := xui.Current()
	font := xui.FontHandle(t.FontDefault)
	w := mentionsMinW
	for _, it := range m.items {
		if lw := xui.TextWidth(it.label(), font) + 24; lw > w {
			w = lw
		}
	}
	if m.loading {
		if lw := xui.TextWidth(mentionsLoadMsg, font) + 24 + 14 + 6; lw > w {
			w = lw
		}
	}
	return w
}

// build 构建弹层: 卡片内容宿主(竖向, 四周 p-1) + ScrollArea(加载行 / 空态 / 条目行)。
func (m *Mentions) build() {
	m.built = true
	if m.panel != nil {
		m.panel.Destroy()
		m.panel = nil
	}
	m.scroll, m.stack, m.rows, m.empty, m.loadingRow = nil, nil, nil, nil, nil

	cw := m.dialogWidth()
	m.popupW = cw
	listH := mentionsEmptyH
	ch := mentionsPad*2 + listH

	panel := newPopoverPanelEx(cw, ch, m.Handle, false, false)
	if panel == nil {
		return
	}
	m.panel = panel

	root := widget.NewLayoutEle(0, 0, 0, 0, panel.Content())
	if root == nil {
		return
	}
	root.EnableHorizon(false)
	root.EnableLayout(true)
	root.EnableAutoWrap(false)
	root.EnableBkTransparent(true)
	root.EnableDrawBorder(false)
	root.SetSpace(0)
	root.SetPadding(mentionsPad, mentionsPad, mentionsPad, mentionsPad)
	root.LayoutItem_SetWidth(xcc.Layout_Size_Fill, 0)
	root.LayoutItem_SetHeight(xcc.Layout_Size_Fixed, ch)
	m.stack = root

	m.scroll = NewScrollArea(0, 0, 0, listH, root.Handle)
	if m.scroll == nil {
		return
	}
	m.scroll.LayoutItem_SetWidth(xcc.Layout_Size_Fixed, cw-mentionsPad*2)
	m.scroll.LayoutItem_SetHeight(xcc.Layout_Size_Fixed, listH)
	stack := m.scroll.ContentStack(0)
	if stack == nil {
		return
	}

	// 加载行(SetLoading 时只显示它)
	m.loadingRow = widget.NewElement(0, 0, 0, mentionsRowH, stack.Handle)
	if m.loadingRow != nil {
		ele := m.loadingRow
		ele.EnableBkTransparent(true)
		ele.EnableDrawBorder(false)
		ele.EnableFocus(false)
		ele.EnableSwitchFocus(false)
		xui.ItemFill(ele)
		ele.LayoutItem_SetHeight(xcc.Layout_Size_Fixed, mentionsRowH)
		ele.AddEvent_Paint(func(hEle int, hDraw int, pbHandled *bool) int {
			m.paintLoadingRow(hEle, hDraw)
			return 0
		})
		ele.Show(false)
	}

	// 空态
	m.empty = widget.NewElement(0, 0, 0, mentionsEmptyH, stack.Handle)
	if m.empty != nil {
		ele := m.empty
		ele.EnableBkTransparent(true)
		ele.EnableDrawBorder(false)
		ele.EnableFocus(false)
		ele.EnableSwitchFocus(false)
		ele.LayoutItem_SetWidth(xcc.Layout_Size_Fixed, cw-mentionsPad*2)
		ele.LayoutItem_SetHeight(xcc.Layout_Size_Fixed, mentionsEmptyH)
		ele.AddEvent_Paint(func(hEle int, hDraw int, pbHandled *bool) int {
			m.paintEmpty(hEle, hDraw)
			return 0
		})
		ele.Show(false)
	}

	m.createRows()
	m.applyFilter()
	m.layoutContent()
}

func (m *Mentions) createRows() {
	if m == nil || m.scroll == nil {
		return
	}
	m.active = -1
	for _, r := range m.rows {
		if r.ele != nil {
			r.ele.Destroy()
		}
	}
	m.rows = m.rows[:0]
	host := m.scroll.Content().Handle
	for _, it := range m.items {
		it := it
		r := &mentionsRow{item: it, shown: true}
		ele := widget.NewElement(0, 0, 0, 0, host)
		if ele != nil {
			r.ele = ele
			ele.EnableBkTransparent(true)
			ele.EnableDrawBorder(false)
			ele.EnableFocus(false)
			ele.EnableSwitchFocus(false)
			xui.ItemFill(ele)
			ele.LayoutItem_SetHeight(xcc.Layout_Size_Fixed, mentionsRowH)
			ele.AddEvent_Paint(func(hEle int, hDraw int, pbHandled *bool) int {
				m.paintRow(r, hEle, hDraw)
				return 0
			})
			ele.AddEvent_MouseMove(func(hEle int, nFlags int, pPt *xc.POINT, pbHandled *bool) int {
				m.hoverRow(r)
				return 0
			})
			ele.AddEvent_MouseStay(func(hEle int, pbHandled *bool) int {
				m.hoverRow(r)
				return 0
			})
			ele.AddEvent_LButtonUp(func(hEle int, nFlags int, pPt *xc.POINT, pbHandled *bool) int {
				m.chooseRow(r)
				return 0
			})
			m.rows = append(m.rows, r)
		}
	}
}

// matchItem 判断条目是否命中当前搜索词(默认按 Value 不区分大小写包含, 同 antd)。
func (m *Mentions) matchItem(it MentionsItem, search string) bool {
	if m.filterOff {
		return true
	}
	if m.filter != nil {
		return m.filter(search, it)
	}
	return strings.Contains(strings.ToLower(it.Value), strings.ToLower(search))
}

func (m *Mentions) initialActive() int32 {
	for i, r := range m.rows {
		if r.shown && !r.item.Disabled {
			return int32(i)
		}
	}
	return -1
}

func (m *Mentions) clearActive() {
	for _, r := range m.rows {
		if !r.active {
			continue
		}
		r.active = false
		if r.ele != nil {
			r.ele.Redraw(false)
		}
	}
	m.active = -1
}

func (m *Mentions) setActive(idx int32) {
	if idx < 0 || int(idx) >= len(m.rows) {
		m.active = -1
		return
	}
	if m.active >= 0 && int(m.active) < len(m.rows) {
		old := m.rows[m.active]
		if old.active {
			old.active = false
			if old.ele != nil {
				old.ele.Redraw(false)
			}
		}
	}
	m.active = idx
	r := m.rows[idx]
	r.active = true
	if r.ele != nil {
		r.ele.Redraw(false)
	}
	m.revealRow(idx)
}

func (m *Mentions) moveActive(dir int32) bool {
	n := len(m.rows)
	if n == 0 {
		return false
	}
	idx := int(m.active)
	if idx < 0 || idx >= n {
		if dir >= 0 {
			idx = -1
		} else {
			idx = n
		}
	}
	for step := 0; step < n; step++ {
		idx = (idx + int(dir) + n) % n
		r := m.rows[idx]
		if r.shown && !r.item.Disabled {
			m.setActive(int32(idx))
			return true
		}
	}
	return false
}

func (m *Mentions) revealRow(idx int32) {
	if m == nil || m.scroll == nil || idx < 0 || idx >= int32(len(m.rows)) {
		return
	}
	r := m.rows[idx]
	if r.ele == nil {
		return
	}
	var ir, cr xc.RECT
	xc.XEle_GetWndClientRect(r.ele.Handle, &ir)
	xc.XEle_GetWndClientRect(m.scroll.Content().Handle, &cr)
	top := ir.Top - cr.Top
	view := m.scroll.GetViewHeight()
	if view <= 0 {
		view = m.scroll.GetHeight()
	}
	if view <= 0 {
		return
	}
	pos := m.scroll.GetViewPosV()
	if top < pos {
		m.scroll.ScrollPosYV(top)
	} else if top+mentionsRowH > pos+view {
		m.scroll.ScrollPosYV(top + mentionsRowH - view)
	}
}

func (m *Mentions) hoverRow(r *mentionsRow) {
	if m == nil || r == nil || !r.shown || r.item.Disabled {
		return
	}
	for i, it := range m.rows {
		if it == r {
			m.setActive(int32(i))
			return
		}
	}
}

func (m *Mentions) chooseRow(r *mentionsRow) {
	if m == nil || r == nil || !r.shown || r.item.Disabled || m.loading {
		return
	}
	m.selectItem(r.item)
}

// applyFilter 按当前搜索词显示 / 隐藏行, 更新空态 / 加载行并重算弹层尺寸。
func (m *Mentions) applyFilter() {
	if m == nil || !m.built || m.dying {
		return
	}
	if m.loading {
		for _, r := range m.rows {
			r.shown = false
			if r.ele != nil {
				r.ele.Show(false)
			}
		}
		if m.empty != nil {
			m.empty.Show(false)
		}
		if m.loadingRow != nil {
			m.loadingRow.Show(true)
		}
		if m.stack != nil {
			m.stack.AdjustLayout()
		}
		m.clearActive()
		m.resizePopup()
		return
	}
	if m.loadingRow != nil {
		m.loadingRow.Show(false)
		xui.Spin(m.loadingRow.Handle, false)
	}
	visible := 0
	for _, r := range m.rows {
		match := m.matchItem(r.item, m.measureText)
		r.shown = match
		if r.ele != nil {
			r.ele.Show(match)
			r.ele.Redraw(false)
		}
		if match {
			visible++
		}
	}
	if m.empty != nil {
		m.empty.Show(visible == 0)
	}
	if m.stack != nil {
		m.stack.AdjustLayout()
	}
	m.clearActive()
	m.setActive(m.initialActive())
	m.resizePopup()
}

// viewHeight 返回列表可视高度: 可见行总高, 空态 40, 上限 250。
func (m *Mentions) viewHeight() int32 {
	if m.loading {
		return mentionsRowH
	}
	h := int32(0)
	for _, r := range m.rows {
		if r.shown {
			h += mentionsRowH
		}
	}
	if h == 0 {
		h = mentionsEmptyH
	}
	if h > mentionsMaxList {
		h = mentionsMaxList
	}
	return h
}

// layoutContent 按当前可见行重算列表 / 卡片尺寸(不要求弹层已打开)。
func (m *Mentions) layoutContent() {
	if m == nil || m.scroll == nil || m.panel == nil {
		return
	}
	cw := m.dialogWidth()
	listH := m.viewHeight()
	m.scroll.SetWidth(cw - mentionsPad*2)
	m.scroll.LayoutItem_SetWidth(xcc.Layout_Size_Fixed, cw-mentionsPad*2)
	m.scroll.SetHeight(listH)
	m.scroll.LayoutItem_SetHeight(xcc.Layout_Size_Fixed, listH)
	ch := mentionsPad*2 + listH
	if m.stack != nil {
		m.stack.SetHeight(ch)
		m.stack.LayoutItem_SetHeight(xcc.Layout_Size_Fixed, ch)
	}
	if m.empty != nil {
		m.empty.SetWidth(cw - mentionsPad*2)
		m.empty.LayoutItem_SetWidth(xcc.Layout_Size_Fixed, cw-mentionsPad*2)
	}
	m.panel.resize(cw, ch)
	if m.stack != nil {
		m.stack.AdjustLayout()
	}
	m.scroll.AdjustLayout()
}

// resizePopup 过滤结果变化后同步尺寸与位置(弹层已打开时).
func (m *Mentions) resizePopup() {
	if m == nil || m.panel == nil || !m.panel.IsOpen() {
		return
	}
	oldW, oldH := m.panel.cw, m.panel.ch
	m.layoutContent()
	if m.panel.cw == oldW && m.panel.ch == oldH {
		return
	}
	m.relocatePopup()
}

// anchorScreen 计算前缀所在行的屏幕逻辑坐标: aL = 前缀字符起点 x, lineTop / lineBot = 行顶 / 行底 y。
func (m *Mentions) anchorScreen() (aL, lineTop, lineBot int32, ok bool) {
	if m == nil || m.Input == nil || m.measureLocation < 0 {
		return 0, 0, 0, false
	}
	if !xc.XC_IsHXCGUI(m.Handle, xcc.XC_ELE) {
		return 0, 0, 0, false
	}
	text := m.GetText()
	row, col := mentionsRowCol(text, m.measureLocation)
	pt := m.GetPointEx(row, col)
	padY := m.padY
	if padY <= 0 {
		padY = mentionsPadY
	}
	p0 := m.GetPointEx(0, 0)
	lineH := p0.Y - padY
	if lineH <= 0 {
		lineH = 18
	}
	hWnd := xc.XWidget_GetHWINDOW(m.Handle)
	if hWnd <= 0 {
		return 0, 0, 0, false
	}
	var rc, wr xc.RECT
	xc.XEle_GetWndClientRect(m.Handle, &rc)
	xc.XWnd_GetRect(hWnd, &wr)
	aL = wr.Left + rc.Left + pt.X
	lineBot = wr.Top + rc.Top + pt.Y
	lineTop = lineBot - lineH
	return aL, lineTop, lineBot, true
}

// initialPopupPos 按 placement 计算首次弹出位置: 放不下自动翻到另一侧, 记录实际方位。
func (m *Mentions) initialPopupPos() (int32, int32) {
	if m == nil || m.panel == nil {
		return 0, 0
	}
	_, lineTop, lineBot, ok := m.anchorScreen()
	if !ok {
		// 取不到前缀位置(极端情形)时退回按整个文本框底部锚定。
		var rc, wr xc.RECT
		xc.XEle_GetWndClientRect(m.Handle, &rc)
		if hWnd := xc.XWidget_GetHWINDOW(m.Handle); hWnd > 0 {
			xc.XWnd_GetRect(hWnd, &wr)
		}
		lineTop = wr.Top + rc.Top
		lineBot = wr.Top + rc.Bottom
	}
	h := m.panel.ch
	if m.placement == MentionsPlacementTop {
		m.lastAbove = true
		if lineTop-h-mentionsGap < 0 && lineBot+mentionsGap+h <= screenBottom(m.Handle) {
			m.lastAbove = false
		}
	} else {
		m.lastAbove = false
		if lineBot+mentionsGap+h > screenBottom(m.Handle) && lineTop-h-mentionsGap >= 0 {
			m.lastAbove = true
		}
	}
	return m.popupPosForSide(m.lastAbove)
}

// popupPosForSide 按指定方位(above = 行上方)算弹层左上角屏幕逻辑坐标。
func (m *Mentions) popupPosForSide(above bool) (int32, int32) {
	if m == nil || m.panel == nil {
		return 0, 0
	}
	aL, lineTop, lineBot, ok := m.anchorScreen()
	if !ok {
		var rc, wr xc.RECT
		xc.XEle_GetWndClientRect(m.Handle, &rc)
		if hWnd := xc.XWidget_GetHWINDOW(m.Handle); hWnd > 0 {
			xc.XWnd_GetRect(hWnd, &wr)
		}
		aL = wr.Left + rc.Left
		lineTop = wr.Top + rc.Top
		lineBot = wr.Top + rc.Bottom
	}
	if above {
		return aL, lineTop - m.panel.ch - mentionsGap
	}
	return aL, lineBot + mentionsGap
}

func (m *Mentions) relocatePopup() {
	if m == nil || m.panel == nil || !m.panel.IsOpen() {
		return
	}
	x, y := m.popupPosForSide(m.lastAbove)
	m.panel.Relocate(m.Handle, x, y)
}

// ===== 选中回填 =====

// selectItem 选中候选: 把 [前缀, 光标) 替换为 prefix+Value+split, 光标放到插入段之后。
func (m *Mentions) selectItem(it MentionsItem) {
	if m == nil || m.dying || it.Disabled || m.Disabled() || m.ReadOnly() || !m.measuring {
		return
	}
	text := m.GetText()
	runes := []rune(text)
	cur := int(m.GetCurPos())
	if cur < 0 {
		cur = 0
	}
	if cur > len(runes) {
		cur = len(runes)
	}
	prefix := m.measurePrefix
	plen := utf8.RuneCountInString(prefix)
	if m.measureLocation < 0 || m.measureLocation+plen > cur {
		m.stopMeasure()
		return
	}
	newText, newCaret := mentionsReplaceMention(text, cur, m.measureLocation, prefix, it.Value, m.split)
	prev := text
	m.suppress = true
	m.Input.SetValue(newText)
	row, col := mentionsRowCol(newText, newCaret)
	m.SetCurPosEx(row, col)
	m.suppress = false
	m.escDismissed = false
	m.stopMeasure()
	m.scheduleFit()
	m.Redraw(false)
	if newText != prev {
		m.emitChange(newText)
	}
	m.emitSelect(it, prefix)
}

// ===== 键盘 =====

func (m *Mentions) onKeyDown(hEle int, wParam, lParam uintptr, pbHandled *bool) int {
	if m == nil {
		return 0
	}
	if int(wParam) != xcc.VK_Enter {
		m.suppressEnterChar = false
	}
	if m.measuring && m.IsOpen() {
		switch int(wParam) {
		case xcc.VK_Down:
			if m.moveActive(1) && pbHandled != nil {
				*pbHandled = true
			}
			return 0
		case xcc.VK_Up:
			if m.moveActive(-1) && pbHandled != nil {
				*pbHandled = true
			}
			return 0
		case xcc.VK_Enter:
			m.suppressEnterChar = true
			if pbHandled != nil {
				*pbHandled = true
			}
			if m.loading {
				return 0
			}
			if m.active >= 0 && int(m.active) < len(m.rows) {
				r := m.rows[m.active]
				if r.shown && !r.item.Disabled {
					m.selectItem(r.item)
					return 0
				}
			}
			if idx := m.initialActive(); idx >= 0 {
				m.selectItem(m.rows[idx].item)
			} else {
				m.stopMeasure()
			}
			return 0
		case xcc.VK_Esc:
			m.escDismissed = true
			m.stopMeasure()
			if pbHandled != nil {
				*pbHandled = true
			}
			return 0
		}
	}
	if int(wParam) == xcc.VK_Enter && !m.measuring {
		m.emitPressEnter()
	}
	return 0
}

// ===== 绘制 =====

func (m *Mentions) paintRow(r *mentionsRow, hEle, hDraw int) {
	p := xui.BeginPaint(hEle, hDraw)
	if p == nil {
		return
	}
	t := xui.Current()
	p.FillRound(&p.Rc, t.Popover, 0) // 擦底(透明元素重绘不擦底)
	if r.active && !r.item.Disabled {
		p.FillRound(&p.Rc, t.Accent, t.RadiusSm())
	}
	fore := t.PopoverForeground
	if r.item.Disabled {
		fore = fore.Mix(t.Popover, 0.5)
	}
	if f := xui.FontHandle(t.FontDefault); f != 0 {
		p.Draw.SetFont(f)
	}
	label := r.item.label()
	if label != "" {
		dy := textVDy(label)
		rc := xc.RECTF{
			Left:   float32(p.Rc.Left + mentionsRowPadX),
			Top:    float32(p.Rc.Top) - dy,
			Right:  float32(p.Rc.Right - mentionsRowPadX),
			Bottom: float32(p.Rc.Bottom) - dy,
		}
		p.TextF(label, &rc, fore, xcc.TextAlignFlag_Left|xcc.TextAlignFlag_Vcenter)
	}
}

func (m *Mentions) paintEmpty(hEle, hDraw int) {
	p := xui.BeginPaint(hEle, hDraw)
	if p == nil {
		return
	}
	t := xui.Current()
	p.FillRound(&p.Rc, t.Popover, 0)
	if f := xui.FontHandle(t.FontDefault); f != 0 {
		p.Draw.SetFont(f)
	}
	p.Text(m.emptyText, &p.Rc, t.MutedForeground, xcc.TextAlignFlag_Center|xcc.TextAlignFlag_Vcenter)
}

func (m *Mentions) paintLoadingRow(hEle, hDraw int) {
	p := xui.BeginPaint(hEle, hDraw)
	if p == nil {
		return
	}
	t := xui.Current()
	p.FillRound(&p.Rc, t.Popover, 0)
	cy := (p.Rc.Top + p.Rc.Bottom) / 2
	x := p.Rc.Left + mentionsRowPadX
	iconRc := xc.RECT{Left: x, Top: cy - 7, Right: x + 14, Bottom: cy + 7}
	// 加载图标按墙钟相位旋转(1s/圈, 由运行时定时器驱动重绘); 退出加载态 / 关闭弹层 /
	// 销毁时显式 Spin(false) 停表, 否则元素会一直按帧重绘(见 DESIGN 第八节 154)。
	p.IconRotated(icons.IconLoaderCircle, &iconRc, t.MutedForeground, 2, xui.Spin(hEle, true)*2*math.Pi)
	x += 14 + 6
	if f := xui.FontHandle(t.FontDefault); f != 0 {
		p.Draw.SetFont(f)
	}
	rc := xc.RECT{Left: x, Top: p.Rc.Top, Right: p.Rc.Right - mentionsRowPadX, Bottom: p.Rc.Bottom}
	p.Text(mentionsLoadMsg, &rc, t.MutedForeground, xcc.TextAlignFlag_Left|xcc.TextAlignFlag_Vcenter)
}

// ===== 自动高度 =====

func (m *Mentions) scheduleFit() {
	if m == nil || !m.autoSize || m.fitPending {
		return
	}
	m.fitPending = true
	app.AfterFunc(0, func() {
		if m == nil {
			return
		}
		m.fitPending = false
		m.fit()
	})
}

// fit 按原生 Edit 的显示行数(含折行)把高度写回: rows*lineH + padY*2, 夹在 minRows / maxRows
// 换算出的最小 / 最大高之间(同 Textarea 的量高口径, 见 DESIGN 第八节 166)。
func (m *Mentions) fit() {
	if m == nil || m.Input == nil || !m.autoSize || m.fitting || !xc.XC_IsHXCGUI(m.Handle, xcc.XC_ELE) {
		return
	}
	if m.GetWidth() <= 0 {
		return
	}
	padY := m.padY
	if padY <= 0 {
		padY = mentionsPadY
	}
	pt := m.GetPointEx(0, 0)
	lineH := pt.Y - padY
	if lineH <= 0 {
		return
	}
	rows := m.GetRowCountEx()
	if rows < 1 {
		rows = 1
	}
	minH := m.minH
	if m.minRows > 0 {
		if h := m.minRows*lineH + padY*2; h > minH {
			minH = h
		}
	}
	h := rows*lineH + padY*2
	if h < minH {
		h = minH
	}
	if m.maxRows > 0 {
		if maxH := m.maxRows*lineH + padY*2; h > maxH {
			h = maxH
		}
	}
	if h == m.GetHeight() {
		return
	}
	m.fitting = true
	m.SetHeight(h)
	m.LayoutItem_SetHeight(xcc.Layout_Size_Fixed, h)
	m.fitting = false
	mentionsReflow(m.Handle)
	if m.IsOpen() {
		m.relocatePopup()
	}
}

// mentionsReflow 只把最近的 ScrollArea 框架(或窗口)重排一次(同 textareaReflow)。
func mentionsReflow(hEle int) {
	for p := xc.XWidget_GetParentEle(hEle); p != 0; p = xc.XWidget_GetParentEle(p) {
		if xc.XC_IsHXCGUI(p, xcc.XC_LAYOUT_FRAME) {
			xc.XEle_AdjustLayout(p)
			xc.XEle_Redraw(p, false)
			return
		}
		if pp := xc.XWidget_GetParentEle(p); pp != 0 && xc.XC_IsHXCGUI(pp, xcc.XC_LAYOUT_FRAME) {
			xc.XEle_AdjustLayout(pp)
			xc.XEle_Redraw(pp, false)
			return
		}
		if xc.XC_IsHXCGUI(p, xcc.XC_WINDOW) {
			xc.XWnd_AdjustLayout(p)
			return
		}
	}
}

// ===== 宿主窗口监听 =====

func (m *Mentions) watchHost() {
	if m == nil || m.hostWatched || m.Handle == 0 {
		return
	}
	hWnd := xc.XWidget_GetHWINDOW(m.Handle)
	if hWnd <= 0 {
		return
	}
	w := window.NewByHandle(hWnd)
	if w == nil {
		return
	}
	m.hostWatched = true
	m.hostWindow = hWnd
	w.AddEvent_LButtonDown(func(hWin int, nFlags uint, pPt *xc.POINT, pbHandled *bool) int {
		m.closeOnOutsidePress(hWin, pPt)
		return 0
	})
	m.hostWheelID = w.AddEvent_MouseWheel(func(hWin int, nFlags uint, pPt *xc.POINT, pbHandled *bool) int {
		if m.measuring || m.IsOpen() {
			m.stopMeasure()
		}
		return 0
	}, true)
}

func (m *Mentions) closeOnOutsidePress(hWin int, pt *xc.POINT) {
	if m == nil || pt == nil || m.Input == nil {
		return
	}
	if !xc.XC_IsHXCGUI(m.Handle, xcc.XC_ELE) || xc.XWidget_GetHWINDOW(m.Handle) != hWin {
		return
	}
	var rc xc.RECT
	xc.XEle_GetWndClientRect(m.Handle, &rc)
	if pt.X >= rc.Left && pt.X < rc.Right && pt.Y >= rc.Top && pt.Y < rc.Bottom {
		return
	}
	if m.measuring || m.IsOpen() {
		m.stopMeasure()
	}
}

// ===== 纯逻辑引擎(无 UI 依赖, 单测覆盖) =====

// mentionsFindMeasure 在光标前文本里找最靠后的前缀; 多个前缀按 rune 位置最大,
// 同位置按配置顺序先到先得。返回前缀的 rune 下标与前缀本身, 未找到返回 (-1, "")。
func mentionsFindMeasure(before string, prefixes []string) (int, string) {
	loc, found := -1, ""
	for _, p := range prefixes {
		if p == "" {
			continue
		}
		idx := strings.LastIndex(before, p)
		if idx < 0 {
			continue
		}
		rloc := utf8.RuneCountInString(before[:idx])
		if rloc > loc {
			loc, found = rloc, p
		}
	}
	return loc, found
}

// mentionsResolveMeasure 按光标前文本与上一次测量状态解析触发: 返回前缀 rune 下标、
// 前缀、搜索词与是否有效。prevActive / prevLoc / prevPrefix 用于邮箱场景: 已有测量中
// 再次出现同一个 "@" 时, 第二个 "@" 属于搜索内容, 不另起测量。
func mentionsResolveMeasure(before string, prefixes []string, prevActive bool, prevLoc int, prevPrefix, split string,
	validate func(search, split string) bool) (loc int, prefix, search string, ok bool) {
	loc, prefix = mentionsFindMeasure(before, prefixes)
	if loc >= 0 && prevActive && prevLoc >= 0 && prevPrefix == "@" && prefix == "@" && loc > prevLoc+1 {
		br := []rune(before)
		if prevLoc < len(br) && br[prevLoc] == '@' {
			query := string(br[prevLoc+1:])
			localPart := string(br[prevLoc+1 : loc])
			if !strings.ContainsAny(query, " \t\r\n") && !mentionsHasAnyPrefix(localPart, prefixes) &&
				(split == "" || !strings.Contains(query, split)) {
				loc = prevLoc
				prefix = "@"
			}
		}
	}
	if loc < 0 {
		return -1, "", "", false
	}
	br := []rune(before)
	plen := utf8.RuneCountInString(prefix)
	if loc+plen > len(br) {
		return -1, "", "", false
	}
	search = string(br[loc+plen:])
	if validate != nil {
		if !validate(search, split) {
			return -1, "", "", false
		}
	} else if split != "" && strings.Contains(search, split) {
		return -1, "", "", false
	}
	return loc, prefix, search, true
}

func mentionsHasAnyPrefix(s string, prefixes []string) bool {
	for _, p := range prefixes {
		if p != "" && strings.Contains(s, p) {
			return true
		}
	}
	return false
}

// mentionsReplaceMention 在 mentionsReplace 基础上处理"光标落在已有提及词内部"的情形:
// 光标在 prefix 之后、旧名字还没走完(后面紧跟非空白 / 非分隔符字符)时整词替换到词尾,
// 避免选新名字后旧名字残留在光标后拼成两个名字(如 @alice 光标移到 @ 后选 bob → @bob )。
func mentionsReplaceMention(text string, caret, measureLocation int, prefix, value, split string) (string, int) {
	r := []rune(text)
	if caret < 0 {
		caret = 0
	}
	if caret > len(r) {
		caret = len(r)
	}
	if measureLocation < 0 {
		measureLocation = 0
	}
	if measureLocation > caret {
		measureLocation = caret
	}
	plen := utf8.RuneCountInString(prefix)
	if caret < len(r) && measureLocation+plen <= caret && !mentionsIsBoundaryRune(r, caret, split) {
		if tokenEnd := mentionsTokenEnd(r, caret, split); tokenEnd > caret {
			return mentionsReplaceRange(r, measureLocation, tokenEnd, prefix, value, split)
		}
	}
	return mentionsReplace(text, caret, measureLocation, prefix, value, split)
}

func mentionsIsBoundaryRune(r []rune, i int, split string) bool {
	if i < 0 || i >= len(r) {
		return true
	}
	if unicode.IsSpace(r[i]) {
		return true
	}
	return split != "" && strings.HasPrefix(string(r[i:]), split)
}

// mentionsTokenEnd 从 from 起扫到当前提及词尾(空白 / 换行 / split 前)。
func mentionsTokenEnd(r []rune, from int, split string) int {
	i := from
	for i < len(r) && !mentionsIsBoundaryRune(r, i, split) {
		i++
	}
	return i
}

// mentionsReplaceRange 把 [start, end) 整段替换为 prefix+value+split, 并处理前后分隔符去重。
func mentionsReplaceRange(r []rune, start, end int, prefix, value, split string) (string, int) {
	if start < 0 {
		start = 0
	}
	if end > len(r) {
		end = len(r)
	}
	if start > end {
		start = end
	}
	before := string(r[:start])
	if split != "" && strings.HasSuffix(before, split) {
		before = before[:len(before)-len(split)]
	}
	if before != "" {
		before += split
	}
	after := string(r[end:])
	if split != "" && strings.HasPrefix(after, split) {
		after = after[len(split):]
	}
	connected := before + prefix + value + split
	return connected + after, utf8.RuneCountInString(connected)
}

// mentionsReplace 按 rc-mentions 的 replaceWithMeasure 口径, 把 [measureLocation, caret) 的
// 触发词替换为 prefix+value+split, 返回新文本与插入符位置(rune 下标)。
func mentionsReplace(text string, caret, measureLocation int, prefix, value, split string) (string, int) {
	r := []rune(text)
	if caret < 0 {
		caret = 0
	}
	if caret > len(r) {
		caret = len(r)
	}
	if measureLocation < 0 {
		measureLocation = 0
	}
	if measureLocation > caret {
		measureLocation = caret
	}
	before := string(r[:measureLocation])
	if split != "" && strings.HasSuffix(before, split) {
		before = before[:len(before)-len(split)]
	}
	if before != "" {
		before += split
	}
	plen := utf8.RuneCountInString(prefix)
	// 已输入搜索词长度(前缀后到光标); 光标后文本若与 value 的剩余部分重复则裁掉(同 rc reduceText).
	typedLen := caret - measureLocation - plen
	targetSuffix := ""
	if typedLen >= 0 {
		if vr := []rune(value); typedLen < len(vr) {
			targetSuffix = string(vr[typedLen:])
		}
	}
	rest := string(r[caret:])
	rest = mentionsReduceRest(rest, targetSuffix, split)
	if split != "" && strings.HasPrefix(rest, split) {
		rest = rest[len(split):]
	}
	connected := before + prefix + value + split
	return connected + rest, utf8.RuneCountInString(connected)
}

// mentionsReduceRest 去掉光标后文本里与目标值剩余片段重复的前缀(同 rc reduceText):
// 光标后文本以分隔符开头时原样保留; 否则与 targetSuffix 逐字符(不区分大小写)比较公共前缀,
// 公共前缀命中的部分裁掉(不匹配处起整段保留)。
func mentionsReduceRest(rest, targetSuffix, split string) string {
	if rest == "" {
		return rest
	}
	if split != "" && strings.HasPrefix(rest, split) {
		return rest
	}
	if targetSuffix == "" {
		return rest
	}
	rr := []rune(rest)
	tr := []rune(targetSuffix)
	n := len(rr)
	if len(tr) < n {
		n = len(tr)
	}
	common := 0
	for common < n && unicode.ToLower(rr[common]) == unicode.ToLower(tr[common]) {
		common++
	}
	return string(rr[common:])
}

// mentionsRowCol 把 rune 下标换算成原生 Edit 的行列(换行按 '\n' 计)。
func mentionsRowCol(text string, pos int) (row, col int32) {
	r := []rune(text)
	if pos < 0 {
		pos = 0
	}
	if pos > len(r) {
		pos = len(r)
	}
	for i := 0; i < pos; i++ {
		if r[i] == '\n' {
			row++
			col = 0
		} else {
			col++
		}
	}
	return row, col
}

// ParseMentions 从文本里解析出全部提及(对应 antd Mentions.getMentions):
// prefixes 为空默认 "@", split 为空默认 " "; split 为空格时按连续空白 / 换行切分,
// 否则按 split 切分; 每段只认第一个命中的前缀, 前缀后值为空则跳过。
func ParseMentions(text string, prefixes []string, split string) []MentionsEntity {
	if len(prefixes) == 0 {
		prefixes = []string{"@"}
	}
	if split == "" {
		split = " "
	}
	var parts []string
	if split == " " {
		parts = strings.FieldsFunc(text, func(r rune) bool {
			return r == ' ' || r == '\r' || r == '\n' || r == '\t'
		})
	} else {
		parts = strings.Split(text, split)
	}
	var out []MentionsEntity
	for _, part := range parts {
		for _, p := range prefixes {
			if p == "" || !strings.HasPrefix(part, p) {
				continue
			}
			val := part[len(p):]
			if val != "" {
				out = append(out, MentionsEntity{Prefix: p, Value: val})
			}
			break
		}
	}
	return out
}
