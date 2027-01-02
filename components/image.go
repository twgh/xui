package ui

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/draw"
	"math"
	"os"

	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"

	"github.com/twgh/xcgui/app"
	"github.com/twgh/xcgui/widget"
	"github.com/twgh/xcgui/xc"
	"github.com/twgh/xcgui/xcc"
	"github.com/twgh/xui"
	"github.com/twgh/xui/icons"
)

// Image 的几何常量(逻辑像素)。
//
// 借鉴 Ant Design Image 的交互语义(可预览的图片: 缩略图 + 占位 / 容错 + 全窗口预览层
// 的缩放 / 旋转 / 翻转 / 拖拽 / 多图组), 视觉按 shadcn 令牌与桌面口径重做:
//   - 默认无外框、无圆角(圆角可通过 WithImageRadius 指定, 走 Radius 同口径的像素值);
//   - 加载态 / 空态 / 容错态用 bg-muted 面板 + 居中图标 + 文案, 文案色 muted-foreground;
//   - 悬停时铺一层半透明黑 + 居中眼睛图标(antd 的预览遮罩, 提示可点击预览);
//   - 预览层是覆盖宿主窗口 Body 的半透明深色遮罩, 白色工具图标与底部胶囊工具栏。
const (
	imgDefaultW     int32 = 160 // 无图且未给宽高时的默认宽
	imgDefaultH     int32 = 100 // 无图且未给宽高时的默认高
	imgIconSize     int32 = 24  // 空态 / 容错态图标边长
	imgTextSize     int32 = 13  // 空态 / 容错态文案字号
	imgSpinnerSize  int32 = 24  // 加载指示器边长
	imgProgressH    int32 = 4   // 进度条高度
	imgProgressPadX int32 = 16  // 进度条左右内距
	imgProgressBot  int32 = 16  // 进度条距底
)

// ImageFit 图片在元素框内的适配方式, 对应 CSS object-fit。
type ImageFit int

const (
	ImageFitContain ImageFit = iota // 完整显示并保持比例, 留白(默认)
	ImageFitCover                   // 铺满元素并保持比例, 超出部分裁切
	ImageFitFill                    // 拉伸铺满元素, 不保持比例
)

// ImagePlaceholder 加载占位形态, 对应 antd 的 placeholder。
type ImagePlaceholder int

const (
	ImagePlaceholderNone     ImagePlaceholder = iota // 不画占位(默认; 仅铺宿主底色)
	ImagePlaceholderSkeleton                         // bg-muted 脉冲骨架块
	ImagePlaceholderSpinner                          // 骨架块 + 旋转加载图标(placeholder={{progress:true}})
	ImagePlaceholderProgress                         // 骨架块 + 百分比文字 + 底部进度条(placeholder={{progress:{percent}}})
)

// ImageTransform 预览图的当前变换, 字段与 antd TransformType 对应。
//
// Rotate 用角度表示(顺时针, 90 的倍数); X / Y 是相对居中位置的平移偏移(逻辑像素,
// 正方向向右 / 向下); Scale 是相对"适配视口"的缩放倍数。
type ImageTransform struct {
	X      float64
	Y      float64
	Rotate float64
	Scale  float64
	FlipX  bool
	FlipY  bool
}

// ImageTransformAction 预览变换动作, 对应 antd 的 TransformAction。
type ImageTransformAction int

const (
	ImageActionFlipY ImageTransformAction = iota
	ImageActionFlipX
	ImageActionRotateLeft
	ImageActionRotateRight
	ImageActionZoomOut
	ImageActionZoomIn
	ImageActionReset
	ImageActionClose
	ImageActionPrev
	ImageActionNext
	ImageActionWheel
	ImageActionDoubleClick
	ImageActionMove
)

// String 返回动作名(与 antd TransformAction 的字符串值一致)。
func (a ImageTransformAction) String() string {
	switch a {
	case ImageActionFlipY:
		return "flipY"
	case ImageActionFlipX:
		return "flipX"
	case ImageActionRotateLeft:
		return "rotateLeft"
	case ImageActionRotateRight:
		return "rotateRight"
	case ImageActionZoomOut:
		return "zoomOut"
	case ImageActionZoomIn:
		return "zoomIn"
	case ImageActionReset:
		return "reset"
	case ImageActionClose:
		return "close"
	case ImageActionPrev:
		return "prev"
	case ImageActionNext:
		return "next"
	case ImageActionWheel:
		return "wheel"
	case ImageActionDoubleClick:
		return "doubleClick"
	case ImageActionMove:
		return "move"
	}
	return ""
}

// imagePreviewConfig 是预览层的共享配置(单图与多图组共用同一套选项)。
type imagePreviewConfig struct {
	minScale     float64
	maxScale     float64
	scaleStep    float64
	movable      bool
	wheel        bool
	mask         bool
	maskAlpha    float64
	maskClosable bool
	closeOnEsc   bool
}

func defaultImagePreviewConfig() imagePreviewConfig {
	return imagePreviewConfig{
		minScale:     1,
		maxScale:     50,
		scaleStep:    0.5,
		movable:      true,
		wheel:        true,
		mask:         true,
		maskAlpha:    0.85,
		maskClosable: true,
		closeOnEsc:   true,
	}
}

// ImagePreviewOption 预览层配置项(单图用 WithImagePreviewOptions 传入, 多图组直接传给 NewImageGroup)。
type ImagePreviewOption func(*imagePreviewConfig)

// WithImagePreviewMinScale 设置最小缩放倍数(默认 1; <=0 或非有限值忽略)。
func WithImagePreviewMinScale(v float64) ImagePreviewOption {
	return func(c *imagePreviewConfig) {
		if !math.IsNaN(v) && !math.IsInf(v, 0) && v > 0 {
			c.minScale = v
		}
	}
}

// WithImagePreviewMaxScale 设置最大缩放倍数(默认 50; <=0 或非有限值忽略)。
func WithImagePreviewMaxScale(v float64) ImagePreviewOption {
	return func(c *imagePreviewConfig) {
		if !math.IsNaN(v) && !math.IsInf(v, 0) && v > 0 {
			c.maxScale = v
		}
	}
}

// WithImagePreviewScaleStep 设置每次按钮 / 键盘缩放的步长(默认 0.5, 每步倍率为 1+step; <=0 忽略)。
func WithImagePreviewScaleStep(v float64) ImagePreviewOption {
	return func(c *imagePreviewConfig) {
		if !math.IsNaN(v) && !math.IsInf(v, 0) && v > 0 {
			c.scaleStep = v
		}
	}
}

// WithImagePreviewMovable 图片放大到超出视口时是否可拖拽平移(默认 true)。
func WithImagePreviewMovable(on bool) ImagePreviewOption {
	return func(c *imagePreviewConfig) { c.movable = on }
}

// WithImagePreviewWheel 是否启用鼠标滚轮缩放(默认 true; 关闭后滚轮仍被预览层吃掉, 不穿透到页面)。
func WithImagePreviewWheel(on bool) ImagePreviewOption {
	return func(c *imagePreviewConfig) { c.wheel = on }
}

// WithImagePreviewMask 是否绘制预览遮罩(默认 true)。关闭后背景透明但仍拦截点击 / 滚轮。
func WithImagePreviewMask(on bool) ImagePreviewOption {
	return func(c *imagePreviewConfig) { c.mask = on }
}

