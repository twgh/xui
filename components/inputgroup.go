package ui

import (
	"github.com/twgh/xcgui/widget"
	"github.com/twgh/xcgui/xc"
	"github.com/twgh/xcgui/xcc"
	"github.com/twgh/xui"
	"github.com/twgh/xui/icons"
)

// Input Group 几何(逻辑像素), 对齐 input-group.tsx(radix-nova):
//   - 容器 h-9(36) / rounded-lg / border-input / shadow-xs;
//   - 内层输入框是 input.tsx 的 h-8(32), 在 36 高的容器里上下各留 2;
//   - addon: inline 侧 pl-2/pr-2(8), block 侧 px-2.5(10) + pt-2/pb-2(8), gap-2(8);
//   - 内层输入框与 addon 相邻的一侧内边距 6(pl-1.5/pr-1.5), 另一侧保持 12(px-3);
//   - addon 内按钮默认 ghost + xs(h-6 = 24), 与 addon 边缘抵消 5(has-[>button]:-ml-[0.3rem])。
const (
	inputGroupH         int32 = 36
	inputGroupInputH    int32 = 32
	inputGroupPadX      int32 = 12
	inputGroupInlineX   int32 = 8
	inputGroupBlockX    int32 = 10
	inputGroupBlockY    int32 = 8
	inputGroupGap       int32 = 8
	inputGroupBtnPull   int32 = 5 // addon 含按钮时的外扩量(负外边距, -0.3rem)
	inputGroupKbdPull   int32 = 2 // addon 只含 Kbd 时的外扩量(-0.15rem)
	inputGroupTextH     int32 = 24
	inputGroupIconSz    int32 = 16
	inputGroupTextareaH int32 = 64
)

// InputGroupAlign 附加件位置, 对应 input-group.tsx 的 align。
type InputGroupAlign int

const (
	// InputGroupInlineStart 输入框起始侧(左), 默认。
	InputGroupInlineStart InputGroupAlign = iota
	// InputGroupInlineEnd 输入框末尾侧(右)。
	InputGroupInlineEnd
	// InputGroupBlockStart 输入框上方(整宽)。会使 Input Group 变成纵向三段式。
	InputGroupBlockStart
	// InputGroupBlockEnd 输入框下方(整宽)。
	InputGroupBlockEnd
)

// InputGroupOption Input Group 配置项。
type InputGroupOption func(*InputGroup)

// WithInputGroupInvalid 设置校验失败态(对应内层控件的 aria-invalid):
// 容器统一画红边框 + ring-3 destructive/20(暗色 /40)。
func WithInputGroupInvalid() InputGroupOption {
	return func(g *InputGroup) { g.invalid = true }
}

// WithInputGroupDisabled 禁用整组(输入框、addon 内按钮、addon 文字全部降到 50%)。
func WithInputGroupDisabled() InputGroupOption {
	return func(g *InputGroup) { g.disabled = true }
}

// InputGroup 输入组: 输入框与附加内容共用一层边框与焦点环。
//
// 对齐 shadcn input-group.tsx(radix-nova)。骨架分三行(纵向):
//
//	[ block-start addon ]   (整宽, 如"Full Name"标题)
//	[ inline-start addon | 输入框 | inline-end addon ]
//	[ block-end addon ]     (整宽, 如字数 / 发送按钮)
//
// 这里**不能**直接把内层输入框当普通 Input 用: Input 自己会画壳体与焦点环,
// 组里再画一层就成了双框。所以内层是"裸输入"(WithInputBare), 边框/环/禁用底色
// 全部由本容器在 Paint 里统一绘制; 输入框与 addon 相邻的一侧把文字内边距收到 6,
// 另一侧保持 12 —— 与上游 `has-[>[data-align=inline-start]]:[&>input]:pl-1.5` 一致。
type InputGroup struct {
	*widget.LayoutEle
	top, inner, bottom *widget.LayoutEle
	input              *Input
	addons             []*InputGroupAddon
	buttons            []*Button
	extra              []int // AttachControl 接进来的外部控件句柄
	invalid            bool
	disabled           bool
	block              bool // 有 block addon(外层变 Auto 高)
	textarea           bool
}

