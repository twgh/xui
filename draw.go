package xui

import (
	"math"

	"github.com/twgh/xcgui/drawx"
	"github.com/twgh/xcgui/wapi/d2d"
	"github.com/twgh/xcgui/xc"
	"github.com/twgh/xcgui/xcc"
)

// Painter 封装绘制回调中的常用操作: 圆角壳、焦点环、边框、状态取色。
// 组件的 onPaint 一般以 BeginPaint 开头, 以它返回的 Painter 操作。
//
// 重要: 绘制坐标系是逻辑像素(DPI=96 基准)。XEle_GetClientRect 返回的
// 是未缩放的逻辑矩形, 框架在渲染时统一做逻辑→物理变换, 因此这里
// 不要对尺寸做任何 DPI 预缩放(实测 DPI=144 时缩放会导致双重放大,
// 指示器撑满元素客户区而被上下裁剪)。
type Painter struct {
	Draw  *drawx.Draw
	hEle  int
	Rc    xc.RECT // 元素客户区(逻辑坐标)
	Scale float64 // 物理/逻辑像素比(高 DPI 下 >1)
}

// 关于"自绘文字字号要不要按 DPI 反除": 曾经怀疑绘制路径会二次乘 DPI 而做过
// 字号反除, 实测反证——反除后文字明显偏小, 所以绘制路径的字号就是逻辑像素,
// 保持 b.Spec().font 原样传入即可。真正要小心的是量测口径:
// app.GetTextShowRect 在 144 DPI 下返回值约为实际绘制宽度的一半(见 dialog.go 页脚量宽)。
//
// 另外句柄有多种: XWidget_GetHWND 取到的是 Win32 HWND, 而 XWnd_* 系列要的是
// xcgui 窗口句柄(hWindow), 中间必须过 XC_hWindowFromHWnd; 把 HWND 直接喂给
// XWnd_GetDPI 会弹"输入句柄可能无效"错误框, 且窗口句柄也不能喂给 XWidget_GetHWND。

// BeginPaint 从元素绘制回调的 hDraw 构造 Painter, 并启用抗锯齿。
func BeginPaint(hEle, hDraw int) *Painter {
	d := drawx.NewByHandle(hDraw)
	if d == nil {
		return nil
	}
	d.EnableSmoothingMode(true)
	var rc xc.RECT
	xc.XEle_GetClientRect(hEle, &rc)
	return &Painter{Draw: d, hEle: hEle, Rc: rc, Scale: dpiScale(xc.XWidget_GetHWINDOW(hEle))}
}

// BeginPaintWindow 从窗口绘制回调的 hDraw 构造 Painter(填窗口客户区)。
func BeginPaintWindow(hWindow, hDraw int) *Painter {
	d := drawx.NewByHandle(hDraw)
	if d == nil {
		return nil
	}
	d.EnableSmoothingMode(true)
	var rc xc.RECT
	xc.XWnd_GetClientRect(hWindow, &rc)
	return &Painter{Draw: d, hEle: hWindow, Rc: rc, Scale: dpiScale(hWindow)}
}

// dpiScale 窗口的物理/逻辑像素比(DPI/96); 取不到窗口或 DPI 时按 1。
// 自绘里做"对齐整设备像素"的细线/发丝线时必须用它 —— 逻辑坐标乘它才是物理像素。
func dpiScale(hWindow int) float64 {
	if hWindow <= 0 {
		return 1
	}
	if dpi := xc.XWnd_GetDPI(hWindow); dpi > 0 {
		return float64(dpi) / 96
	}
	return 1
}

// W, H 返回客户区宽高(逻辑像素)。
func (p *Painter) W() int32 { return p.Rc.Right - p.Rc.Left }

// H 是客户区高度。
func (p *Painter) H() int32 { return p.Rc.Bottom - p.Rc.Top }

// FillRound 填充圆角矩形。
func (p *Painter) FillRound(rc *xc.RECT, color Color, radius int32) {
	if color.IsNone() {
		return
	}
	p.Draw.SetBrushColor(uint32(color))
	p.Draw.FillRoundRect(rc, radius, radius)
}

// StrokeRound 绘制圆角矩形边框。注意线宽沿路径居中, 外扩约 lineWidth/2,
// 贴边的描边会被元素边界裁掉, 需要完整可见时请内缩。
func (p *Painter) StrokeRound(rc *xc.RECT, color Color, radius int32, lineWidth int32) {
	if color.IsNone() {
		return
	}
	p.Draw.SetLineWidth(lineWidth)
	p.Draw.SetBrushColor(uint32(color))
	p.Draw.DrawRoundRect(rc, radius, radius)
}