// WithImagePreviewMaskAlpha 设置预览遮罩不透明度(0~1, 默认 0.85; 越界夹紧)。
func WithImagePreviewMaskAlpha(a float64) ImagePreviewOption {
	return func(c *imagePreviewConfig) {
		if math.IsNaN(a) || math.IsInf(a, 0) {
			return
		}
		if a < 0 {
			a = 0
		} else if a > 1 {
			a = 1
		}
		c.maskAlpha = a
	}
}

// WithImagePreviewMaskClosable 点击图片外的遮罩区域是否关闭预览(默认 true; 对应 mask.closable)。
func WithImagePreviewMaskClosable(on bool) ImagePreviewOption {
	return func(c *imagePreviewConfig) { c.maskClosable = on }
}

// WithImagePreviewCloseOnEsc 按 ESC 是否关闭预览(默认 true)。
func WithImagePreviewCloseOnEsc(on bool) ImagePreviewOption {
	return func(c *imagePreviewConfig) { c.closeOnEsc = on }
}

func (c *imagePreviewConfig) normalize() {
	if c.minScale <= 0 || math.IsNaN(c.minScale) || math.IsInf(c.minScale, 0) {
		c.minScale = 1
	}
	if c.maxScale <= 0 || math.IsNaN(c.maxScale) || math.IsInf(c.maxScale, 0) {
		c.maxScale = c.minScale
	}
	if c.maxScale < c.minScale {
		c.maxScale = c.minScale
	}
	if c.scaleStep <= 0 || math.IsNaN(c.scaleStep) || math.IsInf(c.scaleStep, 0) {
		c.scaleStep = 0.5
	}
	if math.IsNaN(c.maskAlpha) || math.IsInf(c.maskAlpha, 0) {
		c.maskAlpha = 0.85
	}
	if c.maskAlpha < 0 {
		c.maskAlpha = 0
	} else if c.maskAlpha > 1 {
		c.maskAlpha = 1
	}
}

func (c imagePreviewConfig) resetScale() float64 {
	return imgClampFloat(1, c.minScale, c.maxScale)
}

// ---- 图片源 ----

type imgSourceKind uint8

const (
	imgSourceNone imgSourceKind = iota
	imgSourcePath
	imgSourceData
	imgSourceBytes
)

type imgSource struct {
	kind imgSourceKind
	path string
	data []byte
	img  image.Image
}

func (s imgSource) isEmpty() bool { return s.kind == imgSourceNone }

var imgErrNoSource = errors.New("xui: image: 没有图片源")

// imageToNRGBA 把任意 image.Image 转成紧凑的 NRGBA(原点 0,0, 行距 = 宽×4)。
func imageToNRGBA(src image.Image) *image.NRGBA {
	if src == nil {
		return nil
	}
	b := src.Bounds()
	if b.Dx() <= 0 || b.Dy() <= 0 {
		return nil
	}
	if n, ok := src.(*image.NRGBA); ok && n.Rect.Min.X == 0 && n.Rect.Min.Y == 0 &&
		n.Rect.Dx() == n.Stride/4 && n.Stride == n.Rect.Dx()*4 {
		out := image.NewNRGBA(image.Rect(0, 0, n.Rect.Dx(), n.Rect.Dy()))
		copy(out.Pix, n.Pix)
		return out
	}
	out := image.NewNRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(out, out.Rect, src, b.Min, draw.Src)
	return out
}

