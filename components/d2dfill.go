package ui

import (
	"github.com/twgh/xcgui/wapi/d2d"
	"github.com/twgh/xcgui/xc"
	"github.com/twgh/xui"
)

// fillPolygonSmooth 用 D2D 路径几何填充闭合多边形(边缘由 Direct2D 抗锯齿),
// 返回 false 表示当前是 GDI 渲染或资源创建失败, 调用方回落 FillPolygonF。
//
// 为什么不用 XDraw_FillPolygonF: 它在 D2D 渲染下是无抗锯齿的硬填充, 饼图/环形图的
// 扇区与 Steps 圆点上的进度弧都会出现一圈硬台阶(见 DESIGN 第八节 160; 加密采样
// 治不了, 问题在光栅化不在几何)。hEle 用来乘元素 alpha —— 直通绘制绕过了框架的
// 元素 alpha 合成, 否则元素淡入淡出时填充仍是全不透明。
//
// 单独成文件是为了让 chart / steps 两个组件的 registry 闭包都能带上它而互不依赖。
func fillPolygonSmooth(p *xui.Painter, hEle int, col xui.Color, pts []xc.POINTF) bool {
	flat := make([]float32, 0, len(pts)*2)
	for _, q := range pts {
		flat = append(flat, q.X, q.Y)
	}
	return fillPolygonsSmooth(p, hEle, col, [][]float32{flat})
}

