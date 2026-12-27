package ui

import (
	"strconv"

	"github.com/twgh/xcgui/widget"
	"github.com/twgh/xcgui/window"
	"github.com/twgh/xcgui/xc"
	"github.com/twgh/xcgui/xcc"
	"github.com/twgh/xui"
	"github.com/twgh/xui/icons"
)

// 分页组件的几何规格(逻辑像素), 对应 shadcn pagination.tsx + button.tsx 的尺寸类:
// 默认档按 size-8 / h-8(32), sm 档按 size-7 / h-7(28) 与按钮 sm 的 font 13 / gap 4。
const (
	pagGap int32 = 2 // PaginationContent 的 gap-0.5
	// pagMaxLinks 是"不折叠"的最大页数: 超过它就只显示首/末页 + 当前页 ±1 + 省略号。
	pagMaxLinks = 7
	// pagCompactMaxLinks 是紧凑形态(WithPaginationCompact)的最大页数: 超过它折叠成 5 槽。
	pagCompactMaxLinks = 5
)

// pagSpec 是分页某一尺寸档的几何规格。
type pagSpec struct {
	linkH      int32 // 链接方形边长(size-8 / size-7)
	padOuter   int32 // 上一页/下一页靠图标一侧的内边距(pl-1.5! / 收窄)
	padInner   int32 // 上一页/下一页靠文字一侧的内边距(pr-2.5! / 收窄)
	padIn      int32 // 页码数字到方角标边缘的呼吸量(避免两位数贴边)
	icon       int32 // 图标边长(size-4)
	iconGap    int32 // 图标与文字间距(button 的 gap-1.5 / sm 的 gap-1)
	pressShift int32 // 按下位移预留(active:translate-y-px, 语义同 button.go)
	radiusCap  int32 // >0: rounded-[min(--radius-md, cap)]; 0 = RadiusLg
	fontPx     int32 // >0 覆盖字号(sm = 13); 0 = 主题 FontDefault
}

var pagSpecs = map[SelectSize]pagSpec{
	SelectSizeDefault: {linkH: 32, padOuter: 6, padInner: 10, padIn: 4, icon: 16, iconGap: 6, pressShift: 1},
	SelectSizeSm:      {linkH: 28, padOuter: 5, padInner: 8, padIn: 3, icon: 16, iconGap: 4, pressShift: 1, radiusCap: 12, fontPx: 13},
}

// pagSpecOf 返回尺寸档的规格, 未知档按 default。
func pagSpecOf(size SelectSize) pagSpec {
	if sp, ok := pagSpecs[size]; ok {
		return sp
	}
	return pagSpecs[SelectSizeDefault]
}

// radius 返回该尺寸档的链接圆角。
func (sp pagSpec) radius(t *xui.Theme) int32 {
	if sp.radiusCap <= 0 {
		return t.RadiusLg()
	}
	if r := t.RadiusMd(); r < sp.radiusCap {
		return r
	}
	return sp.radiusCap
}

// fontHandle 返回该尺寸档的文字字体句柄。
func (sp pagSpec) fontHandle(t *xui.Theme) int {
	spec := t.FontDefault
	if sp.fontPx > 0 {
		spec.Size = sp.fontPx
	}
	return xui.FontHandle(spec)
}

// Pagination 分页组件(纯自绘: 一个元素承载全部链接, 鼠标驱动)。
//
// 与 shadcn pagination.tsx(radix-nova) 对齐:
//   - 条目序列 = [上一页][1][2]…[n][下一页], 内容整体水平居中
//     (nav 的 mx-auto flex w-full justify-center), 条目间距 gap-0.5;
//   - 页码链接是 Button size="icon"(32×32): 未选中为 ghost(悬停 bg-muted),
//     当前页为 outline(bg-background + border + hover:bg-muted);
//   - 上一页/下一页 = 图标(chevron-left/right, size-4) + 文字, 靠图标一侧 6px、
//     靠文字一侧 10px(pl-1.5 pr-2.5 / 反过来), 图标与文字间距 6px(gap-1.5);
//   - 省略号是 size-8 的 more-horizontal 图标(muted-foreground), 不可点击;
//   - 页数超过 pagMaxLinks(7) 时折叠成 7 个固定槽位(首段 / 中段 / 末段三种排布),
//     槽位数恒定 → 整行宽度不随页码变化, 条目的屏幕位置也不会跳(见 links);
//   - 悬停过渡走运行时 xui.HoverItem(150ms + cubic-bezier, 逐项键 = 下标 + 1),
//     按下 active:translate-y-px 下沉 1px;
//   - 到首页/末页时上一页/下一页按"禁用"绘制(50% 透明, 不响应鼠标)。
//
// 为什么整块自绘而不是拼 Button 子元素: 页码数量随数据变化, 拼子元素就得反复
// 创建/销毁元素并重排布局; 单元素自绘只需要一次命中测试(同 slider.go 的路线)。
//
// 形态对齐 shadcn 文档的三个示例: 完整(上一页/页码/下一页, 默认)、简洁(只有页码,
// WithPaginationSimple)、仅上一页/下一页(WithPaginationNavOnly, 配合"每页行数"选择器)。
// 上一页/下一页还可再隐藏文字只留 chevron(WithPaginationHideText), 对应 `hidden sm:block`。
//
// 键盘可达: 整块是一个 Tab 站点(链接级各占一个 Tab 站点需要每个链接一个元素, 与
// 单元素自绘冲突), 进入后用 ←/→ 在条目间移动、Home/End 跳到首末、Enter/Space 激活;
// 焦点环只在键盘获得焦点时绘制(focus-visible 语义)。
type Pagination struct {
	*widget.Element

	total    int // 总条目数
	pageSize int // 每页条目数
	page     int // 当前页(1 起)
	prevText string
	nextText string
	cb       func(page int)

	mode     pagMode // 显示形态(完整 / 只有页码 / 只有上一页下一页)
	hideText bool    // 上一页/下一页只显示 chevron(文字隐藏)

	size    SelectSize      // 尺寸档(对应 antd size): default 32 / sm 28
	align   PaginationAlign // 内容水平对齐(对应 antd align): 默认居中
	compact bool            // 紧凑页码槽位(对应 antd showLessItems): 折叠 7 槽 → 5 槽

	disabled         bool // 整体禁用(对应 antd disabled): 50% 透明、不可交互
	hideOnSinglePage bool // 只有一页时隐藏(对应 antd hideOnSinglePage)
	hidden           bool // 当前因 hideOnSinglePage 折叠(元素高度已收为 0)

	// 折叠前的尺寸声明: 恢复时原样写回(隐藏只改元素高与布局项高声明, 不动宽)
	savedHT     xcc.Layout_Size_
	savedHParam int32
	savedEleH   int32

	hover   int // 鼠标悬停的条目下标(-1 = 无)
	pressed int // 按下的条目下标(-1 = 无)
	focus   int // 键盘焦点所在条目下标(-1 = 还没进过聚焦态)

	items []pagItem // 最近一次布局结果(绘制与命中测试共用)

	wFont int   // 上次量宽用的字体句柄(-1 = 还没量过)
	prevW int32 // 上一页文字宽
	nextW int32 // 下一页文字宽
}