// NewInputGroup 创建输入组。cy 传 0 使用默认高度 36(h-9);
// 宽度通常配 xui.ItemFill 让它铺满, cx 传 0 时需要调用方声明布局项宽度。
func NewInputGroup(x, y, cx, cy int32, hParent int, opts ...InputGroupOption) *InputGroup {
	g := &InputGroup{}
	for _, o := range opts {
		o(g)
	}
	if cy <= 0 {
		cy = inputGroupH
	}
	outer := widget.NewLayoutEle(x, y, cx, cy, hParent)
	if outer == nil {
		return nil
	}
	g.LayoutEle = outer
	outer.EnableHorizon(false)
	outer.EnableLayout(true)
	outer.EnableBkTransparent(true)
	outer.EnableAutoWrap(false)
	outer.SetSpace(0)
	outer.SetAlignH(xcc.Layout_Align_Left)
	outer.LayoutItem_SetWidth(xcc.Layout_Size_Fill, 0)
	outer.LayoutItem_SetHeight(xcc.Layout_Size_Fixed, cy)
	outer.AddEvent_Paint(g.onPaint)

	// block-start / block-end 先建好并隐藏: 布局会跳过 Show(false) 的子项,
	// 所以"三段式"与"单行"共用同一套骨架, 后面加 addon 时只是 Show(true)。
	g.top = g.newRow(outer.Handle)
	g.top.SetPadding(inputGroupBlockX, inputGroupBlockY, inputGroupBlockX, 0)
	g.top.SetAlignH(xcc.Layout_Align_Left)
	g.top.SetAlignV(xcc.Layout_Align_Center)
	g.top.LayoutItem_SetWidth(xcc.Layout_Size_Fill, 0)
	g.top.LayoutItem_SetHeight(xcc.Layout_Size_Auto, 0)
	g.top.Show(false)

	g.inner = g.newRow(outer.Handle)
	g.inner.LayoutItem_SetWidth(xcc.Layout_Size_Fill, 0)
	g.inner.LayoutItem_SetHeight(xcc.Layout_Size_Fixed, inputGroupInputH)
	g.inner.SetAlignV(xcc.Layout_Align_Center)
	xc.XWidget_LayoutItem_SetMargin(g.inner.Handle, 0, 2, 0, 2)

	g.bottom = g.newRow(outer.Handle)
	g.bottom.SetPadding(inputGroupBlockX, 0, inputGroupBlockX, inputGroupBlockY)
	g.bottom.SetAlignH(xcc.Layout_Align_Left)
	g.bottom.SetAlignV(xcc.Layout_Align_Center)
	g.bottom.LayoutItem_SetWidth(xcc.Layout_Size_Fill, 0)
	g.bottom.LayoutItem_SetHeight(xcc.Layout_Size_Auto, 0)
	g.bottom.Show(false)

	if g.disabled {
		g.SetDisabled(true)
	}
	xui.AttachWindow(outer.Handle)
	return g
}

// newRow 建一个横向流容器(子项垂直居中、不换行)。top 必须排在内层输入行之**前**,
// 所以它直接挂在 group 上(创建顺序 top → inner → bottom 决定纵向顺序)。
func (g *InputGroup) newRow(hParent int) *widget.LayoutEle {
	l := widget.NewLayoutEle(0, 0, 0, 0, hParent)
	if l == nil {
		return nil
	}
	l.EnableHorizon(true)
	l.EnableLayout(true)
	l.EnableBkTransparent(true)
	l.EnableAutoWrap(false)
	l.SetSpace(inputGroupGap)
	l.SetAlignV(xcc.Layout_Align_Center)
	return l
}

// Input 创建(或返回)组内输入框。内层是裸输入: 不画壳体与焦点环, 由本容器统一绘制。
// 选项与 ui.NewInput 相同(占位符/校验/附加件等), 但 WithMultiline 请改用 Textarea。
func (g *InputGroup) Input(opts ...InputOption) *Input {
	if g == nil || g.inner == nil {
		return nil
	}
	if g.input != nil {
		return g.input
	}
	all := make([]InputOption, 0, len(opts)+1)
	all = append(all, WithInputBare())
	all = append(all, opts...)
	in := NewInput(0, 0, 0, 0, g.inner.Handle, all...)
	if in == nil {
		return nil
	}
	in.LayoutItem_SetWidth(xcc.Layout_Size_Weight, 1)
	in.LayoutItem_SetHeight(xcc.Layout_Size_Fixed, inputGroupInputH)
	g.input = in
	// 聚焦/失焦要让容器重画焦点环(内层是裸的, 环只有容器画)。这两件事只能用
	// SetFocus/KillFocus 事件驱动 —— 容器的 Paint 只在自身重绘时才读状态。
	in.AddEvent_SetFocus(func(hEle int, pbHandled *bool) int {
		g.Redraw(true)
		return 0
	})
	in.AddEvent_KillFocus(func(hEle int, pbHandled *bool) int {
		g.Redraw(true)
		return 0
	})
	g.syncInsets()
	return in
}

