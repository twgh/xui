package ui

import (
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

// 悬浮按钮的几何常量(逻辑像素), 数值对齐 Ant Design 的 FloatButton:
// 默认直径 40、圆形、图标 16~18、按钮组向上的条目间距 12。
const (
	floatButtonDefaultSize int32 = 40
	// floatButtonBand 是按钮四周的留白: 投影与键盘焦点环都画在这圈里。
	// 元素绘制被裁剪在自身客户区内, 不留白就只能看到被切掉一半的投影/环。
	floatButtonBand    int32 = 5
	floatButtonIconLen int32 = 18
	floatButtonGap     int32 = 8
	floatButtonPadX    int32 = 14
	floatButtonFontPx  int32 = 14
	// floatButtonGroupGap 是组内相邻条目的间距(antd 的 16 略收: 40px 的圆在桌面上
	// 排 16 会显得松, 与 Card 内的 16 网格对齐时 12 更紧凑)。
	floatButtonGroupGap int32 = 12
	// floatButtonSlide 是组展开/收起时条目的滑动距离。
	floatButtonSlide int32 = 16
)

// 展开动画与悬停判定延时。
const (
	floatButtonGroupOpenDelay  = 80 * time.Millisecond
	floatButtonGroupCloseDelay = 120 * time.Millisecond
)

// FloatButtonType 悬浮按钮的类型, 对应 antd FloatButton 的 type。
type FloatButtonType int

const (
	FloatButtonDefault FloatButtonType = iota // 白底悬浮(卡片色), 投影 + 1px 描边
	FloatButtonPrimary                        // 主色实心
)

// FloatButtonShape 悬浮按钮的形状, 对应 antd 的 shape。
type FloatButtonShape int

const (
	FloatButtonCircle FloatButtonShape = iota // 圆形(默认)
	FloatButtonSquare                         // 圆角方形, 可带文字内容(content)
)

// FloatButtonCorner 停靠角, 供 PinTo 使用。
type FloatButtonCorner int

const (
	FloatButtonTopLeft FloatButtonCorner = iota
	FloatButtonTopRight
	FloatButtonBottomLeft
	FloatButtonBottomRight
)

// FloatButton 悬浮按钮(桌面扩展, 借鉴 Ant Design 的 FloatButton):
// 常驻在页面某个角落、带投影的圆形/方形动作钮, 用于"回到顶部 / 联系客服 /
// 新建"这类在任何滚动位置都看得见的全局操作。
//
// 载体是原生 Button(交互/焦点/键盘白拿), 外壳全部自绘:
//   - 元素 = 视觉圆 + 四周 5px 留白(投影与焦点环), 所以元素比按钮大一圈;
//   - 默认类型 = 卡片色底 + 1px 描边, 悬停换 bg-muted; primary = 主色实心,
//     悬停 80% 不透明度(与 Button 的主按钮同一口径);
//   - 投影是三层逐渐外扩的半透明黑(自绘没有真正的模糊), 按下整体下沉 1px;
//   - 键盘焦点环画在按钮**外侧**, 不挤占按钮本身的尺寸。
//
// 放进流式布局时按普通控件参与排版; 要"钉"在容器角上不随内容流动, 用 PinTo。
type FloatButton struct {
	*widget.Button

	typ       FloatButtonType
	shape     FloatButtonShape
	icon      string
	iconSize  int32
	iconAngle float64 // 图标旋转弧度(组触发钮展开时 + → ×)
	content   string  // 方形按钮的右侧文字(圆形忽略, 同 antd)
	size      int32   // 视觉直径/边长
	badge     int
	dot       bool

	tipText string
	tipOpts []TipOption
	tip     *Tooltip

	onClick func()

	pinParent    int
	pinCorner    FloatButtonCorner
	pinDX, pinDY int32
}

// FloatButtonOption 悬浮按钮配置项。
type FloatButtonOption func(*FloatButton)

// WithFloatButtonType 设置类型(默认 FloatButtonDefault)。
func WithFloatButtonType(t FloatButtonType) FloatButtonOption {
	return func(b *FloatButton) { b.typ = t }
}

// WithFloatButtonShape 设置形状(默认圆形)。
func WithFloatButtonShape(s FloatButtonShape) FloatButtonOption {
	return func(b *FloatButton) { b.shape = s }
}

// WithFloatButtonIcon 设置图标(path 用 github.com/twgh/xui/icons 的常量)。
func WithFloatButtonIcon(path string) FloatButtonOption {
	return func(b *FloatButton) { b.icon = path }
}

// WithFloatButtonIconSize 覆盖图标绘制边长(默认 18)。
func WithFloatButtonIconSize(size int32) FloatButtonOption {
	return func(b *FloatButton) {
		if size > 0 {
			b.iconSize = size
		}
	}
}

// WithFloatButtonContent 设置按钮文字。仅方形按钮支持(antd 同): 圆形空间不够,
// 传了也会忽略; 方形按钮会按"图标 + 间距 + 文字 + 内边距"自动量宽。
func WithFloatButtonContent(text string) FloatButtonOption {
	return func(b *FloatButton) { b.content = text }
}

// WithFloatButtonSize 设置视觉直径/边长(默认 40)。
func WithFloatButtonSize(px int32) FloatButtonOption {
	return func(b *FloatButton) {
		if px > 0 {
			b.size = px
		}
	}
}

// WithFloatButtonBadge 在右上角显示数字徽标(>99 显示 99+, <=0 不显示)。
// 徽标画在按钮角上、允许越过圆形边缘 2px(元素预留的投影带足够容纳)。
func WithFloatButtonBadge(n int) FloatButtonOption {
	return func(b *FloatButton) { b.badge = n }
}

// WithFloatButtonBadgeDot 在右上角显示一个 8px 圆点(不显示数字)。
func WithFloatButtonBadgeDot() FloatButtonOption {
	return func(b *FloatButton) { b.dot = true }
}

// WithFloatButtonTooltip 悬停显示提示气泡(内部自建一个 Tooltip 管理器)。
// opts 与 Tooltip.BindTip 相同(方向/对齐/延迟等), 悬浮按钮常用的组合是把
// 方向指到远离屏幕边缘的一侧, 例如 WithTipSide(ui.TipLeft)。
func WithFloatButtonTooltip(text string, opts ...TipOption) FloatButtonOption {
	return func(b *FloatButton) {
		b.tipText = text
		b.tipOpts = opts
	}
}

// WithFloatButtonClick 点击回调。组内条目点击只执行动作、不收起组(见 FloatButtonGroup)。
func WithFloatButtonClick(fn func()) FloatButtonOption {
	return func(b *FloatButton) { b.onClick = fn }
}

// NewFloatButton 创建悬浮按钮。x/y 是元素左上角(含 5px 投影留白), 尺寸由大小/形状决定。
func NewFloatButton(x, y int32, hParent int, opts ...FloatButtonOption) *FloatButton {
	b := &FloatButton{shape: FloatButtonCircle, size: floatButtonDefaultSize}
	for _, o := range opts {
		o(b)
	}
	if b.size <= 0 {
		b.size = floatButtonDefaultSize
	}
	vw, vh := b.visualSize()
	ele := widget.NewButton(x, y, vw+floatButtonBand*2, vh+floatButtonBand*2, "", hParent)
	if ele == nil {
		return nil
	}
	b.Button = ele
	// 灭掉原生外观, 壳体/图标/文字全部在 onPaint 里画。
	ele.EnableBkTransparent(true)
	ele.SetTextColor(0)
	ele.SetTextAlign(xcc.TextAlignFlag_Center | xcc.TextAlignFlag_Vcenter)
	ele.AddEvent_Paint(b.onPaint)
	// 原生 Tab 切换只改焦点标志、不重绘元素; 不补这两条焦点环要等一次无关重绘才出现。
	ele.AddEvent_SetFocus(func(hEle int, pbHandled *bool) int {
		b.Redraw(false)
		return 0
	})
	ele.AddEvent_KillFocus(func(hEle int, pbHandled *bool) int {
		b.Redraw(false)
		return 0
	})
	ele.AddEvent_LButtonDown(func(hEle int, nFlags int, pPt *xc.POINT, pbHandled *bool) int {
		xui.NotePointerPress()
		return 0
	})
	ele.AddEvent_BnClick(func(hEle int, pbHandled *bool) int {
		b.fireClick()
		return 0
	})
	xui.AttachWindow(ele.Handle)
	b.refreshCursor()
	if b.tipText != "" {
		b.tip = NewTooltip()
		b.tip.BindTip(ele.Handle, b.tipText, b.tipOpts...)
	}
	return b
}

// visualSize 返回按钮的视觉宽高(不含四周投影留白)。方形带文字时按内容量宽。
func (b *FloatButton) visualSize() (int32, int32) {
	h := b.size
	if b.shape == FloatButtonCircle || b.content == "" {
		return h, h
	}
	w := floatButtonPadX*2 + b.iconLength()
	if b.icon != "" && b.content != "" {
		w += floatButtonGap
	}
	if b.content != "" {
		w += xui.TextWidth(b.content, floatButtonFont(xui.Current()))
	}
	if w < h {
		w = h
	}
	return w, h
}

// iconLength 返回图标绘制边长。
func (b *FloatButton) iconLength() int32 {
	if b.iconSize > 0 {
		return b.iconSize
	}
	return floatButtonIconLen
}

// floatButtonFont 返回悬浮按钮文字用的字体句柄(14px, 与 shadcn 的 text-sm 同档)。
func floatButtonFont(t *xui.Theme) int {
	return xui.FontHandle(xui.FontSpec{Family: t.FontDefault.Family, Size: floatButtonFontPx})
}

// SetType 切换类型。
func (b *FloatButton) SetType(t FloatButtonType) *FloatButton {
	if b == nil || b.typ == t {
		return b
	}
	b.typ = t
	b.Redraw(false)
	return b
}

// Type 返回当前类型。
func (b *FloatButton) Type() FloatButtonType {
	if b == nil {
		return FloatButtonDefault
	}
	return b.typ
}

// SetShape 切换形状。圆形会忽略已设置的 content, 方形会按内容重新量宽。
func (b *FloatButton) SetShape(s FloatButtonShape) *FloatButton {
	if b == nil || b.shape == s {
		return b
	}
	b.shape = s
	b.resizeToVisual()
	return b
}

// Shape 返回当前形状。
func (b *FloatButton) Shape() FloatButtonShape {
	if b == nil {
		return FloatButtonCircle
	}
	return b.shape
}

// SetIcon 设置/替换图标(空串 = 不画图标)。
func (b *FloatButton) SetIcon(path string) *FloatButton {
	if b == nil || b.icon == path {
		return b
	}
	b.icon = path
	b.resizeToVisual()
	return b
}

// Icon 返回当前图标 path。
func (b *FloatButton) Icon() string {
	if b == nil {
		return ""
	}
	return b.icon
}

// SetContent 设置方形按钮的右侧文字(圆形忽略)。宽度不足时按内容重新量宽。
func (b *FloatButton) SetContent(text string) *FloatButton {
	if b == nil || b.content == text {
		return b
	}
	b.content = text
	b.resizeToVisual()
	return b
}

// Content 返回当前文字。
func (b *FloatButton) Content() string {
	if b == nil {
		return ""
	}
	return b.content
}

// SetBadge 设置右上角数字徽标(<=0 清除)。
func (b *FloatButton) SetBadge(n int) *FloatButton {
	if b == nil || b.badge == n {
		return b
	}
	b.badge = n
	b.Redraw(false)
	return b
}

// Badge 返回当前徽标数字。
func (b *FloatButton) Badge() int {
	if b == nil {
		return 0
	}
	return b.badge
}

// SetBadgeDot 显示/隐藏右上角圆点。
func (b *FloatButton) SetBadgeDot(v bool) *FloatButton {
	if b == nil || b.dot == v {
		return b
	}
	b.dot = v
	b.Redraw(false)
	return b
}

// SetIconAngle 设置图标旋转弧度(组触发钮的 + → × 展开动画用它)。
func (b *FloatButton) SetIconAngle(rad float64) *FloatButton {
	if b == nil || b.iconAngle == rad {
		return b
	}
	b.iconAngle = rad
	b.Redraw(false)
	return b
}

// SetOnClick 设置点击回调。
func (b *FloatButton) SetOnClick(fn func()) *FloatButton {
	if b == nil {
		return b
	}
	b.onClick = fn
	return b
}

// SetTooltip 设置/替换悬停提示(空串移除)。
func (b *FloatButton) SetTooltip(text string, opts ...TipOption) *FloatButton {
	if b == nil {
		return b
	}
	b.tipText, b.tipOpts = text, opts
	if b.tip == nil {
		if text == "" {
			return b
		}
		b.tip = NewTooltip()
	} else if text == "" {
		b.tip.Unbind(b.Handle)
		return b
	}
	b.tip.BindTip(b.Handle, text, opts...)
	return b
}

// SetDisabled 设置禁用态(50% 半透明、不可点击/聚焦、指针 not-allowed)。
func (b *FloatButton) SetDisabled(v bool) *FloatButton {
	if b == nil {
		return b
	}
	b.Enable(!v)
	b.EnableFocus(!v)
	b.EnableSwitchFocus(!v)
	b.refreshCursor()
	b.Redraw(false)
	return b
}

// Disabled 返回是否禁用。
func (b *FloatButton) Disabled() bool { return b == nil || !b.IsEnable() }

// PinTo 把按钮钉在父容器的某个角上(不参与父级流式布局), 并在父级尺寸变化时
// 自动重新贴角。
//
// 父级可以是窗口或普通 Element(自绘区)。⚠️ **布局容器不行**: 布局容器每次
// AdjustLayout 都会把自己的子元素按行列排回去(Layout_Size_Disable 只影响尺寸,
// 不影响位置, 见 DESIGN 第八节 220)。传布局容器(或滚动框)时本方法会沿父链向上
// 找最近一个能承载绝对定位的宿主(普通 Element, 没有就是窗口), dx/dy 随之相对那个
// 宿主 —— 要"钉在卡片/面板的角上", 请在那个位置放一个普通 Element 当宿主。
func (b *FloatButton) PinTo(hParent int, corner FloatButtonCorner, dx, dy int32) *FloatButton {
	if b == nil || hParent == 0 {
		return b
	}
	host := floatButtonStableHost(hParent)
	if host == 0 {
		return b
	}
	b.pinParent, b.pinCorner, b.pinDX, b.pinDY = host, corner, dx, dy
	b.LayoutItem_SetWidth(xcc.Layout_Size_Disable, 0)
	b.LayoutItem_SetHeight(xcc.Layout_Size_Disable, 0)
	b.placePinned()
	if xc.XC_IsHXCGUI(host, xcc.XC_WINDOW) {
		// ⚠️ 先按类型分流: window.NewByHandle 不校验句柄, 拿元素句柄去用会进
		// XWnd_RegEventC1 并弹"输入句柄可能无效"的模态错误框。
		if w := window.NewByHandle(host); w != nil {
			w.AddEvent_Size(func(hWindow int, nFlags uint, pPt *xc.SIZE, pbHandled *bool) int {
				b.placePinned()
				return 0
			})
		}
	} else if ele := widget.NewElementByHandle(host); ele != nil {
		ele.AddEvent_Size(func(hEle int, nFlags xcc.AdjustLayout_, nAdjustNo uint32, pbHandled *bool) int {
			b.placePinned()
			return 0
		})
	}
	return b
}

// floatButtonStableHost 找到能承载绝对定位的父级: 窗口或普通 Element。
//
// 布局容器与滚动框(LayoutEle / LayoutFrame / ScrollView)会在重排时改写子元素位置,
// 只有"窗口直属"和"普通 Element 的内部"是稳定的(实测, 见 DESIGN 第八节 220)。
func floatButtonStableHost(h int) int {
	for cur := h; cur != 0; {
		if xc.XC_IsHXCGUI(cur, xcc.XC_WINDOW) {
			return cur
		}
		if xc.XC_IsHXCGUI(cur, xcc.XC_ELE) && xc.XObj_GetType(cur) == xcc.XC_ELE {
			return cur
		}
		if p := xc.XWidget_GetParentEle(cur); p != 0 {
			cur = p
			continue
		}
		if hw := xc.XWidget_GetHWINDOW(cur); hw != 0 && hw != cur {
			cur = hw
			continue
		}
		return 0
	}
	return 0
}

// placePinned 按父级客户区与停靠角摆放自己。
func (b *FloatButton) placePinned() {
	if b == nil || b.pinParent == 0 {
		return
	}
	var pr xc.RECT
	if xc.XC_IsHXCGUI(b.pinParent, xcc.XC_WINDOW) {
		xc.XWnd_GetClientRect(b.pinParent, &pr)
	} else if xc.XC_IsHXCGUI(b.pinParent, xcc.XC_ELE) {
		xc.XEle_GetClientRect(b.pinParent, &pr)
	} else {
		return
	}
	pw, ph := pr.Right-pr.Left, pr.Bottom-pr.Top
	ew, eh := b.GetWidth(), b.GetHeight()
	var x, y int32
	switch b.pinCorner {
	case FloatButtonTopRight, FloatButtonBottomRight:
		x = pw - ew - b.pinDX
	default:
		x = b.pinDX
	}
	switch b.pinCorner {
	case FloatButtonBottomLeft, FloatButtonBottomRight:
		y = ph - eh - b.pinDY
	default:
		y = b.pinDY
	}
	if x < 0 {
		x = 0
	}
	if y < 0 {
		y = 0
	}
	b.SetRectEx(x, y, ew, eh, false, xcc.AdjustLayout_No)
}

// resizeToVisual 按当前形状/内容重新计算元素尺寸, 并沿父链重排(尺寸变化会让
// 同排的兄弟整体平移, 必须整窗重绘, 见 repaintResize)。
func (b *FloatButton) resizeToVisual() {
	if b == nil {
		return
	}
	vw, vh := b.visualSize()
	var oldRc xc.RECT
	xc.XEle_GetWndClientRect(b.Handle, &oldRc)
	b.SetWidth(vw + floatButtonBand*2)
	b.SetHeight(vh + floatButtonBand*2)
	reflowAfterResize(b.Handle, oldRc)
	b.Redraw(false)
}

// refreshCursor 按"是否禁用 / 全局 pointer 开关"刷新鼠标指针。
func (b *FloatButton) refreshCursor() {
	if b == nil {
		return
	}
	b.SetCursor(controlCursor(b.Disabled()))
}

// fireClick 触发调用方的点击回调(组触发钮由组另外挂的 BnClick 处理开合)。
func (b *FloatButton) fireClick() {
	if b == nil || b.onClick == nil {
		return
	}
	b.onClick()
}

// resolve 解析底色/描边/图案色。默认类型是卡片色 + 1px border(否则白底落在白卡片
// 上只能靠投影辨认), primary 是主色实心、悬停 80% 不透明度(同 Button)。
func (b *FloatButton) resolve(t *xui.Theme, st xui.State, hv float64) (bg, border, fore xui.Color) {
	if st.Disabled {
		// disabled:opacity-50 的整元素半透明口径同 Button: 文字用 Card 预混,
		// 底色/描边按各自令牌乘 50%(暗色令牌本身带 alpha, 用乘不用覆盖)。
		if b.typ == FloatButtonPrimary {
			return t.Primary.WithAlpha(128), xui.None, t.PrimaryForeground.Mix(t.Card, 0.5)
		}
		if t.IsDark() {
			return t.Input.ScaleAlpha(0.15), t.Input.ScaleAlpha(0.5), t.Foreground.Mix(t.Card, 0.5)
		}
		return t.Background.Mix(t.Card, 0.5), t.Border.WithAlpha(128), t.Foreground.Mix(t.Card, 0.5)
	}
	if b.typ == FloatButtonPrimary {
		return xui.Fade(t.Primary, t.Primary.WithAlpha(204), hv), xui.None, t.PrimaryForeground
	}
	return xui.Fade(t.Card, t.Muted, hv), t.Border, t.Foreground
}

// paintShadow 近似 antd 的三层投影: 外扩 4 层逐渐变淡的半透明黑, 整体下移 1px。
// 自绘没有高斯模糊, 层数越多边缘越柔; 四层已经足够且每帧成本可忽略。
//
// 层数与偏移的口径: 外扩最大 4px + 下移 1px = 距元素边界 5px, 正好用满 floatButtonBand
// (再多就被元素客户区裁掉)。早先只有 3 层且顶部外扩 = d-1, 最内层恰好贴边不外溢,
// 顶部只有 2px 层次的柔光、底部有 4px, 视觉上就是"下面多、上面少"; 现在顶部也有
// 3px 渐变, 只保留下移 1px 的落地感。
func (b *FloatButton) paintShadow(p *xui.Painter, rc xc.RECT, radius int32) {
	const layers = 4
	for i := layers; i >= 1; i-- {
		d := int32(i)
		r := xc.RECT{
			Left:   rc.Left - d,
			Top:    rc.Top - d + 1,
			Right:  rc.Right + d,
			Bottom: rc.Bottom + d + 1,
		}
		// 内层深、外层淡: 多层等 alpha 会让外缘出现一圈硬边
		c := xui.RGBA(0, 0, 0, byte(14-2*i))
		if b.shape == FloatButtonCircle {
			p.Draw.SetBrushColor(uint32(c))
			p.Draw.FillEllipse(&r)
			continue
		}
		p.FillRound(&r, c, radius+d)
	}
}

// paintContent 画图标与(方形的)文字。
//
// 排版一律用**未按下**的 rc, 再把按下位移 dyPhys(画布物理像素)单独加给图标与文字:
// 壳体的下移量在 150% DPI 下会被取整成 1 或 2 物理像素, 而图标盒 / 文字排版各自取整
// 的相位不同 —— 若让内容直接按已下移的逻辑矩形排版, 就会出现"图标和文字没跟壳体一起
// 下沉"(同 Button 的 press.go 口径, 见 DESIGN 第八节 88)。
func (b *FloatButton) paintContent(p *xui.Painter, t *xui.Theme, rc xc.RECT, fore xui.Color,
	dyPhys int32, scale float64) {
	if b.icon == "" && b.content == "" {
		return
	}
	// 文字走浮点矩形, 物理位移要换回逻辑量; 图标直接用物理偏移(IconRotatedOffset)。
	dyLog := float32(0)
	if dyPhys != 0 {
		if scale <= 0 {
			scale = 1
		}
		dyLog = float32(dyPhys) / float32(scale)
	}
	isz := b.iconLength()
	cx := (rc.Left + rc.Right) / 2
	cy := (rc.Top + rc.Bottom) / 2
	drawIcon := func(left int32) {
		ir := xc.RECT{Left: left, Top: cy - isz/2, Right: left + isz, Bottom: cy + isz/2}
		// angle=0 时等同于 Icon; 统一走 Offset 版本好让按下位移与 Button 同口径
		p.IconRotatedOffset(b.icon, &ir, fore, 2, b.iconAngle, 0, dyPhys)
	}
	// 圆形只放图标; 方形带文字时按"图标 + 间距 + 文字"整体居中。
	if b.shape == FloatButtonCircle || b.content == "" {
		if b.icon != "" {
			drawIcon(cx - isz/2)
		}
		return
	}
	f := floatButtonFont(t)
	tw := int32(0)
	if b.content != "" {
		tw = xui.TextWidth(b.content, f)
	}
	contentW := int32(0)
	if b.icon != "" {
		contentW += isz
	}
	if b.content != "" {
		if contentW > 0 {
			contentW += floatButtonGap
		}
		contentW += tw
	}
	x := cx - contentW/2
	if b.icon != "" {
		drawIcon(x)
		x += isz
		if b.content != "" {
			x += floatButtonGap
		}
	}
	if b.content != "" {
		if f != 0 {
			p.Draw.SetFont(f)
		}
		dy := textVDy(b.content)
		rcF := xc.RECTF{
			Left:   float32(x),
			Top:    float32(rc.Top) - dy + dyLog,
			Right:  float32(x + tw + 2),
			Bottom: float32(rc.Bottom) - dy + dyLog,
		}
		p.TextF(b.content, &rcF, fore, xcc.TextAlignFlag_Left|xcc.TextAlignFlag_Vcenter)
	}
}

// paintBadge 画右上角徽标(数字或圆点)。位置越过圆形边缘 2px, 仍在元素的投影留白内。
func (b *FloatButton) paintBadge(p *xui.Painter, t *xui.Theme, rc xc.RECT) {
	if b.dot {
		const r = int32(4)
		ccx, ccy := rc.Right-2, rc.Top+2
		p.Draw.SetBrushColor(uint32(t.Destructive))
		p.Draw.FillEllipse(&xc.RECT{Left: ccx - r, Top: ccy - r, Right: ccx + r, Bottom: ccy + r})
		return
	}
	if b.badge <= 0 {
		return
	}
	text := strconv.Itoa(b.badge)
	if b.badge > 99 {
		text = "99+"
	}
	f := xui.FontHandle(xui.FontSpec{Family: t.FontDefault.Family, Size: 10})
	h := int32(16)
	w := xui.TextWidth(text, f) + 10
	if w < h {
		w = h
	}
	r := xc.RECT{Left: rc.Right + 2 - w, Top: rc.Top - 2, Right: rc.Right + 2, Bottom: rc.Top - 2 + h}
	p.FillRound(&r, t.Destructive, h/2)
	if f != 0 {
		p.Draw.SetFont(f)
	}
	p.Text(text, &r, t.DestructiveForeground,
		xcc.TextAlignFlag_Center|xcc.TextAlignFlag_Vcenter|xcc.TextFormatFlag_NoWrap)
}

// onPaint 绘制投影 / 焦点环 / 壳体 / 图标文字 / 徽标。
func (b *FloatButton) onPaint(hEle int, hDraw int, pbHandled *bool) int {
	p := xui.BeginPaint(hEle, hDraw)
	if p == nil {
		return 0
	}
	*pbHandled = true
	t := xui.Current()
	st := xui.StateOf(hEle)

	visual := xc.RECT{
		Left:   p.Rc.Left + floatButtonBand,
		Top:    p.Rc.Top + floatButtonBand,
		Right:  p.Rc.Right - floatButtonBand,
		Bottom: p.Rc.Bottom - floatButtonBand,
	}
	if visual.Right <= visual.Left || visual.Bottom <= visual.Top {
		return 0
	}
	hv := xui.Hover(hEle, (st.Hover || st.Pressed) && !st.Disabled)
	// 按下整体下沉 1px。元素四周有 5px 留白, 不需要像 Button 那样额外加高。
	// 内容按**未按下**的 baseVisual 排版, 再统一加壳体的实际物理位移 contentDy ——
	// 与 Button 同一口径(见 press.go 的 shellPressShift), 否则 150% DPI 下图标/文字
	// 与壳体各自取整的相位不同, 看起来没有一起下沉。
	baseVisual := visual
	contentDy := int32(0)
	if st.Pressed && !st.Disabled {
		visual.Top += pressShift
		visual.Bottom += pressShift
		contentDy = shellPressShift(p, baseVisual, visual)
	}
	radius := (visual.Bottom - visual.Top) / 2
	if b.shape == FloatButtonSquare {
		radius = t.RadiusLg()
	}

	b.paintShadow(p, visual, radius)

	// 键盘焦点环画在按钮外侧 3px(focus-visible:ring-3 ring-ring/50)。
	if st.Focused && !st.Disabled && xui.FocusedByKeyboard() {
		ring := xc.RECT{
			Left:   visual.Left - 3,
			Top:    visual.Top - 3,
			Right:  visual.Right + 3,
			Bottom: visual.Bottom + 3,
		}
		p.FillRound(&ring, t.Ring.WithAlpha(128), radius+3)
	}

	bg, border, fore := b.resolve(t, st, hv)
	p.FillRound(&visual, bg, radius)
	if !border.IsNone() {
		p.StrokeRound(&visual, border, radius, 1)
	}
	b.paintContent(p, t, baseVisual, fore, contentDy, p.Scale)
	b.paintBadge(p, t, visual)
	return 0
}

// ===== 悬浮按钮组 =====

// FloatButtonPlacement 是组内条目的展开方向(相对触发钮)。
type FloatButtonPlacement int

const (
	FloatButtonPlacementTop FloatButtonPlacement = iota // 向上堆叠(默认)
	FloatButtonPlacementRight
	FloatButtonPlacementBottom
	FloatButtonPlacementLeft
)

// FloatButtonTrigger 是组的展开方式, 对应 antd FloatButton.Group 的 trigger。
type FloatButtonTrigger int

const (
	FloatButtonTriggerClick FloatButtonTrigger = iota // 点击触发钮(默认)
	FloatButtonTriggerHover                           // 悬停触发钮展开, 指针离开整组后收起
	FloatButtonTriggerNone                            // 不响应展开交互: 条目一直展开(触发钮仍显示, 当作组里最后一个动作钮)
)

// FloatButtonGroupOption 悬浮按钮组配置项。
type FloatButtonGroupOption func(*FloatButtonGroup)

// WithFloatButtonGroupTrigger 设置展开方式(默认点击)。
func WithFloatButtonGroupTrigger(mode FloatButtonTrigger) FloatButtonGroupOption {
	return func(g *FloatButtonGroup) { g.triggerMode = mode }
}

// WithFloatButtonGroupPlacement 设置展开方向(默认向上)。
func WithFloatButtonGroupPlacement(p FloatButtonPlacement) FloatButtonGroupOption {
	return func(g *FloatButtonGroup) { g.placement = p }
}

// WithFloatButtonGroupShape 设置整组形状(覆盖条目自己的形状)。
func WithFloatButtonGroupShape(s FloatButtonShape) FloatButtonGroupOption {
	return func(g *FloatButtonGroup) { g.shape = s }
}

// WithFloatButtonGroupSize 设置整组的视觉直径/边长(默认 40)。
func WithFloatButtonGroupSize(px int32) FloatButtonGroupOption {
	return func(g *FloatButtonGroup) {
		if px > 0 {
			g.size = px
		}
	}
}

// WithFloatButtonGroupGap 设置组内条目间距(默认 12)。
func WithFloatButtonGroupGap(px int32) FloatButtonGroupOption {
	return func(g *FloatButtonGroup) {
		if px >= 0 {
			g.gap = px
		}
	}
}

// WithFloatButtonGroupTriggerIcon 换掉触发钮的图标(默认 plus, 展开时旋转 45° 变成 ×)。
func WithFloatButtonGroupTriggerIcon(path string) FloatButtonGroupOption {
	return func(g *FloatButtonGroup) {
		if path != "" {
			g.triggerIcon = path
		}
	}
}

// WithFloatButtonGroupType 设置触发钮与条目的类型(默认 FloatButtonDefault)。
func WithFloatButtonGroupType(t FloatButtonType) FloatButtonGroupOption {
	return func(g *FloatButtonGroup) { g.typ = t }
}

// WithFloatButtonGroupOnOpenChange 注册展开/收起回调(只在状态真正变化时触发)。
func WithFloatButtonGroupOnOpenChange(fn func(open bool)) FloatButtonGroupOption {
	return func(g *FloatButtonGroup) { g.changes = append(g.changes, fn) }
}

// FloatButtonGroup 悬浮按钮组(antd FloatButton.Group 的桌面等价物):
// 一个触发钮 + 若干个向指定方向展开的动作钮。
//
// 实现要点:
//   - 触发钮就是普通 FloatButton; 条目是触发钮在**同一父容器**里的兄弟元素,
//     用绝对坐标摆到触发钮旁边, 并声明 Layout_Size_Disable 不参与流式布局;
//   - 展开/收起用 xui.Presence 驱动: 条目从触发钮一侧滑出 + 淡入, 触发钮图标
//     同时旋转 45°(+ → ×), 不额外起定时器;
//   - 收起语义同 antd: 点组内条目只执行动作、**不收起**; 点击模式点触发钮或组外
//     任意位置收起, 悬停模式指针离开整组后收起;
//   - 因为条目是同一窗口内的兄弟元素, 组只浮在**本容器**之上, 不会盖住父容器
//     以外的内容(要跨面板悬浮请把组建在更高一层容器里, 并在该层最后创建)。
//
// 用法:
//
//	g := ui.NewFloatButtonGroup(0, 0, preview.Handle, ui.WithFloatButtonGroupPlacement(ui.FloatButtonPlacementTop))
//	item := g.AddItem(ui.WithFloatButtonIcon(icons.IconMessageCircle),
//		ui.WithFloatButtonTooltip("联系客服", ui.WithTipSide(ui.TipLeft)))
//	item.SetOnClick(func() { ... })
//	g.PinTo(preview.Handle, ui.FloatButtonBottomRight, 16, 16)
type FloatButtonGroup struct {
	trigger *FloatButton
	items   []*FloatButton
	parent  int // 触发钮与条目共同的父级(构造参数; 窗口句柄也算合法父级)

	placement   FloatButtonPlacement
	triggerMode FloatButtonTrigger
	shape       FloatButtonShape
	typ         FloatButtonType
	size        int32
	gap         int32
	triggerIcon string

	changes []func(open bool)
	open    bool
	v       float64
	key     int32

	timer *time.Timer
	gen   int
	dying bool
}

// NewFloatButtonGroup 在 hParent 里创建悬浮按钮组(只创建触发钮, 条目用 AddItem 追加)。
func NewFloatButtonGroup(x, y int32, hParent int, opts ...FloatButtonGroupOption) *FloatButtonGroup {
	g := &FloatButtonGroup{
		shape:       FloatButtonCircle,
		size:        floatButtonDefaultSize,
		gap:         floatButtonGroupGap,
		triggerMode: FloatButtonTriggerClick,
		triggerIcon: icons.IconPlus,
		key:         xui.NextPresenceKey(),
	}
	for _, o := range opts {
		o(g)
	}
	trigger := NewFloatButton(x, y, hParent,
		WithFloatButtonSize(g.size),
		WithFloatButtonShape(g.shape),
		WithFloatButtonType(g.typ),
		WithFloatButtonIcon(g.triggerIcon))
	if trigger == nil {
		return nil
	}
	g.trigger = trigger
	g.parent = hParent
	if g.triggerMode == FloatButtonTriggerNone {
		g.open, g.v = true, 1
	}
	trigger.AddEvent_BnClick(func(hEle int, pbHandled *bool) int {
		if g.triggerMode == FloatButtonTriggerClick {
			g.Toggle()
		}
		return 0
	})
	if g.triggerMode == FloatButtonTriggerClick {
		g.bindOutsideClose()
	}
	if g.triggerMode == FloatButtonTriggerHover {
		trigger.AddEvent_MouseStay(func(hEle int, pbHandled *bool) int {
			g.scheduleOpen()
			return 0
		})
		trigger.AddEvent_MouseMove(func(hEle int, nFlags int, pPt *xc.POINT, pbHandled *bool) int {
			g.scheduleOpen()
			return 0
		})
		trigger.AddEvent_MouseLeave(func(hEle int, hEleStay int, pbHandled *bool) int {
			if g.open {
				g.scheduleClose()
			} else {
				g.cancelTimer()
			}
			return 0
		})
	}
	// 触发钮尺寸变化(布局/换尺寸档)时, 已展开的条目跟着重新贴边。
	trigger.AddEvent_Size(func(hEle int, nFlags xcc.AdjustLayout_, nAdjustNo uint32, pbHandled *bool) int {
		if g.open || g.triggerMode == FloatButtonTriggerNone {
			g.apply(g.v)
		}
		return 0
	})
	trigger.AddEvent_Destroy(func(hEle int, pbHandled *bool) int {
		g.dying = true
		g.cancelTimer()
		g.items = nil
		// 过渡挂在父容器上, 清场也要按同一个宿主清(宿主长命时漏一次就多一份闭包)。
		xui.DropPresence(g.presenceOwner(), g.key)
		return 0
	})
	return g
}

// bindOutsideClose 点击模式: 点组内任意位置不收起, 点组外收起(同 antd 的 document click)。
//
// 挂在宿主窗口的 WindProc 上而不是做全屏遮罩: 遮罩会吞掉那一次点击, 用户还得再点一下
// 才能真正操作到外面的控件; 窗口消息只"旁听", 不拦截, 外部点击照常生效。
func (g *FloatButtonGroup) bindOutsideClose() {
	hwnd := floatButtonHostWindow(g.trigger.Handle)
	if hwnd == 0 {
		return
	}
	w := window.NewByHandle(hwnd)
	if w == nil {
		return
	}
	w.AddEvent_WindProc(func(hWindow int, message uint32, wParam, lParam uintptr, pbHandled *bool) int {
		const wmMouseDown = 0x0201 // WM_LBUTTONDOWN
		if message != wmMouseDown || g.dying || !g.open || g.triggerMode != FloatButtonTriggerClick {
			return 0
		}
		if !g.pointerOver() {
			g.Close()
		}
		return 0
	})
}

// floatButtonHostWindow 沿父链找元素真正所属的 xcgui 窗口(ScrollArea / 弹层容器里时
// XWidget_GetHWINDOW 拿到的可能不是窗口句柄)。
func floatButtonHostWindow(hEle int) int {
	if hEle == 0 {
		return 0
	}
	if hWnd := xc.XWidget_GetHWINDOW(hEle); hWnd > 0 && xc.XC_IsHXCGUI(hWnd, xcc.XC_WINDOW) {
		return hWnd
	}
	for cur, i := hEle, 0; cur != 0 && i < 32; i++ {
		if xc.XC_IsHXCGUI(cur, xcc.XC_WINDOW) {
			return cur
		}
		cur = xc.XWidget_GetParent(cur)
	}
	return 0
}

// Trigger 返回触发钮(需要单独设类型/图标/提示时用)。
func (g *FloatButtonGroup) Trigger() *FloatButton {
	if g == nil {
		return nil
	}
	return g.trigger
}

// AddItem 追加一个动作钮并返回它(可继续 SetOnClick / SetBadge)。
// 条目默认继承组的形状/尺寸/类型; 传 FloatButtonOption 可逐个覆盖。
func (g *FloatButtonGroup) AddItem(opts ...FloatButtonOption) *FloatButton {
	if g == nil || g.trigger == nil {
		return nil
	}
	parent := g.parent
	if parent == 0 {
		parent = xc.XWidget_GetParentEle(g.trigger.Handle)
	}
	base := []FloatButtonOption{
		WithFloatButtonSize(g.size),
		WithFloatButtonShape(g.shape),
		WithFloatButtonType(g.typ),
	}
	it := NewFloatButton(0, 0, parent, append(base, opts...)...)
	if it == nil {
		return nil
	}
	// 条目是绝对定位的兄弟元素, 不参与父级流式布局(否则每次父级重排都会把它
	// 排回行列里, 并且收起态还会占位)。
	it.LayoutItem_SetWidth(xcc.Layout_Size_Disable, 0)
	it.LayoutItem_SetHeight(xcc.Layout_Size_Disable, 0)
	it.Show(false)
	// 点条目只执行动作, 不收起组(同 antd): 收起靠触发钮或点组外。
	it.AddEvent_MouseStay(func(hEle int, pbHandled *bool) int {
		g.cancelTimer()
		return 0
	})
	it.AddEvent_MouseLeave(func(hEle int, hEleStay int, pbHandled *bool) int {
		if g.open && g.triggerMode == FloatButtonTriggerHover {
			g.scheduleClose()
		}
		return 0
	})
	it.AddEvent_Destroy(func(hEle int, pbHandled *bool) int {
		for i, x := range g.items {
			if x == it {
				g.items = append(g.items[:i], g.items[i+1:]...)
				break
			}
		}
		return 0
	})
	g.items = append(g.items, it)
	if g.triggerMode == FloatButtonTriggerNone {
		it.Show(true)
		g.apply(1)
	}
	return it
}

// Items 返回全部动作钮。
func (g *FloatButtonGroup) Items() []*FloatButton {
	if g == nil {
		return nil
	}
	return g.items
}

// PinTo 把触发钮(连同展开方向)钉在父容器的角上, 见 FloatButton.PinTo。
func (g *FloatButtonGroup) PinTo(hParent int, corner FloatButtonCorner, dx, dy int32) *FloatButtonGroup {
	if g == nil || g.trigger == nil {
		return g
	}
	g.trigger.PinTo(hParent, corner, dx, dy)
	host := g.trigger.pinParent
	if host == 0 {
		return g
	}
	// 宿主尺寸变化时, 已展开的条目要跟着触发钮重新贴边。触发钮的 Size 事件只在
	// "尺寸变了"时触发, 贴角只改位置; 而且先贴角再排条目, 所以这里先补一次贴角。
	if xc.XC_IsHXCGUI(host, xcc.XC_WINDOW) {
		if w := window.NewByHandle(host); w != nil {
			w.AddEvent_Size(func(hWindow int, nFlags uint, pPt *xc.SIZE, pbHandled *bool) int {
				g.trigger.placePinned()
				if g.open {
					g.apply(g.v)
				}
				return 0
			})
		}
	} else if ele := widget.NewElementByHandle(host); ele != nil {
		ele.AddEvent_Size(func(hEle int, nFlags xcc.AdjustLayout_, nAdjustNo uint32, pbHandled *bool) int {
			g.trigger.placePinned()
			if g.open {
				g.apply(g.v)
			}
			return 0
		})
	}
	return g
}

// SetDisabled 禁用整组(触发钮与条目都不响应点击, 指针 not-allowed)。
func (g *FloatButtonGroup) SetDisabled(v bool) *FloatButtonGroup {
	if g == nil {
		return g
	}
	if g.trigger != nil {
		g.trigger.SetDisabled(v)
	}
	for _, it := range g.items {
		it.SetDisabled(v)
	}
	if v {
		g.Close()
	}
	return g
}

// Open 展开(空组/禁用/非菜单模式时忽略)。
func (g *FloatButtonGroup) Open() *FloatButtonGroup {
	if g == nil || g.trigger == nil || g.open || g.triggerMode == FloatButtonTriggerNone {
		return g
	}
	if len(g.items) == 0 || g.trigger.Disabled() {
		return g
	}
	g.cancelTimer()
	g.open = true
	for _, it := range g.items {
		it.Show(true)
		xui.SetElementsAlpha(0, it.Handle)
	}
	g.apply(0) // 先落到"贴住触发钮"的起始位置, 首帧不会闪在终点
	g.animate(true)
	g.notify(true)
	return g
}

// Close 收起。
func (g *FloatButtonGroup) Close() *FloatButtonGroup {
	if g == nil || !g.open || g.triggerMode == FloatButtonTriggerNone {
		return g
	}
	g.cancelTimer()
	g.open = false
	g.animate(false)
	g.notify(false)
	return g
}

// Toggle 在展开/收起之间切换。
func (g *FloatButtonGroup) Toggle() *FloatButtonGroup {
	if g == nil {
		return g
	}
	if g.open {
		return g.Close()
	}
	return g.Open()
}

// SetOpen 按参数展开/收起。
func (g *FloatButtonGroup) SetOpen(open bool) *FloatButtonGroup {
	if open {
		return g.Open()
	}
	return g.Close()
}

// IsOpen 报告是否展开。
func (g *FloatButtonGroup) IsOpen() bool { return g != nil && g.open }

// OnOpenChange 注册展开/收起回调。
func (g *FloatButtonGroup) OnOpenChange(fn func(open bool)) *FloatButtonGroup {
	if g != nil && fn != nil {
		g.changes = append(g.changes, fn)
	}
	return g
}

func (g *FloatButtonGroup) notify(open bool) {
	for _, fn := range g.changes {
		fn(open)
	}
}

// animate 驱动展开/收起过渡: 条目滑出/滑回 + 淡入淡出, 触发钮图标同步旋转。
//
// 过渡的宿主是**父容器**而不是触发钮: Presence 每帧只重绘宿主, 条目滑动时腾出的旧
// 位置必须由父级重绘才能擦掉(宿主是触发钮时, 收起后会在原地留下上一条圆弧形的残影)。
func (g *FloatButtonGroup) animate(visible bool) {
	if g == nil || g.trigger == nil {
		return
	}
	xui.Presence(g.presenceOwner(), g.key, visible, xui.PopupDuration, func(v float64) {
		if g.dying {
			return
		}
		g.apply(v)
	}, func(float64) {
		if g.dying || visible {
			return
		}
		for _, it := range g.items {
			it.Show(false)
		}
		// 隐藏是最后一步, 父级还要再刷一次, 否则最后停下的那条会留下残影。
		g.repaintHost()
	})
}

// presenceOwner 返回过渡的宿主: 优先父容器(条目与它同父, 重绘能擦掉旧位置),
// 拿不到父级时退回触发钮。
func (g *FloatButtonGroup) presenceOwner() int {
	if g == nil {
		return 0
	}
	if g.parent != 0 {
		return g.parent
	}
	if g.trigger != nil {
		return g.trigger.Handle
	}
	return 0
}

// repaintHost 重绘父容器(窗口或普通 Element), 用于擦掉条目腾出的旧像素。
func (g *FloatButtonGroup) repaintHost() {
	h := g.presenceOwner()
	if h == 0 {
		return
	}
	if xc.XC_IsHXCGUI(h, xcc.XC_WINDOW) {
		if w := window.NewByHandle(h); w != nil {
			w.Redraw(false)
		}
		return
	}
	if ele := widget.NewElementByHandle(h); ele != nil {
		ele.Redraw(false)
	}
}

// apply 按进度 v(0=贴住触发钮且全透明, 1=到位)摆放并淡入条目, 同时旋转触发钮图标。
func (g *FloatButtonGroup) apply(v float64) {
	if g == nil || g.trigger == nil {
		return
	}
	g.v = v
	g.trigger.SetIconAngle(v * math.Pi / 4)
	rects := g.itemRects()
	off := int32(float64(floatButtonSlide)*(1-v) + 0.5)
	var dx, dy int32
	switch g.placement {
	case FloatButtonPlacementTop:
		dy = off
	case FloatButtonPlacementBottom:
		dy = -off
	case FloatButtonPlacementLeft:
		dx = off
	case FloatButtonPlacementRight:
		dx = -off
	}
	for i, it := range g.items {
		if i >= len(rects) {
			break
		}
		r := rects[i]
		it.SetRectEx(r.x+dx, r.y+dy, r.w, r.h, false, xcc.AdjustLayout_No)
		xui.SetElementsAlpha(v, it.Handle)
		// Presence 每帧只重绘宿主(触发钮), 条目是兄弟元素, 改完矩形/alpha 要自己重绘;
		// 少了这一句, 末帧位移四舍五入后矩形不变, 条目会停在中间透明度。
		it.Redraw(false)
	}
}

// itemRects 按触发钮当前矩形算出各条目的**终点**矩形(父容器坐标)。
func (g *FloatButtonGroup) itemRects() []floatButtonRect {
	if g == nil || g.trigger == nil {
		return nil
	}
	tr, ok := floatButtonParentRect(g.trigger.Handle)
	if !ok {
		return nil
	}
	sizes := make([]floatButtonRect, 0, len(g.items))
	for _, it := range g.items {
		sizes = append(sizes, floatButtonRect{w: it.GetWidth(), h: it.GetHeight()})
	}
	return floatButtonPlacementRects(tr, sizes, g.placement, g.gap)
}

// floatButtonRect 是父容器坐标下的矩形(逻辑像素)。
type floatButtonRect struct {
	x, y, w, h int32
}

// floatButtonParentRect 返回元素相对父级客户区的矩形。
// 父级是窗口时, 元素坐标本身就是窗口客户区坐标, 不用再减。
func floatButtonParentRect(hEle int) (floatButtonRect, bool) {
	var er xc.RECT
	xc.XEle_GetWndClientRect(hEle, &er)
	parent := xc.XWidget_GetParentEle(hEle)
	if parent == 0 {
		if xc.XWidget_GetHWINDOW(hEle) == 0 {
			return floatButtonRect{}, false
		}
		return floatButtonRect{x: er.Left, y: er.Top, w: er.Right - er.Left, h: er.Bottom - er.Top}, true
	}
	var pr xc.RECT
	xc.XEle_GetWndClientRect(parent, &pr)
	return floatButtonRect{
		x: er.Left - pr.Left,
		y: er.Top - pr.Top,
		w: er.Right - er.Left,
		h: er.Bottom - er.Top,
	}, true
}

// floatButtonPlacementRects 按展开方向计算条目终点: 上下方向与触发钮右对齐、
// 左右方向与触发钮底对齐(与 antd 的固定角布局一致, 组永远朝远离角落的方向长)。
func floatButtonPlacementRects(tr floatButtonRect, items []floatButtonRect, placement FloatButtonPlacement, gap int32) []floatButtonRect {
	out := make([]floatButtonRect, len(items))
	for i, it := range items {
		r := floatButtonRect{w: it.w, h: it.h}
		switch placement {
		case FloatButtonPlacementTop:
			r.x = tr.x + tr.w - it.w
			r.y = tr.y - gap - it.h - int32(i)*(it.h+gap)
		case FloatButtonPlacementBottom:
			r.x = tr.x + tr.w - it.w
			r.y = tr.y + tr.h + gap + int32(i)*(it.h+gap)
		case FloatButtonPlacementLeft:
			r.x = tr.x - gap - it.w - int32(i)*(it.w+gap)
			r.y = tr.y + tr.h - it.h
		case FloatButtonPlacementRight:
			r.x = tr.x + tr.w + gap + int32(i)*(it.w+gap)
			r.y = tr.y + tr.h - it.h
		}
		out[i] = r
	}
	return out
}

// scheduleOpen 悬停模式下延迟展开。
func (g *FloatButtonGroup) scheduleOpen() {
	if g == nil || g.dying || g.triggerMode != FloatButtonTriggerHover {
		return
	}
	if g.open || g.timer != nil || g.trigger == nil || g.trigger.Disabled() {
		return
	}
	gen := g.gen
	g.timer = app.AfterFunc(floatButtonGroupOpenDelay, func() {
		if gen != g.gen {
			return
		}
		g.timer = nil
		if g.dying {
			return
		}
		g.Open()
	})
}

// scheduleClose 悬停模式下延迟收起。
func (g *FloatButtonGroup) scheduleClose() {
	if g == nil || g.dying || !g.open {
		return
	}
	g.cancelTimer()
	gen := g.gen
	g.timer = app.AfterFunc(floatButtonGroupCloseDelay, func() {
		if gen != g.gen {
			return
		}
		g.timer = nil
		if g.dying {
			return
		}
		g.closeIfOutside()
	})
}

// closeIfOutside 指针仍停在触发钮或任一条目上时继续等, 真正离开才收起。
// 鼠标从触发钮移向条目、或从条目移到另一个条目时不会再有 MouseLeave 到达,
// 所以判定看的是"整组并集", 不是单个元素的离开事件。
func (g *FloatButtonGroup) closeIfOutside() {
	if g == nil || !g.open || g.pointerOver() {
		return
	}
	g.Close()
}

// pointerOver 报告物理光标是否落在触发钮或任一条目上。
func (g *FloatButtonGroup) pointerOver() bool {
	var pt wapi.POINT
	if !wapi.GetCursorPos(&pt) {
		return false
	}
	if g.trigger != nil && floatButtonPointIn(g.trigger.Handle, pt) {
		return true
	}
	for _, it := range g.items {
		if xc.XWidget_IsShow(it.Handle) && floatButtonPointIn(it.Handle, pt) {
			return true
		}
	}
	return false
}

func (g *FloatButtonGroup) cancelTimer() {
	if g == nil {
		return
	}
	g.gen++
	if g.timer != nil {
		g.timer.Stop()
		g.timer = nil
	}
}

// floatButtonPointIn 报告物理屏幕坐标是否落在元素矩形内(逻辑矩形按窗口 DPI 换算)。
func floatButtonPointIn(hEle int, pt wapi.POINT) bool {
	hWnd := xc.XWidget_GetHWINDOW(hEle)
	if hWnd <= 0 {
		return false
	}
	var rc, wr xc.RECT
	xc.XEle_GetWndClientRect(hEle, &rc)
	xc.XWnd_GetRect(hWnd, &wr)
	dpi := xc.XWnd_GetDPI(hWnd)
	if dpi <= 0 {
		dpi = 96
	}
	sc := float64(dpi) / 96
	l := int32(float64(wr.Left+rc.Left)*sc + 0.5)
	tp := int32(float64(wr.Top+rc.Top)*sc + 0.5)
	r := int32(float64(wr.Left+rc.Right)*sc + 0.5)
	b := int32(float64(wr.Top+rc.Bottom)*sc + 0.5)
	return int64(pt.X) >= int64(l) && int64(pt.X) < int64(r) &&
		int64(pt.Y) >= int64(tp) && int64(pt.Y) < int64(b)
}