// pagMode 是分页的显示形态。
type pagMode int

const (
	pagModeFull   pagMode = iota // [上一页][1][2]…[n][下一页]
	pagModeSimple                // 只有页码(shadcn 的"简洁"示例)
	pagModeNav                   // 只有上一页/下一页(shadcn 的"仅图标"示例, 配合每页行数选择器)
)

// PaginationAlign 是分页条内容在容器内的水平对齐方式(对应 antd align)。
type PaginationAlign int

const (
	PaginationAlignCenter PaginationAlign = iota // 默认: 内容居中(shadcn mx-auto justify-center)
	PaginationAlignStart                         // 靠左
	PaginationAlignEnd                           // 靠右
)

// PaginationOption 分页组件配置项, 构造时传入。
type PaginationOption func(*Pagination)

// WithPrevText 覆盖"上一页"的文字(shadcn 默认 "Previous")。
func WithPrevText(s string) PaginationOption { return func(g *Pagination) { g.prevText = s } }

// WithNextText 覆盖"下一页"的文字(shadcn 默认 "Next")。
func WithNextText(s string) PaginationOption { return func(g *Pagination) { g.nextText = s } }

// WithPaginationSimple 只要页码, 不显示上一页/下一页(对应文档的"简洁"示例)。
func WithPaginationSimple() PaginationOption {
	return func(g *Pagination) { g.mode = pagModeSimple }
}

// WithPaginationNavOnly 只要上一页/下一页, 不显示页码(对应文档的"仅图标"示例,
// 适合配上"每页行数"选择器的数据表)。
func WithPaginationNavOnly() PaginationOption {
	return func(g *Pagination) { g.mode = pagModeNav }
}

// WithPaginationHideText 上一页/下一页只显示 chevron 图标、不显示文字
// (对应 pagination.tsx 里文字上的 `hidden sm:block`, 窄容器里省地方)。
func WithPaginationHideText() PaginationOption {
	return func(g *Pagination) { g.hideText = true }
}

// WithPaginationDisabled 整体禁用分页(对应 antd disabled): 整条按 50% 透明绘制,
// 不响应鼠标 / 键盘, 不进 Tab 焦点; 程序化 SetTotal / SetPageSize / SetPage 仍生效。
func WithPaginationDisabled() PaginationOption {
	return func(g *Pagination) { g.disabled = true }
}

// WithPaginationHideOnSinglePage 只有一页时隐藏分页器(对应 antd hideOnSinglePage):
// 页数 ≤ 1 时不绘制条目、不响应命中与键盘, 并把元素高度收为 0(流式布局随之收缩);
// 页数回到 ≥ 2 时自动恢复折叠前的高度。
func WithPaginationHideOnSinglePage() PaginationOption {
	return func(g *Pagination) { g.hideOnSinglePage = true }
}

// WithPaginationSize 设置尺寸档(对应 antd size): 只取 default 32 / sm 28 两档;
// sm 的链接方形、文字与图标间距一起收窄, 圆角与按钮 sm 同口径(min(--radius-md, 12))。
func WithPaginationSize(s SelectSize) PaginationOption {
	return func(g *Pagination) { g.size = s }
}

// WithPaginationAlign 设置链接条内容的水平对齐(对应 antd align: start / center / end):
// 只改内容起点, 窄容器放不下时仍左对齐兜底(不裁内容)。
func WithPaginationAlign(a PaginationAlign) PaginationOption {
	return func(g *Pagination) { g.align = a }
}

// WithPaginationCompact 使用紧凑页码槽位(对应 antd showLessItems): 页数多时把折叠
// 从 7 槽缩到 5 槽(靠前 / 靠后带相邻页, 中段只留首末与当前页), 槽位数仍恒定防宽度跳。
func WithPaginationCompact() PaginationOption {
	return func(g *Pagination) { g.compact = true }
}

