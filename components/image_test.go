package ui

import (
	"image"
	"math"
	"testing"

	"github.com/twgh/xcgui/xc"
)

func testNRGBA(w, h int) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			i := y*img.Stride + x*4
			img.Pix[i] = byte(x + 1)
			img.Pix[i+1] = byte(y + 1)
			img.Pix[i+2] = 200
			img.Pix[i+3] = 255
		}
	}
	return img
}

func TestImagePreviewFitSize(t *testing.T) {
	// 小图不放大(scale=1 即 1:1)
	fw, fh := imagePreviewFitSize(100, 50, 1000, 700)
	if fw != 100 || fh != 50 {
		t.Fatalf("小图 fit = %v×%v, want 100×50", fw, fh)
	}
	// 大图按适配区(1000-96=904, 700-56-88=556)等比缩小
	fw, fh = imagePreviewFitSize(2000, 1000, 1000, 700)
	if math.Abs(fw-904) > 0.01 || math.Abs(fh-452) > 0.01 {
		t.Fatalf("大图 fit = %v×%v, want 904×452", fw, fh)
	}
	// 竖图受高度限制: 适配区高 = 700-88-88 = 524 → 524/2000
	fw, fh = imagePreviewFitSize(1000, 2000, 1000, 700)
	if math.Abs(fh-524) > 0.01 || math.Abs(fw-262) > 0.01 {
		t.Fatalf("竖图 fit = %v×%v, want 262×524", fw, fh)
	}
	// 非法尺寸返回 0
	if fw, fh := imagePreviewFitSize(0, 100, 1000, 700); fw != 0 || fh != 0 {
		t.Fatalf("零尺寸 fit = %v×%v, want 0×0", fw, fh)
	}
}

func TestImagePreviewDisplayRectAndPan(t *testing.T) {
	tr := ImageTransform{Scale: 1}
	x, y, w, h := imagePreviewDisplayRect(&tr, 800, 400, 1000, 700)
	if x != 100 || y != 150 || w != 800 || h != 400 {
		t.Fatalf("居中显示 = (%v,%v) %v×%v, want (100,150) 800×400", x, y, w, h)
	}
	// scale=2 仍居中
	tr.Scale = 2
	x, y, w, h = imagePreviewDisplayRect(&tr, 800, 400, 1000, 700)
	if x != -300 || y != -50 || w != 1600 || h != 800 {
		t.Fatalf("2x 显示 = (%v,%v) %v×%v, want (-300,-50) 1600×800", x, y, w, h)
	}

	// scale=1 小图可在视口留白内拖动: 800×400 在 1000×700 里 X 余量 100 / Y 余量 150
	tr = ImageTransform{Scale: 1, X: 80, Y: -40}
	imagePreviewClampPan(&tr, 800, 400, 1000, 700)
	if tr.X != 80 || tr.Y != -40 {
		t.Fatalf("scale=1 留白内平移 = (%v,%v), want (80,-40)", tr.X, tr.Y)
	}
	tr = ImageTransform{Scale: 1, X: 999, Y: -999}
	imagePreviewClampPan(&tr, 800, 400, 1000, 700)
	if tr.X != 100 || tr.Y != -150 {
		t.Fatalf("scale=1 越界平移 = (%v,%v), want (100,-150)", tr.X, tr.Y)
	}
	// scale=2: 显示 1600×800, 视口 1000×700 → X 上限 300, Y 上限 50
	tr = ImageTransform{Scale: 2, X: 999, Y: -999}
	imagePreviewClampPan(&tr, 800, 400, 1000, 700)
	if tr.X != 300 || tr.Y != -50 {
		t.Fatalf("2x 平移 = (%v,%v), want (300,-50)", tr.X, tr.Y)
	}
	// 只有水平超出时, 垂直方向在视口留白内仍可移动(Y 显示 800 < 视口 1000 → 余量 100)
	tr = ImageTransform{Scale: 2, X: 999, Y: 80}
	imagePreviewClampPan(&tr, 800, 400, 1000, 1000)
	if tr.X != 300 || tr.Y != 80 {
		t.Fatalf("仅水平超出平移 = (%v,%v), want (300,80)", tr.X, tr.Y)
	}
}

