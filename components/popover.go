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
)

// Popover 几何常量(逻辑像素), 对齐 shadcn popover.tsx:
// w-72(288) / p-4(16) / sideOffset=4。
const (
	popoverDefaultW int32 = 288
	popoverPad      int32 = 16
	popoverGap      int32 = 4
)

// 悬停/焦点触发的默认延时(antd Popover/Tooltip 6.1+ 的 mouseEnterDelay / mouseLeaveDelay 默认 0.1s)。
const (
	popoverHoverEnterDelay = 100 * time.Millisecond
	popoverHoverLeaveDelay = 100 * time.Millisecond
	// popoverHoverPoll 是"指针仍在触发区/卡片上"时的续期检查间隔: 鼠标从子元素移到卡片留白时
	// 不再有 MouseLeave 事件, 只能靠轮询直到指针真正移出(口径同 HoverCard)。
	popoverHoverPoll = 120 * time.Millisecond
	// popoverFocusCloseDelay 是失焦后延迟确认: 焦点可能是移进了卡片内容(弹层窗口被点击激活),
	// 留一小段时间让焦点先落稳再判断是否关闭。
	popoverFocusCloseDelay = 120 * time.Millisecond
)

// PopoverTrigger 是 Popover 的触发方式, 对应 antd Popover/Tooltip 的 trigger(可多选)。
type PopoverTrigger int

const (
	PopoverTriggerClick       PopoverTrigger = iota // 左键点击开合(默认，对齐 shadcn popover)
	PopoverTriggerHover                             // 指针移入打开 / 移出关闭
	PopoverTriggerFocus                             // 焦点进入打开 / 失焦关闭
	PopoverTriggerContextMenu                       // 右键点击触发区打开
)

// PopoverOption 弹出层配置项。
type PopoverOption func(*Popover)

// WithPopoverContent 设置内容构建回调(content 是纵向流式容器, 宽铺满、高按内容自撑)。
func WithPopoverContent(build func(content int)) PopoverOption {
	return func(p *Popover) { p.build = build }
}

// WithPopoverWidth 覆盖卡片宽度(默认 288 = w-72)。
func WithPopoverWidth(w int32) PopoverOption {
	return func(p *Popover) {
		if w > 0 {
			p.width = w
		}
	}
}

// WithPopoverHeight 固定卡片高度(默认 0 = 按内容自适应)。
func WithPopoverHeight(h int32) PopoverOption {
	return func(p *Popover) {
		if h > 0 {
			p.height = h
		}
	}
}

// WithPopoverPadding 覆盖四周内边距(默认 16 = p-4)。
func WithPopoverPadding(pad int32) PopoverOption {
	return func(p *Popover) {
		if pad >= 0 {
			p.padding = pad
		}
	}
}

// WithPopoverGap 设置弹层与触发区的间距(默认 4 = sideOffset)。
func WithPopoverGap(gap int32) PopoverOption {
	return func(p *Popover) { p.gap = gap }
}

// WithPopoverSide 设置优先方位(默认下方; 放不下会自动翻到对侧)。
func WithPopoverSide(s PopoverSide) PopoverOption {
	return func(p *Popover) { p.side = s }
}

// WithPopoverAlign 设置交叉轴对齐(默认居中)。
func WithPopoverAlign(a PopoverAlign) PopoverOption {
	return func(p *Popover) { p.align = a }
}

// WithPopoverAlignOffset 在 align 之上再沿交叉轴平移若干像素(对应 radix 的 alignOffset,
// 默认 0)。上下方位正数向右、左右方位正数向下; 与 align 组合使用,
// 例如 align=start + alignOffset=-8 把卡片往触发区左缘外侧挪一点。
func WithPopoverAlignOffset(px int32) PopoverOption {
	return func(p *Popover) { p.alignOffset = px }
}

// WithPopoverOnOpenChange 注册开关状态回调。
func WithPopoverOnOpenChange(fn func(open bool)) PopoverOption {
	return func(p *Popover) { p.changes = append(p.changes, fn) }
}

// WithPopoverKeepOnBlur 让弹层不因失焦关闭(只由再次点触发区或 ESC 关闭)。
//
// 内容里嵌了"自己会弹窗"的控件时必须开: 以 ColorPicker 为例, 点它的触发区会先让本弹层
// 因失焦关掉, 取色面板却还开着 —— 用户看到的是"弹窗闪一下就没了, 屏幕上剩一个孤零零的取色面板"。
func WithPopoverKeepOnBlur(keep bool) PopoverOption {
	return func(p *Popover) { p.keepOnBlur = keep }
}

// WithPopoverInitialFocus 指定打开后聚焦的元素(默认聚焦内容区第一个可聚焦控件,
// 对应 Base UI Popup 的 initialFocus)。
func WithPopoverInitialFocus(hEle int) PopoverOption {
	return func(p *Popover) { p.initialFocus = hEle }
}