// Corners 是四角独立的圆角半径(逻辑像素), 用于按钮组这类"外角圆、内角方"的壳。
type Corners struct {
	TopLeft     int32
	TopRight    int32
	BottomRight int32
	BottomLeft  int32
}

// UniformCorners 返回四角相同的圆角。
func UniformCorners(radius int32) Corners {
	return Corners{radius, radius, radius, radius}
}

// Inset 把四角半径同时收缩 d(不小于 0), 供焦点环内芯与描边内缩使用。
func (c Corners) Inset(d int32) Corners {
	f := func(r int32) int32 {
		if r -= d; r < 0 {
			return 0
		}
		return r
	}
	return Corners{f(c.TopLeft), f(c.TopRight), f(c.BottomRight), f(c.BottomLeft)}
}

// FillRoundCorners 填充四角半径可不同的圆角矩形。
func (p *Painter) FillRoundCorners(rc *xc.RECT, color Color, c Corners) {
	if color.IsNone() {
		return
	}
	p.Draw.SetBrushColor(uint32(color))
	p.Draw.FillRoundRectEx(rc, c.TopLeft, c.TopRight, c.BottomRight, c.BottomLeft)
}

// StrokeRoundCorners 绘制四角半径可不同的圆角矩形边框(裁剪/线宽语义同 StrokeRound)。
func (p *Painter) StrokeRoundCorners(rc *xc.RECT, color Color, c Corners, lineWidth int32) {
	if color.IsNone() {
		return
	}
	p.Draw.SetLineWidth(lineWidth)
	p.Draw.SetBrushColor(uint32(color))
	p.Draw.DrawRoundRectEx(rc, c.TopLeft, c.TopRight, c.BottomRight, c.BottomLeft)
}

// FocusFrame 绘制 shadcn v4 风格的聚焦态(focus-visible:ring-3 ring-ring/50):
// 先把元素边缘 [0,3] 区域填 50% 透明焦点色, 调用方随后把正常填充画在
// 内缩 3px 的矩形上——焦点环完全替代边框。
//
// 为什么不用"边框 + 描边环"两层: 元素绘制被裁剪在自身客户区内, 外扩式
// 圆环不可见; 而内侧描边环与边框叠放会在对边产生不均匀的视觉宽度
// (环与边框重合的一侧显窄), 半透明环下还会透出边框黑线。
// 填充式单层结构没有描边居中/裁剪问题, 四边宽度天然一致。
func (p *Painter) FocusFrame(ring Color, fill Color, radius int32) {
	p.RingFrame(ring.WithAlpha(128), fill, radius) // ring-ring/50
}

// RingFrame 与 FocusFrame 同构, 但环带色**按传入值原样**使用(不再统一乘 50%)。
// shadcn 的 aria-invalid 环改成 destructive/20(暗色 /40), 与 focus-visible 的
// ring-ring/50 不是同一个透明度, 所以需要一个能自定义环带色的入口。
func (p *Painter) RingFrame(ring Color, fill Color, radius int32) {
	p.RingFrameCorners(ring, fill, UniformCorners(radius))
}

// FocusFrameCorners 是四角独立的 FocusFrame(按钮组的外角圆/内角方)。
func (p *Painter) FocusFrameCorners(ring Color, fill Color, c Corners) {
	p.RingFrameCorners(ring.WithAlpha(128), fill, c)
}

// RingFrameCorners 是四角独立的 RingFrame。
//
// 环带只涂元素边缘 [0,3] 的 3px 带, 内芯(inset 3)用 fill 填充。两件事必须按这个顺序:
//  1. 内芯可能是**半透明**的(暗色 InputGroup 的 bg-input/30、禁用底色等), 必须让内芯
//     下面只透出页面/卡片, 不能先整块铺环色再把内芯盖上去 —— 那样环色会从半透明内芯里
//     透满整个内部, 暗色校验失败的 InputGroup 会整块发红(见第八节 232);
//  2. 环带用 D2D 路径几何(外圆角矩形 + 反向内圆角矩形, WINDING 挖洞)一次填充, 直边与
//     圆角都精确落在 [0,3]; 不用描边: 描边居中会在圆角处向外鼓出, 贴边的一半在直边被
//     裁掉而在圆角处可见, 外轮廓会变成"方角鼓包";
//  3. 环带内边界必须按 **物理像素取整** 对齐 XDraw 画的内芯 / 内边框(150% DPI 下
//     inset 3 逻辑 = 4.5 物理, XDraw 取整到 5px; D2D 若仍停在 4.5px, 环与边框之间就
//     会露出一条 0.5px 的暗缝, 实测可见, 见第八节 232)。
func (p *Painter) RingFrameCorners(ring Color, fill Color, c Corners) {
	if ring.IsNone() {
		return
	}
	const inset = int32(3)
	inner := xc.RECT{
		Left:   p.Rc.Left + inset,
		Top:    p.Rc.Top + inset,
		Right:  p.Rc.Right - inset,
		Bottom: p.Rc.Bottom - inset,
	}
	if inner.Right-inner.Left < 4 || inner.Bottom-inner.Top < 4 {
		p.FillRoundCorners(&p.Rc, ring, c)
		return
	}
	if !fill.IsNone() {
		p.FillRoundCorners(&inner, fill, c.Inset(inset))
	}
	if p.fillRingSmooth(&p.Rc, c, inset, ring) {
		return
	}
	// 非 D2D 回落: 覆盖式铺底, 只有内芯不透明时才正确(应用固定 D2D, 正常不会走到这里)。
	p.FillRoundCorners(&p.Rc, ring, c)
	if !fill.IsNone() {
		p.FillRoundCorners(&inner, fill, c.Inset(inset))
	}
}