// NewPagination 创建分页组件。cx 是元素宽度(内容在其中按对齐方式摆放, 默认居中,
// 可传布局填充后的宽度), cy 传 0 时使用尺寸档的默认高度(视觉高 + 按下位移预留)。
func NewPagination(x, y, cx, cy int32, hParent int, opts ...PaginationOption) *Pagination {
	g := &Pagination{
		page:     1,
		pageSize: 10,
		prevText: "Previous",
		nextText: "Next",
		hover:    -1,
		pressed:  -1,
		focus:    -1,
		wFont:    -1,
	}
	for _, o := range opts {
		o(g)
	}
	sp := pagSpecOf(g.size)
	if cy <= 0 {
		cy = sp.linkH + sp.pressShift
	}
	if cx <= 0 {
		cx = sp.linkH * 6
	}
	ele := widget.NewElement(x, y, cx, cy, hParent)
	if ele == nil {
		return nil
	}
	g.Element = ele
	ele.EnableBkTransparent(true)
	ele.EnableDrawBorder(false)
	// 整块是一个 Tab 站点: 链接级焦点(每个链接一个 Tab 站点)需要每个链接一个元素,
	// 与单元素自绘冲突 —— 进入后用 ←/→ 在条目间移动(见类型注释)。
	ele.EnableFocus(true)
	ele.EnableSwitchFocus(true)
	xc.XEle_EnableDrawFocus(ele.Handle, false) // 原生焦点框灭掉, 自己画 focus-visible 环

	ele.AddEvent_Paint(g.onPaint)
	// 悬停条目判定: MouseStay 不带坐标, 用 MouseMove 做命中测试
	// (只在命中项变化时重绘, 见 iconTile 的同款处理)
	ele.AddEvent_MouseMove(func(hEle int, nFlags int, pPt *xc.POINT, pbHandled *bool) int {
		if g.disabled || g.hidden {
			return 0
		}
		g.setHover(g.hit(pPt.X, pPt.Y))
		return 0
	})
	ele.AddEvent_MouseLeave(func(hEle, hEleStay int, pbHandled *bool) int {
		g.pressed = -1
		g.setHover(-1)
		return 0
	})
	press := func(hEle int, nFlags int, pPt *xc.POINT, pbHandled *bool) int {
		if g.disabled || g.hidden {
			return 0
		}
		xui.NotePointerPress() // 鼠标操作标记焦点来源, 保持 focus-visible 语义
		g.pressed = g.hit(pPt.X, pPt.Y)
		g.setHover(g.pressed)
		ele.Redraw(true)
		return 0
	}
	ele.AddEvent_LButtonDown(press)
	// 连点同一位置时, 第 2 / 4... 次按下的窗口消息是 WM_LBUTTONDBLCLK, xcgui 不会
	// 派发 LButtonDown(同 input.go 吞双击的说明): 不接双击的话快速连点会丢一半, 点 5 下
	// 只翻 3 页。按下逻辑必须与 LButtonDown 共用, 抬起才能照常命中并翻页。
	ele.AddEvent_LButtonDBClick(press)
	ele.AddEvent_LButtonUp(func(hEle int, nFlags int, pPt *xc.POINT, pbHandled *bool) int {
		if g.disabled || g.hidden {
			g.pressed = -1
			return 0
		}
		idx := g.pressed
		g.pressed = -1
		// 按下与抬起必须落在同一个条目上才算点击(与按钮语义一致)
		if idx >= 0 && idx < len(g.items) && idx == g.hit(pPt.X, pPt.Y) {
			g.activate(g.items[idx])
			g.focus = idx // 键盘操作从这里接着走(浏览器里点过的链接也保持焦点)
		}
		// 翻页回调会在 OnChange 里更新调用方的文字(Label 等): 这里在回调之后对分页元件
		// 做立即重绘(只刷自身区域, 不整窗重绘), 连点下一页即时响应, 调用方 Label 仍会在
		// 下一帧落地(实测 ~7ms)。
		g.redrawNow()
		return 0
	})
	// 焦点进出: 只在"进入"时把焦点放到当前页(没有则第一个可点条目), 并重绘焦点环。
	ele.AddEvent_SetFocus(func(hEle int, pbHandled *bool) int {
		if g.focus < 0 || g.focus >= len(g.items) {
			g.focusIntoView()
		}
		ele.Redraw(true)
		return 0
	})
	ele.AddEvent_KillFocus(func(hEle int, pbHandled *bool) int {
		ele.Redraw(true)
		return 0
	})
	xui.AttachWindow(ele.Handle, true)
	// 键盘处理必须挂在**窗口级**: 元素开了 EnableSwitchFocus(Tab 才能进入)后, xcgui
	// 会把 ←/→ 当成"切换焦点"并在元素 KeyDown 之前就执行 —— 探针实测元素回调里焦点
	// 已经落到下一个控件上, 拦不住。窗口 KeyDown 先于元素派发且此时焦点还正确,
	// 在这里按"当前焦点是不是本元素"分发、置 pbHandled 即可(实测焦点保持不动)。
	if hWindow := xc.XC_hWindowFromHWnd(xc.XWidget_GetHWND(ele.Handle)); hWindow != 0 {
		if w := window.NewByHandle(hWindow); w != nil {
			id := w.AddEvent_KeyDown(func(hWin int, wParam, lParam uintptr, pbHandled *bool) int {
				if xc.XWnd_GetFocusEle(hWin) != ele.Handle {
					return 0
				}
				return g.onKeyDown(wParam, pbHandled)
			})
			// 回调挂在**窗口**上, 元素先于窗口销毁时不会自动摘掉(会留下一个引用死元素的
			// 闭包, 每次按键都白跑一遍) —— 元素销毁时按回调 ID 反注册。注意元素的
			// XE_DESTROY 在窗口销毁**之后**才派发(见 DESIGN 第八节 54), 窗口已经没了
			// 就不能再拿句柄去反注册。
			ele.AddEvent_Destroy(func(hEle int, pbHandled *bool) int {
				if id > 0 {
					if xc.XC_IsHXCGUI(hWindow, xcc.XC_WINDOW) {
						w.RemoveEvent(xcc.WM_KEYDOWN, id)
					}
					id = 0
				}
				return 0
			})
		}
	}
	g.refreshHidden()
	g.syncState()
	return g
}