// WithPopoverFinalFocus 指定关闭后聚焦的元素(通常是打开它的触发区)。
// 不指定时: 只有 ESC 关闭才把焦点还给触发区 —— 点窗口其它控件关掉时不抢焦点
// (那会把用户刚点的输入框焦点抢走), 口径同 Base UI Popup 的 finalFocus。
func WithPopoverFinalFocus(hEle int) PopoverOption {
	return func(p *Popover) { p.finalFocus = hEle }
}

// WithPopoverDefaultOpen 构造完成后立即展开(对应 Base UI Root 的 defaultOpen);
// 内容在创建时就构建, 需要按窗口宽度算内容时请改用 Open。
func WithPopoverDefaultOpen() PopoverOption {
	return func(p *Popover) { p.defaultOpen = true }
}

// WithPopoverControlled 受控模式(对应 Base UI Root 的 open / onOpenChange 组合):
// 点触发区只把**意图**通过 OnOpenChange 发出去, 实际开合由调用方决定(Open / Close / SetOpen)。
func WithPopoverControlled(b bool) PopoverOption {
	return func(p *Popover) { p.controlled = b }
}

// WithPopoverTrigger 设置触发方式, 可传多个组合(如 Hover + Click):
// PopoverTriggerClick(默认) / PopoverTriggerHover / PopoverTriggerFocus / PopoverTriggerContextMenu。
// 不传或传空等价于 Click。悬停/焦点触发打开时不抢焦点(弹层以不激活方式显示, 不执行初始聚焦),
// 用户点进卡片内容后才激活面板; 悬停触发移出触发区/卡片后按 mouseLeaveDelay 关闭。
func WithPopoverTrigger(triggers ...PopoverTrigger) PopoverOption {
	cp := append([]PopoverTrigger(nil), triggers...)
	return func(p *Popover) { p.triggers = normalizePopoverTriggers(cp) }
}

// WithPopoverMouseEnterDelay 设置悬停打开前的延时(默认 100ms, 仅 Hover 触发生效)。
func WithPopoverMouseEnterDelay(d time.Duration) PopoverOption {
	return func(p *Popover) {
		if d >= 0 {
			p.mouseEnterDelay = d
		}
	}
}

// WithPopoverMouseLeaveDelay 设置悬停离开后关闭前的延时(默认 100ms, 仅 Hover 触发生效)。
func WithPopoverMouseLeaveDelay(d time.Duration) PopoverOption {
	return func(p *Popover) {
		if d >= 0 {
			p.mouseLeaveDelay = d
		}
	}
}

// WithPopoverDestroyOnHide 关闭后销毁弹层与内容(对应 antd 的 destroyOnHidden):
// 每次打开都会重新执行 WithPopoverContent 的构建回调, 关闭期间不保留内容窗口与状态;
// 默认不销毁, 面板懒建一次后复用(内容变化用 Refresh)。
func WithPopoverDestroyOnHide() PopoverOption {
	return func(p *Popover) { p.destroyOnHide = true }
}

// normalizePopoverTriggers 去重并校验触发方式; 空列表回落到 Click。
func normalizePopoverTriggers(in []PopoverTrigger) []PopoverTrigger {
	out := make([]PopoverTrigger, 0, len(in))
	seen := map[PopoverTrigger]bool{}
	for _, t := range in {
		if t < PopoverTriggerClick || t > PopoverTriggerContextMenu || seen[t] {
			continue
		}
		seen[t] = true
		out = append(out, t)
	}
	if len(out) == 0 {
		out = append(out, PopoverTriggerClick)
	}
	return out
}