// fillRingSmooth 用 D2D 几何填充圆角矩形环带 [0,inset]: 外轮廓顺时针、内轮廓逆时针,
// WINDING 填充模式下内轮廓被挖成洞。返回 false 表示当前环境不可用(调用方回落)。
func (p *Painter) fillRingSmooth(rc *xc.RECT, c Corners, inset int32, col Color) bool {
	if p == nil || p.Draw == nil || p.Draw.Handle <= 0 || rc == nil {
		return false
	}
	rt := d2d.NewRenderTargetByHandle(xc.XDraw_GetD2dRenderTarget(p.Draw.Handle))
	factory := d2d.NewFactoryByHandle(xc.XC_GetD2dFactory())
	if rt == nil || factory == nil {
		return false
	}
	w0 := float64(p.Rc.Right - p.Rc.Left)
	h0 := float64(p.Rc.Bottom - p.Rc.Top)
	if w0 <= 0 || h0 <= 0 {
		return false
	}
	canvas := p.Rc
	xc.XDraw_ConvRect(p.Draw.Handle, &canvas)
	sx := float64(canvas.Right-canvas.Left) / w0
	sy := float64(canvas.Bottom-canvas.Top) / h0
	if sx <= 0 || sy <= 0 {
		return false
	}
	// 内边界对齐 XDraw 的物理像素取整: 150% 下 3 逻辑 = 4.5 物理, 内芯/边框从第 5 个
	// 物理像素起画, 环带也必须铺满这 5px(否则 4.5~5 之间漏出底色成一条暗缝)。
	insetX := float32(math.Round(float64(inset)*sx) / sx)
	insetY := float32(math.Round(float64(inset)*sy) / sy)
	l, t := float32(rc.Left), float32(rc.Top)
	r, b := float32(rc.Right), float32(rc.Bottom)
	outer := roundRectPolyF(l, t, r, b, c, false)
	inner := roundRectPolyF(l+insetX, t+insetY, r-insetX, b-insetY, c.Inset(inset), true)
	if len(outer) < 6 || len(inner) < 6 {
		return false
	}
	prev, err := rt.GetTransform()
	if err != nil {
		return false
	}
	tm := d2d.D2D1_MATRIX_3X2_F{
		M11: float32(sx),
		M22: float32(sy),
		DX:  float32(float64(canvas.Left) - float64(p.Rc.Left)*sx),
		DY:  float32(float64(canvas.Top) - float64(p.Rc.Top)*sy),
	}
	rt.SetTransform(&tm)
	defer rt.SetTransform(&prev)

	g, err := factory.NewGeometryFigures([]d2d.GeometryFigure{
		{Points: outer, Closed: true},
		{Points: inner, Closed: true},
	})
	if err != nil || g == nil {
		return false
	}
	defer g.Release()
	r_, gg, bl, a := col.RGBA()
	if p.hEle > 0 && xc.XObj_GetType(p.hEle) != xcc.XC_WINDOW {
		if ea := xc.XEle_GetAlpha(p.hEle); ea != 255 {
			a = byte(uint32(a) * uint32(ea) / 255)
		}
	}
	return rt.FillGeometryColor(g.Base(), d2d.NewColorF(r_, gg, bl, a)) == nil
}