func TestImagePreviewScaleAbout(t *testing.T) {
	// 以视口中心缩放: 平移按倍数放大
	tr := ImageTransform{Scale: 1, X: 0, Y: 0}
	if !imagePreviewScaleAbout(&tr, 2, 500, 350, 1000, 700, 1, 50) {
		t.Fatal("缩放应生效")
	}
	if tr.Scale != 2 || tr.X != 0 || tr.Y != 0 {
		t.Fatalf("中心缩放后 = %+v", tr)
	}
	// 以指针 (600,350) 为锚点放大 2 倍: 光标下的图像点保持不动
	tr = ImageTransform{Scale: 1, X: 0, Y: 0}
	imagePreviewScaleAbout(&tr, 2, 600, 350, 1000, 700, 1, 50)
	// 原图中心在 (500,350); 新中心 = 锚点 + 2*(中心-锚点) = (600-200, 350) = (400,350)
	// → pan X = 400-500 = -100
	if math.Abs(tr.Scale-2) > 1e-9 || math.Abs(tr.X+100) > 1e-9 || math.Abs(tr.Y) > 1e-9 {
		t.Fatalf("锚点缩放后 = %+v, want scale=2 x=-100 y=0", tr)
	}
	// 达到上限时不再变化
	tr = ImageTransform{Scale: 50, X: 0, Y: 0}
	if imagePreviewScaleAbout(&tr, 1.5, 500, 350, 1000, 700, 1, 50) {
		t.Fatal("已达上限不应变化")
	}
	// 达到下限时不再变化
	tr = ImageTransform{Scale: 1, X: 0, Y: 0}
	if imagePreviewScaleAbout(&tr, 0.5, 500, 350, 1000, 700, 1, 50) {
		t.Fatal("已达下限不应变化")
	}
}

func TestImagePreviewTransformActions(t *testing.T) {
	if got := ImageActionFlipY.String(); got != "flipY" {
		t.Fatalf("String = %q", got)
	}
	if got := ImageActionReset.String(); got != "reset" {
		t.Fatalf("String = %q", got)
	}
	if got := ImageTransformAction(99).String(); got != "" {
		t.Fatalf("未知动作 String = %q, want 空", got)
	}

	cfg := defaultImagePreviewConfig()
	cfg.normalize()
	tr := imagePreviewResetTransform(cfg)
	acts := imagePreviewActions(tr, cfg)
	// 复位钮常驻: 无论是否变换, 工具栏始终 7 个按钮(位置不随变换跳变)
	if len(acts) != 7 || acts[6] != ImageActionReset {
		t.Fatalf("工具栏动作应固定为 6+1 个且末项为 Reset: %v", acts)
	}
	tr.Scale = 2
	if acts2 := imagePreviewActions(tr, cfg); len(acts2) != 7 || acts2[6] != ImageActionReset {
		t.Fatalf("变换后动作列表应保持不变: %v", acts2)
	}
	tr.Scale = 1
	tr.FlipX = true
	if len(imagePreviewActions(tr, cfg)) != 7 {
		t.Fatal("翻转后动作列表应保持不变")
	}
	tr.FlipX = false
	tr.Rotate = 90
	if len(imagePreviewActions(tr, cfg)) != 7 {
		t.Fatal("旋转后动作列表应保持不变")
	}
	tr.Rotate = 0
	tr.X = 3
	if len(imagePreviewActions(tr, cfg)) != 7 {
		t.Fatal("平移后动作列表应保持不变")
	}
}