// Popover 点击触发的通用弹出卡片, 对应 shadcn popover.tsx。
//
// 与 shadcn 对齐:
//   - 内容 bg-popover + 1px ring + rounded-lg + shadow-md, 默认宽 288、内边距 16;
//   - 点击触发区开合; 点击外部(失焦)或 ESC 关闭, ESC 关闭后焦点回到触发区;
//   - 方位于下方优先, 空间不足自动翻到上方 / 左侧 / 右侧, 并夹在显示器工作区内;
//   - 内容高度按子项自然高度自适应(宽度固定), 也可用 WithPopoverHeight 固定。
//
// 与 shadcn 的差异: 进场只做淡入, 不做 zoom/slide —— 自建阴影窗的元素 alpha
// 是唯一稳定的动画通道(见 popup.go 的说明)。
//
// 用法:
//
//	pop := ui.NewPopover(btn.Handle, ui.WithPopoverContent(func(c int) {
//	    h := ui.NewPopoverHeader(c)
//	    ui.NewPopoverTitle(h.Handle, "标题")
//	    ui.NewPopoverDescription(h.Handle, "说明文字")
//	}))
type Popover struct {
	trigger int
	build   func(content int)

	width       int32
	height      int32
	padding     int32
	gap         int32
	side        PopoverSide
	align       PopoverAlign
	alignOffset int32

	initialFocus int
	finalFocus   int
	defaultOpen  bool
	controlled   bool

	triggers        []PopoverTrigger
	mouseEnterDelay time.Duration
	mouseLeaveDelay time.Duration
	destroyOnHide   bool

	panel      *popoverPanel
	content    *widget.LayoutEle
	built      bool
	measured   bool
	keepOnBlur bool

	hostWatched bool
	// skipRestoreFocus 标记"窗口重新激活时恢复的焦点": 切到其它应用再切回来, xcgui 会在
	// WM_SETFOCUS 后把焦点还给触发区并再派发一次 SetFocus —— 那不是新的聚焦, 不能重开
	// 弹层(同 HoverCard.skipRestoreFocus / AutoComplete.suggestSkipRestoreOpen)。
	// 用户按 Tab、或点击宿主/触发区时清掉, 随后正常按 Focus 语义打开。
	skipRestoreFocus bool
	dead             bool
	hoverTimer       *time.Timer
	hoverGen         int
	focusTimer       *time.Timer
	focusGen         int

	changes []func(open bool)
}

// NewPopover 把弹出卡片绑定到任意元素(通常是一个 Button)。hTrigger 必须有效。
func NewPopover(hTrigger int, opts ...PopoverOption) *Popover {
	if hTrigger == 0 {
		return nil
	}
	p := &Popover{
		trigger:         hTrigger,
		width:           popoverDefaultW,
		padding:         popoverPad,
		gap:             popoverGap,
		triggers:        []PopoverTrigger{PopoverTriggerClick},
		mouseEnterDelay: popoverHoverEnterDelay,
		mouseLeaveDelay: popoverHoverLeaveDelay,
	}
	for _, o := range opts {
		o(p)
	}
	if len(p.triggers) == 0 {
		p.triggers = []PopoverTrigger{PopoverTriggerClick}
	}

	// 原生按钮同时支持鼠标点击与空格/回车; 普通元素只有鼠标事件可借, 键盘激活自己补
	// (对应 Base UI Trigger 的键盘行为: Enter / 空格开合)。
	if p.hasTrigger(PopoverTriggerClick) {
		if xc.XObj_GetType(hTrigger) == xcc.XC_BUTTON {
			if btn := widget.NewButtonByHandle(hTrigger); btn != nil {
				btn.AddEvent_BnClick(func(hEle int, pbHandled *bool) int {
					p.toggle()
					return 0
				})
			}
		} else if ele := widget.NewElementByHandle(hTrigger); ele != nil {
			ele.AddEvent_LButtonUp(func(hEle int, nFlags int, pPt *xc.POINT, pbHandled *bool) int {
				xui.NotePointerPress()
				p.toggle()
				return 0
			})
			ele.AddEvent_KeyDown(func(hEle int, wParam, lParam uintptr, pbHandled *bool) int {
				// VK_RETURN / VK_SPACE: 普通元素不像按钮那样自带键盘激活
				if xui.StateOf(hEle).Focused && (wParam == 0x0D || wParam == 0x20) {
					p.toggle()
					*pbHandled = true
				}
				return 0
			})
		}
	}
	if ele := widget.NewElementByHandle(hTrigger); ele != nil {
		if p.hasTrigger(PopoverTriggerHover) {
			ele.AddEvent_MouseMove(func(hEle int, nFlags int, pPt *xc.POINT, pbHandled *bool) int {
				p.scheduleHoverOpen()
				return 0
			})
			ele.AddEvent_MouseStay(func(hEle int, pbHandled *bool) int {
				p.scheduleHoverOpen()
				return 0
			})
			ele.AddEvent_MouseLeave(func(hEle int, hEleStay int, pbHandled *bool) int {
				if p.IsOpen() {
					if p.hoverTimer == nil {
						p.scheduleHoverClose()
					}
				} else {
					p.cancelHover()
				}
				return 0
			})
		}
		if p.hasTrigger(PopoverTriggerFocus) {
			if !p.hasTrigger(PopoverTriggerClick) {
				// 纯 Focus 触发: 触发区已持有焦点时点击不会再发 SetFocus(点空白关层后焦点
				// 仍留在按钮上), 这里按鼠标点击补一次打开; 延迟到本轮激活 / 面板失焦结算后
				// 再判断, 避免"点触发区时旧面板正被失焦关闭"导致时开时不开。
				ele.AddEvent_LButtonDown(func(hEle int, nFlags int, pPt *xc.POINT, pbHandled *bool) int {
					xui.NotePointerPress()
					p.skipRestoreFocus = false
					app.AfterFunc(0, func() {
						if p.dead || p.IsOpen() {
							return
						}
						p.requestOpen(PopoverTriggerFocus)
					})
					return 0
				})
			}
			ele.AddEvent_SetFocus(func(hEle int, pbHandled *bool) int {
				if p.skipRestoreFocus {
					// 切回本窗口时恢复的焦点不算新的聚焦: 不重开弹层。
					p.skipRestoreFocus = false
					return 0
				}
				// 同时配了 Click 时, 鼠标点击产生的焦点交给点击开合, 避免按下时先打开、再到
				// BnClick 被当成第二次点击关掉; 键盘 Tab 进入仍按 Focus 语义打开。
				if p.hasTrigger(PopoverTriggerClick) && !xui.FocusedByKeyboard() {
					return 0
				}
				p.requestOpen(PopoverTriggerFocus)
				return 0
			})
			ele.AddEvent_KillFocus(func(hEle int, pbHandled *bool) int {
				p.scheduleFocusClose()
				return 0
			})
		}
		ele.AddEvent_Destroy(func(hEle int, pbHandled *bool) int {
			p.dead = true
			p.cancelHover()
			p.cancelFocus()
			if p.panel != nil {
				p.panel.Destroy()
			}
			p.panel, p.content = nil, nil
			p.built, p.measured = false, false
			return 0
		})
	}
	p.watchHost()
	if p.defaultOpen {
		p.Open()
	}
	return p
}