// onKeyDown 处理键盘: ←/→(以及 ↑/↓) 在条目间移动焦点, Home/End 首末, Enter/Space 激活。
//
// 跳过省略号与到边界的禁用条目(同 hit 的可点击口径), 到底后不循环 —— 分页是有序
// 列表, 循环会让人分不清走到了哪一端。整体禁用 / 单页隐藏时整块不响应键盘。
func (g *Pagination) onKeyDown(wParam uintptr, pbHandled *bool) int {
	if g.disabled || g.hidden {
		return 0
	}
	switch wParam {
	case 0x25, 0x27, 0x26, 0x28: // VK_LEFT / VK_RIGHT / VK_UP / VK_DOWN
		// ↑/↓ 也当"上一项/下一项": 分页只有一条横向的条目序列, 且方向键被框架默认
		// 用来切焦点(见调用点), 不拦就会跑到别的控件上。
		g.focusMove(wParam == 0x27 || wParam == 0x28)
	case 0x24, 0x23: // VK_HOME / VK_END
		g.focusMoveToEdge(wParam == 0x23)
	case 0x0D, 0x20: // VK_RETURN / VK_SPACE
		if g.focus >= 0 && g.focus < len(g.items) {
			g.activate(g.items[g.focus])
			g.redrawNow()
		}
	default:
		return 0
	}
	*pbHandled = true
	return 0
}

// focusIntoView 把键盘焦点放到当前页(没有页码条目时退回第一个可点条目)。
func (g *Pagination) focusIntoView() {
	g.refreshItems()
	for i := range g.items {
		if g.items[i].kind == pagPage && g.items[i].page == g.page {
			g.focus = i
			return
		}
	}
	for i := range g.items {
		if g.clickable(i) {
			g.focus = i
			return
		}
	}
	g.focus = -1
}

// focusMove 把焦点往左/往右挪一个可点条目(到端点后不动)。
func (g *Pagination) focusMove(right bool) {
	g.refreshItems()
	if g.focus < 0 || g.focus >= len(g.items) {
		g.focusIntoView()
		g.Redraw(true)
		return
	}
	step := 1
	if !right {
		step = -1
	}
	if i := pagSeek(len(g.items), g.focus+step, step, g.clickable); i >= 0 {
		g.focus = i
		g.Redraw(true)
	}
}

// focusMoveToEdge 把焦点挪到第一个/最后一个可点条目(Home/End 语义, 不是"当前页")。
func (g *Pagination) focusMoveToEdge(last bool) {
	g.refreshItems()
	from, step := 0, 1
	if last {
		from, step = len(g.items)-1, -1
	}
	if i := pagSeek(len(g.items), from, step, g.clickable); i >= 0 {
		g.focus = i
		g.Redraw(true)
	}
}