// Textarea 创建组内文本域(多行裸输入)。cy 传 0 使用 64(min-h-16);
// 有文本域时组高按内容自撑(与上游 has-[>textarea]:h-auto 一致)。
func (g *InputGroup) Textarea(cy int32, opts ...InputOption) *Input {
	if g == nil || g.inner == nil {
		return nil
	}
	if g.input != nil {
		return g.input
	}
	if cy <= 0 {
		cy = inputGroupTextareaH
	}
	all := make([]InputOption, 0, len(opts)+2)
	all = append(all, WithInputBare(), WithMultiline())
	all = append(all, opts...)
	in := NewInput(0, 0, 0, 0, g.inner.Handle, all...)
	if in == nil {
		return nil
	}
	in.LayoutItem_SetWidth(xcc.Layout_Size_Weight, 1)
	in.LayoutItem_SetHeight(xcc.Layout_Size_Fixed, cy)
	g.input, g.textarea = in, true
	in.AddEvent_SetFocus(func(hEle int, pbHandled *bool) int {
		g.Redraw(true)
		return 0
	})
	in.AddEvent_KillFocus(func(hEle int, pbHandled *bool) int {
		g.Redraw(true)
		return 0
	})
	// 文本域形态: 外层高度交给内容, 内行高度就是文本域高
	xc.XWidget_LayoutItem_SetMargin(g.inner.Handle, 0, 0, 0, 0)
	g.inner.LayoutItem_SetHeight(xcc.Layout_Size_Auto, 0)
	g.LayoutItem_SetHeight(xcc.Layout_Size_Auto, 0)
	g.syncInsets()
	return in
}

// Addon 添加一个附加件。align 决定它排在输入框的哪一侧:
// inline-* 与输入框同排, block-* 独占一行(整宽)。
func (g *InputGroup) Addon(align InputGroupAlign, build ...func(*InputGroupAddon)) *InputGroupAddon {
	if g == nil || g.inner == nil {
		return nil
	}
	parent := g.inner.Handle
	switch align {
	case InputGroupBlockStart:
		parent = g.top.Handle
	case InputGroupBlockEnd:
		parent = g.bottom.Handle
	}
	a := &InputGroupAddon{group: g, align: align}
	l := g.newRow(parent)
	if l == nil {
		return nil
	}
	a.LayoutEle = l
	// 竖向位置: inline 侧填满输入行(32), block 侧按内容。
	// 宽度不用 Auto —— 嵌套 LayoutEle 的 Auto 宽在横向主轴里会算成 0(addon 整个消失),
	// 所以由 a.grow()/applyWidth() 按内容累加并锁 Fixed 宽(见 DESIGN 147)。
	if align == InputGroupInlineStart || align == InputGroupInlineEnd {
		l.LayoutItem_SetHeight(xcc.Layout_Size_Fill, 0)
		if align == InputGroupInlineStart {
			a.padL = inputGroupInlineX
		} else {
			a.padR = inputGroupInlineX
		}
		l.SetPadding(a.padL, 0, a.padR, 0)
		a.applyWidth()
		if align == InputGroupInlineStart {
			// 前置 addon 必须排在输入框**左边**(上游是 order-first)。布局按子元素 z 序排,
			// 而调用方通常先 Input 再 Addon, 后建的自然落在右边 —— 用 SetZOrder(0) 挪到首位
			// (实测: xcgui 的子项索引 = z 序 = 布局顺序; InsertChild 对已布局的子项会卡死)。
			xc.XEle_SetZOrder(l.Handle, 0)
			g.AdjustLayout()
		}
	} else {
		l.LayoutItem_SetWidth(xcc.Layout_Size_Fill, 0)
		l.LayoutItem_SetHeight(xcc.Layout_Size_Auto, 0)
	}
	g.addons = append(g.addons, a)

	// block addon 出现后: 显示对应行, 外层改 Auto 高
	if align == InputGroupBlockStart {
		g.top.Show(true)
		g.markBlock()
	} else if align == InputGroupBlockEnd {
		g.bottom.Show(true)
		g.markBlock()
	}
	g.syncInsets()
	for _, fn := range build {
		fn(a)
	}
	if g.disabled {
		g.SetDisabled(true)
	}
	// 点 addon 的文字/图标/空白区把焦点交给输入框(input-group.tsx 的 InputGroupAddon.onClick
	// 在非按钮区域 querySelector('input').focus()); 按钮子项是独立命中目标, 事件不会冒泡到这里,
	// 它们保持自己的点击语义。布局元素默认鼠标穿透, 要接鼠标必须显式关掉(见 DESIGN 185)。
	if align == InputGroupInlineStart || align == InputGroupInlineEnd {
		l.EnableMouseThrough(false)
		l.AddEvent_LButtonUp(func(hEle int, nFlags int, pPt *xc.POINT, pbHandled *bool) int {
			if !g.disabled {
				g.Focus()
			}
			return 0
		})
	}
	return a
}

