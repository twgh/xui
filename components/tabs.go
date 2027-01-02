package ui

import (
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

// TabsOrientation 标签栏取向, 对应 shadcn tabs.tsx 的 orientation。
type TabsOrientation int

const (
	TabsHorizontal TabsOrientation = iota // 标签横向排列, 列表 h-8
	TabsVertical                          // 标签纵向堆叠, 列表 h-fit
)

// TabsVariant 是标签栏的视觉变体, 对应 shadcn tabs.tsx 的 TabsList variant。
type TabsVariant int

const (
	TabsDefault TabsVariant = iota // bg-muted 的胶囊列表, 选中项是 bg-background 的白色小卡片
	TabsLine                       // 透明列表, 选中项只加下划线
)

// TabsActivation 决定"键盘焦点移动"是否等于"切换标签", 对应 radix Tabs 的 activationMode。
type TabsActivation int

const (
	TabsAutomatic TabsActivation = iota // 焦点移到哪个标签就激活哪个(radix 默认)
	TabsManual                          // 焦点移动只挪焦点, Enter/Space 才激活
)

// 标签栏尺寸(逻辑像素, 逐条对应 tabs.tsx 的类)。
const (
	tabsH     int32 = 32 // 横向列表高: h-8
	tabsPad   int32 = 3  // 列表内边距: p-[3px](同时给焦点环留位)
	tabsVTabH int32 = 24 // 纵向单个标签高: text-sm 行高 20 + py-0.5×2
	tabsTextX int32 = 6  // 纵向标签的文字左边距: px-1.5

	// 行内前置图标: [&_svg]:size-4 + gap-1.5 + has-data-[icon=inline-start]:pl-1
	tabsIcon     int32 = 16
	tabsIconGap  int32 = 6
	tabsIconPadX int32 = 4

	// line 变体的 gap-1: 标签之间留 4px(等分宽度时先扣掉)。
	tabsLineGap int32 = 4

	// 换行模式: 单标签的舒适最小宽(3 个中文字 + 左右留白)与行间距。
	// 可用宽装不下时按"行数最少、每行数量均衡"换行, 不去压窄标签。
	tabsWrapMinW int32 = 72
	tabsRowGap   int32 = 4

	// 可关闭标签的关闭钮: 标签内右侧 20×20 命中区(距右缘 3px, 垂直居中), 画 14px lucide x。
	tabsCloseIcon  int32 = 14
	tabsCloseHit   int32 = 20
	tabsCloseInset int32 = 3

	// 可新增标签的 + 钮: 列表末尾的 24×24 幽灵按钮, 与最后一枚标签留 4px。
	tabsAddSize int32 = 24
	tabsAddGap  int32 = 4
)

// TabsItem 是单个标签的内容与状态, 对应 TabsTrigger 的 children 与 disabled。
type TabsItem struct {
	Text     string // 标签文字
	Icon     string // 行内前置图标(path 或整段 SVG, 用法同 xui.Painter.Icon); 空 = 纯文字
	Disabled bool   // 单个标签禁用(disabled:opacity-50; 不可点击、不被方向键选中)
	Closable *bool  // 是否显示关闭钮: nil 跟随 WithTabsClosable; true / false 可单标签覆盖
}

// Tabs 自绘标签栏(等价 shadcn 的 Tabs + TabsList + TabsTrigger)。
// 载体是一个原生 Element(只画列表底), 每个标签是一个原生 Button(行为层),
// 外观全部由本组件绘制。
//
// 与 shadcn tabs.tsx(radix-nova) 对齐:
//   - 列表: rounded-lg p-[3px] h-8(纵向为 h-fit + 标签堆叠), default 变体 bg-muted,
//     line 变体 bg-transparent + gap-1;
//   - 标签: 横向等宽(flex-1)居中, 纵向 w-full 左对齐(justify-start), rounded-md,
//     未选 text-foreground/60 hover 到 text-foreground, 选中 bg-background + text-foreground;
//     可带行内前置图标(size-4 + gap-1.5, 有图标时左内边距 4);
//   - line 变体选中项: 横向在列表底边画 h-0.5 下划线, 纵向在标签右侧画 w-0.5 指示条;
//   - focus-visible: 整块列表是**一个** Tab 站点(radix 的 roving focus), 进入后
//     ←/→(纵向 ↑/↓) 移动焦点、Home/End 首末、automatic 模式移动即切换、
//     manual 模式 Enter/Space 才切换; 焦点环画在当前标签上。
//
// 注意: 标签内容是面板 —— 用 BindPanel 交给组件显隐, 或自己用 OnChange 切换。
type Tabs struct {
	*widget.Element
	list  []*widget.Button // 槽位与下标一一对应; 删条目只隐藏尾部多余按钮, 复用槽位避免在点击回调里销毁自身
	items []TabsItem

	active   int32
	focus    int32
	variant  TabsVariant
	manual   bool
	vertical bool
	wrap     bool
	fit      bool  // 横向按内容宽排列标签簇(贴左), 列表宽随内容收缩(卡片头线型页签用)
	baseW    int32 // 构造时列表宽(非换行模式下标签等分按它算, 不随元素拉伸重排)

	closable   bool
	addable    bool
	addBtn     *widget.Button
	addFocus   bool
	hoverClose int32 // 光标正悬停其关闭钮的标签下标, -1 = 无

	values   []string
	panels   map[int32]int // 标签索引 -> 面板元素句柄
	disabled []int32       // 构造选项里声明的禁用标签, 等标签建好再落地

	hasFocus bool
	keyID    int
	hWindow  int

	cb      func(index int32)
	vcb     func(value string)
	clickCb func(index int32)         // 点击可用标签(含当前项)回调, 与只报值变化的 cb 区分
	closeCb func(index int32) bool    // 关闭钮点击前回调, 返回 false 保留标签
	addCb   func()                    // + 钮激活回调
	vetoes  []func(value string) bool // 可否决的切换, 返回 false 即取消这次切换

	// 换行模式的状态: 上一次宽度(尺寸事件节流)与延迟重排标记。
	lastWrapW  int32
	wrapQueued bool

	// line 变体指示条的当前位置(切换时从旧标签滑到新标签, 见 animateIndicator)。
	// indAnim 期间不要用"当前选中标签的矩形"覆盖它, 否则过渡会被每帧重绘打断。
	indRect  xc.RECT
	indValid bool
	indAnim  bool
	indSeq   uint64
}

// tabsIndicatorDur 是 line 变体指示条滑动的时长(对齐 antd ink bar 的 0.3s):
// 150ms 在 xcgui 约 30ms/帧的定时器下只有 5 帧, 短距离位移接近瞬移;
// 300ms 约 10 帧, 滑动过程清楚可见。
const tabsIndicatorDur = 300 * time.Millisecond

// TabsOption 标签栏配置项。
type TabsOption func(*Tabs)

// WithTabsVariant 设置视觉变体。
func WithTabsVariant(v TabsVariant) TabsOption { return func(t *Tabs) { t.variant = v } }

// WithTabsActive 设置初始选中项。-1 = 初始无选中(对应 Base UI Tabs 的 value=null)。
func WithTabsActive(i int32) TabsOption { return func(t *Tabs) { t.active = i } }

// WithTabsOrientation 设置取向(默认横向)。
func WithTabsOrientation(o TabsOrientation) TabsOption {
	return func(t *Tabs) { t.vertical = o == TabsVertical }
}

// WithTabsVertical 改为纵向堆叠(等价 WithTabsOrientation(TabsVertical))。
func WithTabsVertical() TabsOption { return func(t *Tabs) { t.vertical = true } }

// WithTabsActivation 设置键盘焦点移动是否直接切换标签(默认 TabsAutomatic)。
func WithTabsActivation(a TabsActivation) TabsOption {
	return func(t *Tabs) { t.manual = a == TabsManual }
}

// WithTabsManual 等价 WithTabsActivation(TabsManual): 方向键只挪焦点, Enter/Space 才切换。
func WithTabsManual() TabsOption { return func(t *Tabs) { t.manual = true } }

// WithTabsDisabledAt 禁用若干标签(等价在 TabsTrigger 上加 disabled)。
func WithTabsDisabledAt(indexes ...int32) TabsOption {
	return func(t *Tabs) { t.disabled = append(t.disabled, indexes...) }
}

// WithTabsValues 给每个标签配一个字符串值(radix 的 value), 配合
// SetActiveValue / ActiveValue / OnValueChange 使用。
func WithTabsValues(values ...string) TabsOption {
	return func(t *Tabs) { t.values = append([]string(nil), values...) }
}

// WithTabsWrap 让横向标签在宽度装不下时自动换行(每行均衡分配, 标签高度不变)。
// 开启后列表宽度应交给布局(如 xui.ItemFill): 组件按实际宽度重排, 高度随之增加;
// 纵向标签忽略该选项。
func WithTabsWrap() TabsOption { return func(t *Tabs) { t.wrap = true } }

// WithTabsFitContent 让横向标签按内容宽度排列(标签簇贴左, 列表宽随内容自动收缩, 标签间距 24).
//
// 用于卡片头 / 菜单式线型页签: 标签宽 = 文字(+ 可选行内图标 / 关闭钮)宽, line 变体的
// 指示条也恰好同宽(默认等分铺满时下划线与标签同宽, 文字短时会显得过长)。
// 纵向 / WithTabsWrap 模式下忽略该选项; 增删标签或改文字后列表宽度自动重算并通知祖先重排。
func WithTabsFitContent() TabsOption { return func(t *Tabs) { t.fit = true } }

// WithTabsClosable 让所有标签默认显示关闭钮(对应 antd editable-card 的 closable 默认开);
// 传 false 关闭。单标签可用 TabsItem.Closable 单独覆盖(true 强制显示 / false 强制隐藏)。
// 点关闭钮只移除该标签不切换选中; 关当前项自动回退相邻项(右优先, 末尾回退左)。
func WithTabsClosable(on ...bool) TabsOption {
	v := true
	if len(on) > 0 {
		v = on[0]
	}
	return func(t *Tabs) { t.closable = v }
}

// WithTabsAddable 在列表末尾显示新增钮(+), 点击或键盘激活时触发 OnTabAdd;
// 传 false 隐藏。外部自定义新增触发器不必开它 —— 直接调用 AddTab 即可。
func WithTabsAddable(on ...bool) TabsOption {
	v := true
	if len(on) > 0 {
		v = on[0]
	}
	return func(t *Tabs) { t.addable = v }
}

// NewTabs 创建标签栏。cx 是列表宽度: 横向时标签等宽平分, 纵向时是标签宽度(高度自适应为 n 行)。
// 开启 WithTabsWrap 后, 横向列表按布局给的实际宽度换行, cx 只作为首帧宽度。
func NewTabs(x, y, cx int32, hParent int, labels []string, opts ...TabsOption) *Tabs {
	items := make([]TabsItem, len(labels))
	for i, s := range labels {
		items[i] = TabsItem{Text: s}
	}
	return NewTabsItems(x, y, cx, hParent, items, opts...)
}

// NewTabsItems 创建带图标/禁用状态的标签栏(等价 NewTabs, 但每个标签是一个 TabsItem)。
func NewTabsItems(x, y, cx int32, hParent int, items []TabsItem, opts ...TabsOption) *Tabs {
	tb := &Tabs{items: append([]TabsItem(nil), items...), active: 0, focus: 0, hoverClose: -1}
	for _, o := range opts { // 先应用配置: 取向决定列表尺寸
		o(tb)
	}
	// 按内容宽排列: 初始宽度取标签簇总宽(含 + 钮), 后面布局按内容重算。
	if tb.fit && !tb.vertical && !tb.wrap {
		_, _, _, _, cx = tabsFitLayout(tb.fitWidths(xui.Current()), tabsFitGap, tabsPad, tb.addable)
	}
	for _, i := range tb.disabled {
		if i >= 0 && i < int32(len(tb.items)) {
			tb.items[i].Disabled = true
		}
	}
	if cx <= 0 {
		cx = tabsVTabH * 8
	}
	tb.baseW = cx
	if tb.active < -1 || (len(tb.items) > 0 && tb.active >= int32(len(tb.items))) {
		tb.active = 0 // 越界收回 0(与旧实现一致); 空列表在 rebuildTabs 里归一为 -1
	}
	if len(tb.items) == 0 {
		tb.active = -1
	}
	tb.focus = tb.active
	_, _, _, cy := tabsLayout(cx, len(tb.items), tb.tabGap(), tb.vertical, tb.wrap, tb.addable)

	el := widget.NewElement(x, y, cx, cy, hParent)
	if el == nil {
		return nil
	}
	tb.Element = el
	el.EnableBkTransparent(true)
	el.EnableDrawBorder(false)
	el.AddEvent_Paint(tb.onPaintList)
	// 整块列表是一个 Tab 站点(radix 的 roving focus): 标签自己不再是 Tab 站点,
	// 进入列表后用方向键在标签间移动(见 installKeys); + 钮是独立的原生 Button,
	// 原生控件天然进 Tab 链, 不需要登记为自绘 Tab 站点。
	el.EnableFocus(true)
	el.EnableSwitchFocus(true)
	el.EnableDrawFocus(false)
	el.AddEvent_SetFocus(func(hEle int, pbHandled *bool) int {
		tb.hasFocus = true
		from := tb.active
		if from < 0 {
			from = 0 // 无选中时从第一个可用标签进入
		}
		tb.focus = tb.nearestEnabled(from)
		tb.Redraw(false)
		return 0
	})
	el.AddEvent_KillFocus(func(hEle int, pbHandled *bool) int {
		tb.hasFocus = false
		tb.Redraw(false)
		return 0
	})
	// 点在标签之间的空隙上: 焦点不会离开列表, 但要立刻退出 focus-visible 状态
	el.AddEvent_LButtonDown(func(hEle int, nFlags int, pPt *xc.POINT, pbHandled *bool) int {
		xui.NotePointerPress()
		tb.Redraw(false)
		return 0
	})

	tb.rebuildTabs(false)
	tb.ensureAddButton()
	tb.layoutTabs(false)
	if tb.wrap && !tb.vertical {
		el.AddEvent_Size(tb.onSize)
		tb.scheduleWrap()
	}
	tb.installKeys()
	xui.AttachWindow(el.Handle, true)
	return tb
}

// Active 返回当前选中项索引(-1 = 无选中)。
func (t *Tabs) Active() int32 { return t.active }

// SetActive 设置选中项并重绘(禁用项也可程序化选中, 同 radix 的受控 value)。
// 传 -1 = 取消选中(对应 Base UI Tabs 的 value=null): 所有绑定面板一起隐藏。
// 程序化调用不经过 OnValueChangeVeto。
func (t *Tabs) SetActive(i int32) *Tabs {
	if t == nil || i < -1 || i >= int32(len(t.items)) {
		return t
	}
	return t.setActive(i, false)
}

// ClearActive 取消选中(等价 SetActive(-1)): 没有标签高亮, 绑定面板全部隐藏。
func (t *Tabs) ClearActive() *Tabs { return t.SetActive(-1) }

// setActive 是切换的唯一入口; user = 用户操作(点击 / 方向键 / Enter), 经过否决回调。
func (t *Tabs) setActive(i int32, user bool) *Tabs {
	if t == nil || i == t.active {
		return t
	}
	if user && !t.allowChange(i) {
		// 被否决: 不改选中值, 但焦点按需求已由调用方搬到新标签(同 radio 的否决语义)
		t.Redraw(false)
		return t
	}
	t.active = i
	if i >= 0 {
		t.focus = i
	}
	t.syncPanels()
	t.animateIndicator()
	t.Redraw(false)
	t.notify(i)
	return t
}

// animateIndicator 让 line 变体的指示条从当前位置滑到新选中标签(对应标签的
// transition-all): 每次切换开始一段新过渡(运行时 PresenceOnce), 旧过渡由 indSeq 停写。
// 首次进入(还没有指示条位置)直接落位, 不从 0 滑进来。
func (t *Tabs) animateIndicator() {
	if t == nil || t.variant != TabsLine {
		t.indValid = false
		return
	}
	if t.active < 0 || int(t.active) >= len(t.items) || int(t.active) >= len(t.list) || t.list[t.active] == nil {
		t.indValid = false
		return
	}
	to := indicatorRectOf(t.list[t.active].GetRectEx(), t.vertical)
	if !t.indValid {
		t.indRect = to
		t.indValid = true
		return
	}
	from := t.indRect
	t.indSeq++
	seq := t.indSeq
	t.indAnim = true
	xui.PresenceOnce(t.Handle, true, tabsIndicatorDur, func(v float64) {
		if seq != t.indSeq {
			return
		}
		t.indRect = lerpRect(from, to, v)
		t.Redraw(true)
	}, func(float64) {
		if seq != t.indSeq {
			return
		}
		t.indRect = to
		t.indAnim = false
		t.Redraw(false)
	})
}

// indicatorRectOf 把标签矩形换算成 line 变体指示条的矩形(横向下划线 / 纵向竖条)。
func indicatorRectOf(rc xc.RECT, vertical bool) xc.RECT {
	if vertical {
		// after:inset-y-0 after:-right-1 after:w-0.5 —— 贴在标签右侧
		return xc.RECT{Left: rc.Right + 1, Top: rc.Top, Right: rc.Right + 3, Bottom: rc.Bottom}
	}
	// after:inset-x-0 after:bottom-[-5px] after:h-0.5 —— 贴在**当前行**的底边
	line := tabsPad - 2
	return xc.RECT{Left: rc.Left, Top: rc.Bottom + line, Right: rc.Right, Bottom: rc.Bottom + line + 2}
}

// lerpRect 在两条矩形之间按进度插值(四边分别插值, 跨行切换时也有连续的位移)。
func lerpRect(a, b xc.RECT, v float64) xc.RECT {
	lerp := func(x, y int32) int32 {
		if x == y {
			return x
		}
		d := float64(y-x) * v
		if d >= 0 {
			return x + int32(d+0.5)
		}
		return x - int32(-d+0.5)
	}
	return xc.RECT{
		Left:   lerp(a.Left, b.Left),
		Top:    lerp(a.Top, b.Top),
		Right:  lerp(a.Right, b.Right),
		Bottom: lerp(a.Bottom, b.Bottom),
	}
}

// OnValueChangeVeto 注册"可否决"的切换回调(对应 Base UI Tabs 的 onValueChange +
// eventDetails.cancel()): 在选中值落地**之前**调用, 返回 false 即取消这次切换。
// 鼠标点击、方向键(automatic 模式)与 Enter/空格(manual 模式)走同一条路径;
// 程序化 SetActive / SetActiveValue 不经过否决。常用于"有未保存内容时禁止切页"。
func (t *Tabs) OnValueChangeVeto(fn func(value string) bool) *Tabs {
	if t == nil || fn == nil {
		return t
	}
	t.vetoes = append(t.vetoes, fn)
	return t
}

// allowChange 依次询问否决回调; 没有注册时一律放行。
func (t *Tabs) allowChange(i int32) bool {
	value := ""
	if i >= 0 && int(i) < len(t.values) {
		value = t.values[i]
	}
	for _, fn := range t.vetoes {
		if !fn(value) {
			return false
		}
	}
	return true
}

// Activate 是 SetActive 的别名, 便于与 radix 的触发语义对齐。
func (t *Tabs) Activate(i int32) *Tabs { return t.SetActive(i) }

// OnChange 注册选中项变化回调。
func (t *Tabs) OnChange(fn func(index int32)) *Tabs {
	t.cb = fn
	return t
}

// OnTabClick 注册"标签被点击"回调: 每次点击可用标签都会调用(含重复点击当前选中项),
// 与只在选中值变化时触发的 OnChange / OnValueChange 区分; 禁用标签与程序化 SetActive 不触发。
// 点击同时导致切换时先回调本函数, 再触发 OnChange / OnValueChange(切换被否决时本函数仍已回调)。
func (t *Tabs) OnTabClick(fn func(index int32)) *Tabs {
	if t == nil {
		return t
	}
	t.clickCb = fn
	return t
}

// OnTabClose 注册关闭前回调(可否决): 点击标签关闭钮时先调用, 返回 false 保留该标签并跳过移除;
// 未注册时直接移除。程序化 RemoveTab 不经过本回调(同 SetActive 不经过 OnValueChangeVeto)。
// 需要确认框等异步决策时在回调里返回 false 并自行调用 RemoveTab; 返回 true 时由组件移除, 不要重复移除。
func (t *Tabs) OnTabClose(fn func(index int32) bool) *Tabs {
	if t == nil {
		return t
	}
	t.closeCb = fn
	return t
}

// OnTabAdd 注册新增回调: 点击列表末尾 + 钮(WithTabsAddable)或键盘激活它时调用;
// 回调里通常调用 AddTab 追加并 SetActive 选中; 未注册时 + 钮不产生动作。
func (t *Tabs) OnTabAdd(fn func()) *Tabs {
	if t == nil {
		return t
	}
	t.addCb = fn
	return t
}

// AddTab 在末尾追加一个标签并重建布局, 返回新下标; 不改变当前选中。
// 若配置了 WithTabsValues 或传入 value, 新标签会占用对应的字符串值(未传时补空串),
// 其余标签的下标与值保持不变。
func (t *Tabs) AddTab(item TabsItem, value ...string) int32 {
	if t == nil {
		return -1
	}
	idx := int32(len(t.items))
	oldN := len(t.items)
	t.items = append(t.items, item)
	if len(t.values) > 0 || len(value) > 0 {
		for len(t.values) < oldN {
			t.values = append(t.values, "")
		}
		v := ""
		if len(value) > 0 {
			v = value[0]
		}
		t.values = append(t.values, v)
	}
	t.rebuildTabs(true)
	return idx
}

// RemoveTab 移除指定下标的标签并重建布局(程序化移除, 不经过 OnTabClose)。
// 移除当前选中标签时选中自动回退到右侧相邻项(末尾则回退左侧), 关空后 Active() = -1;
// 字符串值与绑定面板同步移除 / 前移, 不改变剩余标签与面板的对应关系。
func (t *Tabs) RemoveTab(index int32) *Tabs {
	if t == nil || index < 0 || index >= int32(len(t.items)) {
		return t
	}
	t.removeAt(index)
	return t
}

// SetItems 用新列表替换全部标签并重建布局(动态条目场景)。
// 当前选中下标仍在范围内则保留; 越界时夹到最后一个(空列表为 -1); 字符串值按前缀保留并补齐 / 截断;
// 超出新长度的面板绑定被解除并隐藏; 选中下标变化时通知 OnChange / OnValueChange。
func (t *Tabs) SetItems(items []TabsItem) *Tabs {
	if t == nil {
		return t
	}
	oldActive := t.active
	t.items = append([]TabsItem(nil), items...)
	if len(t.values) > 0 {
		if len(t.values) > len(t.items) {
			t.values = t.values[:len(t.items)]
		} else {
			for len(t.values) < len(t.items) {
				t.values = append(t.values, "")
			}
		}
	}
	if len(t.items) == 0 {
		t.active = -1
	} else if t.active >= int32(len(t.items)) {
		t.active = int32(len(t.items)) - 1
	} else if t.active < -1 {
		t.active = -1
	}
	hideParent := 0
	for k, h := range t.panels {
		if k >= int32(len(t.items)) {
			if h != 0 && xc.XC_IsHXCGUI(h, xcc.XC_ELE) {
				xc.XWidget_Show(h, false)
				if hideParent == 0 {
					hideParent = xc.XWidget_GetParentEle(h)
				}
			}
			delete(t.panels, k)
		}
	}
	if hideParent != 0 {
		xc.XEle_AdjustLayout(hideParent)
	}
	t.hoverClose = -1
	t.rebuildTabs(true)
	t.syncPanels()
	if t.active != oldActive {
		t.notify(t.active)
	}
	return t
}

// removeAt 移除指定下标的条目并维护与之关联的选中 / 焦点 / 字符串值 / 面板绑定。
func (t *Tabs) removeAt(idx int32) {
	oldActive := t.active
	oldFocus := t.focus
	oldN := int32(len(t.items))

	// 面板: 被移除标签的面板隐藏并解绑, 其余绑定随下标前移(保持面板跟住各自的标签)。
	if len(t.panels) > 0 {
		var removed int
		t.panels, removed = tabsRemovePanel(t.panels, idx)
		if removed != 0 && xc.XC_IsHXCGUI(removed, xcc.XC_ELE) {
			xc.XWidget_Show(removed, false)
			if p := xc.XWidget_GetParentEle(removed); p != 0 {
				xc.XEle_AdjustLayout(p)
			}
		}
	}

	t.items = append(t.items[:idx], t.items[idx+1:]...)
	if len(t.values) > 0 {
		for int32(len(t.values)) < oldN {
			t.values = append(t.values, "")
		}
		if int(idx) < len(t.values) {
			t.values = append(t.values[:idx], t.values[idx+1:]...)
		}
		if int32(len(t.values)) > int32(len(t.items)) {
			t.values = t.values[:len(t.items)]
		}
	}

	newN := int32(len(t.items))
	switch {
	case oldActive == idx:
		if newN == 0 {
			t.active = -1
		} else if idx < newN {
			t.active = idx
		} else {
			t.active = newN - 1
		}
	case oldActive > idx:
		t.active = oldActive - 1
	}
	switch {
	case oldFocus == idx:
		if newN == 0 {
			t.focus = -1
		} else if t.active >= 0 {
			t.focus = t.active
		} else {
			from := idx
			if from >= newN {
				from = newN - 1
			}
			t.focus = t.nearestEnabled(from)
		}
	case oldFocus > idx:
		t.focus = oldFocus - 1
	default:
		t.focus = oldFocus
	}
	t.hoverClose = -1
	t.rebuildTabs(true)
	t.syncPanels()
	if t.active != oldActive || oldActive == idx {
		t.notify(t.active)
	}
}

// itemClosable 报告某个标签是否显示关闭钮: 单项 Closable 非 nil 时覆盖组级开关。
func (t *Tabs) itemClosable(i int) bool {
	if t == nil || i < 0 || i >= len(t.items) {
		return false
	}
	if t.items[i].Closable != nil {
		return *t.items[i].Closable
	}
	return t.closable
}

// tabsRemovePanel 移除指定标签的面板绑定, 其余绑定下标前移; 返回新映射与被移除项的面板句柄(纯函数便于单测)。
func tabsRemovePanel(panels map[int32]int, idx int32) (map[int32]int, int) {
	if len(panels) == 0 {
		return panels, 0
	}
	removed := panels[idx]
	out := make(map[int32]int, len(panels))
	for k, h := range panels {
		if k == idx {
			continue
		}
		if k > idx {
			k--
		}
		out[k] = h
	}
	return out, removed
}

// ActiveValue 返回当前选中项的字符串值(配合 WithTabsValues; 未配置时返回空串)。
func (t *Tabs) ActiveValue() string {
	if t == nil || int(t.active) < 0 || int(t.active) >= len(t.values) {
		return ""
	}
	return t.values[t.active]
}

// SetActiveValue 按字符串值选中标签(找不到时无操作)。要清空选中用 ClearActive。
func (t *Tabs) SetActiveValue(v string) *Tabs {
	if t == nil {
		return t
	}
	for i, s := range t.values {
		if s == v {
			return t.SetActive(int32(i))
		}
	}
	return t
}

// OnValueChange 注册字符串值变化回调(需配合 WithTabsValues)。
func (t *Tabs) OnValueChange(fn func(value string)) *Tabs {
	t.vcb = fn
	return t
}

// BindPanel 把面板元素与标签绑定: 切换时显示对应面板、隐藏其它面板并重排父级。
// 未绑定的索引不影响任何元素。传 hEle = 0 表示解除该索引的绑定。
func (t *Tabs) BindPanel(index int32, hEle int) *Tabs {
	if t == nil {
		return t
	}
	if t.panels == nil {
		t.panels = map[int32]int{}
	}
	if hEle == 0 {
		delete(t.panels, index)
		return t
	}
	t.panels[index] = hEle
	xc.XWidget_Show(hEle, index == t.active)
	t.reflowPanels()
	return t
}

// SetText 运行时改标签文字(会重量宽, 横向等分布局不受影响)。
func (t *Tabs) SetText(index int32, text string) *Tabs {
	if t == nil || index < 0 || index >= int32(len(t.items)) {
		return t
	}
	t.items[index].Text = text
	t.Redraw(true)
	return t
}

// SetIcon 运行时改标签的行内前置图标(传空串 = 去掉图标)。
func (t *Tabs) SetIcon(index int32, icon string) *Tabs {
	if t == nil || index < 0 || index >= int32(len(t.items)) {
		return t
	}
	t.items[index].Icon = icon
	t.Redraw(true)
	return t
}

// SetDisabled 禁用/启用单个标签: 禁用后不可点击、不被方向键选中、整体 50% 透明。
func (t *Tabs) SetDisabled(index int32, disabled bool) *Tabs {
	if t == nil || index < 0 || index >= int32(len(t.items)) {
		return t
	}
	t.items[index].Disabled = disabled
	if b := t.tabButtonAt(index); b != nil {
		b.Enable(!disabled)
	}
	if disabled {
		t.clearCloseHover(index)
	}
	if disabled && t.focus == index {
		t.focus = t.nearestEnabled(index)
	}
	// 选中项被禁用时自动回退(对应 Base UI Tabs 的 disabled fallback): 落到最近的可用
	// 标签上; 全都被禁用则清空选中(value=null, 面板全部隐藏)。
	// 程序化 SetActive 仍可选中禁用项 —— 受控值照旧生效, 这里只管"用户没法再停在它上面"。
	if disabled && t.active == index {
		next := t.nearestEnabled(index)
		if !t.enabledAt(next) {
			next = -1
		}
		t.setActive(next, false)
	}
	t.redrawAll()
	return t
}

// Disabled 报告某个标签是否禁用。
func (t *Tabs) Disabled(index int32) bool {
	return t != nil && index >= 0 && index < int32(len(t.items)) && t.items[index].Disabled
}

// onClick 处理标签点击: 禁用项不响应; 命中关闭钮时只关该项不切换; 其余情况切换并聚焦列表。
func (t *Tabs) onClick(idx int32) {
	if t == nil || idx < 0 || idx >= int32(len(t.items)) || t.items[idx].Disabled {
		return
	}
	if t.cursorInClose(idx) {
		t.requestClose(idx)
		return
	}
	if !t.handleTabClick(idx) {
		return
	}
	t.focus = idx
	if t.hWindow != 0 && !t.hasFocus {
		xc.XWnd_SetFocusEle(t.hWindow, t.Handle)
	}
	t.setActive(idx, true)
}

// requestClose 处理用户关闭动作: 先问 OnTabClose, 返回 false 保留; 否则移除该标签。
func (t *Tabs) requestClose(idx int32) {
	if t == nil || idx < 0 || idx >= int32(len(t.items)) {
		return
	}
	if t.closeCb != nil && !t.closeCb(idx) {
		return
	}
	t.removeAt(idx)
}

// tabsCloseRect 算标签内关闭钮的命中区: 20×20, 垂直居中, 距标签右缘 3px。
func tabsCloseRect(rc xc.RECT) xc.RECT {
	cy := (rc.Top + rc.Bottom) / 2
	left := rc.Right - tabsCloseInset - tabsCloseHit
	top := cy - tabsCloseHit/2
	return xc.RECT{Left: left, Top: top, Right: left + tabsCloseHit, Bottom: top + tabsCloseHit}
}

// cursorInClose 报告光标当前是否落在第 idx 个标签的关闭钮命中区内。
// 不用 Button 事件里的 pPt: 它在滚动容器里的口径与元素客户区不一致(同 Sidebar.cursorInAction, 见 DESIGN 157)。
func (t *Tabs) cursorInClose(idx int32) bool {
	if t == nil || idx < 0 || int(idx) >= len(t.items) || t.items[idx].Disabled || !t.itemClosable(int(idx)) {
		return false
	}
	btn := t.tabButtonAt(idx)
	if btn == nil {
		return false
	}
	x, y, ok := tabsCursorLocal(btn.Handle)
	if !ok {
		return false
	}
	rc := xc.RECT{Left: 0, Top: 0, Right: btn.GetWidth(), Bottom: btn.GetHeight()}
	cr := tabsCloseRect(rc)
	return x >= cr.Left && x < cr.Right && y >= cr.Top && y < cr.Bottom
}

// tabsCursorLocal 把物理光标位置换算成元素内逻辑坐标:
// 光标(物理屏幕) − 元素窗口客户区在屏幕上的原点(物理) − 元素物理矩形, 再除以 DPI(同 Sidebar.cursorInAction)。
func tabsCursorLocal(hEle int) (int32, int32, bool) {
	hwnd := xc.XWidget_GetHWND(hEle)
	if hwnd == 0 {
		return 0, 0, false
	}
	var cursor wapi.POINT
	if !wapi.GetCursorPos(&cursor) {
		return 0, 0, false
	}
	var origin wapi.POINT
	if !wapi.ClientToScreen(hwnd, &origin) {
		return 0, 0, false
	}
	var rc xc.RECT
	xc.XEle_GetWndClientRectDPI(hEle, &rc)
	scale := 1.0
	if hw := xui.HostWindowOf(hEle); hw != 0 {
		if dpi := xc.XWnd_GetDPI(hw); dpi > 0 {
			scale = float64(dpi) / 96
		}
	}
	x := float64(cursor.X-origin.X-rc.Left) / scale
	y := float64(cursor.Y-origin.Y-rc.Top) / scale
	return int32(x), int32(y), true
}

// updateCloseHover 在光标移动时更新关闭钮悬停态; 状态翻转才重绘对应标签。
func (t *Tabs) updateCloseHover(idx int32) {
	if t == nil || idx < 0 || int(idx) >= len(t.items) || t.items[idx].Disabled || !t.itemClosable(int(idx)) {
		t.clearCloseHover(idx)
		return
	}
	hit := t.cursorInClose(idx)
	old := t.hoverClose
	if hit {
		if old == idx {
			return
		}
		t.hoverClose = idx
	} else {
		if old != idx {
			return
		}
		t.hoverClose = -1
	}
	t.redrawTab(old)
	t.redrawTab(t.hoverClose)
}

// clearCloseHover 清除某个标签的关闭钮悬停态(焦点移出标签 / 标签被禁用时)。
func (t *Tabs) clearCloseHover(idx int32) {
	if t == nil || t.hoverClose != idx {
		return
	}
	t.hoverClose = -1
	t.redrawTab(idx)
}

// handleTabClick 判定一次点击并回调 OnTabClick(抽出来便于脱离元素单测): 越界 / 禁用返回 false;
// 可用标签每次都回调(不看当前选中), 返回 true 交给 onClick 继续聚焦与切换。
func (t *Tabs) handleTabClick(idx int32) bool {
	if t == nil || idx < 0 || idx >= int32(len(t.items)) || t.items[idx].Disabled {
		return false
	}
	if t.clickCb != nil {
		t.clickCb(idx)
	}
	return true
}

// tabGap 返回列表内标签间距: line 变体 gap-1, default 无间距。
func (t *Tabs) tabGap() int32 {
	if t.variant == TabsLine {
		return tabsLineGap
	}
	return 0
}

// tabsComposite 把带透明度的前景色合成到不透明底色上, 返回实色结果。
// 选中态底色从列表底色(th.Muted)淡入时要画不透明混合色: 半透明色叠在元素上会与上一帧残影合成。
func tabsComposite(bg, fg xui.Color) xui.Color {
	fr, fgc, fb, fa := fg.RGBA()
	br, bgc, bb, _ := bg.RGBA()
	a := float64(fa) / 255
	mixc := func(f, b byte) byte { return byte(float64(f)*a + float64(b)*(1-a) + 0.5) }
	return xui.RGBA(mixc(fr, br), mixc(fgc, bgc), mixc(fb, bb), 255)
}

// tabsSlot 是列表内一个标签或新增钮的矩形(逻辑像素, 相对列表左上角)。
type tabsSlot struct {
	x, y, w, h int32
}

// tabsLayout 计算列表内标签与 + 钮的矩形以及列表总高。
// w = 列表宽; n = 标签数; gap = 标签间距; addable 时在末尾安排 24×24 的 + 钮; wrap 仅对横向生效。
// tabsFitGap 是按内容宽排列(WithTabsFitContent)时相邻标签的间距(逻辑像素):
// 标签本身无左右内边距, 下划线宽度 = 文字宽, 靠间距区分标签(对齐 antd 横向菜单页签的观感)。
const tabsFitGap int32 = 24

// tabsFitLayout 按各标签的内容宽度从左往右排列(标签簇贴左), 并给出列表需要的总宽。
// 与 tabsLayout 的等分铺满不同: 标签宽 = 内容宽, 指示条因此只覆盖文字。
func tabsFitLayout(widths []int32, gap, pad int32, addable bool) (rects []tabsSlot, add tabsSlot, hasAdd bool, height, total int32) {
	n := len(widths)
	height = tabsH
	x := pad
	rects = make([]tabsSlot, n)
	for i, w := range widths {
		if w < 1 {
			w = 1
		}
		if i > 0 {
			x += gap
		}
		rects[i] = tabsSlot{x: x, y: tabsPad, w: w, h: tabsH - tabsPad*2}
		x += w
	}
	if addable {
		ax := x
		if n > 0 {
			ax += tabsAddGap
		}
		add = tabsSlot{x: ax, y: (tabsH - tabsAddSize) / 2, w: tabsAddSize, h: tabsAddSize}
		hasAdd = true
		x = ax + tabsAddSize
	}
	total = x + pad
	if total < tabsH {
		total = tabsH
	}
	return
}

// fitWidths 量出每个标签的内容宽度(文字 + 可选行内图标 + 可选关闭钮), 供按内容宽排列使用。
func (t *Tabs) fitWidths(th *xui.Theme) []int32 {
	out := make([]int32, len(t.items))
	if len(t.items) == 0 {
		return out
	}
	fontH := 0
	if th != nil {
		fontH = xui.FontHandle(xui.FontSpec{Family: th.FontDefault.Family, Size: th.FontDefault.Size})
	}
	for i, it := range t.items {
		var w int32
		if it.Text != "" && fontH != 0 {
			w = xui.TextWidth(it.Text, fontH)
		}
		if it.Icon != "" {
			if w > 0 {
				w += tabsIconGap
			}
			w += tabsIcon
		}
		if t.itemClosable(i) {
			if w > 0 {
				w += 4
			}
			w += tabsCloseInset + tabsCloseHit
		}
		if w < 1 {
			w = 1
		}
		out[i] = w
	}
	return out
}

func tabsLayout(w int32, n int, gap int32, vertical, wrap, addable bool) (rects []tabsSlot, add tabsSlot, hasAdd bool, height int32) {
	if w <= 0 {
		w = tabsVTabH * 8
	}
	inner := w - tabsPad*2
	if inner < 1 {
		inner = 1
	}
	if vertical {
		rows := int32(n)
		if addable {
			rows++
		}
		height = rows*tabsVTabH + tabsPad*2
		rects = make([]tabsSlot, n)
		for i := 0; i < n; i++ {
			rects[i] = tabsSlot{x: tabsPad, y: tabsPad + int32(i)*tabsVTabH, w: inner, h: tabsVTabH}
		}
		if addable {
			add = tabsSlot{x: tabsPad, y: tabsPad + int32(n)*tabsVTabH, w: tabsAddSize, h: tabsAddSize}
			hasAdd = true
		}
		return
	}
	if wrap {
		rows, perRow, tabW := tabsWrapGrid(inner, int32(n), gap)
		totalRows := rows
		rects = make([]tabsSlot, n)
		for i := 0; i < n; i++ {
			row := int32(i) / perRow
			col := int32(i) % perRow
			rects[i] = tabsSlot{
				x: tabsPad + col*(tabW+gap),
				y: tabsPad + row*(tabsH+tabsRowGap),
				w: tabW,
				h: tabsH - tabsPad*2,
			}
		}
		if addable {
			hasAdd = true
			if n == 0 {
				add = tabsSlot{x: tabsPad, y: (tabsH - tabsAddSize) / 2, w: tabsAddSize, h: tabsAddSize}
				totalRows = 1
			} else {
				lastCount := int32(n) - (rows-1)*perRow
				lastRight := tabsPad + lastCount*tabW + (lastCount-1)*gap
				if lastRight+tabsAddGap+tabsAddSize <= w-tabsPad {
					add = tabsSlot{
						x: lastRight + tabsAddGap,
						y: tabsPad + (rows-1)*(tabsH+tabsRowGap) + (tabsH-tabsAddSize)/2,
						w: tabsAddSize, h: tabsAddSize,
					}
				} else {
					add = tabsSlot{
						x: tabsPad,
						y: tabsPad + rows*(tabsH+tabsRowGap) + (tabsH-tabsAddSize)/2,
						w: tabsAddSize, h: tabsAddSize,
					}
					totalRows = rows + 1
				}
			}
		}
		if totalRows > 0 {
			height = totalRows*tabsH + (totalRows-1)*tabsRowGap
		} else {
			height = tabsH
		}
		return
	}
	// 横向单行: + 钮占末尾固定 24px + 4px 间隙, 标签在剩余宽度里等分。
	avail := inner
	if addable {
		avail = inner - tabsAddSize - tabsAddGap
		if avail < 1 {
			avail = 1
		}
	}
	tw := int32(1)
	if n > 0 {
		tw = (avail - gap*int32(n-1)) / int32(n)
		if tw < 1 {
			tw = 1
		}
	}
	rects = make([]tabsSlot, n)
	for i := 0; i < n; i++ {
		rects[i] = tabsSlot{
			x: tabsPad + int32(i)*(tw+gap),
			y: tabsPad,
			w: tw,
			h: tabsH - tabsPad*2,
		}
	}
	if addable {
		add = tabsSlot{x: w - tabsPad - tabsAddSize, y: (tabsH - tabsAddSize) / 2, w: tabsAddSize, h: tabsAddSize}
		hasAdd = true
	}
	height = tabsH
	return
}

// layoutTabs 按当前条目数 / 新增钮状态重排标签与 + 钮。
// wrap 横向优先用元素当前宽度(>0 时), 其余用构造时的 baseW; 高度变化同步布局项并按需通知祖先重排。
func (t *Tabs) layoutTabs(reflow bool) {
	if t == nil || t.Element == nil {
		return
	}
	var rects []tabsSlot
	var add tabsSlot
	var hasAdd bool
	var h int32
	w := t.baseW
	widthChanged := false
	if t.fit && !t.vertical && !t.wrap {
		var total int32
		rects, add, hasAdd, h, total = tabsFitLayout(t.fitWidths(xui.Current()), tabsFitGap, tabsPad, t.addable)
		if total < 1 {
			total = 1
		}
		if t.GetWidth() != total {
			t.SetWidth(total)
			widthChanged = true
		}
		t.LayoutItem_SetWidth(xcc.Layout_Size_Fixed, total)
		t.LayoutItem_SetHeight(xcc.Layout_Size_Fixed, h)
	} else {
		if t.wrap && !t.vertical {
			if gw := t.GetWidth(); gw > 0 {
				w = gw
			}
		}
		rects, add, hasAdd, h = tabsLayout(w, len(t.items), t.tabGap(), t.vertical, t.wrap, t.addable)
	}
	for i, r := range rects {
		if btn := t.tabButtonAt(int32(i)); btn != nil {
			btn.SetRectEx(r.x, r.y, r.w, r.h, false, xcc.AdjustLayout_No)
		}
	}
	if t.addBtn != nil {
		if hasAdd {
			t.addBtn.Show(true)
			t.addBtn.SetRectEx(add.x, add.y, add.w, add.h, false, xcc.AdjustLayout_No)
		} else {
			t.addBtn.Show(false)
		}
	}
	if t.wrap && !t.vertical && reflow {
		t.lastWrapW = w
	}
	heightChanged := false
	if t.GetHeight() != h {
		t.SetHeight(h)
		t.LayoutItem_SetHeight(xcc.Layout_Size_Fixed, h)
		heightChanged = true
	}
	if reflow && (heightChanged || widthChanged) {
		t.reflowAncestors()
	}
}

// rebuildTabs 归一选中 / 焦点并让按钮槽位与当前条目数一致(多余槽位隐藏复用, 不在回调里销毁)。
func (t *Tabs) rebuildTabs(reflow bool) {
	if t == nil {
		return
	}
	n := int32(len(t.items))
	if n == 0 {
		t.active, t.focus = -1, -1
	} else {
		if t.active >= n {
			t.active = n - 1
		}
		if t.active < -1 {
			t.active = -1
		}
		if t.focus < 0 || t.focus >= n {
			from := t.active
			if from < 0 {
				from = 0
			}
			t.focus = t.nearestEnabled(from)
		}
	}
	t.hoverClose = -1
	// 条目数量变化后旧指示条矩形已失效: 停掉正在跑的滑动过渡, 下次绘制按当前标签重新落位。
	t.indSeq++
	t.indAnim = false
	t.indValid = false
	if t.Element == nil {
		return
	}
	for i := 0; i < int(n); i++ {
		btn := t.ensureTabButton(i)
		if btn == nil {
			continue
		}
		btn.Show(true)
		btn.Enable(!t.items[i].Disabled)
		// 重建 / 首次创建不是一次交互: 选中态底色与文字色的过渡直接钉到当前状态,
		// 不让首帧从"未选中"淡入(普通 setActive 切换才播 150ms 过渡)。
		xui.SnapHoverItem(btn.Handle, 0, int32(i) == t.active)
	}
	for i := int(n); i < len(t.list); i++ {
		if t.list[i] != nil {
			t.list[i].Show(false)
		}
	}
	t.layoutTabs(reflow)
	t.redrawAll()
}

// ensureTabButton 取得 / 创建第 i 个槽位的标签按钮。槽位下标固定, 按钮事件闭包绑定槽位而非条目身份,
// 因此增删条目只需显示 / 隐藏 / 重排, 不需要创建后改绑或销毁正在派发点击的按钮。
func (t *Tabs) ensureTabButton(i int) *widget.Button {
	for len(t.list) <= i {
		t.list = append(t.list, nil)
	}
	if t.list[i] != nil {
		return t.list[i]
	}
	idx := int32(i)
	btn := widget.NewButton(0, 0, 1, 1, "", t.Handle)
	if btn == nil {
		return nil
	}
	// 标签不再是独立 Tab 站点: 焦点归列表, 键盘导航由组件自己搬(见 installKeys)。
	btn.EnableFocus(false)
	btn.EnableSwitchFocus(false)
	btn.EnableBkTransparent(true) // 灭掉原生外观, 外观在 onPaintTab
	btn.SetText("")               // 文本自绘(要与背景同一图层, 便于选中态换色)
	btn.AddEvent_Paint(t.onPaintTab)
	btn.AddEvent_LButtonDown(func(hEle int, nFlags int, pPt *xc.POINT, pbHandled *bool) int {
		// 鼠标点击后不再匹配 focus-visible: 焦点环画在**列表**上(onPaintList), 而点击
		// 已选中的标签不会改变 active、也就不会触发列表重绘 —— 不在这里主动重绘列表,
		// 环会留在屏幕上, 表现成"点完反而冒出一个矩形框"。
		xui.NotePointerPress()
		t.Redraw(false)
		return 0
	})
	btn.AddEvent_BnClick(func(hEle int, pbHandled *bool) int {
		t.onClick(idx)
		return 0
	})
	btn.AddEvent_MouseMove(func(hEle int, nFlags int, pPt *xc.POINT, pbHandled *bool) int {
		t.updateCloseHover(idx)
		return 0
	})
	btn.AddEvent_MouseLeave(func(hEle, hEleStay int, pbHandled *bool) int {
		t.clearCloseHover(idx)
		return 0
	})
	t.list[i] = btn
	return btn
}

// ensureAddButton 创建列表末尾的 + 钮: 原生 Button(天然进 Tab 链与键盘激活), 外观自绘。
func (t *Tabs) ensureAddButton() {
	if t == nil || !t.addable || t.addBtn != nil || t.Element == nil {
		return
	}
	btn := widget.NewButton(0, 0, tabsAddSize, tabsAddSize, "", t.Handle)
	if btn == nil {
		return
	}
	t.addBtn = btn
	btn.EnableBkTransparent(true)
	btn.SetText("")
	btn.EnableDrawFocus(false)
	btn.EnableFocus(true)
	btn.EnableSwitchFocus(true)
	btn.AddEvent_Paint(t.onPaintAdd)
	btn.AddEvent_LButtonDown(func(hEle int, nFlags int, pPt *xc.POINT, pbHandled *bool) int {
		xui.NotePointerPress()
		return 0
	})
	btn.AddEvent_SetFocus(func(hEle int, pbHandled *bool) int {
		t.addFocus = true
		t.redrawAll()
		return 0
	})
	btn.AddEvent_KillFocus(func(hEle int, pbHandled *bool) int {
		t.addFocus = false
		t.redrawAll()
		return 0
	})
	btn.AddEvent_BnClick(func(hEle int, pbHandled *bool) int {
		t.fireAdd()
		return 0
	})
	btn.AddEvent_KeyDown(func(hEle int, wParam, lParam uintptr, pbHandled *bool) int {
		// 原生 Button 只响应 Enter 触发点击; Space 与标签栏 / 自绘按钮同口径补齐。
		if wParam == 0x20 {
			t.fireAdd()
			*pbHandled = true
		}
		return 0
	})
}

// fireAdd 触发新增回调(+ 钮点击 / 键盘激活)。
func (t *Tabs) fireAdd() {
	if t != nil && t.addCb != nil {
		t.addCb()
	}
}

// tabButtonAt 取槽位 i 的标签按钮(越界或隐藏槽位返回 nil 由调用方处理)。
func (t *Tabs) tabButtonAt(i int32) *widget.Button {
	if t == nil || i < 0 || int(i) >= len(t.list) {
		return nil
	}
	return t.list[i]
}

// redrawTab 只重绘一个标签按钮(关闭钮悬停态变化时用)。
func (t *Tabs) redrawTab(idx int32) {
	if btn := t.tabButtonAt(idx); btn != nil {
		btn.Redraw(false)
	}
}

// installKeys 挂键盘导航。必须挂**窗口级**: 列表开了 EnableSwitchFocus(Tab 才进得来)后,
// xcgui 会把 ←/→ 当成"切换焦点"并在元素 KeyDown 之前执行(见 DESIGN 第八节 152)。
func (t *Tabs) installKeys() {
	// 用 xui.HostWindowOf: 标签栏通常在 ScrollArea 里, 直接映射 HWND 会拿到无效值(见 DESIGN 156)
	t.hWindow = xui.HostWindowOf(t.Handle)
	if t.hWindow == 0 {
		return
	}
	w := window.NewByHandle(t.hWindow)
	if w == nil {
		return
	}
	t.keyID = w.AddEvent_KeyDown(func(hWin int, wParam, lParam uintptr, pbHandled *bool) int {
		if xc.XWnd_GetFocusEle(hWin) != t.Handle {
			return 0
		}
		return t.onKeyDown(wParam, pbHandled)
	})
	t.Element.AddEvent_Destroy(func(hEle int, pbHandled *bool) int {
		if t.keyID > 0 {
			if xc.XC_IsHXCGUI(t.hWindow, xcc.XC_WINDOW) {
				w.RemoveEvent(xcc.WM_KEYDOWN, t.keyID)
			}
			t.keyID = 0
		}
		return 0
	})
}

// onKeyDown 处理键盘: 方向键在可用标签间移动焦点(automatic 下同时切换), Home/End 首末,
// Enter/Space 在 manual 模式下激活, Tab 由框架移出列表。
func (t *Tabs) onKeyDown(wParam uintptr, pbHandled *bool) int {
	if len(t.items) == 0 {
		return 0
	}
	if t.focus < 0 || t.focus >= int32(len(t.items)) {
		t.focus = t.nearestEnabled(0)
	}
	switch wParam {
	case 0x25, 0x26: // VK_LEFT / VK_UP
		t.focusMove(-1)
	case 0x27, 0x28: // VK_RIGHT / VK_DOWN
		t.focusMove(1)
	case 0x24, 0x23: // VK_HOME / VK_END
		t.focusToEdge(wParam == 0x23)
	case 0x0D, 0x20: // VK_RETURN / VK_SPACE
		if t.focus >= 0 && int(t.focus) < len(t.items) && !t.items[t.focus].Disabled {
			t.setActive(t.focus, true)
		}
	default:
		return 0
	}
	*pbHandled = true
	return 0
}

// focusMove 把焦点往前后挪一个可用标签; 到端点不循环(radix Tabs 默认 loop=false)。
// automatic 模式下焦点落定即切换, manual 模式只挪焦点。
func (t *Tabs) focusMove(step int32) {
	if i := tabsSeek(int32(len(t.items)), t.focus+step, step, t.enabledAt); i >= 0 {
		t.setFocusIndex(i)
	}
}

// focusToEdge 把焦点挪到第一个/最后一个可用标签(Home/End)。
func (t *Tabs) focusToEdge(last bool) {
	step, from := int32(1), int32(0)
	if last {
		step, from = -1, int32(len(t.items))-1
	}
	if i := tabsSeek(int32(len(t.items)), from, step, t.enabledAt); i >= 0 {
		t.setFocusIndex(i)
	}
}

// enabledAt 报告某个标签是否可作为键盘焦点落点(禁用项跳过, 同 radix 的 disabled trigger)。
func (t *Tabs) enabledAt(i int32) bool {
	return i >= 0 && i < int32(len(t.items)) && !t.items[i].Disabled
}

// tabsSeek 从 from 起按 step 方向(±1)找第一个满足 ok 的下标, 走完没找到返回 -1。
// 抽成纯函数是为了能单测"跳过禁用标签 / 到端点不循环"的键盘逻辑(不需要真实元素)。
func tabsSeek(n, from, step int32, ok func(int32) bool) int32 {
	if step == 0 || n <= 0 {
		return -1
	}
	for i := from; i >= 0 && i < n; i += step {
		if ok(i) {
			return i
		}
	}
	return -1
}

func (t *Tabs) setFocusIndex(i int32) {
	if t.focus == i {
		return
	}
	t.focus = i
	if t.manual {
		t.Redraw(false)
		return
	}
	// automatic: 焦点移动即激活(radix activationMode="automatic")。
	t.setActive(i, true)
}

// nearestEnabled 从 i 起找一个可用标签(优先自己, 再往后, 最后往前); 全禁用时返回 i。
func (t *Tabs) nearestEnabled(i int32) int32 {
	if i < 0 || i >= int32(len(t.items)) {
		return i
	}
	if !t.items[i].Disabled {
		return i
	}
	for j := i + 1; j < int32(len(t.items)); j++ {
		if !t.items[j].Disabled {
			return j
		}
	}
	for j := i - 1; j >= 0; j-- {
		if !t.items[j].Disabled {
			return j
		}
	}
	return i
}

// notify 广播切换结果: i = -1 表示无选中(值回调收到空串, 对应上游的 value=null)。
func (t *Tabs) notify(i int32) {
	if t.cb != nil {
		t.cb(i)
	}
	if t.vcb != nil {
		if i >= 0 && int(i) < len(t.values) {
			t.vcb(t.values[i])
		} else if i < 0 {
			t.vcb("")
		}
	}
}

// syncPanels 按当前选中项显隐面板并重排(面板显隐改变布局高度)。
func (t *Tabs) syncPanels() {
	if len(t.panels) == 0 {
		return
	}
	parent := 0
	for idx, h := range t.panels {
		if h == 0 || !xc.XC_IsHXCGUI(h, xcc.XC_ELE) {
			continue
		}
		xc.XWidget_Show(h, idx == t.active)
		if parent == 0 {
			parent = xc.XWidget_GetParentEle(h)
		}
	}
	if parent != 0 {
		xc.XEle_AdjustLayout(parent)
	}
	t.redrawAll()
}

// reflowPanels 在绑定面板时按当前状态重排一次父级。
func (t *Tabs) reflowPanels() {
	parent := 0
	for _, h := range t.panels {
		if h != 0 && xc.XC_IsHXCGUI(h, xcc.XC_ELE) {
			parent = xc.XWidget_GetParentEle(h)
			break
		}
	}
	if parent != 0 {
		xc.XEle_AdjustLayout(parent)
	}
	t.redrawAll()
}

// redrawAll 整窗重绘: 只重绘列表会留下旧位置/旧显隐的残影(标签换行、面板切换都踩过)。
func (t *Tabs) redrawAll() {
	if hw := xui.HostWindowOf(t.Handle); hw != 0 {
		xc.XWnd_Redraw(hw, false)
	}
}

// onSize 尺寸事件: 延迟到下一轮 UI 循环再换行, 避免在布局趟里改自己的高度。
func (t *Tabs) onSize(hEle int, nFlags xcc.AdjustLayout_, nAdjustNo uint32, pbHandled *bool) int {
	t.scheduleWrap()
	return 0
}

func (t *Tabs) scheduleWrap() {
	if t == nil || t.wrapQueued {
		return
	}
	t.wrapQueued = true
	app.AfterFunc(0, func() {
		t.wrapQueued = false
		t.relayoutWrap()
	})
}

// relayoutWrap 按当前元素宽度重排换行标签与 + 钮(宽度没变不重复算):
//   - 行数取最少(maxPerRow = 可用宽 / 最小标签宽), 再把标签数平均到各行;
//   - 每行标签等宽、左对齐, 最后一行不足时右侧留空; + 钮优先放末行空位, 放不下另起一行;
//   - 行数变化时同步元素高度与布局项高度, 并逐级通知祖先重排(Auto 高的卡片/页面才会让位)。
func (t *Tabs) relayoutWrap() {
	if t == nil || !t.wrap || t.vertical || t.Element == nil {
		return
	}
	w := t.GetWidth()
	if w <= 0 || w == t.lastWrapW {
		return
	}
	t.layoutTabs(true)
}

// tabsWrapGrid 计算换行网格: 行数取最少(每行最多 inner/tabsWrapMinW 个),
// 再把标签数平均到各行; 返回每行个数与等宽标签宽(gap 是行内标签间距)。
// 标签少/宽不足时返回的 tabW 可能为 0。
func tabsWrapGrid(inner, n, gap int32) (rows, perRow, tabW int32) {
	if inner <= 0 || n <= 0 {
		return 0, 0, 0
	}
	perRowMax := inner / tabsWrapMinW
	if perRowMax < 1 {
		perRowMax = 1
	}
	rows = (n + perRowMax - 1) / perRowMax
	perRow = (n + rows - 1) / rows
	tabW = (inner - gap*(perRow-1)) / perRow
	return rows, perRow, tabW
}

// reflowAncestors 逐级通知祖先重排(同 Alert 的做法): 直接调父级对 ScrollArea 内容区
// 会把宽度打成 0, 遇到 LayoutFrame 必须交给框架自己排。
func (t *Tabs) reflowAncestors() {
	for p := xc.XWidget_GetParentEle(t.Handle); p != 0; p = xc.XWidget_GetParentEle(p) {
		if xc.XC_IsHXCGUI(p, xcc.XC_LAYOUT_FRAME) {
			xc.XEle_AdjustLayout(p)
			break
		}
		if pp := xc.XWidget_GetParentEle(p); pp != 0 && xc.XC_IsHXCGUI(pp, xcc.XC_LAYOUT_FRAME) {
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

// onPaintList 绘制列表底与"画在标签外侧"的三个元素:
// 焦点环(ring-3 需要 3px 外扩空间)、line 变体的指示条(横向下划线 / 纵向右侧竖条)。
func (t *Tabs) onPaintList(hEle int, hDraw int, pbHandled *bool) int {
	p := xui.BeginPaint(hEle, hDraw)
	if p == nil {
		return 0
	}
	*pbHandled = true
	th := xui.Current()

	radius := th.RadiusLg() // rounded-lg; line 变体 data-[variant=line]:rounded-none
	if t.variant == TabsDefault {
		p.FillRound(&p.Rc, th.Muted, radius)
	}

	for i := 0; i < len(t.items) && i < len(t.list); i++ {
		btn := t.list[i]
		if btn == nil {
			continue
		}
		rc := btn.GetRectEx()
		// line 变体的指示条: 位置由 indRect 持有(切换时滑动过渡, 见 animateIndicator)。
		// 不在过渡中时每帧跟住当前选中标签的矩形 —— 窗口缩放/换行重排后它会跟着走。
		if t.variant == TabsLine && int32(i) == t.active {
			cur := indicatorRectOf(rc, t.vertical)
			if !t.indAnim {
				t.indRect, t.indValid = cur, true
			}
		}
		// focus-visible:ring-3 ring-ring/50 —— 只画在键盘焦点所在的那个标签上。
		// 必须画**环带**(外扩的 3px 描边)而不是整块填充: 未选中的标签是透明的,
		// 填充色的内圈会从标签底下透出来, 变成"整块发灰"。
		if t.hasFocus && int32(i) == t.focus && xui.FocusedByKeyboard() {
			halo := xc.RECT{
				Left:   rc.Left - 2,
				Top:    rc.Top - 2,
				Right:  rc.Right + 2,
				Bottom: rc.Bottom + 2,
			}
			p.StrokeRound(&halo, th.Ring.WithAlpha(128), th.RadiusMd()+2, 3)
		}
	}
	// + 钮是独立的原生 Button(Tab 站点), 键盘焦点环带画在列表层(与标签同一口径)。
	if t.addBtn != nil && t.addFocus && xui.FocusedByKeyboard() {
		rc := t.addBtn.GetRectEx()
		halo := xc.RECT{Left: rc.Left - 2, Top: rc.Top - 2, Right: rc.Right + 2, Bottom: rc.Bottom + 2}
		p.StrokeRound(&halo, th.Ring.WithAlpha(128), th.RadiusMd()+2, 3)
	}
	// 指示条统一在标签之后画(它可能跨在相邻标签的边界上, 先画会被后画的标签底盖住)
	if t.variant == TabsLine && t.indValid && t.active >= 0 {
		line := t.indRect
		p.FillRound(&line, th.Foreground, 1)
	}
	return 0
}

// onPaintAdd 绘制末尾的 + 钮: 24×24 幽灵按钮, 悬停 bg-accent, 键盘焦点在列表层画环带 + 自身描边。
func (t *Tabs) onPaintAdd(hEle int, hDraw int, pbHandled *bool) int {
	p := xui.BeginPaint(hEle, hDraw)
	if p == nil {
		return 0
	}
	*pbHandled = true
	th := xui.Current()
	st := xui.StateOf(hEle)
	hv := xui.Hover(hEle, st.Hover)
	if hv > 0 {
		p.FillRound(&p.Rc, th.Accent.ScaleAlpha(hv), th.RadiusMd())
	}
	col := xui.Fade(th.Foreground.WithAlpha(153), th.Foreground, hv)
	cx, cy := (p.Rc.Left+p.Rc.Right)/2, (p.Rc.Top+p.Rc.Bottom)/2
	ir := xc.RECT{Left: cx - tabsIcon/2, Top: cy - tabsIcon/2, Right: cx + tabsIcon/2, Bottom: cy + tabsIcon/2}
	p.Icon(icons.IconPlus, &ir, col, 2)
	if t.addFocus && xui.FocusedByKeyboard() {
		p.StrokeRound(&p.Rc, th.Ring, th.RadiusMd(), 1)
	}
	return 0
}

// onPaintTab 绘制单个标签: 选中态底色 / 图标 + 文本 / 关闭钮 / focus-visible 边框。
func (t *Tabs) onPaintTab(hEle int, hDraw int, pbHandled *bool) int {
	p := xui.BeginPaint(hEle, hDraw)
	if p == nil {
		return 0
	}
	*pbHandled = true
	th := xui.Current()
	st := xui.StateOf(hEle)

	idx := t.indexOf(hEle)
	if idx < 0 || idx >= int32(len(t.items)) {
		return 0
	}
	it := t.items[idx]
	active := idx == t.active
	disabled := it.Disabled || st.Disabled
	radius := th.RadiusMd() // rounded-md
	closable := t.itemClosable(int(idx))
	closeRc := xc.RECT{}
	right := p.Rc.Right
	if closable {
		closeRc = tabsCloseRect(p.Rc)
		right = closeRc.Left - 2
	}

	if t.hasFocus && !disabled && idx == t.focus && xui.FocusedByKeyboard() {
		// focus-visible:border-ring
		p.StrokeRound(&p.Rc, th.Ring, radius, 1)
	}

	// 选中态过渡(对应 tabs.tsx 触发器的 transition-all): 用按钮级 HoverItem 键 0 驱动,
	// 切换时旧标签褪回未选、新标签淡入; 初始 / 重建状态在 rebuildTabs 里 Snap 到位不播。
	av := xui.HoverItem(hEle, 0, active)
	if t.variant == TabsDefault && av > 0 {
		// 底色与列表底色(th.Muted)做不透明混合: 半透明色叠在透明元素上会与上一帧残影合成。
		bg := th.Background
		if th.IsDark() {
			bg = tabsComposite(th.Muted, th.Input.ScaleAlpha(0.30)) // bg-input/30 合成到列表浅底
		}
		p.FillRound(&p.Rc, xui.Fade(th.Muted, bg, av), radius)
		if th.IsDark() {
			p.StrokeRound(&p.Rc, xui.Fade(th.Muted, th.Input, av), radius, 1) // border-input 淡入
		}
	}

	// 文本: 未选 text-foreground/60, 悬停或选中 text-foreground。
	// 悬停与选中共用同一条过渡(取较大进度), 选中切换时文字色跟着淡入淡出。
	hv := xui.Hover(hEle, st.Hover)
	if av > hv {
		hv = av
	}
	color := xui.Fade(th.Foreground.WithAlpha(153), th.Foreground, hv)
	if active && av >= 1 {
		color = th.Foreground
	}
	if disabled {
		// disabled:opacity-50 是组级透明: 文字/图标按宿主底色对半预混(同 Button, 见 DESIGN 61)
		color = color.Mix(th.Muted, 0.5)
	}

	f := xui.FontHandle(xui.FontSpec{
		Family: th.FontDefault.Family,
		Size:   th.FontDefault.Size,
		// text-sm font-medium(500): 中文回退字体没有 Medium 字重, 浏览器按常规渲染,
		// 这里若用 Bold(700) 会明显比 shadcn 粗(实测对比)。
	})
	if f != 0 {
		p.Draw.SetFont(f)
	}

	// 内容宽度: 图标(size-4)+ gap-1.5 + 文字; 横向整体居中(有关闭钮时在关闭钮左侧剩余区域居中),
	// 纵向左对齐(px-1.5 / pl-1)。
	var tw int32
	if it.Text != "" && f != 0 {
		tw = xui.TextWidth(it.Text, f)
	}
	content := tw
	hasIcon := it.Icon != ""
	if hasIcon {
		content += tabsIcon
		if it.Text != "" {
			content += tabsIconGap
		}
	}
	cy := (p.Rc.Top + p.Rc.Bottom) / 2
	x := p.Rc.Left + (right-p.Rc.Left-content)/2
	if t.vertical {
		x = p.Rc.Left + tabsTextX
		if hasIcon {
			x = p.Rc.Left + tabsIconPadX // has-data-[icon=inline-start]:pl-1
		}
	} else if (hasIcon || closable) && x < p.Rc.Left+tabsIconPadX {
		x = p.Rc.Left + tabsIconPadX
	}
	if hasIcon {
		irc := xc.RECT{Left: x, Top: cy - tabsIcon/2, Right: x + tabsIcon, Bottom: cy + tabsIcon/2}
		p.Icon(it.Icon, &irc, color, 2)
		x += tabsIcon + tabsIconGap
	}
	if it.Text != "" {
		dy := textVDy(it.Text)
		rcF := xc.RECTF{
			Left:   float32(x),
			Top:    float32(p.Rc.Top) - dy,
			Right:  float32(right),
			Bottom: float32(p.Rc.Bottom) - dy,
		}
		// whitespace-nowrap(tabs.tsx): 标签变窄(有更多标签 / 关闭钮)时不折成两行, 超宽省略号裁剪。
		p.TextF(it.Text, &rcF, color,
			xcc.TextAlignFlag_Left|xcc.TextAlignFlag_Vcenter|xcc.TextFormatFlag_NoWrap|xcc.TextTrimming_EllipsisCharacter)
	}
	if closable {
		closeCol := color
		if !disabled && t.hoverClose == idx {
			p.FillRound(&closeRc, th.Accent, th.RadiusSm())
			closeCol = th.Foreground
		}
		cx, ccy := (closeRc.Left+closeRc.Right)/2, (closeRc.Top+closeRc.Bottom)/2
		ir := xc.RECT{
			Left:   cx - tabsCloseIcon/2,
			Top:    ccy - tabsCloseIcon/2,
			Right:  cx + tabsCloseIcon/2,
			Bottom: ccy + tabsCloseIcon/2,
		}
		p.Icon(icons.IconX, &ir, closeCol, 2)
	}
	return 0
}

func (t *Tabs) indexOf(hEle int) int32 {
	n := len(t.list)
	if len(t.items) < n {
		n = len(t.items)
	}
	for i := 0; i < n; i++ {
		if b := t.list[i]; b != nil && b.Handle == hEle {
			return int32(i)
		}
	}
	return -1
}