// fillPolygonsSmooth 与 fillPolygonSmooth 相同, 但一次填充多条闭合多边形(共用一次
// FillGeometry, 重叠处按 WINDING 取并集)。虚线边框就是靠它把每一段虚线各自展开成
// 一条窄带后一并填充 —— 逐段描边会在端点接缝处重复覆盖(抗锯齿下深浅不匀), 而一条
// 几何的并集填充每处只合成一次。
func fillPolygonsSmooth(p *xui.Painter, hEle int, col xui.Color, figures [][]float32) bool {
	if p == nil || p.Draw == nil || p.Draw.Handle <= 0 || len(figures) == 0 {
		return false
	}
	rt := d2d.NewRenderTargetByHandle(xc.XDraw_GetD2dRenderTarget(p.Draw.Handle))
	factory := d2d.NewFactoryByHandle(xc.XC_GetD2dFactory())
	if rt == nil || factory == nil {
		return false
	}
	// 直通 D2D 的渲染目标上没有当前元素变换(炫彩是刷新自己的绘制命令时才施加),
	// 必须用 XDraw_ConvRect 把客户区矩形换算成画布坐标(含元素偏移 + DPI 缩放),
	// 再按这个比值设置矩阵。否则高 DPI 下图形会按"逻辑像素当物理像素"画出来 ——
	// 整体缩小 1/1.5 并偏向左上。
	w0 := float64(p.Rc.Right - p.Rc.Left)
	h0 := float64(p.Rc.Bottom - p.Rc.Top)
	if w0 <= 0 || h0 <= 0 {
		return false
	}
	canvas := p.Rc
	xc.XDraw_ConvRect(p.Draw.Handle, &canvas)
	sx := float64(canvas.Right-canvas.Left) / w0
	sy := float64(canvas.Bottom-canvas.Top) / h0
	if sx <= 0 || sy <= 0 { // 换算失败(canvas 与客户区不像同一块区域)就别硬画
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
	defer rt.SetTransform(&prev) // 必须成对恢复: 残留矩阵会把后续绘制一起平移/缩放

	gs := make([]d2d.GeometryFigure, 0, len(figures))
	for _, f := range figures {
		if len(f) < 6 { // 闭合填充至少 3 个点
			continue
		}
		gs = append(gs, d2d.GeometryFigure{Points: f, Closed: true})
	}
	if len(gs) == 0 {
		return false
	}
	g, err := factory.NewGeometryFigures(gs)
	if err != nil || g == nil {
		return false
	}
	defer g.Release()

	r, gg, b, a := col.RGBA()
	if hEle > 0 {
		if ea := xc.XEle_GetAlpha(hEle); ea != 255 {
			a = byte(uint32(a) * uint32(ea) / 255)
		}
	}
	return rt.FillGeometryColor(g.Base(), d2d.NewColorF(r, gg, b, a)) == nil
}

// d2dTransform 设置直通 D2D 的坐标系变换(同 fillPolygonsSmooth 的说明: 直通拿的是父级
// 坐标系, 必须先 XDraw_ConvRect 再按缩放比设矩阵), 返回恢复函数.
func d2dTransform(p *xui.Painter) (rt *d2d.ID2D1RenderTarget, factory *d2d.ID2D1Factory, scale float32, restore func(), ok bool) {
	if p == nil || p.Draw == nil || p.Draw.Handle <= 0 {
		return nil, nil, 0, nil, false
	}
	rt = d2d.NewRenderTargetByHandle(xc.XDraw_GetD2dRenderTarget(p.Draw.Handle))
	factory = d2d.NewFactoryByHandle(xc.XC_GetD2dFactory())
	if rt == nil || factory == nil {
		return nil, nil, 0, nil, false
	}
	w0 := float64(p.Rc.Right - p.Rc.Left)
	h0 := float64(p.Rc.Bottom - p.Rc.Top)
	if w0 <= 0 || h0 <= 0 {
		return nil, nil, 0, nil, false
	}
	canvas := p.Rc
	xc.XDraw_ConvRect(p.Draw.Handle, &canvas)
	sx := float64(canvas.Right-canvas.Left) / w0
	sy := float64(canvas.Bottom-canvas.Top) / h0
	if sx <= 0 || sy <= 0 {
		return nil, nil, 0, nil, false
	}
	prev, err := rt.GetTransform()
	if err != nil {
		return nil, nil, 0, nil, false
	}
	tm := d2d.D2D1_MATRIX_3X2_F{
		M11: float32(sx),
		M22: float32(sy),
		DX:  float32(float64(canvas.Left) - float64(p.Rc.Left)*sx),
		DY:  float32(float64(canvas.Top) - float64(p.Rc.Top)*sy),
	}
	rt.SetTransform(&tm)
	return rt, factory, float32(sx), func() { rt.SetTransform(&prev) }, true
}

func d2dElemColor(hEle int, col xui.Color) d2d.D2D1_COLOR_F {
	r, g, b, a := col.RGBA()
	if hEle > 0 {
		if ea := xc.XEle_GetAlpha(hEle); ea != 255 {
			a = byte(uint32(a) * uint32(ea) / 255)
		}
	}
	return d2d.NewColorF(r, g, b, a)
}

// fillRoundRectSmooth 用 D2D 圆角矩形几何填充(平滑 AA). 返回 false 表示 GDI 渲染或失败,
// 调用方回落 FillRound.
//
// 为什么不直接 FillRound: xcgui 的 FillRound / StrokeRound 在小半径胶囊与 150% DPI 下
// 圆角几何与 D2D 蒙版对不齐(描边弧内缩、胶囊两端出现锯齿/漏色, 见 DESIGN 第八节 244),
// 圆角填充与描边都走 D2D 几何才能保证蒙版、渐变与边框共用同一条边界.
func fillRoundRectSmooth(p *xui.Painter, hEle int, rc xc.RECT, radius float32, col xui.Color) bool {
	rt, factory, _, restore, ok := d2dTransform(p)
	if !ok {
		return false
	}
	defer restore()
	rr := d2d.D2D1_ROUNDED_RECT{
		Rect:    d2d.D2D1_RECT_F{Left: float32(rc.Left), Top: float32(rc.Top), Right: float32(rc.Right), Bottom: float32(rc.Bottom)},
		RadiusX: radius,
		RadiusY: radius,
	}
	g, err := factory.CreateRoundedRectangleGeometry(&rr)
	if err != nil || g == nil {
		return false
	}
	defer g.Release()
	return rt.FillGeometryColor(g.Base(), d2dElemColor(hEle, col)) == nil
}

// strokeRoundRectSmooth 用 D2D 圆角矩形几何描边(与 fillRoundRectSmooth 同边界; 返回 false
// 表示当前环境不可用, 由调用方回落 StrokeRound). width 为逻辑像素线宽.
func strokeRoundRectSmooth(p *xui.Painter, hEle int, rc xc.RECT, radius, width float32, col xui.Color) bool {
	rt, factory, _, restore, ok := d2dTransform(p)
	if !ok {
		return false
	}
	defer restore()
	rr := d2d.D2D1_ROUNDED_RECT{
		Rect:    d2d.D2D1_RECT_F{Left: float32(rc.Left), Top: float32(rc.Top), Right: float32(rc.Right), Bottom: float32(rc.Bottom)},
		RadiusX: radius,
		RadiusY: radius,
	}
	g, err := factory.CreateRoundedRectangleGeometry(&rr)
	if err != nil || g == nil {
		return false
	}
	defer g.Release()
	return rt.DrawGeometryColor(g.Base(), d2dElemColor(hEle, col), width, nil) == nil
}