// roundRectPolyF 把圆角矩形(浮点边界)采样成闭合折线(扁平 x,y 点对); ccw=true 时点序
// 反向 —— 逆时针形状用作环带的内轮廓(与外轮廓方向相反 → WINDING 挖洞)。
func roundRectPolyF(l, t, r, b float32, c Corners, ccw bool) []float32 {
	w := r - l
	h := b - t
	if w <= 0 || h <= 0 {
		return nil
	}
	maxR := w
	if h < maxR {
		maxR = h
	}
	maxR /= 2
	clamp := func(rad int32) float32 {
		f := float32(rad)
		if f < 0 {
			f = 0
		}
		if f > maxR {
			f = maxR
		}
		return f
	}
	tl, tr := clamp(c.TopLeft), clamp(c.TopRight)
	br, bl := clamp(c.BottomRight), clamp(c.BottomLeft)

	pts := make([]float32, 0, 72)
	add := func(x, y float32) {
		if n := len(pts); n >= 2 && pts[n-2] == x && pts[n-1] == y {
			return
		}
		pts = append(pts, x, y)
	}
	arc := func(cx, cy, rad, from, to float32) {
		if rad <= 0 {
			add(cx, cy)
			return
		}
		steps := int(math.Ceil(float64(rad) * math.Abs(float64(to-from)) * 0.5))
		if steps < 2 {
			steps = 2
		}
		for i := 0; i <= steps; i++ {
			a := from + (to-from)*float32(i)/float32(steps)
			add(cx+rad*float32(math.Cos(float64(a))), cy+rad*float32(math.Sin(float64(a))))
		}
	}
	// 顺时针: 左上弧(左→上) → 右上弧(上→右) → 右下弧(右→下) → 左下弧(下→左)
	arc(l+tl, t+tl, tl, float32(math.Pi), float32(1.5*math.Pi))
	arc(r-tr, t+tr, tr, float32(1.5*math.Pi), float32(2*math.Pi))
	arc(r-br, b-br, br, 0, float32(0.5*math.Pi))
	arc(l+bl, b-bl, bl, float32(0.5*math.Pi), float32(math.Pi))
	if ccw {
		for i, j := 0, len(pts)-2; i < j; i, j = i+2, j-2 {
			pts[i], pts[j] = pts[j], pts[i]
			pts[i+1], pts[j+1] = pts[j+1], pts[i+1]
		}
	}
	return pts
}

// Line 绘制一条线段。
func (p *Painter) Line(x1, y1, x2, y2 int32, color Color, lineWidth int32) {
	if color.IsNone() {
		return
	}
	p.Draw.SetLineWidth(lineWidth)
	p.Draw.SetBrushColor(uint32(color))
	p.Draw.DrawLine(x1, y1, x2, y2)
}

// Text 在指定矩形绘制文字, align 为 xcc.TextAlignFlag_* 组合。
// 颜色为 None 时跳过。
func (p *Painter) Text(str string, rc *xc.RECT, color Color, align xcc.TextFormatFlag_) {
	if color.IsNone() || str == "" {
		return
	}
	p.Draw.SetBrushColor(uint32(color))
	p.Draw.SetTextAlign(align)
	p.Draw.DrawText(str, rc)
}

// TextCenter 在元素中央绘制文字。
func (p *Painter) TextCenter(str string, color Color) {
	p.Text(str, &p.Rc, color, xcc.TextAlignFlag_Center|xcc.TextAlignFlag_Vcenter)
}

// TextF 是 Text 的浮点矩形版本, 用于高 DPI 下需要亚逻辑像素位移的场合
// (例如按钮按压时让文字与图标对齐到同一个物理像素, 见 DESIGN 第八节 88)。
func (p *Painter) TextF(str string, rc *xc.RECTF, color Color, align xcc.TextFormatFlag_) {
	if color.IsNone() || str == "" {
		return
	}
	p.Draw.SetBrushColor(uint32(color))
	p.Draw.SetTextAlign(align)
	p.Draw.DrawTextF(str, rc)
}

// State 是组件绘制的统一状态输入。
type State struct {
	Disabled bool
	Hover    bool
	Pressed  bool
	Focused  bool
}

// StateOf 从元素状态标志解析出组件关心的四态。
// 底层: xc.XEle_GetStateFlags 返回 xcc.CombinedState, 各标志位定义见 xcc/combinedstate.go。
func StateOf(hEle int) State {
	f := xc.XEle_GetStateFlags(hEle)
	return State{
		Disabled: f&xcc.Element_State_Flag_Disable != 0,
		Hover:    f&xcc.Element_State_Flag_Stay != 0,
		Pressed:  f&xcc.Element_State_Flag_Down != 0,
		Focused:  f&xcc.Element_State_Flag_Focus != 0,
	}
}