// markBlock 切成"三段式"布局: 外层高度交给内容, 内行高度固定 32(不再上下留 2)。
func (g *InputGroup) markBlock() {
	if g.block {
		return
	}
	g.block = true
	g.LayoutItem_SetHeight(xcc.Layout_Size_Auto, 0)
	xc.XWidget_LayoutItem_SetMargin(g.inner.Handle, 0, 0, 0, 0)
	if !g.textarea {
		g.inner.LayoutItem_SetHeight(xcc.Layout_Size_Fixed, inputGroupInputH)
	}
	g.AdjustLayout()
}

// syncInsets 按 inline addon 的有无设置内层输入框的左右文字内边距:
// 与 addon 相邻的一侧 6(pl-1.5/pr-1.5), 另一侧 12(px-3)。
func (g *InputGroup) syncInsets() {
	if g.input == nil {
		return
	}
	l, r := inputGroupPadX, inputGroupPadX
	for _, a := range g.addons {
		switch a.align {
		case InputGroupInlineStart:
			l = 6
		case InputGroupInlineEnd:
			r = 6
		}
	}
	g.input.setBareInsets(l, r)
}

// SetInvalid 设置/清除整组校验失败态。
func (g *InputGroup) SetInvalid(v bool) *InputGroup {
	if g == nil || g.invalid == v {
		return g
	}
	g.invalid = v
	g.Redraw(true)
	return g
}

// Invalid 返回当前是否处于校验失败态。
func (g *InputGroup) Invalid() bool { return g != nil && g.invalid }

// SetDisabled 禁用/启用整组。
func (g *InputGroup) SetDisabled(v bool) *InputGroup {
	if g == nil {
		return g
	}
	g.disabled = v
	if g.input != nil {
		g.input.Enable(!v)
	}
	for _, b := range g.buttons {
		b.Enable(!v)
	}
	for _, h := range g.extra {
		xc.XEle_Enable(h, !v)
	}
	// addon 内容整体 50%(radix: group-data-[disabled=true]/input-group:opacity-50)。
	// 逐个 SetSubtreeAlpha 而不是 Show(false): 禁用时内容仍在, 只是变淡。
	for _, a := range g.addons {
		if a == nil || a.LayoutEle == nil {
			continue
		}
		xui.SetSubtreeAlpha(0.5, a.LayoutEle.Handle)
	}
	if !v {
		for _, a := range g.addons {
			if a != nil && a.LayoutEle != nil {
				xui.SetSubtreeAlpha(1, a.LayoutEle.Handle)
			}
		}
	}
	g.Redraw(true)
	return g
}

// Disabled 返回整组是否禁用。
func (g *InputGroup) Disabled() bool { return g != nil && g.disabled }

// SetFieldState 实现 FieldControl: 由 Field 级联校验失败/禁用态。
func (g *InputGroup) SetFieldState(invalid, disabled bool) {
	g.SetInvalid(invalid)
	g.SetDisabled(disabled)
}

// FieldDisabled 实现 FieldControl。
func (g *InputGroup) FieldDisabled() bool { return g == nil || g.Disabled() }

// FieldValue 实现 FieldValueProvider: 读取组内输入框/文本域的值(没有内层输入时为空串)。
func (g *InputGroup) FieldValue() string {
	if g == nil || g.input == nil {
		return ""
	}
	return g.input.FieldValue()
}

// AttachControl 把外部控件接进组(对应 input-group.tsx 的 `data-slot=input-group-control`):
// 焦点环判断、Focus() 落点、SetDisabled 的启用状态都把它算进来 —— 第三方输入控件(如可伸缩
// 文本域)放进 Content() 后仍能吃到容器的焦点/禁用语义。控件本身的聚焦能力由调用方保证。
func (g *InputGroup) AttachControl(hEle int) *InputGroup {
	if g == nil || hEle == 0 || hEle == g.controlHandle() {
		return g
	}
	for _, h := range g.extra {
		if h == hEle {
			return g
		}
	}
	g.extra = append(g.extra, hEle)
	if g.disabled {
		xc.XEle_Enable(hEle, false)
	}
	return g
}

// controlHandle 返回组内"主控件"的句柄(裸输入; 没有时 0)。
func (g *InputGroup) controlHandle() int {
	if g == nil || g.input == nil {
		return 0
	}
	return g.input.Handle
}