// imageDecodeBytes 解码编码后的图片字节(png / jpeg / gif; 具体格式由标准库解码器决定)。
func imageDecodeBytes(data []byte) (*image.NRGBA, error) {
	if len(data) == 0 {
		return nil, errors.New("xui: image: 图片数据为空")
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	px := imageToNRGBA(img)
	if px == nil {
		return nil, errors.New("xui: image: 图片内容为空")
	}
	return px, nil
}

// imageLoadSource 解析图片来源为 NRGBA 像素。
func imageLoadSource(s imgSource) (*image.NRGBA, error) {
	switch s.kind {
	case imgSourcePath:
		if s.path == "" {
			return nil, imgErrNoSource
		}
		f, err := os.Open(s.path)
		if err != nil {
			return nil, err
		}
		defer f.Close()
		img, _, err := image.Decode(f)
		if err != nil {
			return nil, err
		}
		px := imageToNRGBA(img)
		if px == nil {
			return nil, errors.New("xui: image: 图片内容为空")
		}
		return px, nil
	case imgSourceBytes:
		return imageDecodeBytes(s.data)
	case imgSourceData:
		if s.img == nil {
			return nil, imgErrNoSource
		}
		px := imageToNRGBA(s.img)
		if px == nil {
			return nil, errors.New("xui: image: 图片内容为空")
		}
		return px, nil
	}
	return nil, imgErrNoSource
}

// ---- Image ----

// ImageOption Image 配置项。
type ImageOption func(*Image)

// WithImageSrc 从本地文件路径加载图片(png / jpeg / gif)。对应 antd Image 的 src
// (桌面版不走 URL, 远端图由调用方下载后交给 WithImageBytes / WithImageData)。
func WithImageSrc(path string) ImageOption {
	return func(im *Image) { im.src = imgSource{kind: imgSourcePath, path: path} }
}

// WithImageData 直接使用已解码的 image.Image 作为图片源。
func WithImageData(img image.Image) ImageOption {
	return func(im *Image) { im.src = imgSource{kind: imgSourceData, img: img} }
}

// WithImageBytes 使用编码后的图片字节作为图片源(如 go:embed 的 png / jpeg / gif)。
func WithImageBytes(data []byte) ImageOption {
	return func(im *Image) {
		im.src = imgSource{kind: imgSourceBytes, data: append([]byte(nil), data...)}
	}
}

// WithImageAlt 设置替代文本(对应 antd 的 alt): 图片未加载 / 加载失败时显示在占位面板里;
// 正常显示图片时不绘制文字。也用作图片的可读名称来源。
func WithImageAlt(s string) ImageOption {
	return func(im *Image) { im.alt = s }
}

// WithImageFit 设置适配方式(默认 ImageFitContain)。尺寸由图本身决定时(只给一边或都不给)
// 适配方式不影响比例, 只在放进更大的固定框 / 被父级拉伸时体现。
func WithImageFit(f ImageFit) ImageOption {
	return func(im *Image) { im.fit = normalizeImageFit(f) }
}

// WithImagePlaceholder 设置加载占位形态(默认 ImagePlaceholderNone)。需要代码先调
// SetLoading(true) 进入加载态并配合 SetProgress 时才会显示占位。
func WithImagePlaceholder(p ImagePlaceholder) ImageOption {
	return func(im *Image) { im.placeholder = normalizeImagePlaceholder(p) }
}

// WithImageFallback 设置加载失败时的兜底图片(本地文件路径, 对应 antd 的 fallback URL)。
// 兜底图加载成功后按当前 Fit 显示; 兜底图也失败时画内置失败面板(图标 + alt / 提示文字)。
func WithImageFallback(path string) ImageOption {
	return func(im *Image) { im.fallbackPath = path }
}

// WithImagePreview 是否允许点击预览(默认 true; false 等于 antd 的 preview={false})。
// 在 ImageGroup 里也可以单独关掉某张图的预览。
func WithImagePreview(enabled bool) ImageOption {
	return func(im *Image) { im.previewEnabled = enabled }
}

// WithImagePreviewSrc 设置自定义预览图(本地文件路径, 对应 antd PreviewType.src):
// 缩略图用原图, 点开预览时显示这张图。
func WithImagePreviewSrc(path string) ImageOption {
	return func(im *Image) { im.previewSrc = imgSource{kind: imgSourcePath, path: path} }
}

// WithImagePreviewData 设置自定义预览图(已解码图片)。
func WithImagePreviewData(img image.Image) ImageOption {
	return func(im *Image) { im.previewSrc = imgSource{kind: imgSourceData, img: img} }
}

// WithImagePreviewBytes 设置自定义预览图(编码后的图片字节)。
func WithImagePreviewBytes(data []byte) ImageOption {
	return func(im *Image) {
		im.previewSrc = imgSource{kind: imgSourceBytes, data: append([]byte(nil), data...)}
	}
}

// WithImagePreviewOptions 传入单图预览的细项配置(缩放范围 / 步长 / 拖拽 / 滚轮 / 遮罩 / ESC)。
// 会覆盖所在 ImageGroup 的配置; 不传时用默认值(或组配置)。
func WithImagePreviewOptions(opts ...ImagePreviewOption) ImageOption {
	return func(im *Image) {
		for _, o := range opts {
			if o != nil {
				im.previewOpts = append(im.previewOpts, o)
			}
		}
	}
}

// WithImageRadius 设置图片圆角(逻辑像素, 默认 0 直角)。圆角由 CPU 侧渲染位图实现,
// 高 DPI 下边缘平滑, Cover / Contain / Fill 都生效。
func WithImageRadius(r int32) ImageOption {
	return func(im *Image) { im.radius = imgClampInt32(r, 0, 1<<20) }
}

// WithImageBackdrop 自定义图片下方的宿主底色(默认主题 Background)。用于 Contain 留白、
// 圆角外缘与占位 / 容错面板; 图片放在 Card 里时可传 func(t) { return t.Card }。
func WithImageBackdrop(fn func(*xui.Theme) xui.Color) ImageOption {
	return func(im *Image) { im.backdrop = fn }
}

// WithImageGroup 把图片登记进预览组(对应 antd Image.PreviewGroup 的上下文包裹):
// 点击任意一张打开组预览, 可用左右箭头 / ←→ 切换, 顶部显示计数。
func WithImageGroup(g *ImageGroup) ImageOption {
	return func(im *Image) { im.group = g }
}

// Image 可点击预览的图片缩略图(桌面扩展, 借鉴 Ant Design Image)。
//
// 载体是普通 Element + 自绘:
//   - 尺寸: 构造参数 cx / cy 是宽高(逻辑像素), 传 0 表示"按图片自然尺寸 / 按另一边等比推导";
//     只给宽(cy=0)时高度随宽度等比变化, 父级把宽度拉伸后高度也会跟着变(CardImage 同口径);
//     都没有图时宽高为 160×100 的默认占位框;
//   - 图片展示: Fit(Contain / Cover / Fill), 无圆角时直接 XDraw_ImageEx 绘制(Cover 用
//     SetClipRect 裁切); 有圆角时在 CPU 侧按物理像素生成带圆角蒙版的位图;
//   - 加载态: SetLoading(true) 显示占位(Skeleton 脉冲 / Spinner 旋转 / Progress 进度条),
//     桌面版本地图同步解码, 需要异步准备图片时由调用方在完成前保持 loading;
//   - 失败 / 空态: 失败时画居中 ImageOff 图标 + alt(或"图片加载失败"), 可配 WithImageFallback;
//     无图时画 Image 图标 + alt(或"暂无图片");
//   - 预览: 点击图片打开预览层(覆盖宿主窗口 Body, 详见 imagepreview.go); 悬停显示深色遮罩
//     与眼睛图标; 支持自定义预览图、单图配置与多图组;
//   - 纯展示不接收键盘焦点; 预览开关会同步手型光标。
type Image struct {
	*widget.Element

	hasW, hasH     bool // 构造时是否显式给了宽 / 高(0 = 自动)
	autoH          bool // 需要按当前宽度与图片比例回写高度
	fit            ImageFit
	alt            string
	placeholder    ImagePlaceholder
	loading        bool
	progress       float64 // 0..100
	radius         int32
	backdrop       func(*xui.Theme) xui.Color
	previewEnabled bool
	previewOpts    []ImagePreviewOption
	previewOpen    bool
	group          *ImageGroup
	hover          bool

	src          imgSource
	fallbackPath string
	pixels       *image.NRGBA // 主图解码结果(预览源)
	shown        *image.NRGBA // 当前展示的像素(主图或兜底图)
	loaded       bool
	loadErr      error
	baseHandle   int // 当前展示像素的 xcgui 位图句柄
	thumbHandle  int // 圆角位图句柄(radius > 0 时使用)
	thumbW       int32
	thumbH       int32
	thumbRadius  int32
	thumbFit     ImageFit
	thumbSrc     *image.NRGBA
	thumbQueued  bool

	previewSrc imgSource

	onLoad       []func()
	onError      []func(error)
	onOpenChange []func(bool)
	onTransform  []func(ImageTransform, ImageTransformAction)

	lastAutoW  int32
	autoQueued bool
	destroyed  bool
}

// NewImage 创建图片。cx/cy 传 0 表示自动尺寸(按图片比例推导; 无图时 160×100 占位)。
func NewImage(x, y, cx, cy int32, hParent int, opts ...ImageOption) *Image {
	im := &Image{
		hasW:           cx > 0,
		hasH:           cy > 0,
		autoH:          cy <= 0,
		fit:            ImageFitContain,
		previewEnabled: true,
	}
	for _, o := range opts {
		if o != nil {
			o(im)
		}
	}
	if im.fit < ImageFitContain || im.fit > ImageFitFill {
		im.fit = ImageFitContain
	}
	if im.placeholder < ImagePlaceholderNone || im.placeholder > ImagePlaceholderProgress {
		im.placeholder = ImagePlaceholderNone
	}

	// 先解码再建元素: 元素初始尺寸依赖图片自然宽高。
	im.loadPrimaryNoCallbacks()
	im.resolveInitialSize(&cx, &cy)

	ele := widget.NewElement(x, y, cx, cy, hParent)
	if ele == nil {
		return nil
	}
	im.Element = ele
	ele.EnableBkTransparent(true)
	ele.EnableDrawBorder(false)
	ele.EnableFocus(false)
	ele.EnableSwitchFocus(false)
	ele.EnableDrawFocus(false)
	ele.LayoutItem_SetWidth(xcc.Layout_Size_Fixed, cx)
	ele.LayoutItem_SetHeight(xcc.Layout_Size_Fixed, cy)

	ele.AddEvent_Paint(im.onPaint)
	ele.AddEvent_MouseStay(func(hEle int, pbHandled *bool) int {
		im.hover = true
		im.Redraw(false)
		return 0
	})
	ele.AddEvent_MouseLeave(func(hEle, hEleStay int, pbHandled *bool) int {
		im.hover = false
		im.Redraw(false)
		return 0
	})
	ele.AddEvent_LButtonUp(func(hEle int, nFlags int, pPt *xc.POINT, pbHandled *bool) int {
		if !im.previewEnabled || !im.loaded || im.loading {
			return 0
		}
		*pbHandled = true
		im.OpenPreview()
		return 0
	})
	ele.AddEvent_Size(func(hEle int, nFlags xcc.AdjustLayout_, nAdjustNo uint32, pbHandled *bool) int {
		im.onSize()
		return 0
	})
	ele.AddEvent_Destroy(func(hEle int, pbHandled *bool) int {
		im.destroyed = true
		xui.Spin(hEle, false)
		xui.Pulse(hEle, false)
		im.releaseBitmaps()
		if im.group != nil {
			im.group.detach(im)
		}
		imagePreviewImageDropped(im)
		im.onLoad, im.onError, im.onOpenChange, im.onTransform = nil, nil, nil, nil
		return 0
	})

	if im.shown != nil {
		im.baseHandle = imgLoadHandle(im.shown)
	}
	if im.radius > 0 {
		im.syncThumb()
	}
	if im.group != nil {
		im.group.attach(im)
	}
	xui.AttachWindow(ele.Handle)
	im.updateCursor()
	return im
}

// normalizeImageFit 夹紧 Fit 枚举。
func normalizeImageFit(f ImageFit) ImageFit {
	if f < ImageFitContain || f > ImageFitFill {
		return ImageFitContain
	}
	return f
}

// normalizeImagePlaceholder 夹紧 Placeholder 枚举。
func normalizeImagePlaceholder(p ImagePlaceholder) ImagePlaceholder {
	if p < ImagePlaceholderNone || p > ImagePlaceholderProgress {
		return ImagePlaceholderNone
	}
	return p
}

// loadPrimaryNoCallbacks 按当前 src + fallbackPath 重新解码图片, 解析成功/失败状态。
func (im *Image) loadPrimaryNoCallbacks() {
	im.loaded = false
	im.loadErr = nil
	im.pixels = nil
	im.shown = nil
	if !im.src.isEmpty() {
		px, err := imageLoadSource(im.src)
		if err == nil && px != nil {
			im.pixels = px
			im.shown = px
			im.loaded = true
		} else {
			if err == nil {
				err = errors.New("xui: image: 图片解码失败")
			}
			im.loadErr = err
		}
	}
	if im.loadErr != nil && im.fallbackPath != "" {
		if px, err := imageLoadSource(imgSource{kind: imgSourcePath, path: im.fallbackPath}); err == nil && px != nil {
			im.shown = px
		}
	}
}

// resolveInitialSize 根据是否显式给宽高与当前展示像素推导元素初始尺寸。
func (im *Image) resolveInitialSize(cx, cy *int32) {
	iw, ih := im.shownSize()
	if *cx > 0 && *cy > 0 {
		return
	}
	if iw > 0 && ih > 0 {
		switch {
		case *cx <= 0 && *cy <= 0:
			*cx, *cy = iw, ih
		case *cx <= 0:
			*cx = int32(math.Round(float64(*cy) * float64(iw) / float64(ih)))
		case *cy <= 0:
			*cy = int32(math.Round(float64(*cx) * float64(ih) / float64(iw)))
		}
	} else {
		if *cx <= 0 && *cy <= 0 {
			*cx, *cy = imgDefaultW, imgDefaultH
		} else if *cy <= 0 {
			*cy = int32(math.Round(float64(*cx) * float64(imgDefaultH) / float64(imgDefaultW)))
		} else if *cx <= 0 {
			*cx = int32(math.Round(float64(*cy) * float64(imgDefaultW) / float64(imgDefaultH)))
		}
	}
	if *cx < 1 {
		*cx = 1
	}
	if *cy < 1 {
		*cy = 1
	}
}

func (im *Image) shownSize() (int32, int32) {
	if im.shown == nil {
		return 0, 0
	}
	return int32(im.shown.Rect.Dx()), int32(im.shown.Rect.Dy())
}

// ---- 运行时状态 ----

// SetSrc 换成本地文件图片并立即解码; 传空串清空图片(同 Clear)。会重置加载态与进度;
// 成功触发 OnLoad, 失败触发 OnError。
func (im *Image) SetSrc(path string) *Image {
	if im == nil {
		return im
	}
	im.src = imgSource{kind: imgSourcePath, path: path}
	im.reload(true)
	return im
}

// SetImageData 换成已解码图片(image.Image)。nil 清空图片。
func (im *Image) SetImageData(img image.Image) *Image {
	if im == nil {
		return im
	}
	if img == nil {
		im.src = imgSource{}
	} else {
		im.src = imgSource{kind: imgSourceData, img: img}
	}
	im.reload(true)
	return im
}

// SetBytes 换成编码后的图片字节(png / jpeg / gif)。空切片清空图片。
func (im *Image) SetBytes(data []byte) *Image {
	if im == nil {
		return im
	}
	if len(data) == 0 {
		im.src = imgSource{}
	} else {
		im.src = imgSource{kind: imgSourceBytes, data: append([]byte(nil), data...)}
	}
	im.reload(true)
	return im
}

// Clear 清空图片回到空态(不触发 OnError)。
func (im *Image) Clear() *Image {
	if im == nil {
		return im
	}
	im.src = imgSource{}
	im.reload(false)
	return im
}

// reload 重新加载源图并刷新显示 / 自动尺寸 / 布局, triggerCallbacks 控制是否通知 OnLoad / OnError。
func (im *Image) reload(triggerCallbacks bool) {
	if im == nil || im.Element == nil || im.destroyed {
		return
	}
	im.loading = false
	im.progress = 0
	xui.Spin(im.Handle, false)
	xui.Pulse(im.Handle, false)
	im.loadPrimaryNoCallbacks()
	im.releaseBitmaps()
	if im.shown != nil {
		im.baseHandle = imgLoadHandle(im.shown)
	}
	im.resizeForSource()
	if im.radius > 0 {
		im.syncThumb()
	}
	im.updateCursor()
	im.Redraw(false)
	if triggerCallbacks {
		if im.loadErr != nil {
			im.emitError(im.loadErr)
		} else if im.loaded {
			im.emitLoad()
		}
	}
}

// resizeForSource 源图变化后按 固定宽/高 标志重新推导自动尺寸并重排祖先。
func (im *Image) resizeForSource() {
	iw, ih := im.shownSize()
	curW, curH := im.GetWidth(), im.GetHeight()
	newW, newH := curW, curH
	if iw > 0 && ih > 0 {
		switch {
		case !im.hasW && !im.hasH:
			newW, newH = iw, ih
		case !im.hasW && im.hasH:
			newW = int32(math.Round(float64(curH) * float64(iw) / float64(ih)))
		case im.hasW && !im.hasH:
			newH = int32(math.Round(float64(curW) * float64(ih) / float64(iw)))
		}
	} else {
		if !im.hasW && !im.hasH {
			newW, newH = imgDefaultW, imgDefaultH
		} else if !im.hasH {
			newH = int32(math.Round(float64(curW) * float64(imgDefaultH) / float64(imgDefaultW)))
		} else if !im.hasW {
			newW = int32(math.Round(float64(curH) * float64(imgDefaultW) / float64(imgDefaultH)))
		}
	}
	if newW < 1 {
		newW = 1
	}
	if newH < 1 {
		newH = 1
	}
	if newW == curW && newH == curH {
		return
	}
	var oldRc xc.RECT
	xc.XEle_GetWndClientRect(im.Handle, &oldRc)
	if newW != curW {
		im.SetWidth(newW)
		im.LayoutItem_SetWidth(xcc.Layout_Size_Fixed, newW)
	}
	if newH != curH {
		im.SetHeight(newH)
		im.LayoutItem_SetHeight(xcc.Layout_Size_Fixed, newH)
	}
	reflowAfterResize(im.Handle, oldRc)
}

// releaseBitmaps 释放自持的 xcgui 图片句柄。
func (im *Image) releaseBitmaps() {
	if im.baseHandle != 0 {
		xc.XImage_Destroy(im.baseHandle)
		im.baseHandle = 0
	}
	if im.thumbHandle != 0 {
		xc.XImage_Destroy(im.thumbHandle)
		im.thumbHandle = 0
	}
	im.thumbSrc = nil
}

// imgLoadHandle 由 NRGBA 像素创建 xcgui 图片句柄。
func imgLoadHandle(px *image.NRGBA) int {
	if px == nil {
		return 0
	}
	w, h := px.Rect.Dx(), px.Rect.Dy()
	if w <= 0 || h <= 0 || len(px.Pix) < w*h*4 {
		return 0
	}
	return xc.XImage_LoadFromDataRGBA(px.Pix, int32(w), int32(h))
}

// SetAlt 设置替代文本(空态 / 失败态显示的文案)。
func (im *Image) SetAlt(s string) *Image {
	if im == nil || im.alt == s {
		return im
	}
	im.alt = s
	im.Redraw(false)
	return im
}

// Alt 返回替代文本。
func (im *Image) Alt() string {
	if im == nil {
		return ""
	}
	return im.alt
}

// SetFit 设置适配方式(Contain / Cover / Fill).
func (im *Image) SetFit(f ImageFit) *Image {
	if im == nil {
		return im
	}
	f = normalizeImageFit(f)
	if im.fit == f {
		return im
	}
	im.fit = f
	if im.radius > 0 {
		im.syncThumb()
	}
	im.Redraw(false)
	return im
}

// Fit 返回适配方式。
func (im *Image) Fit() ImageFit {
	if im == nil {
		return ImageFitContain
	}
	return im.fit
}

// SetPlaceholder 设置加载占位形态。
func (im *Image) SetPlaceholder(p ImagePlaceholder) *Image {
	if im == nil {
		return im
	}
	p = normalizeImagePlaceholder(p)
	if im.placeholder == p {
		return im
	}
	im.placeholder = p
	xui.Spin(im.Handle, false)
	xui.Pulse(im.Handle, false)
	im.Redraw(false)
	return im
}

// Placeholder 返回加载占位形态。
func (im *Image) Placeholder() ImagePlaceholder {
	if im == nil {
		return ImagePlaceholderNone
	}
	return im.placeholder
}

// SetFallback 设置兜底图片路径(空串清除)。会按当前源图重新判定失败态。
func (im *Image) SetFallback(path string) *Image {
	if im == nil || im.Element == nil || im.destroyed || im.fallbackPath == path {
		return im
	}
	im.fallbackPath = path
	im.reload(false)
	return im
}

// SetLoading 进入 / 退出加载态(true 时按 Placeholder 画占位; false 后回到图片 / 失败态)。
func (im *Image) SetLoading(on bool) *Image {
	if im == nil || im.loading == on {
		return im
	}
	im.loading = on
	if !on {
		im.progress = 0
		xui.Spin(im.Handle, false)
		xui.Pulse(im.Handle, false)
	}
	im.updateCursor()
	im.Redraw(false)
	return im
}

// Loading 报告当前是否在加载态。
func (im *Image) Loading() bool { return im != nil && im.loading }

// SetProgress 设置加载进度(0~100, 仅 ImagePlaceholderProgress 显示; 越界夹紧)。
func (im *Image) SetProgress(percent float64) *Image {
	if im == nil {
		return im
	}
	if math.IsNaN(percent) || math.IsInf(percent, 0) {
		return im
	}
	if percent < 0 {
		percent = 0
	} else if percent > 100 {
		percent = 100
	}
	if im.progress == percent {
		return im
	}
	im.progress = percent
	if im.loading && im.placeholder == ImagePlaceholderProgress {
		im.Redraw(false)
	}
	return im
}

// Progress 返回当前加载进度(0~100).
func (im *Image) Progress() float64 {
	if im == nil {
		return 0
	}
	return im.progress
}

// SetRadius 设置圆角(逻辑像素, 0 = 直角).
func (im *Image) SetRadius(r int32) *Image {
	if im == nil {
		return im
	}
	r = imgClampInt32(r, 0, 1<<20)
	if im.radius == r {
		return im
	}
	im.radius = r
	im.syncThumb()
	im.Redraw(false)
	return im
}

// Radius 返回圆角。
func (im *Image) Radius() int32 {
	if im == nil {
		return 0
	}
	return im.radius
}

// SetBackdrop 设置宿主底色回调(传 nil 回到主题 Background)。
func (im *Image) SetBackdrop(fn func(*xui.Theme) xui.Color) *Image {
	if im == nil {
		return im
	}
	im.backdrop = fn
	im.Redraw(false)
	return im
}

// SetPreviewEnabled 开 / 关点击预览(同步手型光标与悬停罩)。
func (im *Image) SetPreviewEnabled(on bool) *Image {
	if im == nil || im.previewEnabled == on {
		return im
	}
	im.previewEnabled = on
	im.updateCursor()
	im.Redraw(false)
	return im
}

// PreviewEnabled 报告是否允许点击预览。
func (im *Image) PreviewEnabled() bool { return im != nil && im.previewEnabled }

// SetPreviewSrc 设置自定义预览图(本地文件路径; 空串清除, 预览回到原图)。
func (im *Image) SetPreviewSrc(path string) *Image {
	if im == nil {
		return im
	}
	if path == "" {
		im.previewSrc = imgSource{}
	} else {
		im.previewSrc = imgSource{kind: imgSourcePath, path: path}
	}
	return im
}

// SetPreviewImageData 设置自定义预览图(已解码图片; nil 清除)。
func (im *Image) SetPreviewImageData(img image.Image) *Image {
	if im == nil {
		return im
	}
	if img == nil {
		im.previewSrc = imgSource{}
	} else {
		im.previewSrc = imgSource{kind: imgSourceData, img: img}
	}
	return im
}

// SetPreviewBytes 设置自定义预览图(编码后的图片字节; 空切片清除)。
func (im *Image) SetPreviewBytes(data []byte) *Image {
	if im == nil {
		return im
	}
	if len(data) == 0 {
		im.previewSrc = imgSource{}
	} else {
		im.previewSrc = imgSource{kind: imgSourceBytes, data: append([]byte(nil), data...)}
	}
	return im
}

// SetGroup 把图片登记进另一个预览组(传 nil 退出当前组)。
func (im *Image) SetGroup(g *ImageGroup) *Image {
	if im == nil || im.group == g {
		return im
	}
	if im.group != nil {
		im.group.detach(im)
	}
	im.group = g
	if g != nil {
		g.attach(im)
	}
	return im
}

// Group 返回图片所属的预览组(没有返回 nil).
func (im *Image) Group() *ImageGroup {
	if im == nil {
		return nil
	}
	return im.group
}

// OpenPreview 用程序打开预览(单图直接打开; 在组里则打开组预览并定位到这张图)。
// 预览被关闭(SetPreviewEnabled(false) / 未加载 / 仍在加载态) 时为空操作。
func (im *Image) OpenPreview() *Image {
	if im == nil || im.Element == nil || im.destroyed || !im.previewEnabled || !im.loaded || im.loading {
		return im
	}
	if im.group != nil {
		im.group.openFrom(im)
		return im
	}
	px := im.previewPixels()
	if px == nil {
		return im
	}
	entry := imagePreviewEntry{
		owner:  im,
		pixels: px,
		iw:     int32(px.Rect.Dx()),
		ih:     int32(px.Rect.Dy()),
	}
	openImagePreview(im, []imagePreviewEntry{entry}, 0, im.resolvePreviewConfig(), nil)
	return im
}

// ClosePreview 用程序关闭这张图(或它所在组)打开的预览。
func (im *Image) ClosePreview() *Image {
	if im == nil || im.Element == nil {
		return im
	}
	if im.group != nil {
		im.group.Close()
		return im
	}
	closeImagePreviewFor(im)
	return im
}

// IsPreviewOpen 报告这张图是否是当前正在预览的图片(单图或组里当前展示的那张)。
func (im *Image) IsPreviewOpen() bool {
	return im != nil && im.previewOpen
}

// Src 返回当前主图文件路径(非文件来源返回空串)。
func (im *Image) Src() string {
	if im == nil || im.src.kind != imgSourcePath {
		return ""
	}
	return im.src.path
}

// Loaded 报告主图是否已成功加载。
func (im *Image) Loaded() bool { return im != nil && im.loaded }

// Err 返回最近一次主图加载失败的错误(成功 / 空态返回 nil)。
func (im *Image) Err() error {
	if im == nil {
		return nil
	}
	return im.loadErr
}

// ImageSize 返回当前展示内容的像素尺寸(有图时; 无图返回 0, 0)。
func (im *Image) ImageSize() (w, h int32) {
	if im == nil {
		return 0, 0
	}
	return im.shownSize()
}

// SetLoadingProgress 是 SetLoading(true) + SetProgress 的便捷组合。
func (im *Image) SetLoadingProgress(percent float64) *Image {
	if im == nil {
		return im
	}
	if !im.loading {
		im.SetLoading(true)
	}
	im.SetProgress(percent)
	return im
}

// OnLoad 注册加载成功回调; 当前已加载时立即回调一次。
func (im *Image) OnLoad(fn func()) *Image {
	if im == nil || fn == nil {
		return im
	}
	im.onLoad = append(im.onLoad, fn)
	if im.loaded {
		fn()
	}
	return im
}

// OnError 注册加载失败回调; 当前处于失败态时立即回调一次。
func (im *Image) OnError(fn func(err error)) *Image {
	if im == nil || fn == nil {
		return im
	}
	im.onError = append(im.onError, fn)
	if im.loadErr != nil {
		fn(im.loadErr)
	}
	return im
}

// OnOpenChange 注册预览打开 / 关闭回调(单图预览; 组预览用 ImageGroup.OnOpenChange)。
func (im *Image) OnOpenChange(fn func(open bool)) *Image {
	if im == nil || fn == nil {
		return im
	}
	im.onOpenChange = append(im.onOpenChange, fn)
	return im
}

// OnTransform 注册预览变换回调(缩放 / 旋转 / 翻转 / 拖拽 / 切换 / 关闭时带上动作)。
func (im *Image) OnTransform(fn func(t ImageTransform, action ImageTransformAction)) *Image {
	if im == nil || fn == nil {
		return im
	}
	im.onTransform = append(im.onTransform, fn)
	return im
}

func (im *Image) emitLoad() {
	for _, fn := range im.onLoad {
		fn()
	}
}

func (im *Image) emitError(err error) {
	for _, fn := range im.onError {
		fn(err)
	}
}

func (im *Image) emitOpenChange(open bool) {
	for _, fn := range im.onOpenChange {
		fn(open)
	}
}

func (im *Image) emitTransform(t ImageTransform, action ImageTransformAction) {
	for _, fn := range im.onTransform {
		fn(t, action)
	}
}

// previewPixels 解析当前图用于预览的像素: 自定义预览图优先(失败回落主图), 否则主图;
// 主图未成功加载(含仅显示兜底图)时返回 nil。
func (im *Image) previewPixels() *image.NRGBA {
	if im == nil || !im.loaded || im.pixels == nil {
		return nil
	}
	if !im.previewSrc.isEmpty() {
		if px, err := imageLoadSource(im.previewSrc); err == nil && px != nil {
			return px
		}
	}
	return im.pixels
}

// resolvePreviewConfig 合成预览配置: 默认 <- 组配置 <- 单图 previewOpts.
func (im *Image) resolvePreviewConfig() imagePreviewConfig {
	cfg := defaultImagePreviewConfig()
	if im != nil && im.group != nil {
		cfg = im.group.cfg
	}
	if im != nil {
		for _, o := range im.previewOpts {
			if o != nil {
				o(&cfg)
			}
		}
	}
	cfg.normalize()
	return cfg
}

// updateCursor 同步手型光标(可预览且已加载且不在加载态才显示手型)。
func (im *Image) updateCursor() {
	if im == nil || im.Element == nil || im.destroyed {
		return
	}
	if im.previewEnabled && im.loaded && !im.loading {
		im.SetCursor(linkCursor())
	} else {
		im.SetCursor(0)
	}
}

// onSize 尺寸变化: 有圆角时重排生成位图; 高度自动时按新宽度回写高度。
func (im *Image) onSize() {
	if im == nil || im.destroyed {
		return
	}
	if im.radius > 0 {
		im.scheduleThumb()
	}
	if im.autoH && im.shown != nil {
		im.scheduleAutoHeight()
	}
}

func (im *Image) scheduleAutoHeight() {
	if im == nil || im.autoQueued {
		return
	}
	w := im.GetWidth()
	if w <= 0 || w == im.lastAutoW {
		return
	}
	im.autoQueued = true
	app.AfterFunc(0, func() {
		im.autoQueued = false
		im.applyAutoHeight()
	})
}

func (im *Image) applyAutoHeight() {
	if im == nil || im.destroyed || !im.autoH || im.shown == nil {
		return
	}
	w, h := im.GetWidth(), im.GetHeight()
	iw, ih := im.shownSize()
	if w <= 0 || iw <= 0 || ih <= 0 {
		return
	}
	im.lastAutoW = w
	nh := int32(math.Round(float64(w) * float64(ih) / float64(iw)))
	if nh < 1 || nh == h {
		return
	}
	var oldRc xc.RECT
	xc.XEle_GetWndClientRect(im.Handle, &oldRc)
	im.SetHeight(nh)
	im.LayoutItem_SetHeight(xcc.Layout_Size_Fixed, nh)
	reflowAfterResize(im.Handle, oldRc)
}

// scheduleThumb 圆角位图尺寸变化时延迟到下一轮消息重建(避免在布局趟里改位图)。
func (im *Image) scheduleThumb() {
	if im == nil || im.thumbQueued || im.radius <= 0 {
		return
	}
	im.thumbQueued = true
	app.AfterFunc(0, func() {
		im.thumbQueued = false
		if im == nil || im.destroyed || im.radius <= 0 {
			return
		}
		im.syncThumb()
		im.Redraw(false)
	})
}

// syncThumb 按当前尺寸 / 像素 / Fit / 圆角重建圆角位图句柄(radius <= 0 或像素为空时只释放)。
func (im *Image) syncThumb() {
	if im == nil || im.Element == nil || im.radius <= 0 || im.shown == nil {
		if im != nil && im.thumbHandle != 0 {
			xc.XImage_Destroy(im.thumbHandle)
			im.thumbHandle = 0
		}
		if im != nil {
			im.thumbSrc = nil
		}
		return
	}
	lw, lh := im.GetWidth(), im.GetHeight()
	if lw <= 0 || lh <= 0 {
		return
	}
	if im.thumbHandle != 0 && im.thumbSrc == im.shown && im.thumbW == lw && im.thumbH == lh &&
		im.thumbFit == im.fit && im.thumbRadius == im.radius {
		return
	}
	dpi := imgDPI(im.Handle)
	scale := float64(dpi) / 96
	dw := int(math.Round(float64(lw) * scale))
	dh := int(math.Round(float64(lh) * scale))
	if dw < 1 {
		dw = 1
	}
	if dh < 1 {
		dh = 1
	}
	radiusPx := float64(im.radius) * scale
	data := imgRenderBitmap(im.shown, dw, dh, im.fit, radiusPx)
	if im.thumbHandle != 0 {
		xc.XImage_Destroy(im.thumbHandle)
		im.thumbHandle = 0
	}
	im.thumbHandle = xc.XImage_LoadFromDataRGBA(data, int32(dw), int32(dh))
	im.thumbSrc = im.shown
	im.thumbW, im.thumbH = lw, lh
	im.thumbFit = im.fit
	im.thumbRadius = im.radius
}

// imgDPI 取元素所属窗口的 DPI(取不到按 96)。
func imgDPI(hEle int) int32 {
	if hEle != 0 {
		if hw := xc.XWidget_GetHWINDOW(hEle); hw != 0 {
			if dpi := xc.XWnd_GetDPI(hw); dpi > 0 {
				return dpi
			}
		}
	}
	return 96
}

// ---- 绘制 ----

func (im *Image) onPaint(hEle int, hDraw int, pbHandled *bool) int {
	p := xui.BeginPaint(hEle, hDraw)
	if p == nil {
		return 0
	}
	*pbHandled = true
	t := xui.Current()
	rc := p.Rc
	radius := im.radius
	if w, h := rc.Right-rc.Left, rc.Bottom-rc.Top; w > 0 && h > 0 {
		if maxR := minInt32(w, h) / 2; radius > maxR {
			radius = maxR
		}
	}
	backdrop := t.Background
	if im.backdrop != nil {
		backdrop = im.backdrop(t)
	}
	// 透明元素重绘不擦底: 先铺宿主底色(圆角时用圆角矩形, 让外角保持透明)。
	p.FillRound(&rc, backdrop, radius)

	if im.loading {
		im.paintPlaceholder(p, t, rc, radius, backdrop)
		return 0
	}
	if im.loaded && im.shown != nil {
		im.paintImage(p, rc, radius)
		im.paintHover(p, rc, radius)
		return 0
	}
	// 主图失败但有兜底图: 画兜底图(不加悬停罩, 不可预览)。
	if im.shown != nil {
		im.paintImage(p, rc, radius)
		return 0
	}
	im.paintEmptyOrError(p, t, rc, radius)
	return 0
}

func (im *Image) paintImage(p *xui.Painter, rc xc.RECT, radius int32) {
	if radius > 0 {
		if im.thumbHandle != 0 {
			p.Draw.XDraw_ImageEx(im.thumbHandle, rc.Left, rc.Top, rc.Right-rc.Left, rc.Bottom-rc.Top)
		}
		return
	}
	if im.baseHandle == 0 {
		return
	}
	iw, ih := im.shownSize()
	if iw <= 0 || ih <= 0 {
		return
	}
	w := float64(rc.Right - rc.Left)
	h := float64(rc.Bottom - rc.Top)
	if w <= 0 || h <= 0 {
		return
	}
	switch im.fit {
	case ImageFitFill:
		p.Draw.XDraw_ImageEx(im.baseHandle, rc.Left, rc.Top, int32(w), int32(h))
	case ImageFitCover:
		scale := math.Max(w/float64(iw), h/float64(ih))
		dw := int32(math.Round(float64(iw) * scale))
		dh := int32(math.Round(float64(ih) * scale))
		x := rc.Left + int32(math.Round((w-float64(dw))/2))
		y := rc.Top + int32(math.Round((h-float64(dh))/2))
		p.Draw.SetClipRect(&rc)
		p.Draw.XDraw_ImageEx(im.baseHandle, x, y, dw, dh)
		p.Draw.ClearClip()
	default: // ImageFitContain
		scale := math.Min(w/float64(iw), h/float64(ih))
		dw := int32(math.Round(float64(iw) * scale))
		dh := int32(math.Round(float64(ih) * scale))
		x := rc.Left + int32(math.Round((w-float64(dw))/2))
		y := rc.Top + int32(math.Round((h-float64(dh))/2))
		p.Draw.XDraw_ImageEx(im.baseHandle, x, y, dw, dh)
	}
}

func (im *Image) paintHover(p *xui.Painter, rc xc.RECT, radius int32) {
	if !im.previewEnabled {
		_ = xui.Hover(im.Handle, false)
		return
	}
	hv := xui.Hover(im.Handle, im.hover && !im.loading)
	if hv <= 0.001 {
		return
	}
	alpha := byte(110*hv + 0.5)
	if alpha > 0 {
		p.FillRound(&rc, xui.RGBA(0, 0, 0, alpha), radius)
	}
	w, h := rc.Right-rc.Left, rc.Bottom-rc.Top
	side := minInt32(w, h) * 28 / 100
	if side < 20 {
		side = 20
	}
	if side > 40 {
		side = 40
	}
	ir := xc.RECT{
		Left:   rc.Left + (w-side)/2,
		Top:    rc.Top + (h-side)/2,
		Right:  rc.Left + (w-side)/2 + side,
		Bottom: rc.Top + (h-side)/2 + side,
	}
	ic := xui.RGBA(255, 255, 255, byte(235*hv+0.5))
	p.Icon(icons.IconEye, &ir, ic, 2)
}

func (im *Image) paintPlaceholder(p *xui.Painter, t *xui.Theme, rc xc.RECT, radius int32, backdrop xui.Color) {
	switch im.placeholder {
	case ImagePlaceholderSkeleton:
		phase := xui.Pulse(im.Handle, true)
		opacity := 0.75 + 0.25*math.Cos(2*math.Pi*phase)
		p.FillRound(&rc, backdrop.Mix(t.Muted, opacity), radius)
	case ImagePlaceholderSpinner:
		p.FillRound(&rc, t.Muted, radius)
		phase := xui.Spin(im.Handle, true)
		box := imgCenteredRect(rc, imgSpinnerSize, imgSpinnerSize, 0)
		p.IconRotated(icons.IconLoaderCircle, &box, t.MutedForeground, 2, phase*2*math.Pi)
	case ImagePlaceholderProgress:
		p.FillRound(&rc, t.Muted, radius)
		w := rc.Right - rc.Left
		pct := int32(math.Round(im.progress))
		if pct < 0 {
			pct = 0
		}
		if pct > 100 {
			pct = 100
		}
		imgSetFont(p, t, imgTextSize, true)
		textRc := rc
		textRc.Top -= imgProgressH
		p.Text(fmt.Sprintf("%d%%", pct), &textRc, t.MutedForeground,
			xcc.TextAlignFlag_Center|xcc.TextAlignFlag_Vcenter)
		// 底部进度条
		if w > 2*imgProgressPadX+8 {
			track := xc.RECT{
				Left:   rc.Left + imgProgressPadX,
				Top:    rc.Bottom - imgProgressBot - imgProgressH,
				Right:  rc.Right - imgProgressPadX,
				Bottom: rc.Bottom - imgProgressBot,
			}
			if track.Top < rc.Top+2 {
				track.Top = rc.Top + 2
				track.Bottom = track.Top + imgProgressH
			}
			p.FillRound(&track, t.Border, imgProgressH/2)
			fillW := (track.Right - track.Left) * pct / 100
			if fillW > 0 {
				fill := xc.RECT{Left: track.Left, Top: track.Top, Right: track.Left + fillW, Bottom: track.Bottom}
				p.FillRound(&fill, t.Primary, imgProgressH/2)
			}
		}
	default:
		// None: 只保留上面已铺的底色。
	}
}

func (im *Image) paintEmptyOrError(p *xui.Painter, t *xui.Theme, rc xc.RECT, radius int32) {
	empty := im.src.isEmpty() && im.loadErr == nil
	p.FillRound(&rc, t.Muted, radius)
	w, h := rc.Right-rc.Left, rc.Bottom-rc.Top
	if w <= 0 || h <= 0 {
		return
	}
	text := im.alt
	if text == "" {
		if empty {
			text = "暂无图片"
		} else {
			text = "图片加载失败"
		}
	}
	icon := icons.IconImageOff
	if empty {
		icon = icons.IconImage
	}
	hasText := text != "" && h >= 44
	if hasText {
		cx := (rc.Left + rc.Right) / 2
		cy := (rc.Top + rc.Bottom) / 2
		box := xc.RECT{Left: cx - imgIconSize/2, Top: cy - 22, Right: cx + imgIconSize/2, Bottom: cy - 22 + imgIconSize}
		p.Icon(icon, &box, t.MutedForeground, 2)
		imgSetFont(p, t, imgTextSize, false)
		tr := xc.RECT{Left: rc.Left + 4, Top: cy + 4, Right: rc.Right - 4, Bottom: cy + 4 + 18}
		p.Text(text, &tr, t.MutedForeground, xcc.TextAlignFlag_Center|xcc.TextAlignFlag_Vcenter)
	} else {
		box := imgCenteredRect(rc, imgIconSize, imgIconSize, 0)
		p.Icon(icon, &box, t.MutedForeground, 2)
	}
}

// ---- 纯绘制 / 像素小工具 ----

// imgSetFont 给 Painter 设置主题字体(指定字号与是否粗体)。
func imgSetFont(p *xui.Painter, t *xui.Theme, size int32, bold bool) {
	if p == nil || t == nil {
		return
	}
	spec := t.FontDefault
	spec.Size = size
	spec.Bold = bold
	if f := xui.FontHandle(spec); f != 0 {
		p.Draw.SetFont(f)
	}
}

// imgCenteredRect 在 rc 内居中取 size×size 的矩形; dy 为垂直偏移。
func imgCenteredRect(rc xc.RECT, w, h, dy int32) xc.RECT {
	cx := rc.Left + (rc.Right-rc.Left)/2
	cy := rc.Top + (rc.Bottom-rc.Top)/2 + dy
	return xc.RECT{Left: cx - w/2, Top: cy - h/2, Right: cx - w/2 + w, Bottom: cy - h/2 + h}
}

func imgAbs32(v int32) int32 {
	if v < 0 {
		return -v
	}
	return v
}

func imgClampFloat(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func imgClampInt32(v, lo, hi int32) int32 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// imgRenderBitmap 把源图按 fit 适配并带圆角蒙版渲染成 dstW×dstH 的非预乘 RGBA 字节
// (物理像素, 高 DPI 下边缘平滑; contain 的留白与圆角外为透明)。
func imgRenderBitmap(src *image.NRGBA, dstW, dstH int, fit ImageFit, radius float64) []byte {
	data := make([]byte, dstW*dstH*4)
	if src == nil || dstW <= 0 || dstH <= 0 {
		return data
	}
	sw, sh := src.Rect.Dx(), src.Rect.Dy()
	if sw <= 0 || sh <= 0 {
		return data
	}
	if radius > float64(minInt32(int32(dstW), int32(dstH)))/2 {
		radius = float64(minInt32(int32(dstW), int32(dstH))) / 2
	}
	var scale, offX, offY float64
	switch fit {
	case ImageFitCover:
		scale = math.Max(float64(dstW)/float64(sw), float64(dstH)/float64(sh))
		offX = (float64(dstW) - float64(sw)*scale) / 2
		offY = (float64(dstH) - float64(sh)*scale) / 2
	case ImageFitFill:
		scale = 0 // Fill 在下面单独按轴映射
	default: // Contain
		scale = math.Min(float64(dstW)/float64(sw), float64(dstH)/float64(sh))
		offX = (float64(dstW) - float64(sw)*scale) / 2
		offY = (float64(dstH) - float64(sh)*scale) / 2
	}
	for y := 0; y < dstH; y++ {
		py := float64(y) + 0.5
		for x := 0; x < dstW; x++ {
			px := float64(x) + 0.5
			cov := imgRoundCoverage(px, py, float64(dstW), float64(dstH), radius)
			if cov <= 0 {
				continue
			}
			var sx, sy float64
			switch fit {
			case ImageFitFill:
				sx = px*float64(sw)/float64(dstW) - 0.5
				sy = py*float64(sh)/float64(dstH) - 0.5
			case ImageFitContain:
				if px < offX || px >= offX+float64(sw)*scale || py < offY || py >= offY+float64(sh)*scale {
					continue
				}
				sx = (px-offX)/scale - 0.5
				sy = (py-offY)/scale - 0.5
			default: // Cover
				sx = (px-offX)/scale - 0.5
				sy = (py-offY)/scale - 0.5
			}
			r, g, b, a := imgSampleBilinear(src, sx, sy)
			i := (y*dstW + x) * 4
			data[i] = r
			data[i+1] = g
			data[i+2] = b
			data[i+3] = byte(float64(a)*cov + 0.5)
		}
	}
	return data
}

// imgSampleBilinear 在源图 NRGBA 上双线性采样, 返回非预乘 RGBA(越界夹到边缘)。
func imgSampleBilinear(src *image.NRGBA, sx, sy float64) (byte, byte, byte, byte) {
	w, h := src.Rect.Dx(), src.Rect.Dy()
	if w <= 0 || h <= 0 {
		return 0, 0, 0, 0
	}
	maxX, maxY := float64(w-1), float64(h-1)
	if sx < 0 {
		sx = 0
	} else if sx > maxX {
		sx = maxX
	}
	if sy < 0 {
		sy = 0
	} else if sy > maxY {
		sy = maxY
	}
	x0, y0 := int(math.Floor(sx)), int(math.Floor(sy))
	x1, y1 := x0+1, y0+1
	if x1 > w-1 {
		x1 = w - 1
	}
	if y1 > h-1 {
		y1 = h - 1
	}
	fx, fy := sx-float64(x0), sy-float64(y0)
	i00 := (y0*src.Stride + x0*4)
	i10 := (y0*src.Stride + x1*4)
	i01 := (y1*src.Stride + x0*4)
	i11 := (y1*src.Stride + x1*4)
	out := [4]byte{}
	for c := 0; c < 4; c++ {
		v00 := float64(src.Pix[i00+c])
		v10 := float64(src.Pix[i10+c])
		v01 := float64(src.Pix[i01+c])
		v11 := float64(src.Pix[i11+c])
		top := v00 + (v10-v00)*fx
		bot := v01 + (v11-v01)*fx
		out[c] = byte(top + (bot-top)*fy + 0.5)
	}
	return out[0], out[1], out[2], out[3]
}

// imgRoundCoverage 返回点 (px,py) 在圆角矩形 [0,w]×[0,h] 内的抗锯齿覆盖率(0~1)。
func imgRoundCoverage(px, py, w, h, r float64) float64 {
	if w <= 0 || h <= 0 {
		return 0
	}
	if r <= 0 {
		if px >= 0 && px <= w && py >= 0 && py <= h {
			return 1
		}
		return 0
	}
	if r > math.Min(w, h)/2 {
		r = math.Min(w, h) / 2
	}
	qx := math.Abs(px-w/2) - (w/2 - r)
	qy := math.Abs(py-h/2) - (h/2 - r)
	if qx < 0 {
		qx = 0
	}
	if qy < 0 {
		qy = 0
	}
	d := math.Hypot(qx, qy) - r
	if d <= -0.5 {
		return 1
	}
	if d >= 0.5 {
		return 0
	}
	return 0.5 - d
}