// hasTrigger 报告是否配置了某种触发方式。
func (p *Popover) hasTrigger(t PopoverTrigger) bool {
	for _, x := range p.triggers {
		if x == t {
			return true
		}
	}
	return false
}

// toggle 处理触发区的开合: 受控模式下只广播意图, 由调用方调 Open / Close。
func (p *Popover) toggle() {
	if p == nil {
		return
	}
	if p.panel != nil && p.panel.RecentlyClosed() {
		return
	}
	open := !p.IsOpen()
	if p.controlled {
		p.notify(open)
		return
	}
	if open {
		p.cancelHover()
		p.cancelFocus()
		p.openBy(PopoverTriggerClick)
	} else {
		p.Close()
	}
}

// requestOpen 触发方式请求打开: 受控模式只广播意图, 非受控直接打开。
func (p *Popover) requestOpen(src PopoverTrigger) {
	if p == nil || p.dead || p.IsOpen() {
		return
	}
	if p.controlled {
		p.notify(true)
		return
	}
	p.cancelFocus()
	p.openBy(src)
}

// requestClose 触发方式请求关闭: 受控模式只广播意图, 非受控直接关闭。
func (p *Popover) requestClose() {
	if p == nil || p.dead {
		return
	}
	if p.controlled {
		if p.IsOpen() {
			p.notify(false)
		}
		return
	}
	p.Close()
}

// cancelHover 取消失悬停计时器(待打开或待关闭/轮询)。
func (p *Popover) cancelHover() {
	p.hoverGen++
	if p.hoverTimer != nil {
		p.hoverTimer.Stop()
		p.hoverTimer = nil
	}
}

// cancelFocus 取消失焦后的延迟关闭检查。
func (p *Popover) cancelFocus() {
	p.focusGen++
	if p.focusTimer != nil {
		p.focusTimer.Stop()
		p.focusTimer = nil
	}
}

// scheduleHoverOpen 在 mouseEnterDelay 后打开(已打开则取消待关闭的悬停计时)。
func (p *Popover) scheduleHoverOpen() {
	if p == nil || p.dead {
		return
	}
	if p.IsOpen() {
		// 光标从卡片回到触发区: 取消正在排队的关闭/轮询。
		p.cancelHover()
		return
	}
	if p.hoverTimer != nil {
		return // 已在排队, 悬停移动不重置计时
	}
	gen := p.hoverGen
	delay := p.mouseEnterDelay
	if delay < 0 {
		delay = 0
	}
	fire := func() {
		if gen != p.hoverGen {
			return
		}
		p.hoverTimer = nil
		if p.dead || p.IsOpen() || !p.pointerOver() {
			return
		}
		p.requestOpen(PopoverTriggerHover)
	}
	if delay <= 0 {
		fire()
		return
	}
	p.hoverTimer = app.AfterFunc(delay, fire)
}

// scheduleHoverClose 在 mouseLeaveDelay 后检查指针是否已离开触发区与卡片, 离开了才关闭。
func (p *Popover) scheduleHoverClose() {
	if p == nil || p.dead || !p.IsOpen() {
		return
	}
	p.cancelHover()
	gen := p.hoverGen
	delay := p.mouseLeaveDelay
	if delay < 0 {
		delay = 0
	}
	fire := func() {
		if gen != p.hoverGen {
			return
		}
		p.hoverTimer = nil
		if p.dead || !p.IsOpen() {
			return
		}
		p.checkHoverClose(gen)
	}
	if delay <= 0 {
		fire()
		return
	}
	p.hoverTimer = app.AfterFunc(delay, fire)
}