// Controls 返回已接进组的全部控件句柄(主控件在前)。
func (g *InputGroup) Controls() []int {
	if g == nil {
		return nil
	}
	out := make([]int, 0, 1+len(g.extra))
	if h := g.controlHandle(); h != 0 {
		out = append(out, h)
	}
	return append(out, g.extra...)
}

// Focus 把焦点放到组内输入框(没有内层输入时落到第一个已接控件)。
func (g *InputGroup) Focus() *InputGroup {
	if g != nil && g.input != nil {
		g.input.SetFocus()
	} else if g != nil {
		for _, h := range g.extra {
			if xui.FocusElement(h) {
				break
			}
		}
	}
	return g
}

// focused 判断组内是否有控件持有焦点(内层是裸输入, 环由容器按这个状态画;
// 已接的外部控件同样算)。
func (g *InputGroup) focused() bool {
	if g == nil {
		return false
	}
	if g.input != nil && xui.StateOf(g.input.Handle).Focused {
		return true
	}
	for _, h := range g.extra {
		if xui.StateOf(h).Focused {
			return true
		}
	}
	return false
}

func (g *InputGroup) onPaint(hEle int, hDraw int, pbHandled *bool) int {
	p := xui.BeginPaint(hEle, hDraw)
	if p == nil {
		return 0
	}
	*pbHandled = true
	t := xui.Current()
	// 背板: 亮色 bg-transparent(等价卡片/页面底色), 暗色 bg-input/30.
	// 暗色 input 令牌自带透明度(白 15%), 必须 ScaleAlpha(0.30) 叠成 4.5% 白;
	// 用 Mix 会把 alpha 通道也插值成不透明灰, 整块发亮成明显偏灰的底(见第八节 35).
	bg, border := t.Background, t.Input
	if t.IsDark() {
		bg = t.Input.ScaleAlpha(0.30)
	}
	if g.disabled {
		// disabled:bg-input/50(暗色 /80) + 组级 opacity-50, 与 Input 同款叠法
		a := 0.5
		if t.IsDark() {
			a = 0.8
		}
		bg = t.Input.ScaleAlpha(a).ScaleAlpha(0.5)
		border = t.Input.ScaleAlpha(0.5)
	}
	corners := groupCorners(hEle, t.RadiusLg())
	const inset = int32(3)
	switch {
	case g.invalid && !g.disabled:
		halo, borderColor := t.Destructive.WithAlpha(51), t.Destructive
		if t.IsDark() {
			halo, borderColor = t.Destructive.WithAlpha(102), t.Destructive.WithAlpha(128)
		}
		p.RingFrameCorners(halo, bg, corners)
		inner := xc.RECT{
			Left:   p.Rc.Left + inset,
			Top:    p.Rc.Top + inset,
			Right:  p.Rc.Right - inset,
			Bottom: p.Rc.Bottom - inset,
		}
		if inner.Right-inner.Left > 4 && inner.Bottom-inner.Top > 4 {
			p.StrokeRoundCorners(&inner, borderColor, corners.Inset(inset), 1)
		}
	case g.focused() && !g.disabled:
		p.FocusFrameCorners(t.Ring, bg, corners)
		inner := xc.RECT{
			Left:   p.Rc.Left + inset,
			Top:    p.Rc.Top + inset,
			Right:  p.Rc.Right - inset,
			Bottom: p.Rc.Bottom - inset,
		}
		if inner.Right-inner.Left > 4 && inner.Bottom-inner.Top > 4 {
			p.StrokeRoundCorners(&inner, t.Ring, corners.Inset(inset), 1)
		}
	default:
		p.FillRoundCorners(&p.Rc, bg, corners)
		p.StrokeRoundCorners(&p.Rc, border, corners, 1)
	}
	return 0
}

// ===== 附加件 =====

// InputGroupAddon 组内附加件: 一行横向容器(间距 8), 可放文字/图标/按钮/Kbd/Spinner,
// 也可以直接拿 Content() 放任意控件(自己声明的控件请同时声明布局项宽度)。
type InputGroupAddon struct {
	*widget.LayoutEle
	group    *InputGroup
	align    InputGroupAlign
	padL     int32
	padR     int32
	contentW int32 // 已追加内容的宽度合计
	items    int32 // 已追加内容个数(用来算间距)
	hasBtn   bool  // 含按钮(整组外扩 -5px; 文字排版也跟按钮共用 textVDy, 见 Text)
	hasKbd   bool  // 只含 Kbd 时外扩 -2px(同上游 has-[>kbd]:-ml-[0.15rem])
}