func TestImagePreviewConfigOptions(t *testing.T) {
	cfg := defaultImagePreviewConfig()
	if cfg.minScale != 1 || cfg.maxScale != 50 || cfg.scaleStep != 0.5 ||
		!cfg.movable || !cfg.wheel || !cfg.mask || cfg.maskAlpha != 0.85 ||
		!cfg.maskClosable || !cfg.closeOnEsc {
		t.Fatalf("默认预览配置 = %+v", cfg)
	}
	WithImagePreviewMinScale(0.5)(&cfg)
	WithImagePreviewMaxScale(4)(&cfg)
	WithImagePreviewScaleStep(0.25)(&cfg)
	WithImagePreviewMovable(false)(&cfg)
	WithImagePreviewWheel(false)(&cfg)
	WithImagePreviewMask(false)(&cfg)
	WithImagePreviewMaskAlpha(0.4)(&cfg)
	WithImagePreviewMaskClosable(false)(&cfg)
	WithImagePreviewCloseOnEsc(false)(&cfg)
	cfg.normalize()
	if cfg.minScale != 0.5 || cfg.maxScale != 4 || cfg.scaleStep != 0.25 ||
		cfg.movable || cfg.wheel || cfg.mask || cfg.maskAlpha != 0.4 ||
		cfg.maskClosable || cfg.closeOnEsc {
		t.Fatalf("选项未生效: %+v", cfg)
	}
	if got := cfg.resetScale(); got != 1 {
		t.Fatalf("resetScale = %v, want 1", got)
	}
	// max < min 时夹到 min; 非法值忽略 / 透明度夹紧
	cfg = defaultImagePreviewConfig()
	WithImagePreviewMinScale(3)(&cfg)
	WithImagePreviewMaxScale(1)(&cfg)
	WithImagePreviewMinScale(-1)(&cfg)
	WithImagePreviewScaleStep(0)(&cfg)
	WithImagePreviewMaskAlpha(2)(&cfg)
	cfg.normalize()
	if cfg.minScale != 3 || cfg.maxScale != 3 || cfg.scaleStep != 0.5 || cfg.maskAlpha != 1 {
		t.Fatalf("夹紧后配置 = %+v", cfg)
	}
	if got := cfg.resetScale(); got != 3 {
		t.Fatalf("min=3 时 resetScale = %v, want 3", got)
	}
}

func TestImageOptionsAndGroup(t *testing.T) {
	im := &Image{fit: ImageFitContain, previewEnabled: true}
	WithImageAlt("风景")(im)
	WithImageFit(ImageFitCover)(im)
	WithImagePlaceholder(ImagePlaceholderProgress)(im)
	WithImageRadius(12)(im)
	WithImageRadius(-5)(im)
	WithImagePreview(false)(im)
	WithImageFallback("fallback.png")(im)
	WithImagePreviewOptions(WithImagePreviewMaxScale(3), WithImagePreviewScaleStep(0.2))(im)
	if im.alt != "风景" || im.fit != ImageFitCover || im.placeholder != ImagePlaceholderProgress ||
		im.radius != 0 || im.previewEnabled || im.fallbackPath != "fallback.png" {
		t.Fatalf("Image 选项未生效: %+v", im)
	}
	cfg := im.resolvePreviewConfig()
	if cfg.maxScale != 3 || cfg.scaleStep != 0.2 || cfg.minScale != 1 {
		t.Fatalf("单图预览配置 = %+v", cfg)
	}
	// 组配置 + 单图覆盖
	g := NewImageGroup(WithImagePreviewMaxScale(8), WithImagePreviewMaskAlpha(0.6))
	WithImageGroup(g)(im)
	cfg = im.resolvePreviewConfig()
	if cfg.maxScale != 3 || cfg.maskAlpha != 0.6 {
		t.Fatalf("组合配置 = %+v, want max=3(单图覆盖) alpha=0.6(组)", cfg)
	}
	if g.Count() != 0 || g.Current() != -1 || g.IsOpen() {
		t.Fatalf("空组初始状态错误: count=%d current=%d open=%v", g.Count(), g.Current(), g.IsOpen())
	}
	// nil 保护
	var nilIm *Image
	if nilIm.Alt() != "" || nilIm.Fit() != ImageFitContain || nilIm.Loaded() || nilIm.IsPreviewOpen() ||
		nilIm.Progress() != 0 || nilIm.PreviewEnabled() || nilIm.Radius() != 0 || nilIm.Group() != nil {
		t.Fatal("nil Image 取值应返回零值")
	}
	var nilG *ImageGroup
	if nilG.Count() != 0 || nilG.Current() != -1 || nilG.IsOpen() {
		t.Fatal("nil ImageGroup 取值应返回零值")
	}
}