// checkHoverClose 指针仍在触发区/卡片上就续期轮询(鼠标从子元素移到卡片留白不再有 MouseLeave),
// 真正离开才请求关闭。
func (p *Popover) checkHoverClose(gen int) {
	if p.dead || !p.IsOpen() {
		return
	}
	if !p.pointerOver() {
		p.requestClose()
		return
	}
	p.hoverTimer = app.AfterFunc(popoverHoverPoll, func() {
		if gen != p.hoverGen {
			return
		}
		p.hoverTimer = nil
		p.checkHoverClose(gen)
	})
}

// scheduleFocusClose 失焦后延迟确认: 焦点还在触发区或已进入卡片(弹层窗口激活)就不关,
// 移到宿主其它控件 / 其它应用才关闭。
func (p *Popover) scheduleFocusClose() {
	if p == nil || p.dead || !p.IsOpen() {
		return
	}
	p.cancelFocus()
	gen := p.focusGen
	p.focusTimer = app.AfterFunc(popoverFocusCloseDelay, func() {
		if gen != p.focusGen {
			return
		}
		p.focusTimer = nil
		if p.dead || !p.IsOpen() {
			return
		}
		if p.focusStays() {
			return
		}
		p.requestClose()
	})
}

// focusStays 报告焦点是否仍属于本弹层(触发区焦点未走 / 弹层窗口已成为前台);
// 切换到了其它应用 / 窗口时即使宿主窗口还记着旧焦点元素也算离开。
func (p *Popover) focusStays() bool {
	fg := wapi.GetForegroundWindow()
	if p.panel != nil && p.panel.alive() && uintptr(p.panel.win.GetHWND()) == fg {
		return true
	}
	hWnd := hostWindowOf(p.trigger)
	if hWnd == 0 {
		return false
	}
	if fg != 0 {
		if win := xc.XWnd_GetHWND(hWnd); win != 0 && uintptr(win) != fg {
			return false
		}
	}
	return focusWithin(p.trigger, xc.XWnd_GetFocusEle(hWnd))
}

// focusWithin 报告 hFocus 是否在 hRoot 的子树内(沿父链上溯).
func focusWithin(hRoot, hFocus int) bool {
	for h := hFocus; h != 0; h = xc.XWidget_GetParentEle(h) {
		if h == hRoot {
			return true
		}
	}
	return false
}

// pointerOver 报告光标是否压在触发区或弹层窗口(含阴影带)上。
func (p *Popover) pointerOver() bool {
	if p == nil || p.dead {
		return false
	}
	var pt wapi.POINT
	if !wapi.GetCursorPos(&pt) {
		return false
	}
	if pointInElement(p.trigger, pt) {
		return true
	}
	if p.panel != nil && p.panel.alive() {
		var wr wapi.RECT
		if wapi.GetWindowRect(p.panel.win.GetHWND(), &wr) {
			return int64(pt.X) >= int64(wr.Left) && int64(pt.X) < int64(wr.Right) &&
				int64(pt.Y) >= int64(wr.Top) && int64(pt.Y) < int64(wr.Bottom)
		}
	}
	return false
}

// cursorInTrigger 报告光标是否落在触发区上。
func (p *Popover) cursorInTrigger() bool {
	var pt wapi.POINT
	if !wapi.GetCursorPos(&pt) {
		return false
	}
	return pointInElement(p.trigger, pt)
}