// grow 记一笔内容宽度并重算 addon 宽度。
func (a *InputGroupAddon) grow(w int32) {
	a.contentW += w
	a.items++
	a.applyWidth()
}

// applyWidth 把 addon 锁成"内容宽 + 左右内边距 + 间距"的 Fixed 宽。
// 不能用 Auto: 横向主轴上嵌套 LayoutEle 的 Auto 宽实测算成 0, 整个 addon 会消失。
func (a *InputGroupAddon) applyWidth() {
	if a == nil || a.LayoutEle == nil || a.items == 0 {
		return
	}
	if a.align == InputGroupBlockStart || a.align == InputGroupBlockEnd {
		return // block 侧是整宽(Fill), 宽度交给布局
	}
	w := inputGroupAddonWidth(a.contentW, a.padL, a.padR, a.items)
	a.SetWidth(w)
	a.LayoutItem_SetWidth(xcc.Layout_Size_Fixed, w)
	// 首/尾内容贴到容器边缘: 上游把负外边距加在 **addon** 上(has-[>button]:ml/-mr),
	// 一个 addon 只外扩一次 —— 加在按钮上时"一个 addon 里放两个按钮"会被外扩两次,
	// 输入框多占 10px、按钮之间也少 5px 的间距。
	pull := inputGroupAddonPull(a.hasBtn, a.hasKbd)
	switch a.align {
	case InputGroupInlineStart:
		xc.XWidget_LayoutItem_SetMargin(a.Handle, -pull, 0, 0, 0)
	case InputGroupInlineEnd:
		xc.XWidget_LayoutItem_SetMargin(a.Handle, 0, 0, -pull, 0)
	}
	// 宽度是布局项声明, 必须让父级重排才生效(自己 AdjustLayout 只重排内部)。
	if a.group != nil {
		a.group.AdjustLayout()
	}
	a.AdjustLayout()
}

// inputGroupAddonWidth 是 addon 的固定宽: 内容宽合计 + 左右内边距 + 子项间距。
func inputGroupAddonWidth(contentW, padL, padR, items int32) int32 {
	w := contentW + padL + padR
	if items > 1 {
		w += (items - 1) * inputGroupGap
	}
	if w < 1 {
		w = 1
	}
	return w
}

// inputGroupAddonPull 返回 addon 相对输入框一侧的外扩量: 有按钮按按钮(5), 只有 Kbd 按 Kbd(2)。
func inputGroupAddonPull(hasBtn, hasKbd bool) int32 {
	if hasBtn {
		return inputGroupBtnPull
	}
	if hasKbd {
		return inputGroupKbdPull
	}
	return 0
}

// Content 返回附加件容器句柄(自由放置原生控件用)。
func (a *InputGroupAddon) Content() int {
	if a == nil || a.LayoutEle == nil {
		return 0
	}
	return a.LayoutEle.Handle
}

// Text 追加一段附加文字(text-sm, muted-foreground)。
func (a *InputGroupAddon) Text(s string) *InputGroupAddon {
	if a == nil || s == "" {
		return a
	}
	t := xui.Current()
	w := inputTextWidth(t, s, t.FontDefault.Size)
	e := widget.NewElement(0, 0, w+1, inputGroupTextH, a.Handle)
	if e == nil {
		return a
	}
	e.EnableBkTransparent(true)
	e.EnableDrawBorder(false)
	e.EnableFocus(false)
	e.EnableSwitchFocus(false)
	e.LayoutItem_SetWidth(xcc.Layout_Size_Fixed, w+1)
	e.LayoutItem_SetHeight(xcc.Layout_Size_Fixed, inputGroupTextH)
	draw := func(hEle int, hDraw int, pbHandled *bool) int {
		p := xui.BeginPaint(hEle, hDraw)
		if p == nil {
			return 0
		}
		*pbHandled = true
		tt := xui.Current()
		if f := xui.FontHandle(tt.FontDefault); f != 0 {
			p.Draw.SetFont(f)
		}
		// 与同一行的按钮共用中文光学修正(textVDy): 按钮用 TextF 上移半像素, 这里若用
		// 整型矩形 p.Text, 块级行里"说明文字 + 按钮"的墨迹就相差 1 物理像素。
		// 但行内附加件旁边常是原生 Edit(输入框), 原生文字没有这个修正, 跟着按钮偏移
		// 反而会与输入框文字错开 —— 所以只在附加件里确实有文字按钮时才启用。
		dy := float32(0)
		if a.hasBtn {
			dy = textVDy(s)
		}
		rcF := xc.RECTF{
			Left:   float32(p.Rc.Left),
			Top:    float32(p.Rc.Top) - dy,
			Right:  float32(p.Rc.Right),
			Bottom: float32(p.Rc.Bottom) - dy,
		}
		p.TextF(s, &rcF, tt.MutedForeground, xcc.TextAlignFlag_Left|xcc.TextAlignFlag_Vcenter)
		return 0
	}
	e.AddEvent_Paint(draw)
	xui.AttachWindow(e.Handle)
	a.grow(w + 1)
	return a
}