// pagSeek 从 from 起按 step 方向(±1)找第一个满足 ok 的下标, 走完没找到返回 -1。
// 抽成纯函数是为了能单测键盘的"跳过省略号/到边界导航项"逻辑(不需要真实元素)。
func pagSeek(n, from, step int, ok func(int) bool) int {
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

// refreshItems 在没有绘制过(刚创建就被 Tab 到)时先算一次条目表。
func (g *Pagination) refreshItems() {
	if len(g.items) > 0 {
		return
	}
	var rc xc.RECT
	xc.XEle_GetClientRect(g.Handle, &rc)
	g.build(rc)
}

// clickable 报告条目下标是否可点(省略号与到边界的上一页/下一页不可点)。
func (g *Pagination) clickable(i int) bool {
	if g.disabled || g.hidden || i < 0 || i >= len(g.items) {
		return false
	}
	it := g.items[i]
	pages := g.PageCount()
	if it.kind == pagEllipsis {
		return false
	}
	if it.kind == pagPrev && g.page <= 1 {
		return false
	}
	if it.kind == pagNext && g.page >= pages {
		return false
	}
	return true
}

// SetTotal 设置总条目数(0 也占一页)。开启 hideOnSinglePage 时页数回到 1 会自动折叠。
func (g *Pagination) SetTotal(total int) *Pagination {
	if total < 0 {
		total = 0
	}
	g.total = total
	g.clampPage()
	g.refreshHidden()
	g.Redraw(false)
	return g
}

// SetPageSize 设置每页条目数(至少 1)。
func (g *Pagination) SetPageSize(size int) *Pagination {
	if size < 1 {
		size = 1
	}
	g.pageSize = size
	g.clampPage()
	g.refreshHidden()
	g.Redraw(false)
	return g
}

// SetPage 设置当前页(1 起, 越界夹紧)。**不触发** OnChange —— 供调用方把
// 组件状态同步到自己的数据游标(OnChange 只响应鼠标点击)。
func (g *Pagination) SetPage(page int) *Pagination {
	g.page = page
	g.clampPage()
	g.Redraw(false)
	return g
}

// SetDisabled 设置整体禁用(对应 antd disabled): 50% 透明、不响应鼠标 / 键盘 / 焦点;
// 程序化 SetTotal / SetPageSize / SetPage 仍生效。
func (g *Pagination) SetDisabled(v bool) *Pagination {
	if g == nil {
		return g
	}
	g.disabled = v
	if v {
		g.hover, g.pressed, g.focus = -1, -1, -1
	}
	g.syncState()
	g.Redraw(false)
	return g
}

// Disabled 返回是否整体禁用。
func (g *Pagination) Disabled() bool { return g == nil || g.disabled }

// SetHideOnSinglePage 设置"只有一页时隐藏"(对应 antd hideOnSinglePage):
// 页数 ≤ 1 时不绘制条目、不响应命中与键盘, 并把元素高度收为 0; 页数回到 ≥ 2 时恢复。
func (g *Pagination) SetHideOnSinglePage(v bool) *Pagination {
	if g == nil {
		return g
	}
	g.hideOnSinglePage = v
	g.refreshHidden()
	g.Redraw(false)
	return g
}

// refreshHidden 按当前页数收敛 hideOnSinglePage 的折叠状态。
//
// 折叠不用 Show(false): 它会把布局项高度声明重置成 Layout_Size_Disable 且 Show(true)
// 不恢复(见 DESIGN 第八节 197)。这里改为记住元素高与布局项高度声明, 折叠时把元素高与
// 布局项高度都改成 0, 恢复时原样写回并逐级重排祖先。
func (g *Pagination) refreshHidden() {
	if g == nil || g.Element == nil {
		return
	}
	want := pagShouldHide(g.hideOnSinglePage, g.PageCount())
	if want == g.hidden {
		return
	}
	if want {
		var old xc.RECT
		xc.XEle_GetWndClientRect(g.Handle, &old)
		g.hidden = true
		g.hover, g.pressed, g.focus = -1, -1, -1
		g.items = g.items[:0]
		g.LayoutItem_GetHeight(&g.savedHT, &g.savedHParam)
		g.savedEleH = g.GetHeight()
		if g.savedEleH <= 0 {
			sp := pagSpecOf(g.size)
			g.savedEleH = sp.linkH + sp.pressShift
		}
		g.SetHeight(0)
		g.LayoutItem_SetHeight(xcc.Layout_Size_Fixed, 0)
		g.syncState()
		pagReflow(g.Handle, old)
	} else {
		var old xc.RECT
		xc.XEle_GetWndClientRect(g.Handle, &old)
		g.hidden = false
		g.SetHeight(g.savedEleH)
		g.LayoutItem_SetHeight(g.savedHT, g.savedHParam)
		g.syncState()
		pagReflow(g.Handle, old)
		g.Redraw(false)
	}
}

// pagShouldHide 报告是否应因 hideOnSinglePage 折叠(页数 ≤ 1)。
// 抽成纯函数便于单测(不需要真实元素)。
func pagShouldHide(hideOnSinglePage bool, pages int) bool {
	return hideOnSinglePage && pages <= 1
}

// syncState 把禁用 / 折叠状态同步到原生元素: 禁用关 Enable, 禁用或折叠都不进 Tab。
func (g *Pagination) syncState() {
	if g == nil || g.Element == nil {
		return
	}
	g.Enable(!g.disabled)
	g.EnableFocus(!g.disabled && !g.hidden)
	g.EnableSwitchFocus(!g.disabled && !g.hidden)
	g.SetCursor(controlCursor(g.disabled))
}

// pagReflow 在元素高度变化后逐级通知祖先重排, 并把整窗重绘一次(擦掉折叠 / 恢复前的
// 旧像素; 口径同 group.go 的 reflowAfterResize, 这里保留局部实现以免把按钮组一并拉进
// pagination 闭包)。
func pagReflow(hEle int, oldRc xc.RECT) {
	if hEle == 0 || !xc.XC_IsHXCGUI(hEle, xcc.XC_ELE) {
		return
	}
	xc.XEle_AdjustLayout(hEle)
	for p := xc.XWidget_GetParentEle(hEle); p != 0; p = xc.XWidget_GetParentEle(p) {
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
	var newRc xc.RECT
	xc.XEle_GetWndClientRect(hEle, &newRc)
	if oldRc.Left == newRc.Left && oldRc.Top == newRc.Top &&
		oldRc.Right == newRc.Right && oldRc.Bottom == newRc.Bottom {
		return
	}
	if hwnd := xc.XWidget_GetHWND(hEle); hwnd != 0 {
		if hw := xc.XC_hWindowFromHWnd(hwnd); hw != 0 {
			xc.XWnd_Redraw(hw, true)
		}
	}
}

// Page 返回当前页(1 起)。
func (g *Pagination) Page() int { return g.page }

// PageCount 返回总页数(至少 1)。
func (g *Pagination) PageCount() int {
	if g.pageSize < 1 {
		return 1
	}
	n := (g.total + g.pageSize - 1) / g.pageSize
	if n < 1 {
		n = 1
	}
	return n
}

// OnChange 注册页码变化回调(page 为 1 起的新页码; SetPage 不会触发)。
func (g *Pagination) OnChange(fn func(page int)) *Pagination {
	g.cb = fn
	return g
}

// setPage 切页: notify=true(鼠标点击)时触发 OnChange。
func (g *Pagination) setPage(page int, notify bool) {
	if page < 1 {
		page = 1
	}
	if n := g.PageCount(); page > n {
		page = n
	}
	if page == g.page {
		return
	}
	g.page = page
	// 这里不重绘: 鼠标点击 / 键盘激活的调用方在回调之后对元件做立即重绘(redrawNow),
	// 避免元件延迟重绘合并到下一帧带来的发顿。
	if notify && g.cb != nil {
		g.cb(page)
	}
}

// redrawNow 在翻页回调之后对分页元件做一次立即重绘: 只刷分页自身区域, 不整窗重绘;
// 实测调用方在 OnChange 里 SetText + Redraw(false) 的 Label 仍会在下一帧(~7ms)落地
// (元件立即重绘不会吞掉回调之后才标记的待重绘区域), 连续点下一页即时响应不发顿。
func (g *Pagination) redrawNow() {
	if g == nil || g.Element == nil {
		return
	}
	g.Element.Redraw(true)
}

// clampPage 把当前页夹回 [1, PageCount]。
func (g *Pagination) clampPage() {
	if n := g.PageCount(); g.page > n {
		g.page = n
	}
	if g.page < 1 {
		g.page = 1
	}
}

// activate 响应点击。
func (g *Pagination) activate(it pagItem) {
	switch it.kind {
	case pagPrev:
		g.setPage(g.page-1, true)
	case pagNext:
		g.setPage(g.page+1, true)
	case pagPage:
		g.setPage(it.page, true)
	}
}

// setHover 更新悬停条目(变化才重绘)。
func (g *Pagination) setHover(i int) {
	if g.hover == i {
		return
	}
	g.hover = i
	g.Element.Redraw(true)
}

// links 返回要显示的页码序列(0 表示省略号); compact 形态走 5 槽折叠。
//
// 三段式取自 shadcn 文档里 generatePagination 的写法(首段 / 中段 / 末段), 但**三段
// 都固定占同样多的槽位**: 官方那版首段 6 个、中段 7 个, 翻页跨段时整行会宽出一个页码位,
// 居中排布下"下一页"会跟着往右跳(实测反馈: 点着点着就点不到了)。槽位数恒定 → 条目
// 总宽恒定 → 每个条目的位置都不随页码变化(点击位置稳定)。
func (g *Pagination) links() []int {
	if g.compact {
		return pagCompactLinks(g.page, g.PageCount())
	}
	return pagLinks(g.page, g.PageCount())
}

// pagLinks 是默认的 7 槽折叠(恒定 7 槽: 首段 / 中段 / 末段三种排布)。
func pagLinks(p, n int) []int {
	if n <= pagMaxLinks {
		out := make([]int, 0, n)
		for i := 1; i <= n; i++ {
			out = append(out, i)
		}
		return out
	}
	switch {
	case p <= 4:
		// [1][2][3][4][5][…][n]
		return []int{1, 2, 3, 4, 5, 0, n}
	case p >= n-3:
		// [1][…][n-4][n-3][n-2][n-1][n]
		return []int{1, 0, n - 4, n - 3, n - 2, n - 1, n}
	default:
		// [1][…][p-1][p][p+1][…][n]
		return []int{1, 0, p - 1, p, p + 1, 0, n}
	}
}

// pagCompactLinks 是紧凑形态的 5 槽折叠(对应 antd showLessItems: 5 页码减到 3 个):
// 靠前 [1][2][3][…][n] / 靠后 [1][…][n-2][n-1][n] / 中段 [1][…][p][…][n],
// 页数 > 5 时恒为 5 槽, 槽位数恒定 → 整行宽度与条目位置不随页码跳。
func pagCompactLinks(p, n int) []int {
	if n <= pagCompactMaxLinks {
		out := make([]int, 0, n)
		for i := 1; i <= n; i++ {
			out = append(out, i)
		}
		return out
	}
	switch {
	case p <= 3:
		// [1][2][3][…][n]
		return []int{1, 2, 3, 0, n}
	case p >= n-2:
		// [1][…][n-2][n-1][n]
		return []int{1, 0, n - 2, n - 1, n}
	default:
		// [1][…][p][…][n]
		return []int{1, 0, p, 0, n}
	}
}

// hit 返回客户区内 (x,y) 命中的条目下标, 未命中(或落在不可点击条目上)返回 -1。
func (g *Pagination) hit(x, y int32) int {
	if g.disabled || g.hidden {
		return -1
	}
	var rc xc.RECT
	xc.XEle_GetClientRect(g.Handle, &rc)
	g.build(rc)
	for i := range g.items {
		if !g.clickable(i) {
			continue // 省略号(同 shadcn 的 sr-only span)/ 到边界的上一页下一页
		}
		it := g.items[i]
		if x >= it.rc.Left && x < it.rc.Right && y >= it.rc.Top && y < it.rc.Bottom {
			return i
		}
	}
	return -1
}

// sequence 返回条目序列(只有 kind/page, 没有矩形), 供 build 与单测共用。
//
// 完整 = [上一页][1][2]…[n][下一页] / 简洁 = [1][2]…[n] / 仅导航 = [上一页][下一页]。
func (g *Pagination) sequence() []pagItem {
	var out []pagItem
	if g.mode != pagModeSimple {
		out = append(out, pagItem{kind: pagPrev})
	}
	if g.mode != pagModeNav {
		for _, v := range g.links() {
			if v == 0 {
				out = append(out, pagItem{kind: pagEllipsis})
				continue
			}
			out = append(out, pagItem{kind: pagPage, page: v})
		}
	}
	if g.mode != pagModeSimple {
		out = append(out, pagItem{kind: pagNext})
	}
	return out
}

// build 计算条目矩形(绘制与命中测试共用)。origin 是元素客户区矩形。
func (g *Pagination) build(origin xc.RECT) {
	if g.hidden {
		g.items = g.items[:0]
		return
	}
	g.refresh()
	g.items = append(g.items[:0], g.sequence()...)
	sp := pagSpecOf(g.size)

	// 宽度: 页码/省略号是尺寸档方形, 上一页/下一页 = 内边距 + 图标 + 间距 + 文字 + 内边距
	prevW, nextW := g.prevW, g.nextW
	if g.hideText {
		prevW, nextW = 0, 0
	}
	widths := make([]int32, len(g.items))
	content := pagGap * int32(len(g.items)-1)
	for i := range g.items {
		w := sp.linkH
		switch g.items[i].kind {
		case pagPrev:
			w = sp.padOuter + sp.icon + prevW + sp.padInner
			if prevW > 0 {
				w += sp.iconGap
			}
			if g.hideText {
				w = sp.linkH // 隐藏文字只剩方形链接(同默认档 32 方块)
			}
		case pagNext:
			w = sp.padInner + nextW + sp.icon + sp.padOuter
			if nextW > 0 {
				w += sp.iconGap
			}
			if g.hideText {
				w = sp.linkH
			}
		}
		widths[i] = w
		content += w
	}

	// 定位: 按对齐方式摆放内容(默认居中), 垂直居中
	itemH := sp.linkH + sp.pressShift
	h := origin.Bottom - origin.Top
	x := pagContentX(origin.Left, origin.Right-origin.Left, content, g.align)
	y := origin.Top + (h-itemH)/2
	for i := range g.items {
		g.items[i].rc = xc.RECT{Left: x, Top: y, Right: x + widths[i], Bottom: y + itemH}
		x += widths[i] + pagGap
	}

	g.normalizeFocus()
}

// pagContentX 返回链接条内容在容器内的起点: 按 align 取左 / 居中 / 靠右,
// 窄容器放不下时夹到左缘(左对齐兜底, 不裁条目)。
func pagContentX(left, width, content int32, align PaginationAlign) int32 {
	var x int32
	switch align {
	case PaginationAlignStart:
		x = left
	case PaginationAlignEnd:
		x = left + width - content
	default:
		x = left + (width-content)/2
	}
	if x < left {
		x = left
	}
	return x
}

// normalizeFocus 在条目表重建后收敛焦点下标: 页码变化的折叠可能让它越界, 或者
// 落到省略号/到边界的导航条目上。清零后下一次按方向键会重新落到当前页。
func (g *Pagination) normalizeFocus() {
	if g.focus >= 0 && (g.focus >= len(g.items) || !g.clickable(g.focus)) {
		g.focus = -1
	}
}

// refresh 在字体变化时重新量上一页/下一页的文字宽度(按尺寸档字体: default = 主题字体, sm = 13)。
func (g *Pagination) refresh() {
	f := pagSpecOf(g.size).fontHandle(xui.Current())
	if f == g.wFont {
		return
	}
	g.wFont = f
	g.prevW = pagTextWidth(g.prevText, f)
	g.nextW = pagTextWidth(g.nextText, f)
}

// pagTextWidth 量一段文字的逻辑宽度(单行)。
//
// 坑(探针实测): `app.GetTextShowRect` 的 width 参数传 0 时**不是"不限宽"**,
// 而是按一个字符宽折行 —— 返回的 CX 只是单行宽度、CY 变成行数×行高(3 个汉字 = CX 15/CY 59)。
// 所以量宽必须给足 width 并加 NoWrap, 此时 CX 就是真实逻辑宽度(汉字 15px/字 @14px 字号),
// 不需要任何倍率校正。
func pagTextWidth(text string, hFont int) int32 {
	return xui.TextWidth(text, hFont) // 量宽口径收在运行时(见 xui/text.go)
}

// pagItemKind 是条目类型。
type pagItemKind int

const (
	pagPrev pagItemKind = iota
	pagPage
	pagEllipsis
	pagNext
)

// pagItem 是分页条目: kind 决定绘制与可点击性, rc 是命中矩形(含按下位移预留的全高)。
type pagItem struct {
	kind pagItemKind
	page int // 1 起(pagPage)
	rc   xc.RECT
}

func (g *Pagination) onPaint(hEle int, hDraw int, pbHandled *bool) int {
	p := xui.BeginPaint(hEle, hDraw)
	if p == nil {
		return 0
	}
	*pbHandled = true
	t := xui.Current()

	// 先铺宿主底色: 本组件只画局部形状(悬停底色/描边), 不铺底的话上一帧的像素会残留
	// (透明元素重绘不擦底, 见 DESIGN 第八节 28)。默认用 Card —— 分页通常放在卡片上。
	p.FillRound(&p.Rc, t.Card, 0)
	if g.hidden {
		return 0
	}

	g.build(p.Rc)
	sp := pagSpecOf(g.size)
	fontH := sp.fontHandle(t)
	if fontH != 0 {
		p.Draw.SetFont(fontH)
	}
	// focus-visible: 只有键盘获得的焦点才画环(鼠标点击不画, 同 shadcn 的 :focus-visible)。
	// 环画在**当前条目**上而不是整块元素上 —— 分页是多链接并列, 整块环会看不出是哪一项。
	focusedByKey := xui.StateOf(hEle).Focused && xui.FocusedByKeyboard() && !g.disabled
	pages := g.PageCount()
	fg, border, ellipCol := t.Foreground, t.Border, t.MutedForeground
	if g.disabled {
		// 整体禁用按 disabled:opacity-50: 各颜色与宿主底色(Card)对半预混(同 Button),
		// 不直接加 alpha —— 文字叠在半透明壳体上会二次透出底色。
		fg = fg.Mix(t.Card, 0.5)
		border = border.Mix(t.Card, 0.5)
		ellipCol = ellipCol.Mix(t.Card, 0.5)
	}

	for i := range g.items {
		it := g.items[i]
		hv := xui.HoverItem(hEle, int32(i), i == g.hover && !g.disabled)
		// 按下 active:translate-y-px: 壳体下沉; 内容跟随壳体在**物理像素**上的实际
		// 位移(1 逻辑像素在 150% DPI 下会被取整成 1 或 2 物理像素, 文字与图标各自
		// 取整相位不同, 会显得没一起动, 见 button.go 的 shellPressShift / DESIGN 88)。
		baseShell := it.rc
		baseShell.Bottom -= sp.pressShift
		shell := baseShell
		contentDy := int32(0)
		if i == g.pressed && !g.disabled {
			shell.Top += sp.pressShift
			shell.Bottom += sp.pressShift
			contentDy = shellPressShift(p, baseShell, shell)
		}

		// 焦点项: 先铺 3px 环带, 内芯再铺回宿主底色(同 Button 的画法), 本体视觉
		// 画在内芯上 —— 直接整块铺环色会盖掉条目自己的底色/描边。
		radius := sp.radius(t)
		bgRc := shell
		if focusedByKey && i == g.focus {
			p.FillRound(&shell, t.Ring.WithAlpha(128), radius)
			inner := pagInset(shell, 3)
			if inner.Right-inner.Left > 4 && inner.Bottom-inner.Top > 4 {
				p.FillRound(&inner, t.Card, radius-3)
				bgRc = inner
			}
		}
		if bgRc != shell {
			radius -= 3
		}

		switch it.kind {
		case pagEllipsis:
			// size-8 + more-horizontal(muted-foreground), 无悬停反馈
			g.drawIcon(p, icons.IconMoreHorizontal, baseShell, sp.icon, ellipCol, contentDy)

		case pagPage:
			if it.page == g.page {
				// 当前页 = outline 变体(bg-background + border-border hover:bg-muted)
				if g.disabled {
					p.FillRound(&bgRc, t.Background.Mix(t.Card, 0.5), radius)
					p.StrokeRound(&bgRc, border, radius, 1)
				} else {
					p.FillRound(&bgRc, xui.Fade(t.Background, t.Muted, hv), radius)
					p.StrokeRound(&bgRc, t.Border, radius, 1)
				}
			} else if !g.disabled {
				// 其它页 = ghost 变体(悬停才有底色)
				if bg := xui.Fade(xui.None, t.Muted, hv); !bg.IsNone() {
					p.FillRound(&bgRc, bg, radius)
				}
			}
			g.drawText(p, strconv.Itoa(it.page), baseShell, fg, xcc.TextAlignFlag_Center, sp.padIn, contentDy)

		case pagPrev, pagNext:
			dis := (it.kind == pagPrev && g.page <= 1) || (it.kind == pagNext && g.page >= pages)
			if !g.disabled && !dis {
				if bg := xui.Fade(xui.None, t.Muted, hv); !bg.IsNone() {
					p.FillRound(&bgRc, bg, radius)
				}
			}
			// 到边界: 按禁用绘制(50% 透明, 不响应鼠标); 整体禁用用预混后的前景色
			col := fg
			if !g.disabled && dis {
				col = t.Foreground.WithAlpha(128)
			}
			midY := (baseShell.Top + baseShell.Bottom) / 2
			midX := (baseShell.Left + baseShell.Right) / 2
			if it.kind == pagPrev {
				iconRc := xc.RECT{
					Left:   baseShell.Left + sp.padOuter,
					Top:    midY - sp.icon/2,
					Right:  baseShell.Left + sp.padOuter + sp.icon,
					Bottom: midY + sp.icon/2,
				}
				if g.hideText {
					// 只留 chevron: 图标在整个链接里居中(而不是贴左)
					iconRc = xc.RECT{
						Left:   midX - sp.icon/2,
						Top:    midY - sp.icon/2,
						Right:  midX + sp.icon/2,
						Bottom: midY + sp.icon/2,
					}
				}
				p.IconRotatedOffset(icons.IconChevronLeft, &iconRc, col, 2, 0, 0, contentDy)
				// 文字矩形右边界取到壳体右缘: 量宽偏小时也不会截字
				// (尾部留给 pr-1.5 的余量, 文字左对齐所以观感不变)
				if !g.hideText { // 只留 chevron 时不能画文字: 退化的矩形会留下一条竖线残影
					textRc := xc.RECT{
						Left:   iconRc.Right + sp.iconGap,
						Top:    baseShell.Top,
						Right:  baseShell.Right,
						Bottom: baseShell.Bottom,
					}
					g.drawText(p, g.prevText, textRc, col, xcc.TextAlignFlag_Left, 0, contentDy)
				}
			} else {
				iconRc := xc.RECT{
					Left:   baseShell.Right - sp.padOuter - sp.icon,
					Top:    midY - sp.icon/2,
					Right:  baseShell.Right - sp.padOuter,
					Bottom: midY + sp.icon/2,
				}
				if g.hideText {
					iconRc = xc.RECT{
						Left:   midX - sp.icon/2,
						Top:    midY - sp.icon/2,
						Right:  midX + sp.icon/2,
						Bottom: midY + sp.icon/2,
					}
				}
				p.IconRotatedOffset(icons.IconChevronRight, &iconRc, col, 2, 0, 0, contentDy)
				// 同上: 左边界取到壳体左缘, 右对齐文字不会被截头
				if !g.hideText {
					textRc := xc.RECT{
						Left:   baseShell.Left,
						Top:    baseShell.Top,
						Right:  iconRc.Left - sp.iconGap,
						Bottom: baseShell.Bottom,
					}
					g.drawText(p, g.nextText, textRc, col, xcc.TextAlignFlag_Right, 0, contentDy)
				}
			}
		}
	}
	return 0
}

// pagInset 把矩形四边各内缩 d。
func pagInset(rc xc.RECT, d int32) xc.RECT {
	rc.Left += d
	rc.Top += d
	rc.Right -= d
	rc.Bottom -= d
	return rc
}

// drawText 在 rc 内水平方向按 align 对齐、垂直居中绘制一段文字, 左右各内缩 inset。
// dy 是按下时内容跟随壳体的**物理像素**位移(见 shellPressShift), 用 TextF 承载,
// 避免 1 逻辑像素在 150% DPI 下被取整到与图标不同的物理行。
func (g *Pagination) drawText(p *xui.Painter, text string, rc xc.RECT, color xui.Color,
	align xcc.TextFormatFlag_, inset, dy int32) {
	if text == "" {
		return
	}
	rc.Left += inset
	rc.Right -= inset
	scale := p.Scale
	if scale <= 0 {
		scale = 1
	}
	dyF := float32(dy) / float32(scale)
	dyF -= textVDy(text)
	rcF := xc.RECTF{
		Left:   float32(rc.Left),
		Top:    float32(rc.Top) + dyF,
		Right:  float32(rc.Right),
		Bottom: float32(rc.Bottom) + dyF,
	}
	p.TextF(text, &rcF, color,
		align|xcc.TextAlignFlag_Vcenter|xcc.TextFormatFlag_NoWrap)
}

// drawIcon 在 rc 内居中绘制一枚 size-4 图标, dy 语义同 drawText(物理像素)。
func (g *Pagination) drawIcon(p *xui.Painter, path string, rc xc.RECT, size int32, color xui.Color, dy int32) {
	midX := (rc.Left + rc.Right) / 2
	midY := (rc.Top + rc.Bottom) / 2
	iconRc := xc.RECT{
		Left:   midX - size/2,
		Top:    midY - size/2,
		Right:  midX + size/2,
		Bottom: midY + size/2,
	}
	p.IconRotatedOffset(path, &iconRc, color, 2, 0, 0, dy)
}
