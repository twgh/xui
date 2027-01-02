package ui

import (
	"github.com/twgh/xcgui/widget"
	"github.com/twgh/xcgui/xc"
	"github.com/twgh/xcgui/xcc"
	"github.com/twgh/xui"
)

// Ribbon 的几何常量(逻辑像素), 对应 Ant Design Badge.Ribbon:
// 距内容顶边 8、高 22(行高)、左右内距 8; 外端伸出内容边 8px 并在下方接一个
// 8×6(8 宽按 0.75 缩放)的加深折角。包裹层在伸出侧留 8px 绘制带。
const (
	ribbonH      int32 = 22
	ribbonTop    int32 = 8
	ribbonBand   int32 = 8
	ribbonPadX   int32 = 8
	ribbonCorner int32 = 6 // 折角高度: 8 * 0.75
)

// RibbonPlacement 缎带位置, 对应 Ant Design Badge.Ribbon 的 placement。
type RibbonPlacement int

const (
	RibbonPlacementEnd   RibbonPlacement = iota // 右上角(默认, end)
	RibbonPlacementStart                        // 左上角(start)
)

// RibbonOption Ribbon 配置项。
type RibbonOption func(*Ribbon)

// WithRibbonPlacement 设置缎带位置(默认右上角 RibbonPlacementEnd)。
func WithRibbonPlacement(p RibbonPlacement) RibbonOption {
	return func(r *Ribbon) { r.placement = p }
}

// WithRibbonColor 自定义缎带颜色(默认主题主色; 文字色按底色亮度自动挑对比色)。
func WithRibbonColor(c xui.Color) RibbonOption {
	return func(r *Ribbon) { r.color, r.colorFunc = c, nil }
}

// WithRibbonColorFunc 用主题函数给缎带上色(切主题实时重算)。
func WithRibbonColorFunc(fn func(*xui.Theme) xui.Color) RibbonOption {
	return func(r *Ribbon) { r.colorFunc, r.color = fn, xui.None }
}

// Ribbon 缎带(借鉴 Ant Design Badge.Ribbon): 包住一张卡片/面板, 在其右上角或
// 左上角画一条带折角的缎带。
//
// 载体与 Indicator 相同: LayoutEle + Paint_End(子元素之后绘制), Auto 宽高 =
// 内容 + 伸出侧 8px 绘制带(子元素建在 Content().Handle 里)。缎带画在内容顶边下方
// 8px, 不走内容布局 —— 典型用法是包一张 Card:
//
//	rb := ui.NewRibbon(0, 0, 0, 0, "Hippies", parent.Handle)
//	card := ui.NewCard(0, 0, 0, 0, rb.Content().Handle)
type Ribbon struct {
	*widget.LayoutEle

	text      string
	placement RibbonPlacement
	color     xui.Color
	colorFunc func(*xui.Theme) xui.Color
	padL      int32
	padR      int32
}

// NewRibbon 创建缎带包裹层。text 为缎带文字(空串不绘制); 子元素通过 Content() 创建。
// 宽高按内容自撑(Auto), 放进流式布局时无需声明尺寸; 宽度铺满时子元素比列宽少 8px
// (伸出侧的绘制带), 见类型注释。
func NewRibbon(x, y, cx, cy int32, text string, hParent int, opts ...RibbonOption) *Ribbon {
	r := &Ribbon{text: text}
	for _, o := range opts {
		o(r)
	}
	ele := widget.NewLayoutEle(x, y, cx, cy, hParent)
	if ele == nil {
		return nil
	}
	r.LayoutEle = ele
	ele.EnableLayout(true)
	ele.EnableBkTransparent(true)
	ele.EnableDrawBorder(false)
	ele.EnableHorizon(false)
	ele.EnableAutoWrap(false)
	ele.EnableFocus(false)
	ele.EnableSwitchFocus(false)
	ele.EnableDrawFocus(false)
	ele.LayoutItem_SetWidth(xcc.Layout_Size_Auto, 0)
	ele.LayoutItem_SetHeight(xcc.Layout_Size_Auto, 0)
	ele.EnableEvent_XE_PAINT_END()
	ele.AddEvent_Paint_End(r.onPaint)
	r.applyBand()
	xui.AttachWindow(ele.Handle)
	return r
}

// Content 返回承载被包裹内容的布局容器(把卡片等子元素建在它的 Handle 里)。
func (r *Ribbon) Content() *widget.LayoutEle {
	if r == nil {
		return nil
	}
	return r.LayoutEle
}

// SetText 更新缎带文字(空串不绘制)。
func (r *Ribbon) SetText(s string) *Ribbon {
	if r == nil || r.text == s {
		return r
	}
	r.text = s
	r.Redraw(false)
	return r
}

// Text 返回缎带文字。
func (r *Ribbon) Text() string {
	if r == nil {
		return ""
	}
	return r.text
}

// SetPlacement 切换缎带位置(重算伸出侧绘制带并重排)。
func (r *Ribbon) SetPlacement(p RibbonPlacement) *Ribbon {
	if r == nil || r.placement == p {
		return r
	}
	var old xc.RECT
	xc.XEle_GetWndClientRect(r.Handle, &old)
	r.placement = p
	r.applyBand()
	reflowAfterResize(r.Handle, old)
	r.Redraw(false)
	return r
}