// watchHost 给宿主窗口挂"点外部关闭 / ESC 关闭 / 右键触发"回调(每个宿主只挂一次)。
func (p *Popover) watchHost() {
	if p == nil || p.hostWatched || p.trigger == 0 {
		return
	}
	hWnd := hostWindowOf(p.trigger)
	if hWnd == 0 {
		return
	}
	host := window.NewByHandle(hWnd)
	if host == nil {
		return
	}
	p.hostWatched = true
	host.AddEvent_KillFocus(func(hWindow int, pbHandled *bool) int {
		// 宿主窗口失去激活(切到其它软件窗口 / 桌面): 悬停、焦点打开的弹层不抢焦点,
		// 宿主失焦后弹层不会收到面板自己的 KillFocus, 必须在这里立即收起;
		// 同时记下恢复焦点标记 —— 切回来时 xcgui 恢复的 SetFocus 不能把弹层又弹出来。
		p.skipRestoreFocus = true
		if p.IsOpen() {
			app.AfterFunc(0, func() {
				if p.dead || !p.IsOpen() {
					return
				}
				// 焦点进了卡片内容(弹层窗口被点击激活)不算离开宿主。
				if p.panel != nil && p.panel.alive() &&
					uintptr(p.panel.win.GetHWND()) == wapi.GetForegroundWindow() {
					return
				}
				p.requestClose()
			})
		}
		return 0
	})
	host.AddEvent_WindProc(func(hWindow int, message uint32, wParam, lParam uintptr, pbHandled *bool) int {
		if message == wapi.WM_LBUTTONDOWN {
			// 用户在宿主里点击是真实操作: 清掉"恢复焦点"标记
			p.skipRestoreFocus = false
			if p.IsOpen() {
				// 只配了悬停/焦点/右键触发时, 点触发区本身不收起面板(没有点击开合语义)。
				if !p.hasTrigger(PopoverTriggerClick) && p.cursorInTrigger() {
					return 0
				}
				p.Close()
			}
		}
		return 0
	})
	host.AddEvent_KeyDown(func(hWindow int, wParam, lParam uintptr, pbHandled *bool) int {
		if wParam == 0x09 { // VK_TAB: 新的键盘聚焦, 清掉恢复焦点标记
			p.skipRestoreFocus = false
		}
		// 悬停/焦点触发的弹层不主动抢焦点, 键盘仍在宿主窗口上: 宿主焦点下的 ESC 也要能收起。
		if wParam == xcc.VK_Esc && p.IsOpen() {
			p.requestClose()
			if pbHandled != nil {
				*pbHandled = true
			}
		}
		return 0
	})
	if p.hasTrigger(PopoverTriggerHover) {
		// 元素级 MouseMove 在 ScrollArea / 嵌套布局里的控件上不可靠(同 Tooltip 的窗口级命中测试):
		// 宿主窗口级 MouseMove + 光标命中触发区矩形, 任何位置的触发区都能悬停打开。
		host.AddEvent_MouseMove(func(hWindow int, nFlags uint, pPt *xc.POINT, pbHandled *bool) int {
			p.onHostMouseMove(pPt)
			return 0
		})
	}
	if p.hasTrigger(PopoverTriggerContextMenu) {
		host.AddEvent_RButtonUp(func(hWindow int, nFlags uint, pPt *xc.POINT, pbHandled *bool) int {
			p.onRightUp(pPt, pbHandled)
			return 0
		})
	}
}

// pointInTriggerClient 报告宿主窗口客户区坐标是否落在触发区矩形内(与窗口 MouseMove 的 pPt 同坐标系)。
func (p *Popover) pointInTriggerClient(pt *xc.POINT) bool {
	if pt == nil || p == nil || p.trigger == 0 || !xc.XC_IsHXCGUI(p.trigger, xcc.XC_ELE) {
		return false
	}
	var rc xc.RECT
	xc.XEle_GetWndClientRect(p.trigger, &rc)
	return pt.X >= rc.Left && pt.X < rc.Right && pt.Y >= rc.Top && pt.Y < rc.Bottom
}

// onHostMouseMove 是悬停触发的窗口级命中测试: 光标压在触发区上调度打开, 离开且已打开时
// 调度关闭; 已在排队的关闭计时不因鼠标在别处移动而反复重置。
func (p *Popover) onHostMouseMove(pPt *xc.POINT) {
	if p == nil || p.dead {
		return
	}
	if p.pointInTriggerClient(pPt) {
		if p.IsOpen() {
			p.cancelHover()
		} else {
			p.scheduleHoverOpen()
		}
		return
	}
	if p.IsOpen() {
		if p.hoverTimer == nil {
			p.scheduleHoverClose()
		}
		return
	}
	p.cancelHover()
}

// onRightUp 在宿主窗口右键事件里做触发区命中测试: 命中就打开(右键触发方式),
// 点在别处时收起已打开的卡片(右键同属点击外部)。
func (p *Popover) onRightUp(pPt *xc.POINT, pbHandled *bool) {
	if p == nil || p.dead || pPt == nil || (pbHandled != nil && *pbHandled) {
		return
	}
	if !xc.XC_IsHXCGUI(p.trigger, xcc.XC_ELE) || !xc.XEle_IsEnable(p.trigger) || !xc.XWidget_IsShow(p.trigger) {
		return
	}
	var rc xc.RECT
	xc.XEle_GetWndClientRect(p.trigger, &rc)
	if pPt.X < rc.Left || pPt.X >= rc.Right || pPt.Y < rc.Top || pPt.Y >= rc.Bottom {
		if p.IsOpen() {
			p.requestClose()
		}
		return
	}
	if pbHandled != nil {
		*pbHandled = true
	}
	if p.IsOpen() {
		return
	}
	p.requestOpen(PopoverTriggerContextMenu)
}