func TestImageRoundCoverage(t *testing.T) {
	// 直角矩形: 内部 1 外部 0
	if c := imgRoundCoverage(10, 10, 20, 20, 0); c != 1 {
		t.Fatalf("直角内部 = %v", c)
	}
	if c := imgRoundCoverage(21, 10, 20, 20, 0); c != 0 {
		t.Fatalf("直角外部 = %v", c)
	}
	// 圆角: 中心 1, 角点 0, 边缘抗锯齿在 (0,1)
	if c := imgRoundCoverage(50, 50, 100, 100, 16); c != 1 {
		t.Fatalf("中心 = %v, want 1", c)
	}
	if c := imgRoundCoverage(1, 1, 100, 100, 16); c != 0 {
		t.Fatalf("角点 = %v, want 0", c)
	}
	if c := imgRoundCoverage(0.5, 0.5, 100, 100, 16); c < 0 || c > 1 {
		t.Fatalf("边缘覆盖 = %v, 应在 0..1", c)
	}
}

func TestImageRenderBitmapFit(t *testing.T) {
	src := testNRGBA(4, 2) // 宽 4 高 2
	// Fill: 4×2 拉到 8×8, 每像素取源色; 不透明中心
	data := imgRenderBitmap(src, 8, 8, ImageFitFill, 0)
	if len(data) != 8*8*4 {
		t.Fatalf("位图长度 = %d", len(data))
	}
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			i := (y*8 + x) * 4
			if data[i+3] != 255 {
				t.Fatalf("Fill 像素 (%d,%d) alpha=%d, want 255", x, y, data[i+3])
			}
		}
	}
	// Contain: 4×2 放进 8×8 → 内容 8×4 居中(y=2..5), 上下留白透明
	data = imgRenderBitmap(src, 8, 8, ImageFitContain, 0)
	if data[(0*8+4)*4+3] != 0 {
		t.Fatal("Contain 顶部留白应透明")
	}
	if data[(4*8+4)*4+3] != 255 {
		t.Fatal("Contain 内容区应不透明")
	}
	// Cover: 4×2 铺满 8×8 → 全幅不透明
	data = imgRenderBitmap(src, 8, 8, ImageFitCover, 0)
	if data[(0*8+0)*4+3] != 255 || data[(7*8+7)*4+3] != 255 {
		t.Fatal("Cover 应铺满")
	}
	// 圆角: 角点透明、中心不透明
	data = imgRenderBitmap(src, 20, 20, ImageFitFill, 8)
	if data[0] != 0 || data[3] != 0 {
		t.Fatal("圆角角点应透明")
	}
	if data[(10*20+10)*4+3] != 255 {
		t.Fatal("圆角中心应不透明")
	}
	// 源图 nil 返回全透明, 不 panic
	data = imgRenderBitmap(nil, 4, 4, ImageFitContain, 0)
	if len(data) != 4*4*4 || data[3] != 0 {
		t.Fatal("nil 源图应返回全透明位图")
	}
}