// Placement 返回缎带位置。
func (r *Ribbon) Placement() RibbonPlacement {
	if r == nil {
		return RibbonPlacementEnd
	}
	return r.placement
}

// SetColor 自定义缎带颜色(传 xui.None 恢复主题主色; 会清掉 SetColorFunc)。
func (r *Ribbon) SetColor(c xui.Color) *Ribbon {
	if r == nil {
		return r
	}
	r.color, r.colorFunc = c, nil
	r.Redraw(false)
	return r
}

// SetColorFunc 用主题函数给缎带上色(传 nil 恢复主题主色)。
func (r *Ribbon) SetColorFunc(fn func(*xui.Theme) xui.Color) *Ribbon {
	if r == nil {
		return r
	}
	r.colorFunc, r.color = fn, xui.None
	r.Redraw(false)
	return r
}

// Color 返回显式设置的缎带颜色(未设置或走主题函数时返回 xui.None)。
func (r *Ribbon) Color() xui.Color {
	if r == nil {
		return xui.None
	}
	return r.color
}

// applyBand 按位置把伸出侧绘制带写到 padding 上。
// 左上角(start)时给包裹项加 -8 左边距, 抵消 padding-left 让内容仍贴布局槽左边,
// 同时包裹层向左多出 8px 画缎带伸出段(需父容器左侧有至少 8px 留白, 否则会被裁掉)。
func (r *Ribbon) applyBand() {
	if r == nil || r.Handle == 0 {
		return
	}
	l, rr := int32(0), ribbonBand
	if r.placement == RibbonPlacementStart {
		l, rr = ribbonBand, 0
		r.LayoutItem_SetMargin(-ribbonBand, 0, 0, 0)
	} else {
		r.LayoutItem_SetMargin(0, 0, 0, 0)
	}
	if l != r.padL || rr != r.padR {
		r.padL, r.padR = l, rr
		r.SetPadding(l, 0, rr, 0)
	}
}

// onPaint(Paint_End) 画缎带本体与底部折角, 并绘文字。
func (r *Ribbon) onPaint(hEle int, hDraw int, pbHandled *bool) int {
	p := xui.BeginPaint(hEle, hDraw)
	if p == nil {
		return 0
	}
	*pbHandled = true
	if r.text == "" {
		return 0
	}
	t := xui.Current()
	bg, fg := t.Primary, t.PrimaryForeground
	if r.colorFunc != nil {
		if c := r.colorFunc(t); !c.IsNone() {
			bg, fg = c, indicatorContrastText(c)
		}
	} else if !r.color.IsNone() {
		bg, fg = r.color, indicatorContrastText(r.color)
	}

	content := xc.RECT{
		Left:   p.Rc.Left + r.padL,
		Top:    p.Rc.Top,
		Right:  p.Rc.Right - r.padR,
		Bottom: p.Rc.Bottom,
	}
	font := indicatorFont(t)
	tw := xui.TextWidth(r.text, font)
	w := tw + 2*ribbonPadX
	top := content.Top + ribbonTop
	var rc xc.RECT
	if r.placement == RibbonPlacementStart {
		rc = xc.RECT{Left: content.Left - ribbonBand, Top: top, Right: content.Left - ribbonBand + w, Bottom: top + ribbonH}
	} else {
		rc = xc.RECT{Left: content.Right + ribbonBand - w, Top: top, Right: content.Right + ribbonBand, Bottom: top + ribbonH}
	}

	// 缎带本体: 折角侧的外下角收直角(antd 的 border-end-start/end-radius: 0)
	rad := t.RadiusSm()
	if rad > ribbonH/2 {
		rad = ribbonH / 2
	}
	if rad < 0 {
		rad = 0
	}
	corners := xui.UniformCorners(rad)
	if r.placement == RibbonPlacementStart {
		corners.BottomLeft = 0
	} else {
		corners.BottomRight = 0
	}
	p.FillRoundCorners(&rc, bg, corners)

	// 折角: 缎带伸出段下方 8×6 的三角(按底色加深 25%, 对应 brightness(75%))
	fold := bg.Darken(0.25)
	y := rc.Bottom
	var pts []xc.POINTF
	if r.placement == RibbonPlacementStart {
		x := rc.Left
		pts = []xc.POINTF{
			{X: float32(x), Y: float32(y)},
			{X: float32(x + ribbonBand), Y: float32(y)},
			{X: float32(x + ribbonBand), Y: float32(y + ribbonCorner)},
		}
	} else {
		x := rc.Right - ribbonBand
		pts = []xc.POINTF{
			{X: float32(x), Y: float32(y)},
			{X: float32(x + ribbonBand), Y: float32(y)},
			{X: float32(x), Y: float32(y + ribbonCorner)},
		}
	}
	p.Draw.SetBrushColor(uint32(fold))
	p.Draw.FillPolygonF(pts)

	indicatorDrawText(p, r.text, rc, fg, font,
		xcc.TextAlignFlag_Center|xcc.TextAlignFlag_Vcenter|xcc.TextFormatFlag_NoWrap)
	return 0
}