// applyInitialFocus 打开后落焦点: 指定了 initialFocus 就用它, 否则聚焦内容区第一个
// 可聚焦控件(同 Base UI Popup 的默认行为)。
func (p *Popover) applyInitialFocus() {
	if p == nil || p.content == nil {
		return
	}
	if h := p.initialFocus; h != 0 && focusElement(h) {
		return
	}
	focusFirstIn(p.content.Handle)
}

// applyFinalFocus 关闭后还焦点: 指定了 finalFocus 就聚焦它, 否则还给触发区。
func (p *Popover) applyFinalFocus() {
	if p == nil {
		return
	}
	if h := p.finalFocus; h != 0 {
		focusElement(h)
		return
	}
	focusElement(p.trigger)
}

// Content 返回内容容器句柄(首次调用时构建内容)。未设置构建回调时返回 0。
func (p *Popover) Content() int {
	if p == nil || !p.ensureBuilt() {
		return 0
	}
	return p.content.Handle
}

// Open 打开弹层(程序化打开等价于点击触发: 激活面板并执行初始聚焦)。
func (p *Popover) Open() *Popover {
	if p == nil {
		return p
	}
	p.cancelHover()
	p.cancelFocus()
	return p.openBy(PopoverTriggerClick)
}

// openBy 按触发来源打开弹层: Hover / Focus 以不激活方式显示且不抢焦点(焦点留在触发区),
// Click / ContextMenu 与程序化 Open 激活面板并执行 initialFocus。
func (p *Popover) openBy(src PopoverTrigger) *Popover {
	if p == nil || p.dead || !p.ensureBuilt() {
		return p
	}
	if p.panel.IsOpen() {
		return p
	}
	quiet := src == PopoverTriggerHover || src == PopoverTriggerFocus
	p.panel.showWithoutActivate = quiet
	if !p.measured {
		p.measure()
	}
	x, y := p.placement()
	p.panel.ShowAt(p.trigger, x, y)
	p.panel.showWithoutActivate = false
	p.notify(true)
	if !quiet {
		p.applyInitialFocus()
	}
	return p
}

// Close 关闭弹层。
func (p *Popover) Close() *Popover {
	if p == nil {
		return p
	}
	p.cancelHover()
	p.cancelFocus()
	if p.panel != nil {
		p.panel.Hide()
	}
	return p
}

// SetOpen 按参数打开/关闭弹层。
func (p *Popover) SetOpen(open bool) *Popover {
	if open {
		return p.Open()
	}
	return p.Close()
}

// IsOpen 报告弹层是否打开。
func (p *Popover) IsOpen() bool { return p != nil && p.panel != nil && p.panel.IsOpen() }

// Refresh 重新量一次内容高度(内容子项增减后调用), 打开中时保持在原位置。
func (p *Popover) Refresh() *Popover {
	if p == nil || !p.built || p.panel == nil {
		return p
	}
	if p.panel.IsOpen() {
		// 打开中只重排内容并重绘, 不做离屏测量(测量会先把窗口挪到 -30000 再隐藏)
		p.content.AdjustLayout()
		if p.panel.alive() {
			p.panel.win.Redraw(true)
		}
		return p
	}
	p.measure()
	return p
}

// SetContentHeight 直接指定内容高度, 打开中也立刻生效(不经过离屏测量, 不闪)。
// 用于内容高度可以自己算准的场景 —— 比如"底部按钮按需显隐"的面板: 子项显隐后
// 走 Refresh 只会 AdjustLayout, 窗口高度不会跟着变, 于是按钮那一段变成空白。
func (p *Popover) SetContentHeight(h int32) *Popover {
	if p == nil || h <= 0 {
		return p
	}
	p.height = h
	if p.panel != nil && p.panel.IsOpen() && p.panel.alive() {
		p.panel.resize(p.width, h)
	}
	p.measured = true
	return p
}

// measure 量一次内容高度/应用固定高度; 首次 Open 与 Refresh 时调用。
func (p *Popover) measure() {
	if p.height > 0 {
		p.panel.resize(p.width, p.height)
		p.measured = true
		return
	}
	if h := p.panel.MeasureContent(p.padding); h <= 0 {
		// 空内容也保留 p-4 的上下留白, 与上游空卡片一致
		p.panel.resize(p.width, p.padding*2)
	}
	p.measured = true
}