func TestImageRotateFlipPixels(t *testing.T) {
	src := testNRGBA(3, 2)
	// 无旋转无翻转返回原指针
	if got := imgRotateFlipPixels(src, 0, false, false); got != src {
		t.Fatal("恒等变换应直接返回原图")
	}
	// 顺时针 90°: 3×2 → 2×3; 源 (0,0) 跑去目标 (1,0) (右上角)
	got := imgRotateFlipPixels(src, 1, false, false)
	if got.Rect.Dx() != 2 || got.Rect.Dy() != 3 {
		t.Fatalf("90° 尺寸 = %d×%d, want 2×3", got.Rect.Dx(), got.Rect.Dy())
	}
	if got.Pix[4] != src.Pix[0] || got.Pix[5] != src.Pix[1] || got.Pix[6] != src.Pix[2] {
		t.Fatalf("90° 右上角像素 = %v, want 源左上 %v", got.Pix[4:8], src.Pix[:4])
	}
	// 源 (2,0) → 目标 (1,2) (右下角)
	si := 0*src.Stride + 2*4
	di := 2*got.Stride + 1*4
	if got.Pix[di] != src.Pix[si] || got.Pix[di+1] != src.Pix[si+1] {
		t.Fatal("90° 右下角像素映射错误")
	}
	// 180°: 尺寸不变, 左上 = 源右下
	got = imgRotateFlipPixels(src, 2, false, false)
	if got.Rect.Dx() != 3 || got.Rect.Dy() != 2 {
		t.Fatal("180° 尺寸应不变")
	}
	si = 1*src.Stride + 2*4
	if got.Pix[0] != src.Pix[si] || got.Pix[1] != src.Pix[si+1] {
		t.Fatal("180° 左上应等于源右下")
	}
	// 270°: 3×2 → 2×3; 源 (0,0) → 目标 (0,1) (左下角)
	got = imgRotateFlipPixels(src, 3, false, false)
	if got.Rect.Dx() != 2 || got.Rect.Dy() != 3 {
		t.Fatalf("270° 尺寸 = %d×%d, want 2×3", got.Rect.Dx(), got.Rect.Dy())
	}
	di = 2*got.Stride + 0*4
	if got.Pix[di] != src.Pix[0] || got.Pix[di+1] != src.Pix[1] {
		t.Fatal("270° 左下应等于源左上")
	}
	// 水平翻转: (0,0) 与 (2,0) 互换
	got = imgRotateFlipPixels(src, 0, true, false)
	if got.Pix[0] != src.Pix[2*4] || got.Pix[1] != src.Pix[2*4+1] {
		t.Fatal("水平翻转后左上应等于源右上")
	}
	// 垂直翻转: 3×2, (0,0) 与 (0,1) 互换
	got = imgRotateFlipPixels(src, 0, false, true)
	si = 1*src.Stride + 0*4
	if got.Pix[0] != src.Pix[si] || got.Pix[1] != src.Pix[si+1] {
		t.Fatal("垂直翻转后左上应等于源左下")
	}
	// 旋转 + 翻转组合: 先旋转 90° 再水平翻转(屏幕轴)
	got = imgRotateFlipPixels(src, 1, true, false)
	if got.Rect.Dx() != 2 || got.Rect.Dy() != 3 {
		t.Fatalf("旋转+翻转尺寸 = %d×%d", got.Rect.Dx(), got.Rect.Dy())
	}
	si = 0*src.Stride + 0*4
	di = 0*got.Stride + 1*4 // 水平翻转后源左上应落在右上
	if got.Pix[di] != src.Pix[si] {
		t.Fatal("90°+水平翻转后源左上应在目标右上")
	}
}