// Icon 追加一枚图标(size-4 = 16, muted-foreground)。path 可用 icons.IconXxx 常量。
func (a *InputGroupAddon) Icon(path string) *InputGroupAddon {
	if a == nil || path == "" {
		return a
	}
	e := widget.NewElement(0, 0, inputGroupIconSz, inputGroupIconSz, a.Handle)
	if e == nil {
		return a
	}
	e.EnableBkTransparent(true)
	e.EnableDrawBorder(false)
	e.EnableFocus(false)
	e.EnableSwitchFocus(false)
	e.LayoutItem_SetWidth(xcc.Layout_Size_Fixed, inputGroupIconSz)
	e.LayoutItem_SetHeight(xcc.Layout_Size_Fixed, inputGroupIconSz)
	e.AddEvent_Paint(func(hEle int, hDraw int, pbHandled *bool) int {
		p := xui.BeginPaint(hEle, hDraw)
		if p == nil {
			return 0
		}
		*pbHandled = true
		p.Icon(path, &p.Rc, xui.Current().MutedForeground, 2)
		return 0
	})
	xui.AttachWindow(e.Handle)
	a.grow(inputGroupIconSz)
	return a
}

// Button 追加一个按钮(默认 ghost + xs = 24 高, 对应 InputGroupButton 的默认值)。
// 字号固定跟正文(text-sm): 上游 InputGroupButton 的 xs/sm 只改高度/内边距, 不改字号,
// 用 Button 自己的 xs 会把字降到 12px, 与旁边的输入文字不是一套。圆角同理:
// xs 是 rounded-[calc(--radius-5px)]、sm 是 rounded-md(见 applyInputGroupButton)。
// 组内首个/末个按钮会自动外扩 5px, 让它的视觉内边距贴住容器边缘。
func (a *InputGroupAddon) Button(text string, opts ...ButtonOption) *Button {
	if a == nil {
		return nil
	}
	all := []ButtonOption{WithVariant(ButtonGhost), WithSize(ButtonSizeXs)}
	all = append(all, opts...)
	b := NewButton(0, 0, 0, 0, text, a.Handle, all...)
	if b == nil {
		return nil
	}
	applyInputGroupButton(b)
	// 先加的文字元素可能已经按"无按钮"画过一帧, 翻转后重画一次(见 Text 的 dy)。
	if !a.hasBtn {
		a.hasBtn = true
		a.Redraw(true)
	}
	a.fixButtonBox(b)
	a.grow(b.GetWidth()) // 外扩量由 applyWidth 统一加在 addon 上(见上)
	a.group.buttons = append(a.group.buttons, b)
	return b
}

// applyInputGroupButton 把 InputGroupButton 与 Button 尺寸档不一致的两处对齐上游:
//   - 字号固定正文(text-sm), xs/sm 不再各自降字号;
//   - 圆角独立: xs/icon-xs 是 calc(--radius - 5px), sm/icon-sm 是 rounded-md。
func applyInputGroupButton(b *Button) {
	if sz := xui.Current().FontDefault.Size; sz > 0 && b.fontPx == 0 {
		b.fontPx = sz
		b.FitWidth()
	}
	switch b.size {
	case ButtonSizeXs, ButtonSizeIconXs:
		b.radiusMode = 1
	case ButtonSizeSm, ButtonSizeIconSm:
		b.radiusMode = 2
	}
}

// fixButtonBox 让 addon 按钮的布局盒等于视觉高(24):
// 元素高是 24+pressShift(按下位移预留, 见 press.go), 直接把布局高压成 24 会把
// 视觉壳压成 23, 并且比同一行里的说明文字高半个逻辑像素(按钮文字看起来偏上)。
// 盒高保持 24、用 -1 底边距吃掉预留: 壳正好 24, 上下居中, 按下位移也不会被裁。
func (a *InputGroupAddon) fixButtonBox(b *Button) {
	if a == nil || b == nil {
		return
	}
	// 视觉高要按按钮自己的尺寸档算: xs / icon-xs 是 24, sm / icon-sm 是 28。
	// 写死 24 会把 sm 按钮压扁(复合 addon 的尺寸行会暴露)。
	h := b.Spec().height
	if h <= 0 {
		h = 24
	}
	b.LayoutItem_SetHeight(xcc.Layout_Size_Fixed, h+pressShift)
	var m xc.RECT
	xc.XWidget_LayoutItem_GetMargin(b.Handle, &m)
	xc.XWidget_LayoutItem_SetMargin(b.Handle, m.Left, m.Top, m.Right, -pressShift)
	// 块级行的高度由最高的子项决定(24): 按下时壳体会往下吃掉那 1px 预留,
	// 没有余量会被父级裁掉(看起来按下时底边不动、壳体"变矮")。给行留 1px 底部
	// 内边距, 预留落在行内。行内 addon 本身有输入框撑高, 不需要。
	if a.align == InputGroupBlockStart || a.align == InputGroupBlockEnd {
		a.SetPadding(0, 0, 0, pressShift)
	}
}