// ensureBuilt 懒创建弹层与内容(尺寸只在第一次构建时量, 之后用 Refresh 更新)。
func (p *Popover) ensureBuilt() bool {
	if p.built {
		return p.panel != nil
	}
	p.watchHost()
	p.built = true
	ch := p.height
	if ch <= 0 {
		ch = p.padding*2 + 1 // 临时高度; 内容量出来后 resize
	}
	panel := newPopoverPanelEx(p.width, ch, p.trigger, true, true)
	if panel == nil {
		return false
	}
	content := panel.LayoutContent(p.padding, 8)
	if content == nil {
		panel.Destroy()
		return false
	}
	p.panel, p.content = panel, content
	panel.keepOnBlur = p.keepOnBlur
	// ESC 是键盘关闭, 焦点必须还给触发区; 点外部关掉时不抢焦点(见 WithPopoverFinalFocus)
	panel.OnEsc = func() { p.applyFinalFocus() }
	panel.OnHide = func() {
		p.cancelHover()
		p.cancelFocus()
		if p.finalFocus != 0 {
			focusElement(p.finalFocus)
		}
		if p.destroyOnHide && p.panel == panel {
			// 立刻摘掉引用让下次 Open 重新构建, 旧窗在本次 Hide 返回后的下一帧销毁
			// (弹层可能正在自己的 KillFocus 回调里关闭, 不在事件栈内直接销毁自身窗口)。
			p.panel, p.content = nil, nil
			p.built, p.measured = false, false
			old := panel
			app.AfterFunc(0, func() { old.Destroy() })
		}
		p.notify(false)
	}
	if p.build != nil {
		p.build(content.Handle)
	}
	if p.hasTrigger(PopoverTriggerHover) {
		// 指针在卡片窗口内移动/离开: 取消待关闭计时 / 离开卡片后重新调度关闭确认
		// (宿主窗口收不到"指针在弹层上"的 MouseMove, 这两条必须挂在弹层窗口自己上)。
		panel.win.AddEvent_MouseMove(func(hWindow int, nFlags uint, pPt *xc.POINT, pbHandled *bool) int {
			p.cancelHover()
			return 0
		})
		panel.win.AddEvent_MouseLeave(func(hWindow int, pbHandled *bool) int {
			if p.IsOpen() && p.hoverTimer == nil {
				p.scheduleHoverClose()
			}
			return 0
		})
	}
	return true
}

func (p *Popover) notify(open bool) {
	for _, fn := range p.changes {
		fn(open)
	}
}

// placement 计算弹层左上角(屏幕逻辑像素, 与 popoverPanel.ShowAt 同口径), 并处理翻转与工作区夹取。
func (p *Popover) placement() (int32, int32) {
	return popupPositionOffset(p.trigger, p.width, p.panel.ch, p.side, p.align, p.gap, p.alignOffset)
}

// PopoverHeader 弹层标题区: 纵向流, 间距 4(gap-1)。
func PopoverHeader(hParent int) *widget.LayoutEle {
	h := widget.NewLayoutEle(0, 0, 0, 0, hParent)
	if h == nil {
		return nil
	}
	h.EnableHorizon(false)
	h.EnableLayout(true)
	h.EnableBkTransparent(true)
	h.EnableAutoWrap(false)
	h.SetSpace(4)
	h.LayoutItem_SetWidth(xcc.Layout_Size_Fill, 0)
	h.LayoutItem_SetHeight(xcc.Layout_Size_Auto, 0)
	return h
}

// PopoverTitle 弹层标题: font-medium, text-sm。
func PopoverTitle(hParent int, text string) *Label {
	l := NewLabel(0, 0, 0, 20, text, hParent).SetMedium().SetFontSize(14)
	xui.ItemFill(l)
	return l
}

// PopoverDescription 弹层说明: text-sm muted。
func PopoverDescription(hParent int, text string) *Label {
	l := NewLabel(0, 0, 0, 20, text, hParent).SetMuted().SetFontSize(14)
	xui.ItemFill(l)
	return l
}

// hostWindowOf 找到元素所在窗口的 xcgui 句柄(能挂 AddEvent_WindProc 的那个)。
//
// 别用 XWidget_GetHWND: 它给的是 Win32 HWND, 拿它当 xcgui 句柄用会弹"句柄可能无效"。
// 这里要的是 XWidget_GetHWINDOW 的结果, 父链遍历只做兜底。
func hostWindowOf(hEle int) int {
	if hEle == 0 {
		return 0
	}
	// 元素在 ScrollArea(LayoutFrame) 这类自带 HWND 的容器里时, XWidget_GetHWINDOW 返回的是
	// 子窗口句柄(实测 7, 不是 xcgui 窗口): 挂在上面的窗口级回调全部收不到, 表现为悬停/
	// 右键与宿主焦点下的 ESC 都没反应。xui.HostWindowOf 沿 HWND 父链找真正的 xcgui 窗口。
	if hWnd := xui.HostWindowOf(hEle); hWnd > 0 {
		return hWnd
	}
	for i := 0; i < 32 && hEle != 0; i++ {
		if xc.XC_GetObjectType(hEle) == xcc.XC_WINDOW {
			return hEle
		}
		hEle = xc.XWidget_GetParent(hEle)
	}
	return 0
}