func TestImagePreviewToolbarLayout(t *testing.T) {
	acts := []ImageTransformAction{ImageActionFlipY, ImageActionFlipX, ImageActionRotateLeft, ImageActionRotateRight, ImageActionZoomOut, ImageActionZoomIn}
	bar, rects := imagePreviewToolbarLayout(1000, 700, acts)
	if len(rects) != len(acts) {
		t.Fatalf("按钮数 = %d, want %d", len(rects), len(acts))
	}
	// 宽 = 2*8 + 6*32 + 5*4 = 228, 居中 x0 = 386
	if bar.Right-bar.Left != 228 || bar.Left != 386 || bar.Bottom != 700-20 || bar.Top != 700-20-44 {
		t.Fatalf("工具栏 = %+v", bar)
	}
	for i := 1; i < len(rects); i++ {
		if rects[i].Left != rects[i-1].Right+4 {
			t.Fatalf("按钮 %d 左缘 = %d, 期望紧接上一按钮 + 4", i, rects[i].Left)
		}
	}
	// 7 个动作(含 Reset)加宽 36
	bar2, rects2 := imagePreviewToolbarLayout(1000, 700, append(acts, ImageActionReset))
	if len(rects2) != 7 || bar2.Right-bar2.Left != 228+36 {
		t.Fatalf("7 动作工具栏宽 = %d", bar2.Right-bar2.Left)
	}
}

func TestImagePreviewHitGeometry(t *testing.T) {
	o := &imagePreviewOverlay{
		w: 1000, h: 700,
		hoverHit: imgHitNone,
		session: &imagePreviewSession{
			entries: []imagePreviewEntry{{groupIndex: 0}, {groupIndex: 1}},
			current: 0,
			cfg:     defaultImagePreviewConfig(),
			t:       ImageTransform{Scale: 1},
			curW:    800, curH: 400,
		},
	}
	// 关闭钮右上角 44 热区
	cr := o.closeRect()
	if !imgPointInRect(cr.Left+2, cr.Top+2, cr) || imgPointInRect(cr.Left-1, cr.Top, cr) {
		t.Fatal("关闭钮热区不正确")
	}
	if hit := o.hitAt(cr.Left+2, cr.Top+2); hit != imgHitClose {
		t.Fatalf("关闭钮命中 = %v, want Close", hit)
	}
	// 组内 2 张: 左右切换箭头, 第一张时 Prev 禁用
	prev, next, ok := o.navRects()
	if !ok {
		t.Fatal("多图应有切换箭头")
	}
	if o.hitAt(prev.Left+2, prev.Top+2) != imgHitPrev || o.hitEnabled(imgHitPrev) {
		t.Fatal("第一张时 Prev 应命中但禁用")
	}
	if o.hitAt(next.Left+2, next.Top+2) != imgHitNext || !o.hitEnabled(imgHitNext) {
		t.Fatal("第一张时 Next 应命中且可用")
	}
	// 工具栏: 初始不显示 Reset; 缩放后显示 Reset
	zoomOutHit := imgHitOfAction(ImageActionZoomOut)
	if o.hitEnabled(zoomOutHit) || !o.hitEnabled(imgHitOfAction(ImageActionZoomIn)) {
		t.Fatal("scale=1 时 ZoomOut 应禁用(已达 minScale) / ZoomIn 应可用")
	}
	// 复位钮常驻但无变换时禁用(变暗不可点)
	resetHit := imgHitOfAction(ImageActionReset)
	if o.hitEnabled(resetHit) {
		t.Fatal("无变换时 Reset 应禁用")
	}
	o.session.t.Scale = 2
	if !o.hitEnabled(resetHit) {
		t.Fatal("有变换时 Reset 应可用")
	}
	o.session.t.Scale = 1
	// 可拖拽不依赖"已放大到超出视口": movable 打开且图片有像素即可(scale=1 也能在视口内拖)
	if !o.canPan() {
		t.Fatal("scale=1 且 movable 开启时应可拖拽")
	}
	o.session.cfg.movable = false
	if o.canPan() {
		t.Fatal("movable=false 时不应可拖拽")
	}
	o.session.cfg.movable = true
	// 命中图片中心
	if !o.hitImage(500, 350) {
		t.Fatal("图片中心应命中")
	}
	if o.hitImage(10, 10) {
		t.Fatal("左上角不在图片内")
	}
	// 单图无切换箭头
	o.session.entries = o.session.entries[:1]
	if _, _, ok := o.navRects(); ok {
		t.Fatal("单图不应有切换箭头")
	}
}

