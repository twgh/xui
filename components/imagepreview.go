package ui

import (
	"fmt"
	"image"
	"math"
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

// 预览层几何常量(逻辑像素)。
//
// 预览层借鉴 Ant Design Image 的 Preview 交互语义(全视口遮罩 + 居中图片 + 底部胶囊
// 工具栏 + 两侧切换箭头 + 左上计数), 视觉按 shadcn 的深色覆盖层口径重做:
//   - 遮罩: 固定黑色, 默认 85% 不透明(可 WithImagePreviewMaskAlpha / Mask(false) 覆盖);
//   - 工具栏: 底部居中的深色胶囊, 19 高图标(白色 65% / 悬停 95% / 禁用 25%), 按钮 32 见方;
//   - 关闭 / 切换钮: 44 见方圆形热区, 悬停时出现半透明白底;
//   - 适配区: 左右各让 48, 顶让 56, 底让 88 给计数与工具栏; 小图不放大(scale=1 即 1:1)。
const (
	imgPrevPad          int32 = 16 // 左右 / 底部控制钮距窗口边
	imgPrevPadTop       int32 = 40 // 顶部控制钮距窗口边(让开 30 高的自绘标题栏)
	imgPrevBtnSize      int32 = 44 // 关闭 / 切换钮热区
	imgPrevToolbarBtn   int32 = 32 // 工具栏按钮边长
	imgPrevToolbarGap   int32 = 4  // 工具栏按钮间距
	imgPrevToolbarPadX  int32 = 8  // 工具栏左右内距
	imgPrevToolbarH     int32 = 44 // 工具栏高度
	imgPrevToolbarBot   int32 = 20 // 工具栏距底
	imgPrevFitPadX      int32 = 48 // 适配区左右留白
	imgPrevFitPadTop    int32 = 88 // 适配区顶部留白(让开计数与关闭钮)
	imgPrevFitPadBottom int32 = 88 // 适配区底部留白(工具栏)
)

const imagePreviewFadeDur = 150 * time.Millisecond

// ===== 预览组 =====

// ImageGroup 预览组(对应 antd Image.PreviewGroup): 把若干 Image 登记成一组,
// 点击任意一张打开组预览, 可用两侧箭头 / ←→ 在组内切换, 左上角显示"当前 / 总数"。
//
// Go 侧没有 React 上下文, 组以显式登记替代: 创建组后用 WithImageGroup(group) 或
// Image.SetGroup(group) 把图片挂进来。组配置(NewImageGroup 的选项)对组内图片生效,
// 单图仍可用 WithImagePreviewOptions 覆盖; 单图 WithImagePreview(false) 从组里退出预览。
//
// 组没有元素载体(不占布局); 预览层按当前图片所在窗口懒创建。
type ImageGroup struct {
	cfg      imagePreviewConfig
	images   []*Image
	open     bool
	current  int
	overlay  *imagePreviewOverlay
	onChange []func(current, prev int)
	onOpen   []func(open bool, current int)
	onXform  []func(t ImageTransform, action ImageTransformAction)
}

// NewImageGroup 创建预览组。选项与单图 WithImagePreviewOptions 共用同一组
// WithImagePreviewXxx 配置项(缩放范围 / 步长 / 可拖拽 / 滚轮 / 遮罩 / ESC)。
func NewImageGroup(opts ...ImagePreviewOption) *ImageGroup {
	g := &ImageGroup{cfg: defaultImagePreviewConfig(), current: -1}
	for _, o := range opts {
		if o != nil {
			o(&g.cfg)
		}
	}
	g.cfg.normalize()
	return g
}

func (g *ImageGroup) attach(im *Image) {
	if g == nil || im == nil {
		return
	}
	for _, x := range g.images {
		if x == im {
			return
		}
	}
	g.images = append(g.images, im)
}

func (g *ImageGroup) detach(im *Image) {
	if g == nil || im == nil {
		return
	}
	for i, x := range g.images {
		if x == im {
			g.images = append(g.images[:i], g.images[i+1:]...)
			break
		}
	}
	if g.open && g.overlay != nil && g.overlay.session != nil && g.overlay.session.group == g {
		g.overlay.close()
	}
}

// Count 返回组内登记图片数(含已关掉预览的图片).
func (g *ImageGroup) Count() int {
	if g == nil {
		return 0
	}
	return len(g.images)
}

// Images 返回组内图片的快照切片(按登记顺序).
func (g *ImageGroup) Images() []*Image {
	if g == nil {
		return nil
	}
	out := make([]*Image, len(g.images))
	copy(out, g.images)
	return out
}

// Current 返回预览当前图的索引(按组内登记顺序, 0 起); 未打开时返回 -1。
func (g *ImageGroup) Current() int {
	if g == nil || !g.open {
		return -1
	}
	return g.current
}

// IsOpen 报告组预览是否正在显示。
func (g *ImageGroup) IsOpen() bool { return g != nil && g.open }

// Preview 打开组预览并定位到第 index 张(索引按组内登记顺序, 越界 / 该图不可预览时无操作).
func (g *ImageGroup) Preview(index int) *ImageGroup {
	if g == nil || index < 0 || index >= len(g.images) {
		return g
	}
	target := g.images[index]
	if target == nil || !target.previewEnabled || !target.loaded || target.loading {
		return g
	}
	entries := make([]imagePreviewEntry, 0, len(g.images))
	targetEntry := -1
	for i, im := range g.images {
		if im == nil || im.Element == nil || im.destroyed || !im.previewEnabled || !im.loaded || im.loading {
			continue
		}
		px := im.previewPixels()
		if px == nil {
			continue
		}
		if im == target {
			targetEntry = len(entries)
		}
		entries = append(entries, imagePreviewEntry{
			owner:      im,
			pixels:     px,
			iw:         int32(px.Rect.Dx()),
			ih:         int32(px.Rect.Dy()),
			groupIndex: i,
		})
	}
	if targetEntry < 0 {
		return g
	}
	openImagePreview(target, entries, targetEntry, target.resolvePreviewConfig(), g)
	return g
}

func (g *ImageGroup) openFrom(im *Image) {
	if g == nil || im == nil {
		return
	}
	for i, x := range g.images {
		if x == im {
			g.Preview(i)
			return
		}
	}
}

// Close 关闭组预览(未打开时无操作).
func (g *ImageGroup) Close() *ImageGroup {
	if g == nil {
		return g
	}
	if g.overlay != nil && g.overlay.open && g.overlay.session != nil && g.overlay.session.group == g {
		g.overlay.close()
	}
	return g
}

// Next 切到组内下一张(已是最后一张 / 未打开时无操作).
func (g *ImageGroup) Next() *ImageGroup {
	if g == nil {
		return g
	}
	if g.overlay != nil && g.overlay.open && g.overlay.session != nil && g.overlay.session.group == g {
		g.overlay.step(1, ImageActionNext)
	}
	return g
}

// Prev 切到组内上一张(已是第一张 / 未打开时无操作).
func (g *ImageGroup) Prev() *ImageGroup {
	if g == nil {
		return g
	}
	if g.overlay != nil && g.overlay.open && g.overlay.session != nil && g.overlay.session.group == g {
		g.overlay.step(-1, ImageActionPrev)
	}
	return g
}

// OnChange 注册切换回调: current 为新索引, prev 为切换前的索引(均按组内登记顺序).
func (g *ImageGroup) OnChange(fn func(current, prev int)) *ImageGroup {
	if g == nil || fn == nil {
		return g
	}
	g.onChange = append(g.onChange, fn)
	return g
}

// OnOpenChange 注册组预览开合回调: open 为开关, current 为当时展示的图片索引(关闭时为关闭前那张).
func (g *ImageGroup) OnOpenChange(fn func(open bool, current int)) *ImageGroup {
	if g == nil || fn == nil {
		return g
	}
	g.onOpen = append(g.onOpen, fn)
	return g
}

// OnTransform 注册组预览的变换回调(对应 antd PreviewGroup 的 onTransform).
func (g *ImageGroup) OnTransform(fn func(t ImageTransform, action ImageTransformAction)) *ImageGroup {
	if g == nil || fn == nil {
		return g
	}
	g.onXform = append(g.onXform, fn)
	return g
}

func (g *ImageGroup) emitChange(cur, prev int) {
	for _, fn := range g.onChange {
		fn(cur, prev)
	}
}

func (g *ImageGroup) emitOpenChange(open bool, current int) {
	for _, fn := range g.onOpen {
		fn(open, current)
	}
}

func (g *ImageGroup) emitTransform(t ImageTransform, action ImageTransformAction) {
	for _, fn := range g.onXform {
		fn(t, action)
	}
}

// ===== 预览状态与会话 =====

type imagePreviewEntry struct {
	owner      *Image
	pixels     *image.NRGBA
	iw, ih     int32
	groupIndex int // 在组里的原始索引(单图为 0)
}

// imagePreviewSession 是一次打开预览的会话(条目 / 当前索引 / 配置 / 变换状态 / 当前位图)。
type imagePreviewSession struct {
	overlay *imagePreviewOverlay
	group   *ImageGroup
	single  *Image
	entries []imagePreviewEntry
	current int
	cfg     imagePreviewConfig

	t         ImageTransform
	handle    int
	curW      int32
	curH      int32
	orientKey int // 位 0-1 = 旋转四分之一圈数, 位 2 = flipX, 位 3 = flipY; -1 = 未构建
}

func (s *imagePreviewSession) currentEntry() *imagePreviewEntry {
	if s == nil || s.current < 0 || s.current >= len(s.entries) {
		return nil
	}
	return &s.entries[s.current]
}

func imagePreviewResetTransform(cfg imagePreviewConfig) ImageTransform {
	return ImageTransform{Scale: cfg.resetScale()}
}

// imagePreviewOrientationKey 把 Rotate(度)与翻转合成为方位键。
func imagePreviewOrientationKey(t ImageTransform) int {
	q := int(math.Round(t.Rotate/90)) % 4
	if q < 0 {
		q += 4
	}
	key := q & 3
	if t.FlipX {
		key |= 4
	}
	if t.FlipY {
		key |= 8
	}
	return key
}

// syncOrientation 按当前旋转 / 翻转重建位图句柄(方位没变时不动); force 强制重建。
func (s *imagePreviewSession) syncOrientation(force bool) {
	if s == nil {
		return
	}
	e := s.currentEntry()
	if e == nil || e.pixels == nil {
		s.destroyHandle()
		s.curW, s.curH = 0, 0
		s.orientKey = -1
		return
	}
	key := imagePreviewOrientationKey(s.t)
	if !force && s.handle != 0 && s.orientKey == key {
		return
	}
	s.destroyHandle()
	q := key & 3
	px := imgRotateFlipPixels(e.pixels, q, s.t.FlipX, s.t.FlipY)
	if px == nil {
		s.curW, s.curH = 0, 0
		s.orientKey = key
		return
	}
	s.curW, s.curH = int32(px.Rect.Dx()), int32(px.Rect.Dy())
	s.handle = imgLoadHandle(px)
	s.orientKey = key
}

func (s *imagePreviewSession) destroyHandle() {
	if s != nil && s.handle != 0 {
		xc.XImage_Destroy(s.handle)
		s.handle = 0
	}
}

func (s *imagePreviewSession) destroy() {
	if s == nil {
		return
	}
	s.destroyHandle()
	s.entries = nil
	s.group = nil
	s.single = nil
}

// imgRotateFlipPixels 对 NRGBA 像素做四分之一圈顺时针旋转与屏幕轴向翻转。
// 无旋转无翻转时直接返回原图; 否则返回新分配的 NRGBA。
func imgRotateFlipPixels(src *image.NRGBA, turns int, flipX, flipY bool) *image.NRGBA {
	if src == nil {
		return nil
	}
	q := ((turns % 4) + 4) % 4
	sw, sh := src.Rect.Dx(), src.Rect.Dy()
	if sw <= 0 || sh <= 0 {
		return nil
	}
	if q == 0 && !flipX && !flipY {
		return src
	}
	var mid *image.NRGBA
	midW, midH := sw, sh
	if q == 0 {
		mid = src
	} else {
		if q == 1 || q == 3 {
			midW, midH = sh, sw
		}
		mid = image.NewNRGBA(image.Rect(0, 0, midW, midH))
		for y := 0; y < midH; y++ {
			for x := 0; x < midW; x++ {
				var sx, sy int
				switch q {
				case 1: // 顺时针 90°
					sx, sy = y, sh-1-x
				case 2: // 180°
					sx, sy = sw-1-x, sh-1-y
				default: // 顺时针 270°(逆时针 90°)
					sx, sy = sw-1-y, x
				}
				srcOff := sy*src.Stride + sx*4
				dstOff := y*mid.Stride + x*4
				copy(mid.Pix[dstOff:dstOff+4], src.Pix[srcOff:srcOff+4])
			}
		}
	}
	if !flipX && !flipY {
		return mid
	}
	out := image.NewNRGBA(image.Rect(0, 0, midW, midH))
	for y := 0; y < midH; y++ {
		sy := y
		if flipY {
			sy = midH - 1 - y
		}
		for x := 0; x < midW; x++ {
			sx := x
			if flipX {
				sx = midW - 1 - x
			}
			srcOff := sy*mid.Stride + sx*4
			dstOff := y*out.Stride + x*4
			copy(out.Pix[dstOff:dstOff+4], mid.Pix[srcOff:srcOff+4])
		}
	}
	return out
}

// ===== 预览几何(纯函数, 便于单测) =====

// imagePreviewFitSize 计算 scale=1 时的图片显示尺寸: 完整放进适配区, 小图不放大。
func imagePreviewFitSize(iw, ih, viewW, viewH int32) (float64, float64) {
	if iw <= 0 || ih <= 0 || viewW <= 0 || viewH <= 0 {
		return 0, 0
	}
	availW := float64(viewW) - 2*float64(imgPrevFitPadX)
	availH := float64(viewH) - float64(imgPrevFitPadTop) - float64(imgPrevFitPadBottom)
	if availW < 32 {
		availW = 32
	}
	if availH < 32 {
		availH = 32
	}
	s := math.Min(math.Min(availW/float64(iw), availH/float64(ih)), 1)
	if s <= 0 || math.IsNaN(s) || math.IsInf(s, 0) {
		return 0, 0
	}
	return float64(iw) * s, float64(ih) * s
}

// imagePreviewDisplayRect 按变换计算图片在视口里的绘制矩形(逻辑像素, 浮点)。
func imagePreviewDisplayRect(t *ImageTransform, curW, curH, viewW, viewH int32) (x, y, w, h float64) {
	if t == nil {
		return 0, 0, 0, 0
	}
	fw, fh := imagePreviewFitSize(curW, curH, viewW, viewH)
	if fw <= 0 || fh <= 0 {
		return 0, 0, 0, 0
	}
	dw, dh := fw*t.Scale, fh*t.Scale
	cx := float64(viewW)/2 + t.X
	cy := float64(viewH)/2 + t.Y
	return cx - dw/2, cy - dh/2, dw, dh
}

// imagePreviewClampPan 把平移偏移夹进"图片始终完整覆盖自身应在的区域"的范围:
// 图片比视口大时可在溢出量 |显示−视口|/2 内拖动(两边不露白); 图片比视口小时同样按
// |视口−显示|/2 允许在两侧留白内移动(所以 scale=1 的小图也能拖动, 不会一按就不动)。
func imagePreviewClampPan(t *ImageTransform, curW, curH, viewW, viewH int32) {
	if t == nil {
		return
	}
	fw, fh := imagePreviewFitSize(curW, curH, viewW, viewH)
	dw, dh := fw*t.Scale, fh*t.Scale
	maxX := math.Abs(dw-float64(viewW)) / 2
	maxY := math.Abs(dh-float64(viewH)) / 2
	t.X = imgClampFloat(t.X, -maxX, maxX)
	t.Y = imgClampFloat(t.Y, -maxY, maxY)
}

// imagePreviewScaleAbout 以视口内 (ax, ay) 为锚点缩放; 返回缩放倍数是否真的变化。
func imagePreviewScaleAbout(t *ImageTransform, factor float64, ax, ay float64, viewW, viewH int32, minScale, maxScale float64) bool {
	if t == nil || factor <= 0 || math.IsNaN(factor) || math.IsInf(factor, 0) {
		return false
	}
	oldScale := t.Scale
	if oldScale <= 0 {
		oldScale = 1
	}
	ns := imgClampFloat(oldScale*factor, minScale, maxScale)
	if math.Abs(ns-oldScale) < 1e-9 {
		return false
	}
	f := ns / oldScale
	cw := float64(viewW) / 2
	ch := float64(viewH) / 2
	cx := cw + t.X
	cy := ch + t.Y
	t.X = ax - cw + f*(cx-ax)
	t.Y = ay - ch + f*(cy-ay)
	t.Scale = ns
	return true
}

func imagePreviewTransformDirty(t ImageTransform, baseScale float64) bool {
	return math.Abs(t.Scale-baseScale) > 1e-6 || math.Abs(t.Rotate) > 1e-6 ||
		t.FlipX || t.FlipY || math.Abs(t.X) > 0.01 || math.Abs(t.Y) > 0.01
}

// imagePreviewActions 返回工具栏动作列表(与 antd 默认工具栏顺序一致: 翻转 / 旋转 / 缩放, 最后是复位)。
// 复位钮常驻显示而不是按需出现 —— 按钮数量变化会让整条工具栏重排, 鼠标停在旧按钮位置上却点到
// 移动后的按钮(或落空); 无效变换时复位钮由 hitEnabled 标成禁用(变暗、不可点、不触发回调)。
func imagePreviewActions(t ImageTransform, cfg imagePreviewConfig) []ImageTransformAction {
	return []ImageTransformAction{
		ImageActionFlipY, ImageActionFlipX,
		ImageActionRotateLeft, ImageActionRotateRight,
		ImageActionZoomOut, ImageActionZoomIn, ImageActionReset,
	}
}

// imagePreviewToolbarLayout 返回工具栏底胶囊与各按钮的矩形。
func imagePreviewToolbarLayout(w, h int32, actions []ImageTransformAction) (bar xc.RECT, rects []xc.RECT) {
	n := len(actions)
	if n == 0 {
		return xc.RECT{}, nil
	}
	btn, gap, padX := imgPrevToolbarBtn, imgPrevToolbarGap, imgPrevToolbarPadX
	tw := padX*2 + int32(n)*btn + int32(n-1)*gap
	if tw > w-16 {
		// 窗口极窄时压缩按钮间距仍保持可点(极端情况下按钮会重叠, 但不会越界消失)
		tw = w - 16
		if tw < 0 {
			tw = 0
		}
	}
	th := imgPrevToolbarH
	x0 := (w - tw) / 2
	y0 := h - imgPrevToolbarBot - th
	if x0 < 8 {
		x0 = 8
	}
	if y0 < 8 {
		y0 = 8
	}
	bar = xc.RECT{Left: x0, Top: y0, Right: x0 + tw, Bottom: y0 + th}
	by := y0 + (th-btn)/2
	for i := 0; i < n; i++ {
		bx := x0 + padX + int32(i)*(btn+gap)
		rects = append(rects, xc.RECT{Left: bx, Top: by, Right: bx + btn, Bottom: by + btn})
	}
	return bar, rects
}

func imgPointInRect(x, y int32, rc xc.RECT) bool {
	return x >= rc.Left && x < rc.Right && y >= rc.Top && y < rc.Bottom
}

func imgPreviewActionIcon(a ImageTransformAction) string {
	switch a {
	case ImageActionFlipY:
		return icons.IconFlipVertical
	case ImageActionFlipX:
		return icons.IconFlipHorizontal
	case ImageActionRotateLeft:
		return icons.IconRotateCcw
	case ImageActionRotateRight:
		return icons.IconRotateCw
	case ImageActionZoomOut:
		return icons.IconZoomOut
	case ImageActionZoomIn:
		return icons.IconZoomIn
	case ImageActionReset:
		return icons.IconRefreshCw
	}
	return ""
}

// ===== 预览覆盖层 =====

type imgPrevHit int

const (
	imgHitNone imgPrevHit = iota
	imgHitClose
	imgHitPrev
	imgHitNext
	imgHitToolbar
	imgHitToolbarBase
)

func imgHitOfAction(a ImageTransformAction) imgPrevHit { return imgHitToolbarBase + imgPrevHit(a) }

func (h imgPrevHit) action() (ImageTransformAction, bool) {
	if h < imgHitToolbarBase {
		return 0, false
	}
	a := ImageTransformAction(h - imgHitToolbarBase)
	switch a {
	case ImageActionFlipY, ImageActionFlipX, ImageActionRotateLeft, ImageActionRotateRight,
		ImageActionZoomOut, ImageActionZoomIn, ImageActionReset:
		return a, true
	}
	return 0, false
}

// imagePreviewOverlay 每个宿主窗口一个预览覆盖层(懒创建, 常驻到窗口销毁)。
//
// 复用单实例的原因: 键盘钩子 / 窗口尺寸 / 最小化挂起 / 主题重绘都只在创建时注册一次;
// 会话(session)负责每次打开时的图片条目、配置与变换状态。
type imagePreviewOverlay struct {
	hWnd int
	win  *window.Window
	ele  *widget.Element

	fadeKey int32
	keyID   int
	keyReg  bool

	open      bool
	suspended bool
	destroyed bool

	session *imagePreviewSession
	w, h    int32

	hoverHit   imgPrevHit
	pressedHit imgPrevHit
	overImage  bool
	maskPress  bool

	dragArmed  bool
	dragging   bool
	dragStartX int32
	dragStartY int32
	dragOrigX  float64
	dragOrigY  float64

	prevFocus int
}

// imagePreviewPool 是宿主窗口句柄 → 预览覆盖层的表(窗口销毁时随元素销毁登记清理)。
var imagePreviewPool = map[int]*imagePreviewOverlay{}

func getImagePreviewOverlay(hWnd int) *imagePreviewOverlay {
	if o := imagePreviewPool[hWnd]; o != nil && !o.destroyed && o.ele != nil &&
		xc.XC_IsHXCGUI(o.ele.Handle, xcc.XC_ELE) {
		return o
	}
	if hWnd == 0 || !xc.XC_IsHXCGUI(hWnd, xcc.XC_WINDOW) {
		return nil
	}
	win := app.NewWindowByHandle(hWnd)
	if win == nil {
		return nil
	}
	ele := widget.NewElement(0, 0, 10, 10, hWnd)
	if ele == nil {
		return nil
	}
	o := &imagePreviewOverlay{
		hWnd:     hWnd,
		win:      win,
		ele:      ele,
		fadeKey:  xui.NextPresenceKey(),
		keyID:    -1,
		hoverHit: imgHitNone,
	}
	ele.EnableBkTransparent(true)
	ele.EnableDrawBorder(false)
	ele.EnableFocus(false)
	ele.EnableSwitchFocus(false)
	xc.XEle_EnableDrawFocus(ele.Handle, false)
	ele.EnableEvent_XE_MOUSEWHEEL(true)
	ele.AddEvent_Paint(o.onPaint)
	ele.AddEvent_LButtonDown(o.onDown)
	ele.AddEvent_LButtonUp(o.onUp)
	ele.AddEvent_LButtonDBClick(o.onDoubleClick)
	ele.AddEvent_MouseMove(o.onMove)
	ele.AddEvent_MouseLeave(o.onLeave)
	ele.AddEvent_MouseWheel(o.onWheel)
	ele.AddEvent_Destroy(func(hEle int, pbHandled *bool) int {
		o.onDestroyed()
		return 0
	})
	win.AddEvent_Size(func(hWindow int, nFlags uint, pPt *xc.SIZE, pbHandled *bool) int {
		if hWindow == o.hWnd {
			o.onWindowSize()
		}
		return 0
	})
	win.AddEvent_WindProc(o.onWindProc)
	xui.OnThemeChangeFor(ele.Handle, func(*xui.Theme) {
		if o.open && !o.destroyed {
			o.invalidate()
		}
	})
	ele.Show(false)
	imagePreviewPool[hWnd] = o
	return o
}

func (o *imagePreviewOverlay) onDestroyed() {
	if o == nil {
		return
	}
	o.destroyed = true
	o.keyReg = false
	if imagePreviewPool[o.hWnd] == o {
		delete(imagePreviewPool, o.hWnd)
	}
	if o.session != nil {
		if e := o.session.currentEntry(); e != nil && e.owner != nil {
			e.owner.previewOpen = false
		}
		if o.session.single != nil {
			o.session.single.previewOpen = false
		}
		if g := o.session.group; g != nil {
			g.open = false
			g.current = -1
			if g.overlay == o {
				g.overlay = nil
			}
		}
		o.session.destroy()
		o.session = nil
	}
	o.open = false
}

func (o *imagePreviewOverlay) layout() {
	if o == nil || o.destroyed || o.ele == nil || !xc.XC_IsHXCGUI(o.ele.Handle, xcc.XC_ELE) {
		return
	}
	var wr xc.RECT
	xc.XWnd_GetRect(o.hWnd, &wr)
	ow, oh := wr.Right-wr.Left, wr.Bottom-wr.Top
	if ow <= 0 || oh <= 0 {
		return
	}
	mx, my := int32(0), int32(0)
	var body xc.RECT
	xc.XWnd_GetBodyRect(o.hWnd, &body)
	if body.Right > body.Left && body.Bottom > body.Top &&
		(body.Left > 0 || body.Top > 0 || body.Right < ow || body.Bottom < oh) {
		mx, my = body.Left, body.Top
		ow, oh = body.Right-body.Left, body.Bottom-body.Top
	}
	if ow <= 0 || oh <= 0 {
		return
	}
	xc.XEle_SetRect(o.ele.Handle, &xc.RECT{Left: mx, Top: my, Right: mx + ow, Bottom: my + oh},
		false, xcc.AdjustLayout_No)
	o.w, o.h = ow, oh
}

func (o *imagePreviewOverlay) onWindowSize() {
	if o == nil || o.destroyed || !o.open || o.suspended {
		return
	}
	o.layout()
	o.invalidate()
}

func (o *imagePreviewOverlay) onWindProc(hWindow int, message uint32, wParam, lParam uintptr, pbHandled *bool) int {
	if hWindow != o.hWnd {
		return 0
	}
	if message == wapi.WM_SIZE {
		switch wParam {
		case 1: // SIZE_MINIMIZED: 与 Dialog 同款挂起(异型阴影窗口最小化还原后元素绘制可能失效)
			if o.open && !o.suspended && !o.destroyed {
				o.suspended = true
				if o.ele != nil {
					o.ele.Show(false)
				}
			}
		case 0, 2: // SIZE_RESTORED / SIZE_MAXIMIZED
			if o.suspended && o.open && !o.destroyed {
				app.AfterFunc(0, func() {
					if !o.suspended || !o.open || o.destroyed {
						return
					}
					o.suspended = false
					o.layout()
					o.ele.Show(true)
					o.ele.SetZOrderEx(0, xcc.Zorder_Top)
					xui.SetElementsAlpha(1, o.ele.Handle)
					o.invalidate()
				})
			}
		}
	}
	return 0
}

func (o *imagePreviewOverlay) guardKey() {
	if o == nil || o.win == nil || o.keyReg {
		return
	}
	id := o.win.AddEvent_KeyDown(o.onKeyDown)
	if id >= 0 {
		o.keyID = id
		o.keyReg = true
	}
}

func (o *imagePreviewOverlay) unguardKey() {
	if o == nil || !o.keyReg {
		return
	}
	if o.keyID >= 0 {
		xc.WndEventBus.RemoveCallback(o.hWnd, xcc.WM_KEYDOWN, o.keyID)
	}
	o.keyReg = false
	o.keyID = -1
}

func (o *imagePreviewOverlay) invalidate() {
	if o == nil || o.destroyed || o.ele == nil {
		return
	}
	if o.ele.Handle != 0 && xc.XC_IsHXCGUI(o.ele.Handle, xcc.XC_ELE) {
		o.ele.Redraw(false)
	}
	if o.hWnd != 0 && xc.XC_IsHXCGUI(o.hWnd, xcc.XC_WINDOW) {
		xc.XWnd_Redraw(o.hWnd, true)
	}
}

func (o *imagePreviewOverlay) applyFade(v float64) {
	if o == nil || o.destroyed || o.ele == nil {
		return
	}
	xui.SetElementsAlpha(v, o.ele.Handle)
}

func (o *imagePreviewOverlay) restoreFocus() {
	if o.prevFocus != 0 && !o.destroyed &&
		xc.XC_IsHXCGUI(o.prevFocus, xcc.XC_ELE) && xc.XWidget_IsShow(o.prevFocus) {
		xc.XWnd_SetFocusEle(o.hWnd, o.prevFocus)
	}
	o.prevFocus = 0
}

// close 关闭当前预览: 逻辑上立即关闭(撤键 / 发关闭回调 / 清组状态), 视觉上淡出后隐藏并释放会话。
func (o *imagePreviewOverlay) close() {
	if o == nil || o.destroyed || !o.open {
		return
	}
	o.open = false
	o.unguardKey()
	o.pressedHit = imgHitNone
	o.hoverHit = imgHitNone
	o.maskPress = false
	o.dragging = false
	o.dragArmed = false
	if o.ele != nil && !o.destroyed {
		o.ele.SetCapture(false)
		o.ele.SetCursor(0)
	}
	o.restoreFocus()
	o.emitCloseEvents()
	if o.ele == nil || o.destroyed {
		return
	}
	xui.Presence(o.hWnd, o.fadeKey, false, imagePreviewFadeDur, o.applyFade, func(v float64) {
		if o.open || o.destroyed {
			return
		}
		o.ele.Show(false)
		if o.session != nil {
			o.session.destroy()
			o.session = nil
		}
		xc.XWnd_Redraw(o.hWnd, true)
	})
}

// emitCloseEvents 通知关闭: 复位预览开关、组状态与回调(包括 onTransform 的 close 动作)。
func (o *imagePreviewOverlay) emitCloseEvents() {
	s := o.session
	if s == nil {
		return
	}
	if e := s.currentEntry(); e != nil && e.owner != nil {
		e.owner.previewOpen = false
	}
	if s.single != nil {
		s.single.previewOpen = false
	}
	if s.group != nil {
		g := s.group
		last := g.current
		g.open = false
		g.current = -1
		if g.overlay == o {
			g.overlay = nil
		}
		g.emitTransform(s.t, ImageActionClose)
		g.emitOpenChange(false, last)
		return
	}
	if s.single != nil {
		s.single.emitTransform(s.t, ImageActionClose)
		s.single.emitOpenChange(false)
	}
}

// openImagePreview 打开预览会话。anchor 提供宿主窗口(及单图回调归属), entries 是本次可切换图列表,
// start 是起始条目下标, group 非 nil 表示组预览。
func openImagePreview(anchor *Image, entries []imagePreviewEntry, start int, cfg imagePreviewConfig, group *ImageGroup) {
	if anchor == nil || anchor.Element == nil || len(entries) == 0 || start < 0 || start >= len(entries) {
		return
	}
	hWnd := xui.HostWindowOf(anchor.Handle)
	if hWnd == 0 {
		return
	}
	o := getImagePreviewOverlay(hWnd)
	if o == nil {
		return
	}
	// 已有打开的会话: 立即关闭旧会话(发关闭回调)再开新的; 正在淡出的旧会话直接丢弃。
	if o.open {
		o.open = false
		o.unguardKey()
		o.pressedHit = imgHitNone
		o.hoverHit = imgHitNone
		o.maskPress = false
		o.dragging = false
		o.dragArmed = false
		if o.ele != nil {
			o.ele.SetCapture(false)
		}
		o.emitCloseEvents()
		if o.session != nil {
			o.session.destroy()
			o.session = nil
		}
	} else if o.session != nil {
		o.session.destroy()
		o.session = nil
	}

	cfg.normalize()
	s := &imagePreviewSession{
		overlay:   o,
		group:     group,
		entries:   entries,
		current:   start,
		cfg:       cfg,
		orientKey: -1,
	}
	if group == nil {
		s.single = anchor
	}
	s.t = imagePreviewResetTransform(cfg)
	o.session = s
	o.open = true
	o.suspended = false
	o.hoverHit = imgHitNone
	o.pressedHit = imgHitNone
	o.maskPress = false
	o.dragging = false
	o.dragArmed = false
	s.syncOrientation(true)

	o.guardKey()
	if o.prevFocus == 0 {
		o.prevFocus = xc.XWnd_GetFocusEle(hWnd)
	}
	xc.XWnd_SetFocusEle(hWnd, 0)

	e := s.currentEntry()
	if e != nil && e.owner != nil {
		e.owner.previewOpen = true
	}
	if group != nil {
		group.open = true
		if e != nil {
			group.current = e.groupIndex
		}
		group.overlay = o
		if e != nil {
			group.emitOpenChange(true, e.groupIndex)
		}
	} else {
		anchor.previewOpen = true
		anchor.emitOpenChange(true)
	}
	if !o.open || o.destroyed || o.session != s {
		return
	}
	o.layout()
	if o.ele == nil || o.destroyed {
		return
	}
	o.ele.Show(true)
	o.ele.SetZOrderEx(0, xcc.Zorder_Top)
	xui.SetElementsAlpha(0, o.ele.Handle)
	xc.XWnd_Redraw(hWnd, true)
	xui.Presence(hWnd, o.fadeKey, true, imagePreviewFadeDur, o.applyFade, nil)
	o.invalidate()
}

// closeImagePreviewFor 关闭以 im 为单图会话的预览。
func closeImagePreviewFor(im *Image) {
	if im == nil {
		return
	}
	for _, o := range imagePreviewPool {
		if o == nil || !o.open || o.session == nil {
			continue
		}
		if o.session.single == im {
			o.close()
		}
	}
}

// imagePreviewImageDropped 在图片元素销毁时清理: 若当前预览正展示它则关闭预览。
func imagePreviewImageDropped(im *Image) {
	if im == nil {
		return
	}
	for _, o := range imagePreviewPool {
		if o == nil || !o.open || o.session == nil {
			continue
		}
		s := o.session
		if s.single == im {
			o.close()
			continue
		}
		for _, e := range s.entries {
			if e.owner == im {
				o.close()
				break
			}
		}
	}
}

// ===== 键盘 / 鼠标交互 =====

func (o *imagePreviewOverlay) onKeyDown(hWindow int, wParam, lParam uintptr, pbHandled *bool) int {
	if hWindow != o.hWnd || !o.open || o.session == nil {
		return 0
	}
	if pbHandled != nil {
		*pbHandled = true
	}
	s := o.session
	switch wParam {
	case 0x1B: // Esc
		if s.cfg.closeOnEsc {
			o.close()
		}
	case 0x25: // ←
		o.step(-1, ImageActionPrev)
	case 0x27: // →
		o.step(1, ImageActionNext)
	case 0xBB, 0x6B: // = / 小键盘 +
		o.zoomBy(1+s.cfg.scaleStep, ImageActionZoomIn, float64(o.w)/2, float64(o.h)/2)
	case 0xBD, 0x6D: // - / 小键盘 -
		o.zoomBy(1/(1+s.cfg.scaleStep), ImageActionZoomOut, float64(o.w)/2, float64(o.h)/2)
	case 0x30, 0x60: // 0 / 小键盘 0
		o.applyReset(ImageActionReset)
	}
	return 0
}

func (o *imagePreviewOverlay) emitTransform(action ImageTransformAction) {
	s := o.session
	if s == nil {
		return
	}
	if s.group != nil {
		s.group.emitTransform(s.t, action)
	} else if s.single != nil {
		s.single.emitTransform(s.t, action)
	}
}

func (o *imagePreviewOverlay) canStep(dir int) bool {
	s := o.session
	if s == nil || len(s.entries) <= 1 {
		return false
	}
	ni := s.current + dir
	return ni >= 0 && ni < len(s.entries)
}

// step 在组内前后切换图片(非组预览 / 已到边界时无操作)。
func (o *imagePreviewOverlay) step(dir int, action ImageTransformAction) {
	if !o.open || o.destroyed || o.session == nil {
		return
	}
	s := o.session
	if !o.canStep(dir) {
		return
	}
	oldOwner := s.currentEntry().owner
	prevOrig := 0
	if s.group != nil {
		prevOrig = s.group.current
	}
	if oldOwner != nil {
		oldOwner.previewOpen = false
	}
	s.current += dir
	s.t = imagePreviewResetTransform(s.cfg)
	s.syncOrientation(true)
	ne := s.currentEntry()
	if ne != nil && ne.owner != nil {
		ne.owner.previewOpen = true
	}
	if s.group != nil && ne != nil {
		s.group.current = ne.groupIndex
		s.group.emitChange(ne.groupIndex, prevOrig)
		if !o.open || o.session != s {
			return
		}
	}
	o.emitTransform(action)
	if !o.open || o.session != s {
		return
	}
	o.hoverHit = imgHitNone
	o.updateCursor()
	o.invalidate()
}

func (o *imagePreviewOverlay) zoomBy(factor float64, action ImageTransformAction, ax, ay float64) bool {
	s := o.session
	if s == nil {
		return false
	}
	if !imagePreviewScaleAbout(&s.t, factor, ax, ay, o.w, o.h, s.cfg.minScale, s.cfg.maxScale) {
		return false
	}
	imagePreviewClampPan(&s.t, s.curW, s.curH, o.w, o.h)
	o.emitTransform(action)
	if !o.open || o.session != s {
		return true
	}
	o.hoverHit = imgHitNone
	o.updateCursor()
	o.invalidate()
	return true
}

func (o *imagePreviewOverlay) rotateBy(delta float64, action ImageTransformAction) {
	s := o.session
	if s == nil {
		return
	}
	rot := math.Mod(s.t.Rotate+delta+3600, 360)
	s.t.Rotate = rot
	s.t.X, s.t.Y = 0, 0
	s.syncOrientation(false)
	imagePreviewClampPan(&s.t, s.curW, s.curH, o.w, o.h)
	o.emitTransform(action)
	if !o.open || o.session != s {
		return
	}
	o.hoverHit = imgHitNone
	o.updateCursor()
	o.invalidate()
}

func (o *imagePreviewOverlay) flip(horizontal bool, action ImageTransformAction) {
	s := o.session
	if s == nil {
		return
	}
	if horizontal {
		s.t.FlipX = !s.t.FlipX
	} else {
		s.t.FlipY = !s.t.FlipY
	}
	s.syncOrientation(false)
	imagePreviewClampPan(&s.t, s.curW, s.curH, o.w, o.h)
	o.emitTransform(action)
	if !o.open || o.session != s {
		return
	}
	o.hoverHit = imgHitNone
	o.updateCursor()
	o.invalidate()
}

func (o *imagePreviewOverlay) applyReset(action ImageTransformAction) {
	s := o.session
	if s == nil || !imagePreviewTransformDirty(s.t, s.cfg.resetScale()) {
		return
	}
	s.t = imagePreviewResetTransform(s.cfg)
	s.syncOrientation(false)
	o.emitTransform(action)
	if !o.open || o.session != s {
		return
	}
	o.hoverHit = imgHitNone
	o.updateCursor()
	o.invalidate()
}

func (o *imagePreviewOverlay) triggerAction(a ImageTransformAction) {
	s := o.session
	if s == nil {
		return
	}
	switch a {
	case ImageActionZoomIn:
		o.zoomBy(1+s.cfg.scaleStep, a, float64(o.w)/2, float64(o.h)/2)
	case ImageActionZoomOut:
		o.zoomBy(1/(1+s.cfg.scaleStep), a, float64(o.w)/2, float64(o.h)/2)
	case ImageActionRotateLeft:
		o.rotateBy(-90, a)
	case ImageActionRotateRight:
		o.rotateBy(90, a)
	case ImageActionFlipX:
		o.flip(true, a)
	case ImageActionFlipY:
		o.flip(false, a)
	case ImageActionReset:
		o.applyReset(a)
	}
}

func (o *imagePreviewOverlay) closeRect() xc.RECT {
	return xc.RECT{
		Left:   o.w - imgPrevPad - imgPrevBtnSize,
		Top:    imgPrevPadTop,
		Right:  o.w - imgPrevPad,
		Bottom: imgPrevPadTop + imgPrevBtnSize,
	}
}

func (o *imagePreviewOverlay) navRects() (prev, next xc.RECT, ok bool) {
	if o.session == nil || len(o.session.entries) <= 1 {
		return prev, next, false
	}
	y := (o.h - imgPrevBtnSize) / 2
	prev = xc.RECT{Left: imgPrevPad, Top: y, Right: imgPrevPad + imgPrevBtnSize, Bottom: y + imgPrevBtnSize}
	next = xc.RECT{Left: o.w - imgPrevPad - imgPrevBtnSize, Top: y, Right: o.w - imgPrevPad, Bottom: y + imgPrevBtnSize}
	return prev, next, true
}

func (o *imagePreviewOverlay) toolbarLayout() (xc.RECT, []xc.RECT, []ImageTransformAction) {
	s := o.session
	if s == nil {
		return xc.RECT{}, nil, nil
	}
	acts := imagePreviewActions(s.t, s.cfg)
	bar, rects := imagePreviewToolbarLayout(o.w, o.h, acts)
	return bar, rects, acts
}

func (o *imagePreviewOverlay) hitAt(x, y int32) imgPrevHit {
	if o.session == nil {
		return imgHitNone
	}
	if imgPointInRect(x, y, o.closeRect()) {
		return imgHitClose
	}
	if prev, next, ok := o.navRects(); ok {
		if imgPointInRect(x, y, prev) {
			return imgHitPrev
		}
		if imgPointInRect(x, y, next) {
			return imgHitNext
		}
	}
	bar, rects, acts := o.toolbarLayout()
	if imgPointInRect(x, y, bar) {
		for i, rc := range rects {
			if i < len(acts) && imgPointInRect(x, y, rc) {
				return imgHitOfAction(acts[i])
			}
		}
		return imgHitToolbar
	}
	return imgHitNone
}

func (o *imagePreviewOverlay) hitEnabled(hit imgPrevHit) bool {
	s := o.session
	if s == nil {
		return false
	}
	switch hit {
	case imgHitClose:
		return true
	case imgHitPrev:
		return o.canStep(-1)
	case imgHitNext:
		return o.canStep(1)
	case imgHitToolbar, imgHitNone:
		return false
	}
	a, ok := hit.action()
	if !ok {
		return false
	}
	switch a {
	case ImageActionZoomOut:
		return s.t.Scale > s.cfg.minScale+1e-6
	case ImageActionZoomIn:
		return s.t.Scale < s.cfg.maxScale-1e-6
	case ImageActionReset:
		return imagePreviewTransformDirty(s.t, s.cfg.resetScale())
	}
	return true
}

func (o *imagePreviewOverlay) hitImage(x, y int32) bool {
	s := o.session
	if s == nil || s.curW <= 0 || s.curH <= 0 {
		return false
	}
	rx, ry, rw, rh := imagePreviewDisplayRect(&s.t, s.curW, s.curH, o.w, o.h)
	if rw <= 0 || rh <= 0 {
		return false
	}
	fx, fy := float64(x), float64(y)
	return fx >= rx && fx < rx+rw && fy >= ry && fy < ry+rh
}

// canPan 报告当前图片是否可拖拽: 只要 movable 开着且图片位图有效就允许(含 scale=1 的小图,
// 可在视口留白内移动; 不再要求图片先放大到超出视口, 否则默认倍率下按住图片完全不动).
func (o *imagePreviewOverlay) canPan() bool {
	s := o.session
	return s != nil && s.cfg.movable && s.curW > 0 && s.curH > 0
}

func (o *imagePreviewOverlay) updateCursor() {
	if o == nil || o.destroyed || o.ele == nil || !o.open {
		if o != nil && o.ele != nil && !o.destroyed {
			o.ele.SetCursor(0)
		}
		return
	}
	if o.dragging || (o.hoverHit == imgHitNone && o.overImage && o.canPan()) {
		o.ele.SetCursor(linkCursor())
		return
	}
	if o.hoverHit != imgHitNone && o.hitEnabled(o.hoverHit) {
		o.ele.SetCursor(linkCursor())
		return
	}
	o.ele.SetCursor(0)
}

func (o *imagePreviewOverlay) updateHoverAt(x, y int32) {
	hit := o.hitAt(x, y)
	over := hit == imgHitNone && o.hitImage(x, y)
	if hit == o.hoverHit && over == o.overImage {
		return
	}
	o.hoverHit = hit
	o.overImage = over
	if o.ele != nil && !o.destroyed {
		if (hit != imgHitNone && o.hitEnabled(hit)) || (over && o.canPan()) {
			o.ele.SetCursor(linkCursor())
		} else if !o.dragging {
			o.ele.SetCursor(0)
		}
	}
	o.invalidate()
}

func (o *imagePreviewOverlay) onDown(hEle int, nFlags int, pPt *xc.POINT, pbHandled *bool) int {
	if !o.open || o.destroyed || o.session == nil || pPt == nil {
		return 0
	}
	if pbHandled != nil {
		*pbHandled = true
	}
	o.pressedHit = imgHitNone
	o.maskPress = false
	o.dragArmed = false
	o.dragging = false
	if hit := o.hitAt(pPt.X, pPt.Y); hit != imgHitNone {
		o.pressedHit = hit
		return 0
	}
	if o.hitImage(pPt.X, pPt.Y) {
		if o.canPan() {
			o.dragArmed = true
			o.dragging = false
			o.overImage = true
			o.dragStartX, o.dragStartY = pPt.X, pPt.Y
			o.dragOrigX, o.dragOrigY = o.session.t.X, o.session.t.Y
			if o.ele != nil {
				o.ele.SetCapture(true)
			}
		}
		return 0
	}
	o.maskPress = true
	return 0
}

func (o *imagePreviewOverlay) onUp(hEle int, nFlags int, pPt *xc.POINT, pbHandled *bool) int {
	if !o.open || o.destroyed || o.session == nil {
		return 0
	}
	if pbHandled != nil {
		*pbHandled = true
	}
	if o.dragging || o.dragArmed {
		o.endDrag()
		if pPt != nil {
			o.updateHoverAt(pPt.X, pPt.Y)
		}
		return 0
	}
	if pressed := o.pressedHit; pressed != imgHitNone {
		o.pressedHit = imgHitNone
		if pPt != nil && o.hitAt(pPt.X, pPt.Y) == pressed && o.hitEnabled(pressed) {
			o.triggerHit(pressed)
		} else if pPt != nil {
			o.updateHoverAt(pPt.X, pPt.Y)
		} else {
			o.invalidate()
		}
		return 0
	}
	if o.maskPress {
		o.maskPress = false
		if pPt != nil && o.hitAt(pPt.X, pPt.Y) == imgHitNone && !o.hitImage(pPt.X, pPt.Y) {
			if s := o.session; s != nil && s.cfg.maskClosable {
				o.close()
				return 0
			}
		}
		if pPt != nil {
			o.updateHoverAt(pPt.X, pPt.Y)
		}
		return 0
	}
	if pPt != nil {
		o.updateHoverAt(pPt.X, pPt.Y)
	}
	return 0
}

func (o *imagePreviewOverlay) triggerHit(hit imgPrevHit) {
	switch hit {
	case imgHitClose:
		o.close()
	case imgHitPrev:
		o.step(-1, ImageActionPrev)
	case imgHitNext:
		o.step(1, ImageActionNext)
	default:
		if a, ok := hit.action(); ok {
			o.triggerAction(a)
		}
	}
}

func (o *imagePreviewOverlay) endDrag() {
	o.dragArmed = false
	o.dragging = false
	if o.ele != nil && !o.destroyed {
		o.ele.SetCapture(false)
	}
}

func (o *imagePreviewOverlay) onMove(hEle int, nFlags int, pPt *xc.POINT, pbHandled *bool) int {
	if !o.open || o.destroyed || o.session == nil || pPt == nil {
		return 0
	}
	if o.dragArmed || o.dragging {
		if nFlags&1 == 0 { // 左键已松开(窗口外松手拿不到 UP)
			o.endDrag()
			return 0
		}
		dx := pPt.X - o.dragStartX
		dy := pPt.Y - o.dragStartY
		if !o.dragging {
			if imgAbs32(dx) < 2 && imgAbs32(dy) < 2 {
				return 0
			}
			o.dragging = true
			o.hoverHit = imgHitNone
			o.updateCursor()
		}
		s := o.session
		oldX, oldY := s.t.X, s.t.Y
		s.t.X = o.dragOrigX + float64(dx)
		s.t.Y = o.dragOrigY + float64(dy)
		imagePreviewClampPan(&s.t, s.curW, s.curH, o.w, o.h)
		if s.t.X != oldX || s.t.Y != oldY {
			o.emitTransform(ImageActionMove)
			if !o.open || o.session != s {
				return 0
			}
			o.invalidate()
		}
		return 0
	}
	o.updateHoverAt(pPt.X, pPt.Y)
	return 0
}

func (o *imagePreviewOverlay) onLeave(hEle, hEleStay int, pbHandled *bool) int {
	if !o.open || o.destroyed || o.dragging {
		return 0
	}
	if o.hoverHit != imgHitNone || o.overImage {
		o.hoverHit = imgHitNone
		o.overImage = false
		if o.ele != nil {
			o.ele.SetCursor(0)
		}
		o.invalidate()
	}
	return 0
}

func (o *imagePreviewOverlay) onDoubleClick(hEle int, nFlags int, pPt *xc.POINT, pbHandled *bool) int {
	if !o.open || o.destroyed || o.session == nil || pPt == nil {
		return 0
	}
	// xcgui 的第二次按下只发 LButtonDBClick(不再发 LButtonDown): 落在工具栏 / 箭头 / 关闭钮
	// 上就是"连点两下", 必须当作第二次点击执行一次动作, 否则连点会隔一次失效。
	if hit := o.hitAt(pPt.X, pPt.Y); hit != imgHitNone {
		if pbHandled != nil {
			*pbHandled = true
		}
		o.pressedHit = imgHitNone
		o.maskPress = false
		o.dragArmed = false
		o.dragging = false
		if o.hitEnabled(hit) {
			o.triggerHit(hit)
		}
		return 0
	}
	if !o.hitImage(pPt.X, pPt.Y) {
		return 0
	}
	if pbHandled != nil {
		*pbHandled = true
	}
	o.pressedHit = imgHitNone
	o.maskPress = false
	o.dragging = false
	o.dragArmed = false
	o.endDrag()
	base := o.session.cfg.resetScale()
	if imagePreviewTransformDirty(o.session.t, base) {
		o.applyReset(ImageActionDoubleClick)
	} else {
		o.zoomBy(1+o.session.cfg.scaleStep, ImageActionDoubleClick, float64(pPt.X), float64(pPt.Y))
	}
	return 0
}

func (o *imagePreviewOverlay) onWheel(hEle int, nFlags int, pPt *xc.POINT, pbHandled *bool) int {
	if !o.open || o.destroyed || o.session == nil {
		return 0
	}
	if pbHandled != nil {
		*pbHandled = true
	}
	if pPt == nil || !o.session.cfg.wheel {
		return 0
	}
	delta := int32(int16(uint16(uint32(nFlags) >> 16)))
	if delta == 0 {
		return 0
	}
	factor := math.Pow(1.1, float64(delta)/120.0)
	o.zoomBy(factor, ImageActionWheel, float64(pPt.X), float64(pPt.Y))
	return 0
}

// ===== 绘制 =====

func (o *imagePreviewOverlay) onPaint(hEle int, hDraw int, pbHandled *bool) int {
	p := xui.BeginPaint(hEle, hDraw)
	if p == nil {
		return 0
	}
	*pbHandled = true
	s := o.session
	if s == nil {
		return 0
	}
	o.w, o.h = p.W(), p.H()
	w, h := o.w, o.h
	if w <= 0 || h <= 0 {
		return 0
	}
	t := xui.Current()

	// 遮罩(固定黑色, 不随主题变化)
	if s.cfg.mask {
		a := byte(s.cfg.maskAlpha*255 + 0.5)
		if a > 0 {
			p.FillRound(&p.Rc, xui.RGBA(0, 0, 0, a), 0)
		}
	}

	// 图片
	if s.handle != 0 && s.curW > 0 && s.curH > 0 {
		rx, ry, rw, rh := imagePreviewDisplayRect(&s.t, s.curW, s.curH, w, h)
		if rw > 0.5 && rh > 0.5 {
			p.Draw.XDraw_ImageEx(s.handle,
				int32(math.Round(rx)), int32(math.Round(ry)),
				int32(math.Round(rw)), int32(math.Round(rh)))
		}
	}

	// 左上计数(组预览)
	if len(s.entries) > 1 {
		imgSetFont(p, t, 14, true)
		tr := xc.RECT{Left: imgPrevPad, Top: imgPrevPadTop - 2, Right: imgPrevPad + 140, Bottom: imgPrevPadTop + 26}
		txtColor := xui.RGBA(255, 255, 255, 235)
		p.Text(fmt.Sprintf("%d / %d", s.current+1, len(s.entries)), &tr, txtColor,
			xcc.TextAlignFlag_Left|xcc.TextAlignFlag_Vcenter)
	}

	// 关闭钮
	o.paintIconButton(p, o.closeRect(), icons.IconX, 20, o.hoverHit == imgHitClose && o.hitEnabled(imgHitClose), true)

	// 左右切换箭头
	if prev, next, ok := o.navRects(); ok {
		o.paintNavButton(p, prev, icons.IconChevronLeft, o.hitEnabled(imgHitPrev), o.hoverHit == imgHitPrev)
		o.paintNavButton(p, next, icons.IconChevronRight, o.hitEnabled(imgHitNext), o.hoverHit == imgHitNext)
	}

	// 底部工具栏
	bar, rects, acts := o.toolbarLayout()
	if len(rects) > 0 {
		p.FillRound(&bar, xui.RGBA(0, 0, 0, 200), imgPrevToolbarH/2)
		p.StrokeRound(&bar, xui.RGBA(255, 255, 255, 26), imgPrevToolbarH/2, 1)
		for i, a := range acts {
			hit := imgHitOfAction(a)
			enabled := o.hitEnabled(hit)
			hovered := o.hoverHit == hit && enabled
			rc := rects[i]
			if hovered {
				bg := xui.RGBA(255, 255, 255, 34)
				p.FillRound(&rc, bg, imgPrevToolbarBtn/2)
			}
			icon := imgPreviewActionIcon(a)
			if icon == "" {
				continue
			}
			alpha := byte(64)
			if enabled {
				if hovered {
					alpha = 242
				} else {
					alpha = 166
				}
			}
			size := int32(18)
			ir := imgCenteredRect(rc, size, size, 0)
			p.Icon(icon, &ir, xui.RGBA(255, 255, 255, alpha), 2)
		}
	}
	return 0
}

// paintIconButton 画关闭钮: 44 热区, 悬停时出现半透明白底圆, 中心图标 size 大小。
func (o *imagePreviewOverlay) paintIconButton(p *xui.Painter, rc xc.RECT, icon string, size int32, hovered bool, alwaysVisible bool) {
	if hovered {
		bg := xui.RGBA(255, 255, 255, 38)
		p.FillRound(&rc, bg, imgPrevBtnSize/2)
	}
	alpha := byte(220)
	if !alwaysVisible {
		alpha = 80
	}
	ir := imgCenteredRect(rc, size, size, 0)
	p.Icon(icon, &ir, xui.RGBA(255, 255, 255, alpha), 2)
}

func (o *imagePreviewOverlay) paintNavButton(p *xui.Painter, rc xc.RECT, icon string, enabled, hovered bool) {
	var bg xui.Color
	switch {
	case !enabled:
		bg = xui.RGBA(0, 0, 0, 70)
	case hovered:
		bg = xui.RGBA(255, 255, 255, 54)
	default:
		bg = xui.RGBA(0, 0, 0, 130)
	}
	p.FillRound(&rc, bg, imgPrevBtnSize/2)
	alpha := byte(80)
	if enabled {
		if hovered {
			alpha = 245
		} else {
			alpha = 215
		}
	}
	ir := imgCenteredRect(rc, 22, 22, 0)
	p.Icon(icon, &ir, xui.RGBA(255, 255, 255, alpha), 2)
}