// IconButton 追加一个纯图标按钮(默认 ghost + icon-xs = 24×24)。
func (a *InputGroupAddon) IconButton(icon string, opts ...ButtonOption) *Button {
	if a == nil {
		return nil
	}
	all := []ButtonOption{WithVariant(ButtonGhost), WithSize(ButtonSizeIconXs), WithIcon(icon)}
	all = append(all, opts...)
	b := NewButton(0, 0, 0, 0, "", a.Handle, all...)
	if b == nil {
		return nil
	}
	applyInputGroupButton(b)
	if !a.hasBtn {
		a.hasBtn = true
	}
	a.fixButtonBox(b)
	a.grow(b.GetWidth())
	a.group.buttons = append(a.group.buttons, b)
	return b
}

// MenuButton 追加一个下拉菜单触发按钮(复合 addon): build 定义的菜单在点击时弹出。
// text 为空 = 纯图标按钮(默认 ghost + icon-xs); icon 为空 = 纯文字按钮; 都非空时
// 图标放在文字尾部(与文档的 chevron 一致)。菜单只 build 一次, 勾选/单选状态在
// 多次打开之间保持(与 ui.NewMenu 相同)。
//
//	group.Addon(ui.InputGroupInlineEnd).MenuButton("", icons.IconChevronDown,
//		func(m *ui.Menu) { m.Item("All"); m.Item("Files") })
func (a *InputGroupAddon) MenuButton(text, icon string, build func(*Menu), opts ...ButtonOption) *Button {
	if a == nil || (text == "" && icon == "") {
		return nil
	}
	all := make([]ButtonOption, 0, len(opts)+2)
	if text != "" && icon != "" {
		all = append(all, WithButtonTrailingIcon(icon))
	}
	all = append(all, opts...)
	all = append(all, WithButtonHasPopup()) // aria-haspopup: 按下不整体下沉
	var b *Button
	if text == "" {
		b = a.IconButton(icon, all...)
	} else {
		b = a.Button(text, all...)
	}
	if b == nil {
		return nil
	}
	m := NewMenu()
	if build != nil {
		build(m)
	}
	b.AddEvent_BnClick(func(hEle int, pbHandled *bool) int {
		if b.IsEnable() {
			m.PopupAtElement(b.Handle)
		}
		return 0
	})
	return b
}

// Kbd 追加一个键帽(如 "⌘K"), 与 input-group 文档的 Kbd 示例一致。
// 返回附加件以便继续链式追加; 需要改键帽文字时用 NewKbd(a.Handle, ...) 自己建一个。
func (a *InputGroupAddon) Kbd(text string) *InputGroupAddon {
	if a == nil {
		return a
	}
	if k := NewKbd(a.Handle, text); k != nil {
		a.hasKbd = true
		a.grow(k.GetWidth())
	}
	return a
}

// Spinner 追加一个加载指示器(16, muted), 用于 "Saving..." 这类进行中状态。
func (a *InputGroupAddon) Spinner() *Spinner {
	if a == nil {
		return nil
	}
	sp := NewSpinner(a.Handle, WithSpinnerSize(16), WithSpinnerMuted())
	if sp != nil {
		a.grow(16)
	}
	return sp
}

// Search 是"搜索组"的便捷写法: 前置搜索图标 + 占位符。
// 等价于 Addon(InputGroupInlineStart).Icon(icons.IconSearch) + Input(WithPlaceholder(...))。
func (g *InputGroup) Search(placeholder string, opts ...InputOption) *Input {
	if g == nil {
		return nil
	}
	g.Addon(InputGroupInlineStart).Icon(icons.IconSearch)
	all := make([]InputOption, 0, len(opts)+1)
	all = append(all, WithPlaceholder(placeholder))
	all = append(all, opts...)
	return g.Input(all...)
}