func TestImagePreviewOrientationKey(t *testing.T) {
	cases := []struct {
		t    ImageTransform
		want int
	}{
		{ImageTransform{}, 0},
		{ImageTransform{Rotate: 90}, 1},
		{ImageTransform{Rotate: 180}, 2},
		{ImageTransform{Rotate: 270}, 3},
		{ImageTransform{Rotate: 360}, 0},
		{ImageTransform{Rotate: -90}, 3},
		{ImageTransform{FlipX: true}, 4},
		{ImageTransform{FlipY: true}, 8},
		{ImageTransform{Rotate: 90, FlipX: true, FlipY: true}, 1 | 4 | 8},
	}
	for _, c := range cases {
		if got := imagePreviewOrientationKey(c.t); got != c.want {
			t.Fatalf("orientationKey(%+v) = %d, want %d", c.t, got, c.want)
		}
	}
}

func TestImagePreviewDoubleClickOnToolbar(t *testing.T) {
	cfg := defaultImagePreviewConfig()
	o := &imagePreviewOverlay{
		w: 1000, h: 700, open: true,
		session: &imagePreviewSession{
			entries: []imagePreviewEntry{{groupIndex: 0}},
			cfg:     cfg,
			t:       imagePreviewResetTransform(cfg),
			curW:    400, curH: 300,
		},
	}
	_, rects, acts := o.toolbarLayout()
	if len(acts) != 7 || len(rects) != 7 {
		t.Fatalf("工具栏应固定 7 个按钮: acts=%v", acts)
	}
	// 找放大钮(缩放默认 1 时仅放大可用)
	idx := -1
	for i, a := range acts {
		if a == ImageActionZoomIn {
			idx = i
			break
		}
	}
	if idx < 0 {
		t.Fatal("工具栏缺少放大钮")
	}
	rc := rects[idx]
	pt := &xc.POINT{X: (rc.Left + rc.Right) / 2, Y: (rc.Top + rc.Bottom) / 2}
	// xcgui 连点的第二次按下只发 LButtonDBClick: 每次都应再放一步(1 → 1.5 → 2.25)
	handled := false
	o.onDoubleClick(0, 0, pt, &handled)
	if !handled || math.Abs(o.session.t.Scale-1.5) > 1e-9 {
		t.Fatalf("第一次工具钮连点: scale=%v handled=%v, want 1.5/true", o.session.t.Scale, handled)
	}
	handled = false
	o.onDoubleClick(0, 0, pt, &handled)
	if !handled || math.Abs(o.session.t.Scale-2.25) > 1e-9 {
		t.Fatalf("第二次工具钮连点: scale=%v handled=%v, want 2.25/true", o.session.t.Scale, handled)
	}
	// 双击图片区域: 已有变换时复位
	imgPt := &xc.POINT{X: 500, Y: 350}
	handled = false
	o.onDoubleClick(0, 0, imgPt, &handled)
	if !handled || o.session.t.Scale != 1 {
		t.Fatalf("图片双击复位: scale=%v handled=%v, want 1/true", o.session.t.Scale, handled)
	}
	// 复位钮默认态禁用: 连点不产生变化也不报错
	resetPt := &xc.POINT{X: (rects[6].Left + rects[6].Right) / 2, Y: (rects[6].Top + rects[6].Bottom) / 2}
	handled = false
	o.onDoubleClick(0, 0, resetPt, &handled)
	if o.session.t.Scale != 1 {
		t.Fatalf("默认态复位钮连点应无操作, scale=%v", o.session.t.Scale)
	}
}
