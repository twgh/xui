package ui

import (
	"image"
	"image/draw"
	"math"

	"github.com/twgh/xcgui/app"
	"github.com/twgh/xcgui/widget"
	"github.com/twgh/xcgui/window"
	"github.com/twgh/xcgui/xc"
	"github.com/twgh/xcgui/xcc"
	"github.com/twgh/xui"
)

// CardSize 卡片尺寸预设, 对应 shadcn card.tsx 的 size。
// shadcn 用 `--card-spacing` 表达内边距: default = spacing(4) = 16px, sm = spacing(3) = 12px。
type CardSize int

const (
	CardSizeDefault CardSize = iota // 内边距 16
	CardSizeSm                      // 内边距 12(卡片标题也应变小, 见下)
)

// CardVariant 卡片形态, 对应 Ant Design Card 的 variant(outlined / borderless)与 type=inner。
//
// 本库没有内建卡头插槽, antd 的 bordered / inner 两个正交开关收敛成单一形态三档:
//   - outlined(默认): bg-card + ring-1 ring-foreground/10, 对应 shadcn card.tsx;
//   - borderless: 去掉描边, 保留卡片底色(在灰底页面背景上使用);
//   - inner: 嵌套层级卡片, 底色 = Card 与 Muted 各半的实色(≈ bg-muted/50), 描边同 outlined。
type CardVariant int

const (
	CardVariantOutlined   CardVariant = iota // 默认: 有描边
	CardVariantBorderless                    // 无描边
	CardVariantInner                         // 嵌套内部卡片: bg-muted/50
)

// CardOption 卡片配置项。
type CardOption func(*Card)

// WithCardSize 设置卡片尺寸预设(sm = 内边距 12)。
func WithCardSize(s CardSize) CardOption { return func(c *Card) { c.size = s } }

// WithCardSpacing 直接设置卡片的内边距 / 段间距(对应上游 `--card-spacing` 任意值, 如 16/20/24/32)。
//
// 它同时作用于内容区的左右内距与上下外边距、以及页脚的内边距 —— 单独改 `Card.Padding`
// 字段不会同步这些, 布局会错位。与 WithCardSize 一起用时后写的生效。
func WithCardSpacing(px int32) CardOption {
	return func(c *Card) { c.spacing = px; c.spacingSet = true }
}

// WithCardVariant 设置卡片形态(默认 CardVariantOutlined)。对应 antd Card 的 variant 与 type=inner。
func WithCardVariant(v CardVariant) CardOption { return func(c *Card) { c.variant = v } }

// WithCardHoverable 开启悬停浮起(悬停时描边加深 + 底部内阴影淡入)。
func WithCardHoverable() CardOption { return func(c *Card) { c.hoverable = true } }

// WithCardLoading 让卡片以加载态创建: 内容子项隐藏, 显示骨架占位块(操作组照常显示)。
// 卡片构造后继续添加的内容子项会在下一轮重绘前自动隐藏(见 SetLoading)。
func WithCardLoading() CardOption { return func(c *Card) { c.loading = true } }

// Card 自绘卡片容器: 圆角面板 + 边框, 自带标题/说明/页脚类型的静态排版助手。
//
// 与 shadcn card.tsx 对齐: rounded-xl, bg-card, ring-1 ring-foreground/10
// (卡片描边是 10% 前景色, 不是 Border 令牌), 内边距 16(或 size=sm 的 12)。
//
// **卡片本身是布局容器**(底层 LayoutEle, 竖直流式): 内容区
// (ContentStack 返回的那个)是它的子项, 随卡片尺寸自动跟随 —— 卡片被父布局拉伸/切成
// Auto 高度时, 内容区与其内的控件一起跟随, 不需要调用方重算宽度。
// 卡片若要按内容自撑高度, 把布局项高度声明成 `xcc.Layout_Size_Auto` 即可。
type Card struct {
	*widget.LayoutEle
	Padding    int32 // 内容内边距(逻辑像素)
	size       CardSize
	stack      *widget.LayoutEle // 内容区(懒建, 只建一个)
	footer     *CardFooter       // 页脚(Footer 建的; 有页脚时内容区底部内距归 0)
	spacing    int32             // WithCardSpacing 的显式值(0 = 未设置)
	spacingSet bool

	variant   CardVariant // 形态: outlined / borderless / inner
	hoverable bool        // 悬停浮起
	hover     bool        // 当前悬停(窗口级 MouseMove 跟踪)
	stopHover func()      // 反注册窗口级悬停监听

	loading         bool              // 加载态: 隐藏内容子项, 显示骨架块
	loadingBox      *widget.LayoutEle // 骨架块(构造时建好, 默认隐藏; Show(false) 会清掉布局声明, 显示时重写)
	loadingTitle    *Skeleton         // 标题条(宽 = 内容宽 40%)
	loadingLines    [3]*Skeleton      // 三行段落占位(前两行铺满, 末行 60% 宽)
	loadingW        int32             // 上次按哪条内容宽算过骨架条宽度
	loadingPend     bool              // 已预约一次骨架宽度重算
	loadingHidden   []cardHiddenChild // 加载态被隐藏的内容子项(保存布局声明供恢复)
	loadingSyncPend bool              // 已预约一次"隐藏加载中新增子项"

	actionBar *CardActionBar // 底部操作组(Actions 建的; 加载态不隐藏)
	grids     []*CardGrid    // 网格容器(Grid 建的; SetSpacing 同步格子内距)
}

// NewCard 创建卡片。cx/cy 是卡片尺寸(放进布局时由布局项声明覆盖); opts 见 WithCardSize 等。
func NewCard(x, y, cx, cy int32, hParent int, opts ...CardOption) *Card {
	ele := widget.NewLayoutEle(x, y, cx, cy, hParent)
	if ele == nil {
		return nil
	}
	c := &Card{LayoutEle: ele, variant: CardVariantOutlined}
	for _, o := range opts {
		o(c)
	}
	c.Padding = 16
	if c.size == CardSizeSm {
		c.Padding = 12
	}
	if c.spacingSet && c.spacing > 0 {
		c.Padding = c.spacing
	}
	// 竖直流式 + 关掉"纵向溢出换列": LayoutEle 在主轴放不下下一项时会把它甩到下一列
	// (x += 容器宽度, y = 0), 表现为控件整块消失(实测, 见 DESIGN 第八节 41)。
	ele.EnableHorizon(false)
	ele.EnableLayout(true)
	ele.EnableAutoWrap(false)
	ele.EnableBkTransparent(true)
	ele.AddEvent_Paint(c.onPaint)
	// 描边在 Paint_End 画: 父元素 Paint 先于子元素, 直接画在 onPaint 里会被
	// 页脚 / 操作组 / 封面图这些满宽子项的填充盖掉, 只剩上面有边框(见 DESIGN 第八节)。
	ele.EnableEvent_XE_PAINT_END()
	ele.AddEvent_Paint_End(c.onPaintEnd)
	xui.AttachWindow(ele.Handle)

	c.buildLoadingBox()
	if c.hoverable {
		c.enableHoverWatch()
	}
	if c.loading {
		c.applyLoading(true)
	}
	return c
}

// Variant 返回卡片形态(默认 CardVariantOutlined)。
func (c *Card) Variant() CardVariant {
	if c == nil {
		return CardVariantOutlined
	}
	return c.variant
}

// SetVariant 运行时切换形态(outlined / borderless / inner), 只重绘不重排。
func (c *Card) SetVariant(v CardVariant) *Card {
	if c == nil || c.LayoutEle == nil {
		return c
	}
	if c.variant == v {
		return c
	}
	c.variant = v
	c.Redraw(false)
	return c
}

// Hoverable 报告是否开启悬停浮起。
func (c *Card) Hoverable() bool { return c != nil && c.hoverable }

// SetHoverable 开关悬停浮起: 开启时挂窗口级 MouseMove 监听, 关闭时立即复位并移除监听。
func (c *Card) SetHoverable(on bool) *Card {
	if c == nil || c.LayoutEle == nil {
		return c
	}
	if on == c.hoverable {
		return c
	}
	c.hoverable = on
	if on {
		c.enableHoverWatch()
	} else {
		c.disableHoverWatch()
		c.hover = false
		c.Redraw(false)
	}
	return c
}

// Loading 报告卡片是否处于加载态。
func (c *Card) Loading() bool { return c != nil && c.loading }

// SetLoading 切换加载态(对应 antd Card 的 loading):
// 加载态隐藏内容子项(内容区 / 页脚 / 通栏块 / 图片), 显示骨架占位块, 操作组照常显示;
// 关闭时恢复全部内容子项被隐藏前的布局声明并重排。
//
// 隐藏不用裸 Show(false) 记个状态了事: 它会把布局项宽高类型清成 Layout_Size_Disable 且
// Show(true) 不恢复(见 DESIGN 第八节 197), 所以切换时逐个保存 / 写回布局声明与元素矩形。
func (c *Card) SetLoading(on bool) *Card {
	if c == nil || c.LayoutEle == nil {
		return c
	}
	if on == c.loading && !on {
		return c
	}
	c.applyLoading(on)
	return c
}

// applyLoading 落实加载态切换。
func (c *Card) applyLoading(on bool) {
	if c == nil || c.LayoutEle == nil || c.loadingBox == nil {
		return
	}
	if on {
		c.loading = true
		c.syncLoadingChildren()
		return
	}
	if !c.loading {
		return
	}
	var old xc.RECT
	xc.XEle_GetWndClientRect(c.Handle, &old)
	c.loading = false
	c.loadingBox.Show(false)
	c.setLoadingPulse(false)
	c.restoreLoadingChildren()
	reflowAfterResize(c.Handle, old)
	c.Redraw(false)
}

// ContentLeft 内容区左边界(相对卡片) —— 即内边距。
func (c *Card) ContentLeft() int32 { return c.Padding }

// ContentTop 内容区上边界(相对卡片) —— 即内边距。
func (c *Card) ContentTop() int32 { return c.Padding }

// Size 返回卡片尺寸预设(sm 卡片的内边距/页脚内边距都是 12)。
func (c *Card) Size() CardSize {
	if c == nil {
		return CardSizeDefault
	}
	return c.size
}

// TitleSize 返回卡片标题字号(对应上游 `text-base` / sm 卡片的 `text-sm`):
// default 16, sm 14。标题创建后用它设置字号, 与卡片尺寸保持一致。
func (c *Card) TitleSize() int32 {
	if c != nil && c.size == CardSizeSm {
		return 14
	}
	return 16
}

// SetSpacing 运行时改卡片内边距 / 段间距(对应上游 `--card-spacing`), 并同步内容区与页脚后重排。
//
// 只改 `Card.Padding` 字段不会同步内容区与页脚的内距(它们各自记着自己的值), 界面会错位,
// 改间距一律走这里。
func (c *Card) SetSpacing(px int32) *Card {
	if c == nil {
		return nil
	}
	if px < 0 {
		px = 0
	}
	c.spacing, c.spacingSet = px, true
	c.Padding = px
	c.syncSpacing()
	return c
}

// Spacing 返回当前内边距 / 段间距(= 字段 Padding 的当前值)。
func (c *Card) Spacing() int32 {
	if c == nil {
		return 0
	}
	return c.Padding
}

// syncSpacing 把 Padding 下发到内容区(左右内距、上边距与下边距)和页脚内距, 然后重排。
//
// 内容区的下边距在有页脚时归 0: 上游 card.tsx 用 `has-data-[slot=card-footer]:pb-0`
// 去掉卡片底部内距 —— 页脚自带 padding, 否则内容与页脚之间会多出一整段内距。
func (c *Card) syncSpacing() {
	if c == nil {
		return
	}
	if c.stack != nil && xc.XC_IsHXCGUI(c.stack.Handle, xcc.XC_ELE) {
		// 先设元素 padding(左右)再设布局项外边距(上下) —— 顺序无要求, 但两处都要设,
		// 否则卡片被 Fill 宽排过后子项会按卡片全宽解析而向右溢出(见 DESIGN 第八节 129)。
		c.stack.SetPadding(c.Padding, 0, c.Padding, 0)
		bottom := c.Padding
		if c.footer != nil {
			bottom = 0
		}
		c.stack.LayoutItem_SetMargin(0, c.Padding, 0, bottom)
		c.stack.AdjustLayout()
	}
	if c.footer != nil {
		c.footer.SetPadding(c.Padding)
	}
	// 骨架块与内容区同口径: 左右 padding 约束骨架条宽, 上下外边距计入 Auto 高。
	if c.loadingBox != nil && xc.XC_IsHXCGUI(c.loadingBox.Handle, xcc.XC_ELE) {
		c.loadingBox.LayoutItem_SetMargin(0, c.Padding, 0, c.Padding)
		c.loadingBox.SetPadding(c.Padding, 0, c.Padding, 0)
		c.loadingW = 0
		if c.loading {
			c.scheduleLoadingWidths()
		}
		c.loadingBox.AdjustLayout()
	}
	// 网格格子的四边内距跟随卡片 spacing(对应 antd 的 bodyPadding / bodyPaddingSM)。
	for _, g := range c.grids {
		g.syncPadding()
	}
	c.AdjustLayout()
	c.Redraw(false)
}

// Footer 创建与卡片尺寸匹配的页脚(内边距跟随卡片: default 16 / sm 12, 或 WithCardSpacing 的值),
// 并以 Fill 宽作为卡片的布局项 —— 通常直接用它, 不必再算 NewCardFooter 的参数。
func (c *Card) Footer(cy int32) *CardFooter {
	if c == nil {
		return nil
	}
	f := NewCardFooter(0, 0, 0, cy, c.Handle, WithCardFooterPadding(c.Padding))
	if f == nil {
		return nil
	}
	xui.ItemFill(f)
	c.footer = f
	c.syncSpacing() // 有页脚了: 内容区底部内距归 0(见 syncSpacing)
	return f
}

// ContentWidth 内容区当前宽度(卡片宽 - 两侧内边距)。
func (c *Card) ContentWidth() int32 { return c.GetWidth() - c.Padding*2 }

// ContentStack 取卡片的内容区 —— 一个纵向流式布局容器, 卡片里那串内容都挂在它下面。
// 子项间距 space; 左右内边距用**元素 padding**表达, 上下用布局项外边距(计入卡片 Auto 高度)。
//
// 左右不能写成布局项外边距: 卡片是 Fill 宽时(Card 自己被父布局排过), 外边距只平移内容区,
// 子项的 Fill 宽仍按**卡片全宽**解析 —— 行容器/Progress/分隔线会向右溢出 16px, 贴右缘的
// 文字和按钮被卡片边界裁掉(实测, 见 DESIGN 第八节 129)。元素 padding 会真实约束子项 Fill 宽。
//
// 高度按**内容自撑**(Auto): 卡片高度可以是 Auto(自撑)也可以是固定值, 内容都贴着上边排。
// 内容要撑满卡片高度(表格/树/图标网格这类"越高越好"的内容)时, 卡片高度给固定值(或 Fill),
// 再对内容区与目标子项声明 `xui.ItemFillHeight`。
//
// 同一个卡片只建一个内容区: 重复调用返回同一个, 只是把 space 改掉。
func (c *Card) ContentStack(space int32) *widget.LayoutEle {
	if c.stack == nil {
		l := widget.NewLayoutEle(0, 0, 0, 0, c.Handle)
		l.EnableHorizon(false)
		l.EnableLayout(true)
		l.EnableBkTransparent(true)
		l.EnableAutoWrap(false)
		l.LayoutItem_SetWidth(xcc.Layout_Size_Fill, 0)
		l.LayoutItem_SetHeight(xcc.Layout_Size_Auto, 0)
		bottom := c.Padding
		if c.footer != nil {
			bottom = 0 // 页脚自带内距, 内容区下边距归 0(见 syncSpacing)
		}
		l.LayoutItem_SetMargin(0, c.Padding, 0, bottom) // 上下用外边距, 计入卡片 Auto 高度
		l.SetPadding(c.Padding, 0, c.Padding, 0)        // 左右用元素 padding, 约束子项 Fill 宽
		c.stack = l
	}
	c.stack.SetSpace(space)
	return c.stack
}

// FullBleed 创建一个**通栏**子容器: 左右不受卡片内边距约束(内容贴到卡片左右边缘),
// 对应上游用 `-mx-(--card-spacing)` 做的 edge-to-edge 块(分隔线 / 图片 / 表格)。
//
// 它不是 ContentStack 的子项 —— 内容区的左右内边距是由元素 padding 实现的, 子项无法
// "逃出"这层约束(改用负外边距会让 Fill 子项按错误宽度解析, 见 DESIGN 8.129)。
// 所以通栏块是**卡片的直接子项**, 按创建顺序参与卡片的竖排:
//
//	stack := card.ContentStack(12)   // 先填内容
//	...                            // 通栏块想要在内容**上方**时, 就在建内容区之前创建
//	img := card.FullBleed(0)       // 0 = 高度按内容自撑
//	ui.NewLabel(0, 0, 0, 0, "通栏内容", img.Handle)
//
// 有页脚时通栏块与页脚之间不再额外留内距(页脚自带 p-(--card-spacing))。
func (c *Card) FullBleed(cy int32) *widget.LayoutEle {
	if c == nil {
		return nil
	}
	l := widget.NewLayoutEle(0, 0, 0, cy, c.Handle)
	if l == nil {
		return nil
	}
	l.EnableHorizon(false)
	l.EnableLayout(true)
	l.EnableBkTransparent(true)
	l.EnableAutoWrap(false)
	l.LayoutItem_SetWidth(xcc.Layout_Size_Fill, 0)
	if cy > 0 {
		l.LayoutItem_SetHeight(xcc.Layout_Size_Fixed, cy)
	} else {
		l.LayoutItem_SetHeight(xcc.Layout_Size_Auto, 0)
	}
	// 通栏块存在时, 内容区底部内距照旧(它可能夹在内容区与页脚之间), 不需要改 stack。
	xui.AttachWindow(l.Handle)
	return l
}

// CardImage 卡片图片槽: 宽铺满卡片, 贴卡片上/下外缘的圆角跟随卡片, 高度按图片宽高比随卡片宽度自适应。
type CardImage struct {
	*widget.LayoutEle
	card   *Card
	handle int
	iw, ih int32 // 图片原始宽高(只用于算比例)
	lastW  int32 // 最近一次用于同步的宽度, 高度回写引发的尺寸事件靠它去重
	queued bool
}

// Image 在卡片里放一个通栏图片槽(卡片的直接子项, 与 FullBleed 同一条竖排):
// 宽铺满卡片, 高度 = 当前卡宽 × 图片高/宽 —— 卡片变宽变窄时自动跟随。
// 图片位于卡片最上 / 最下外缘时, 该侧的圆角跟随卡片圆角(与 antd Card 封面一致);
// 夹在中间时该侧保持直角。想要它在内容上方, 就在 ContentStack 之前创建。加载失败返回 nil(不占布局)。
func (c *Card) Image(path string) *CardImage {
	if c == nil || path == "" {
		return nil
	}
	h := xc.XImage_LoadFile(path)
	if h == 0 {
		return nil
	}
	return c.imageSlot(h, xc.XImage_GetWidth(h), xc.XImage_GetHeight(h))
}

// ImageData 用已解码的图片创建通栏图片槽(口径同 Image: 宽度铺满、外缘圆角跟随卡片、高度按比例)。
func (c *Card) ImageData(img image.Image) *CardImage {
	if c == nil || img == nil {
		return nil
	}
	b := img.Bounds()
	if b.Dx() <= 0 || b.Dy() <= 0 {
		return nil
	}
	rgba, ok := img.(*image.RGBA)
	if !ok {
		rgba = image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
		draw.Draw(rgba, rgba.Bounds(), img, b.Min, draw.Src)
	}
	h := xc.XImage_LoadFromGoImage(rgba)
	if h == 0 {
		return nil
	}
	return c.imageSlot(h, int32(b.Dx()), int32(b.Dy()))
}

func (c *Card) imageSlot(handle int, iw, ih int32) *CardImage {
	el := widget.NewLayoutEle(0, 0, 0, 0, c.Handle)
	if el == nil {
		xc.XImage_Destroy(handle)
		return nil
	}
	el.EnableHorizon(false)
	el.EnableLayout(true)
	el.EnableBkTransparent(true)
	el.EnableAutoWrap(false)
	el.LayoutItem_SetWidth(xcc.Layout_Size_Fill, 0)
	el.LayoutItem_SetHeight(xcc.Layout_Size_Fixed, 0)

	ci := &CardImage{LayoutEle: el, card: c, handle: handle, iw: iw, ih: ih}
	el.AddEvent_Paint(ci.onPaint)
	el.AddEvent_Size(func(hEle int, _ xcc.AdjustLayout_, _ uint32, _ *bool) int {
		ci.onSize()
		return 0
	})
	el.AddEvent_Destroy(func(hEle int, _ *bool) int {
		if ci.handle != 0 {
			xc.XImage_Destroy(ci.handle)
			ci.handle = 0
		}
		return 0
	})
	xui.AttachWindow(el.Handle)
	return ci
}

func (ci *CardImage) onPaint(hEle int, hDraw int, pbHandled *bool) int {
	p := xui.BeginPaint(hEle, hDraw)
	if p == nil {
		return 0
	}
	*pbHandled = true
	if ci.handle != 0 {
		rc := p.Rc
		r := xui.Current().RadiusXl()
		// XDraw_ImageMaskRect 的圆角 RECT 映射: Left=左上, Top=右上, Right=右下, Bottom=左下(探针实测)。
		round := xc.RECT{}
		if parent := xc.XWidget_GetParentEle(hEle); parent != 0 {
			if cardEdgeChild(parent, hEle, false) {
				round.Left, round.Top = r, r
			}
			if cardEdgeChild(parent, hEle, true) {
				round.Right, round.Bottom = r, r
			}
		}
		if round.Left != 0 || round.Top != 0 || round.Right != 0 || round.Bottom != 0 {
			p.Draw.ImageMaskRect(ci.handle, &rc, &rc, &round)
		} else {
			p.Draw.XDraw_ImageEx(ci.handle, rc.Left, rc.Top, rc.Right-rc.Left, rc.Bottom-rc.Top)
		}
	}
	return 0
}

// onSize 宽度变化时排队回写高度。高度回写会再触发一次尺寸事件, 用 lastW 去重;
// 真正的写高放到下一轮消息, 避免在布局趟里改尺寸造成重入/震荡(同 AspectRatio)。
func (ci *CardImage) onSize() {
	if ci == nil {
		return
	}
	w := ci.GetWidth()
	if w <= 0 || w == ci.lastW {
		return
	}
	ci.lastW = w
	if ci.queued {
		return
	}
	ci.queued = true
	app.AfterFunc(0, func() {
		ci.queued = false
		ci.applyHeight()
	})
}

// applyHeight 按当前宽度写回固定高度(通栏槽只缩放宽, 不裁切)。
func (ci *CardImage) applyHeight() {
	if ci == nil || ci.handle == 0 || ci.iw <= 0 || ci.ih <= 0 {
		return
	}
	if !xc.XC_IsHXCGUI(ci.Handle, xcc.XC_ELE) {
		return
	}
	w := ci.GetWidth()
	if w <= 0 {
		return
	}
	h := int32(math.Round(float64(w) * float64(ci.ih) / float64(ci.iw)))
	if h <= 0 || h == ci.GetHeight() {
		return
	}
	ci.SetHeight(h)
	ci.LayoutItem_SetHeight(xcc.Layout_Size_Fixed, h)
	if ci.card != nil {
		ci.card.AdjustLayout()
	}
	ci.Redraw(false)
}

func (c *Card) onPaint(hEle int, hDraw int, pbHandled *bool) int {
	p := xui.BeginPaint(hEle, hDraw)
	if p == nil {
		return 0
	}
	*pbHandled = true
	t := xui.Current()
	if c.loading {
		// 加载态下新增的直接子项(如 WithCardLoading() 之后再建内容区)在下一轮消息里隐藏,
		// 不在绘制回调里改子项显隐。
		c.scheduleLoadingSync()
	}
	hv := 0.0
	if c.hoverable {
		hv = xui.Hover(hEle, c.hover)
	}
	c.paintShell(p, t, hv)
	return 0
}

// fillColor 返回卡片当前形态的底色(inner = Card 与 Muted 各半的实色, 避免半透明叠画)。
func (c *Card) fillColor(t *xui.Theme) xui.Color {
	if c != nil && c.variant == CardVariantInner {
		return t.Card.Mix(t.Muted, 0.5)
	}
	return t.Card
}

// paintShell 画卡片底色与 hoverable 的底部内阴影带; 描边另在 onPaintEnd(子元素之后)画。
//
// 自绘元素裁剪在自身矩形内(见 DESIGN-PITFALLS 255), 画不出 CSS box-shadow 那样的外投影,
// 悬停"浮起"用内描边加深 + 底部 3px 内阴影带近似(内阴影带由"整块铺淡黑再盖回卡片底"留下边缘)。
func (c *Card) paintShell(p *xui.Painter, t *xui.Theme, hv float64) {
	r := t.RadiusXl()
	fill := c.fillColor(t)
	p.FillRound(&p.Rc, fill, r)
	if c.hoverable && hv > 0 {
		alpha := int(math.Round(18 * hv))
		if alpha > 0 {
			if alpha > 255 {
				alpha = 255
			}
			p.FillRound(&p.Rc, xui.RGBA(0, 0, 0, byte(alpha)), r)
			inner := p.Rc
			inner.Left++
			inner.Top++
			inner.Right--
			inner.Bottom -= 3
			if inner.Right-inner.Left > 2 && inner.Bottom-inner.Top > 2 {
				ir := r - 1
				if ir < 0 {
					ir = 0
				}
				p.FillRound(&inner, fill, ir)
			}
		}
	}
}

// onPaintEnd 在卡片全部子项绘制完成后画描边(ring-1 foreground/10, hoverable 时过渡到 /20)。
// 满宽子项(页脚 / 操作组 / 封面图)会铺到卡片边缘, 描边必须画在它们之上, 四边边框才完整。
func (c *Card) onPaintEnd(hEle int, hDraw int, pbHandled *bool) int {
	if c.variant == CardVariantBorderless {
		return 0
	}
	p := xui.BeginPaint(hEle, hDraw)
	if p == nil {
		return 0
	}
	*pbHandled = true
	t := xui.Current()
	hv := 0.0
	if c.hoverable {
		hv = xui.Hover(hEle, c.hover)
	}
	ring := xui.Fade(t.Foreground.WithAlpha(26), t.Foreground.WithAlpha(51), hv)
	p.StrokeRound(&p.Rc, ring, t.RadiusXl(), 1)
	return 0
}

// NewCardTitle 卡片标题。
// 与 shadcn card.tsx 对齐: `text-base`(16) + `font-medium`(中文下 500 回落到常规字重,
// 所以不开粗体 —— 用粗体字形会明显偏粗)。size=sm 的卡片标题应为 text-sm(14),
// 用 `card.TitleSize()` 取字号后 `SetFontSize`(构造器拿不到所属卡片, 无法自动判断)。
func NewCardTitle(x, y, cx int32, text string, hParent int) *Label {
	return NewLabel(x, y, cx, 24, text, hParent).SetFontSize(16)
}

// NewCardDescription 卡片说明文字。
// 与 shadcn card.tsx 对齐: `text-sm text-muted-foreground`(弱化色)。
func NewCardDescription(x, y, cx int32, text string, hParent int) *Label {
	return NewLabel(x, y, cx, 20, text, hParent).SetMuted()
}

// CardHeader 卡片头: 一行两列 —— 左列放标题/说明(竖排), 右列放动作(贴右上)。
//
// 对齐 shadcn card.tsx:
//   - CardHeader = grid auto-rows-min items-start gap-1, 有 CardAction 时
//     grid-cols-[1fr_auto](左列占满剩余宽, 动作列按内容宽);
//   - CardAction = col-start-2 row-span-2 row-start-1 self-start justify-self-end
//     —— **跨越标题与说明两行、顶端对齐**贴在右上角。所以动作列是整行高的一块,
//     不是"标题行里的一格": 标题再长(换行)动作也不会被挤下去。
//
// 用法(parent = 卡片内容区 ContentStack 的返回值, space = shadcn 的 gap-1 = 4):
//
//	h := ui.NewCardHeader(stack.Handle, 4)
//	xui.ItemFill(ui.NewCardTitle(0, 0, 0, "标题", h.TitleStack().Handle))
//	xui.ItemFill(ui.NewCardDescription(0, 0, 0, "说明", h.TitleStack().Handle))
//	xui.ItemFill(ui.NewButton(0, 0, 0, 0, "", h.ActionStack().Handle,
//		ui.WithIcon(icons.IconEllipsis), ui.WithSize(ui.ButtonSizeIconSm)))
type CardHeader struct {
	*widget.LayoutEle
	title        *widget.LayoutEle
	action       *widget.LayoutEle
	space        int32
	titleW       int32        // 上次写回标题/描述子项的 Fixed 宽(见 syncTitleWidth)
	synced       map[int]bool // 由 syncTitleWidth 锁过宽的标题列子项(后续尺寸变化要跟着更新)
	syncPending  bool
	narrow       bool // 当前是否处于"窄卡"排布(动作列换到第二行)
	narrowQueued bool
}

// cardHeaderStackW 是卡片头的换行断点: 宽度小于它时动作列从右上角换到标题下方
// (上游用 @container/card-header 的容器查询做同一件事)。
const cardHeaderStackW int32 = 300

// NewCardHeader 创建卡片头。parent 传卡片内容区(ContentStack 的返回值)。
// 头的宽度已声明为 Fill(卡片内容区宽), 高度 Auto 自撑, 调用方不需要再声明尺寸。
func NewCardHeader(x, y, cx int32, hParent int, space int32) *CardHeader {
	row := widget.NewLayoutEle(x, y, cx, 0, hParent)
	if row == nil {
		return nil
	}
	h := &CardHeader{LayoutEle: row, space: space}
	row.EnableHorizon(true)
	row.EnableLayout(true)
	row.EnableBkTransparent(true)
	row.EnableAutoWrap(false) // 横向行放不下时别把动作列甩到下一行(见 DESIGN 41)
	row.SetSpace(space)
	row.SetAlignV(xcc.Layout_Align_Top) // items-start: 动作列顶端对齐
	row.LayoutItem_SetWidth(xcc.Layout_Size_Fill, 0)
	row.LayoutItem_SetHeight(xcc.Layout_Size_Auto, 0)
	xui.AttachWindow(row.Handle)
	// 左列先建出来(哪怕没人往里放标题): 它是 `1fr` 的占位列, 只有它存在,
	// 只放动作、不写标题的卡片头才会把动作顶到右边(同 shadcn 的 grid-cols-[1fr_auto])。
	h.TitleStack()
	// 容器查询(@container/card-header)的等价物: 卡片头变窄时把动作列换到标题下方。
	row.AddEvent_Size(func(hEle int, nFlags xcc.AdjustLayout_, nAdjustNo uint32, pbHandled *bool) int {
		h.scheduleResponsive()
		return 0
	})
	return h
}

// scheduleResponsive 把"按宽度切横/竖排布"推迟到下一轮消息: 在尺寸事件里改布局方向会重入
// 当前布局趟。
func (h *CardHeader) scheduleResponsive() {
	if h == nil || h.narrowQueued {
		return
	}
	h.narrowQueued = true
	app.AfterFunc(0, func() {
		h.narrowQueued = false
		h.applyResponsive()
	})
}

// applyResponsive 按卡片头当前宽度切换排布:
//   - 宽卡(≥ cardHeaderStackW): 横向一行两列 —— 标题列 Weight 1 吃剩余, 动作列贴右上;
//   - 窄卡: 竖向两行 —— 标题列铺满, 动作列缩到内容宽并右对齐(放到标题下面)。
func (h *CardHeader) applyResponsive() {
	if h == nil || h.title == nil || !xc.XC_IsHXCGUI(h.Handle, xcc.XC_ELE) {
		return
	}
	w := h.GetWidth()
	if w <= 0 {
		return
	}
	narrow := h.action != nil && w < cardHeaderStackW
	if narrow == h.narrow {
		return
	}
	h.narrow = narrow
	if narrow {
		h.EnableHorizon(false)
		h.title.LayoutItem_SetWidth(xcc.Layout_Size_Fill, 0)
		h.action.SetAlignH(xcc.Layout_Align_Right) // 竖排时动作缩到内容宽并靠右
	} else {
		h.EnableHorizon(true)
		h.title.LayoutItem_SetWidth(xcc.Layout_Size_Weight, 1)
		h.action.SetAlignH(xcc.Layout_Align_Left)
	}
	h.AdjustLayout()
}

// TitleStack 取左侧标题/说明的竖排容器(构造时已建, 同时充当 1fr 占位列)。
// 标题与说明按 space 间距堆叠。
func (h *CardHeader) TitleStack() *widget.LayoutEle {
	if h.title == nil {
		l := widget.NewLayoutEle(0, 0, 0, 0, h.Handle)
		l.EnableHorizon(false)
		l.EnableLayout(true)
		l.EnableBkTransparent(true)
		l.EnableAutoWrap(false)
		l.SetSpace(h.space)
		l.LayoutItem_SetWidth(xcc.Layout_Size_Weight, 1) // 1fr
		l.LayoutItem_SetHeight(xcc.Layout_Size_Auto, 0)
		// 横向行里的 Weight 宽嵌套列不会把宽度下发给 Fill 子项(见 DESIGN 第八节 101):
		// 卡片内容区改用元素 padding 后(见 129), 标题/描述会变成 0 宽而整段消失。
		// 这里在标题列尺寸确定后, 把它的 Fill 子项按实测宽锁成 Fixed。
		l.AddEvent_Size(func(hEle int, nFlags xcc.AdjustLayout_, nAdjustNo uint32, pbHandled *bool) int {
			h.syncTitleWidth()
			return 0
		})
		h.title = l
	}
	return h.title
}

// syncTitleWidth 把标题列的 Fill 子项锁成实测宽。
//
// 标题列是横向行里的 Weight 宽嵌套布局, 它的 Fill 子项(标题/说明)拿不到宽度
// (见 DESIGN 第八节 101)。延迟到下一轮消息再写 Fixed, 避免在布局趟里改子项尺寸
// 触发重入; 宽度没变就完全不动。
func (h *CardHeader) syncTitleWidth() {
	if h == nil || h.title == nil || h.syncPending {
		return
	}
	w := h.title.GetWidth()
	if w <= 0 || w == h.titleW {
		return
	}
	h.syncPending = true
	app.AfterFunc(0, func() {
		h.syncPending = false
		if h == nil || h.title == nil || !xc.XC_IsHXCGUI(h.title.Handle, xcc.XC_ELE) {
			return
		}
		w := h.title.GetWidth()
		if w <= 0 || w == h.titleW {
			return
		}
		h.titleW = w
		next := make(map[int]bool, len(h.synced))
		for i := int32(0); i < xc.XEle_GetChildCount(h.title.Handle); i++ {
			child := xc.XEle_GetChildByIndex(h.title.Handle, i)
			var typ xcc.Layout_Size_
			var cw int32
			xc.XWidget_LayoutItem_GetWidth(child, &typ, &cw)
			// 第一次是 Fill, 锁过之后变成 Fixed —— 后续宽度变化要按"本组件锁过的子项"
			// 继续更新, 不能只看 Fill, 否则缩放后标题/说明停在旧宽。
			if typ == xcc.Layout_Size_Fill || h.synced[child] {
				xc.XWidget_LayoutItem_SetWidth(child, xcc.Layout_Size_Fixed, w)
				next[child] = true
			}
		}
		h.synced = next
		h.title.AdjustLayout()
	})
}

// ActionStack 取右侧动作区(随需创建), 横排、宽高都按内容自撑, 贴右上角。
func (h *CardHeader) ActionStack() *widget.LayoutEle {
	if h.action == nil {
		l := widget.NewLayoutEle(0, 0, 0, 0, h.Handle)
		l.EnableHorizon(true)
		l.EnableLayout(true)
		l.EnableBkTransparent(true)
		l.EnableAutoWrap(false)
		l.SetSpace(h.space)
		l.SetAlignV(xcc.Layout_Align_Center)
		l.LayoutItem_SetWidth(xcc.Layout_Size_Auto, 0)
		l.LayoutItem_SetHeight(xcc.Layout_Size_Auto, 0)
		h.action = l
		// 动作区可能是头部已经排过之后才建的: 补一次"窄卡换行"判定。
		h.scheduleResponsive()
	}
	return h.action
}

// CardFooterOption 页脚配置项。
type CardFooterOption func(*CardFooter)

// WithCardFooterPadding 设置页脚四边内边距(对应 shadcn 的 p-(--card-spacing))。
// 默认 16; size=sm 的卡片传 12(用 Card.Footer 时自动跟随)。
func WithCardFooterPadding(p int32) CardFooterOption {
	return func(f *CardFooter) { f.Padding = p }
}

// CardFooter 卡片页脚: 顶边一条 border-t + bg-muted/50, 只有**下两角**随卡片圆角
// (shadcn card.tsx 的 CardFooter: `flex items-center rounded-b-xl border-t bg-muted/50 p-4`)。
//
// 页脚自己是横向布局容器(子项垂直居中、高度按内容自撑), 内容放在 Content() 返回的
// 内层容器里 —— 那一层带四边内边距, 所以按钮/文字不会贴边。直接挂到页脚上的子项
// 会跳过内边距, 只有确实要贴边的内容(自定义背景/分隔线)才那样用。
//
// 用法: `footer := card.Footer(0)`(推荐, 内边距跟随卡片尺寸), 或
// `ui.NewCardFooter(0, 0, 0, 0, card.Handle)` 后声明 `xui.ItemFill(footer)`;
// 再往 `footer.Content()` 里放控件。
type CardFooter struct {
	*widget.LayoutEle
	Padding int32             // 四边内边距(逻辑像素)
	content *widget.LayoutEle // 内层内容区(带内边距外边距)
}

// NewCardFooter 创建页脚容器。cy 传 0 = 高度按内容自撑(含上下内边距);
// 传固定值则锁高, 内容在页脚内垂直居中。
func NewCardFooter(x, y, cx, cy int32, hParent int, opts ...CardFooterOption) *CardFooter {
	ele := widget.NewLayoutEle(x, y, cx, cy, hParent)
	if ele == nil {
		return nil
	}
	f := &CardFooter{LayoutEle: ele, Padding: 16}
	for _, o := range opts {
		o(f)
	}
	ele.EnableHorizon(true)
	ele.EnableLayout(true)
	ele.EnableAutoWrap(false) // 页脚一行放不下时别把子项甩到下一行(见 DESIGN 41)
	ele.EnableBkTransparent(true)
	ele.SetAlignV(xcc.Layout_Align_Center) // items-center
	ele.LayoutItem_SetWidth(xcc.Layout_Size_Fill, 0)
	if cy > 0 {
		ele.LayoutItem_SetHeight(xcc.Layout_Size_Fixed, cy)
	} else {
		ele.LayoutItem_SetHeight(xcc.Layout_Size_Auto, 0)
	}

	// 内层内容区: 宽铺满, 高按内容自撑。左右内边距用元素 padding(约束子项 Fill 宽),
	// 上下用布局项外边距(计入页脚 Auto 高度)—— 与 ContentStack 同一套原因:
	// 四边都用外边距时, 页脚被父布局排成 Fill 宽后, 内层子项的 Fill 宽会按页脚全宽解析,
	// 右侧溢出 16px(实测, 见 DESIGN 第八节 129)。
	inner := widget.NewLayoutEle(0, 0, 0, 0, ele.Handle)
	inner.EnableHorizon(true)
	inner.EnableLayout(true)
	inner.EnableAutoWrap(false)
	inner.EnableBkTransparent(true)
	inner.SetAlignV(xcc.Layout_Align_Center)
	inner.LayoutItem_SetWidth(xcc.Layout_Size_Fill, 0)
	inner.LayoutItem_SetHeight(xcc.Layout_Size_Auto, 0)
	inner.LayoutItem_SetMargin(0, f.Padding, 0, f.Padding)
	inner.SetPadding(f.Padding, 0, f.Padding, 0)
	f.content = inner

	ele.AddEvent_Paint(f.onPaint)
	xui.AttachWindow(ele.Handle)
	return f
}

// SetPadding 运行时改页脚内边距(对应上游 p-(--card-spacing)), 并重排。
// 用 Card.Footer 建的页脚会被 Card.SetSpacing 自动同步, 不需要单独调用。
func (f *CardFooter) SetPadding(px int32) *CardFooter {
	if f == nil || f.content == nil {
		return f
	}
	if px < 0 {
		px = 0
	}
	f.Padding = px
	f.content.LayoutItem_SetMargin(0, px, 0, px)
	f.content.SetPadding(px, 0, px, 0)
	f.content.AdjustLayout()
	f.AdjustLayout()
	f.Redraw(false)
	return f
}

// Content 返回页脚的内层内容区(横向流式、子项垂直居中、四边已留出内边距)。
// 页脚要竖排(如登录卡的两个整宽按钮)时对返回值调 `EnableHorizon(false)`。
func (f *CardFooter) Content() *widget.LayoutEle {
	if f == nil {
		return nil
	}
	return f.content
}

// ContentStack 设置内容区子项间距并返回它(与 Card.ContentStack 同名同义)。
func (f *CardFooter) ContentStack(space int32) *widget.LayoutEle {
	if f == nil || f.content == nil {
		return nil
	}
	f.content.SetSpace(space)
	return f.content
}

func (f *CardFooter) onPaint(hEle int, hDraw int, pbHandled *bool) int {
	p := xui.BeginPaint(hEle, hDraw)
	if p == nil {
		return 0
	}
	*pbHandled = true
	t := xui.Current()
	// bg-muted/50(半透明底叠在卡片上), 只有贴卡片外缘的那一侧才随 rounded-xl 收角:
	// 后面还跟着操作组时底边是卡片内部边界, 必须保持直角, 否则页脚与操作组之间会漏出圆弧缺口。
	bg := t.Muted.ScaleAlpha(0.5)
	r := t.RadiusXl()
	cc := xui.Corners{}
	if parent := xc.XWidget_GetParentEle(hEle); parent != 0 {
		if cardEdgeChild(parent, hEle, false) {
			cc.TopLeft, cc.TopRight = r, r
		}
		if cardEdgeChild(parent, hEle, true) {
			cc.BottomLeft, cc.BottomRight = r, r
		}
	} else {
		cc.BottomLeft, cc.BottomRight = r, r
	}
	// 一次画出整块圆角, 不用"整块 + 方角补丁"拼接(半透明色在交叠区会合成两次)。
	p.FillRoundCorners(&p.Rc, bg, cc)
	// border-t
	p.Line(p.Rc.Left, p.Rc.Top, p.Rc.Right, p.Rc.Top, t.Border, 1)
	return 0
}

// ===== 加载态与骨架占位 =====

// cardHiddenChild 记录加载态被隐藏的内容子项: 隐藏前的布局项宽高声明与元素矩形。
// Show(false) 会把布局项宽高类型清成 Layout_Size_Disable 且 Show(true) 不恢复(见 DESIGN 第八节 197)。
type cardHiddenChild struct {
	h      int
	wType  xcc.Layout_Size_
	wVal   int32
	hType  xcc.Layout_Size_
	hVal   int32
	margin xc.RECT
	ew, eh int32
}

// cardDirectChildren 返回元素的全部直接子项句柄(按创建顺序)。
func cardDirectChildren(hParent int) []int {
	n := xc.XEle_GetChildCount(hParent)
	if n <= 0 {
		return nil
	}
	out := make([]int, 0, n)
	for i := int32(0); i < n; i++ {
		if h := xc.XEle_GetChildByIndex(hParent, i); h != 0 {
			out = append(out, h)
		}
	}
	return out
}

// cardEdgeChild 判断 hChild 是不是父容器里最上(top=false)/最下(top=true)的可见直接子项。
// 满宽子项(页脚 / 操作组 / 封面图)的填充要盖住卡片边缘: 只有贴外缘的那一侧才按卡片
// 圆角收角, 中间夹着的边界保持直角 —— 否则页脚后面再放操作组时, 页脚底部会提前圆角。
func cardEdgeChild(hParent, hChild int, bottom bool) bool {
	if hParent == 0 || hChild == 0 {
		return false
	}
	first, last := 0, 0
	for _, h := range cardDirectChildren(hParent) {
		if !xc.XC_IsHXCGUI(h, xcc.XC_ELE) || !xc.XWidget_IsShow(h) {
			continue
		}
		if first == 0 {
			first = h
		}
		last = h
	}
	if bottom {
		return last == hChild
	}
	return first == hChild
}

// buildLoadingBox 建内置骨架块(默认隐藏): 标题条 + 三行段落占位, 全部走 Skeleton 的脉冲。
// 位置在卡片直接子项里只是占位 —— 隐藏时布局项为 Disable 不占空间, 加载态显示时别的子项都被隐藏。
func (c *Card) buildLoadingBox() {
	l := widget.NewLayoutEle(0, 0, 0, 0, c.Handle)
	if l == nil {
		return
	}
	l.EnableHorizon(false)
	l.EnableLayout(true)
	l.EnableAutoWrap(false)
	l.EnableBkTransparent(true)
	l.EnableFocus(false)
	l.EnableSwitchFocus(false)
	l.LayoutItem_SetWidth(xcc.Layout_Size_Fill, 0)
	l.LayoutItem_SetHeight(xcc.Layout_Size_Auto, 0)
	l.LayoutItem_SetMargin(0, c.Padding, 0, c.Padding)
	l.SetPadding(c.Padding, 0, c.Padding, 0)
	l.SetSpace(8)

	c.loadingTitle = NewSkeleton(0, 0, 120, 18, l.Handle, WithSkeletonStatic())
	if c.loadingTitle != nil {
		c.loadingTitle.LayoutItem_SetWidth(xcc.Layout_Size_Fixed, 120)
		c.loadingTitle.LayoutItem_SetHeight(xcc.Layout_Size_Fixed, 18)
		c.loadingTitle.LayoutItem_SetMargin(0, 0, 0, 4)
	}
	for i := 0; i < 3; i++ {
		s := NewSkeleton(0, 0, 0, 12, l.Handle, WithSkeletonStatic())
		c.loadingLines[i] = s
		if s == nil {
			continue
		}
		if i < 2 {
			s.LayoutItem_SetWidth(xcc.Layout_Size_Fill, 0)
		} else {
			s.LayoutItem_SetWidth(xcc.Layout_Size_Fixed, 120)
		}
		s.LayoutItem_SetHeight(xcc.Layout_Size_Fixed, 12)
	}
	l.AddEvent_Size(func(hEle int, _ xcc.AdjustLayout_, _ uint32, _ *bool) int {
		c.scheduleLoadingWidths()
		return 0
	})
	xui.AttachWindow(l.Handle)
	l.Show(false)
	c.loadingBox = l
}

// showLoadingBlock 显示骨架块并重写被 Show(false) 清掉的布局声明, 开启脉冲。
func (c *Card) showLoadingBlock() {
	if c == nil || c.loadingBox == nil {
		return
	}
	c.loadingBox.Show(true)
	c.loadingBox.LayoutItem_SetWidth(xcc.Layout_Size_Fill, 0)
	c.loadingBox.LayoutItem_SetHeight(xcc.Layout_Size_Auto, 0)
	c.loadingBox.LayoutItem_SetMargin(0, c.Padding, 0, c.Padding)
	c.loadingBox.SetPadding(c.Padding, 0, c.Padding, 0)
	if c.loadingTitle != nil {
		tw := c.loadingTitle.GetWidth()
		if tw <= 0 {
			tw = 120
		}
		c.loadingTitle.LayoutItem_SetWidth(xcc.Layout_Size_Fixed, tw)
		c.loadingTitle.LayoutItem_SetHeight(xcc.Layout_Size_Fixed, 18)
		c.loadingTitle.LayoutItem_SetMargin(0, 0, 0, 4)
	}
	for i, s := range c.loadingLines {
		if s == nil {
			continue
		}
		if i < 2 {
			s.LayoutItem_SetWidth(xcc.Layout_Size_Fill, 0)
		} else {
			lw := s.GetWidth()
			if lw <= 0 {
				lw = 120
			}
			s.LayoutItem_SetWidth(xcc.Layout_Size_Fixed, lw)
		}
		s.LayoutItem_SetHeight(xcc.Layout_Size_Fixed, 12)
	}
	c.setLoadingPulse(true)
	c.loadingW = 0
	// 骨架条宽度等下一轮布局落定后再按实测宽重算。
	app.AfterFunc(0, func() {
		c.loadingW = 0
		c.syncLoadingWidths()
	})
}

// setLoadingPulse 开关骨架脉冲; 退出加载态即停表(不显式关闭会让 Pulse 定时器空转)。
func (c *Card) setLoadingPulse(on bool) {
	if c.loadingTitle != nil {
		c.loadingTitle.SetPulse(on)
	}
	for _, s := range c.loadingLines {
		if s != nil {
			s.SetPulse(on)
		}
	}
}

// scheduleLoadingWidths 把骨架条宽度重算推迟到下一轮 UI 消息: 尺寸事件里改子项布局会重入。
func (c *Card) scheduleLoadingWidths() {
	if c == nil || c.loadingPend || !c.loading {
		return
	}
	c.loadingPend = true
	app.AfterFunc(0, func() {
		c.loadingPend = false
		c.syncLoadingWidths()
	})
}

// syncLoadingWidths 按骨架块内容宽重算标题条(40%)与末行(60%)的 Fixed 宽。
func (c *Card) syncLoadingWidths() {
	if c == nil || !c.loading || c.loadingBox == nil || !xc.XC_IsHXCGUI(c.loadingBox.Handle, xcc.XC_ELE) {
		return
	}
	w := c.loadingBox.GetWidth() - c.Padding*2
	if w <= 0 || w == c.loadingW {
		return
	}
	c.loadingW = w
	setW := func(s *Skeleton, n int32) {
		if s == nil {
			return
		}
		if n > w {
			n = w
		}
		if n < 1 {
			n = 1
		}
		s.SetWidth(n)
		s.LayoutItem_SetWidth(xcc.Layout_Size_Fixed, n)
	}
	if c.loadingTitle != nil {
		tw := w * 40 / 100
		if tw < 48 {
			tw = 48
		}
		setW(c.loadingTitle, tw)
	}
	if s := c.loadingLines[2]; s != nil {
		lw := w * 60 / 100
		if lw < 48 {
			lw = 48
		}
		setW(s, lw)
	}
	c.loadingBox.AdjustLayout()
}

// hideLoadingChild 隐藏一个内容子项并记下它的布局声明(已记过则不重复隐藏)。
//
// 隐藏不只是 Show(false): 那会把布局项宽高类型清成 Layout_Size_Disable —— 该模式是
// "用元素自身尺寸", 元素矩形还在, 父布局仍会给它留出原来的高度(实测加载态下方留一大块空白);
// 外边距也照算。这里额外把布局项宽高与四边外边距都置 0 不占位, 恢复时原样写回。
func (c *Card) hideLoadingChild(h int) bool {
	for _, st := range c.loadingHidden {
		if st.h == h {
			return false
		}
	}
	st := cardHiddenChild{h: h, ew: xc.XEle_GetWidth(h), eh: xc.XEle_GetHeight(h)}
	xc.XWidget_LayoutItem_GetWidth(h, &st.wType, &st.wVal)
	xc.XWidget_LayoutItem_GetHeight(h, &st.hType, &st.hVal)
	xc.XWidget_LayoutItem_GetMargin(h, &st.margin)
	c.loadingHidden = append(c.loadingHidden, st)
	xc.XWidget_Show(h, false)
	xc.XWidget_LayoutItem_SetWidth(h, xcc.Layout_Size_Fixed, 0)
	xc.XWidget_LayoutItem_SetHeight(h, xcc.Layout_Size_Fixed, 0)
	xc.XWidget_LayoutItem_SetMargin(h, 0, 0, 0, 0)
	return true
}

// restoreLoadingChildren 恢复加载态隐藏的内容子项: Show(true) + 写回保存的布局声明 / 外边距 / 元素矩形。
func (c *Card) restoreLoadingChildren() {
	for _, st := range c.loadingHidden {
		h := st.h
		if !xc.XC_IsHXCGUI(h, xcc.XC_ELE) {
			continue
		}
		xc.XWidget_Show(h, true)
		if st.ew > 0 {
			xc.XEle_SetWidth(h, st.ew)
		}
		if st.eh > 0 {
			xc.XEle_SetHeight(h, st.eh)
		}
		xc.XWidget_LayoutItem_SetWidth(h, st.wType, st.wVal)
		xc.XWidget_LayoutItem_SetHeight(h, st.hType, st.hVal)
		xc.XWidget_LayoutItem_SetMargin(h, st.margin.Left, st.margin.Top, st.margin.Right, st.margin.Bottom)
	}
	c.loadingHidden = nil
}

// syncLoadingChildren 进入 / 保持加载态: 隐藏全部内容子项(操作组与骨架块除外), 显示骨架块。
func (c *Card) syncLoadingChildren() {
	if c == nil || c.loadingBox == nil {
		return
	}
	var old xc.RECT
	xc.XEle_GetWndClientRect(c.Handle, &old)
	added := false
	for _, h := range cardDirectChildren(c.Handle) {
		if h == c.loadingBox.Handle {
			continue
		}
		if c.actionBar != nil && h == c.actionBar.Handle {
			continue
		}
		if !xc.XC_IsHXCGUI(h, xcc.XC_ELE) || !xc.XWidget_IsShow(h) {
			continue
		}
		if c.hideLoadingChild(h) {
			added = true
		}
	}
	boxShown := xc.XWidget_IsShow(c.loadingBox.Handle)
	if added || !boxShown {
		if !boxShown {
			c.showLoadingBlock()
		}
		reflowAfterResize(c.Handle, old)
		c.Redraw(false)
	}
}

// scheduleLoadingSync 加载态下发现还有可见的内容子项(如构造后新加的内容区)时, 下一轮消息隐藏。
func (c *Card) scheduleLoadingSync() {
	if c == nil || c.loadingBox == nil || c.loadingSyncPend || !c.loading {
		return
	}
	need := !xc.XWidget_IsShow(c.loadingBox.Handle)
	if !need {
		for _, h := range cardDirectChildren(c.Handle) {
			if h == c.loadingBox.Handle || (c.actionBar != nil && h == c.actionBar.Handle) {
				continue
			}
			if xc.XC_IsHXCGUI(h, xcc.XC_ELE) && xc.XWidget_IsShow(h) {
				need = true
				break
			}
		}
	}
	if !need {
		return
	}
	c.loadingSyncPend = true
	app.AfterFunc(0, func() {
		c.loadingSyncPend = false
		if c.loading {
			c.syncLoadingChildren()
		}
	})
}

// ===== 悬停跟踪(窗口级 MouseMove) =====

// watchElementHover 用窗口级 MouseMove 跟踪指针是否落在元素矩形内(且祖先都可见)。
//
// 不用元素级 MouseStay/Leave: 指针落在子元素上时父元素收不到 MouseMove(见 DESIGN 第八节 156),
// 悬停 / 离开会随子元素出现抖动; 窗口级每次移动按矩形命中重算最稳, ScrollArea 内也生效。
// 返回反注册函数: 元素销毁时调用(窗口已销毁时跳过; 元素的 XE_DESTROY 在窗口销毁之后才派发)。
func watchElementHover(hEle int, onChange func(bool)) func() {
	if hEle == 0 || onChange == nil {
		return nil
	}
	hWindow := xui.HostWindowOf(hEle)
	if hWindow == 0 {
		return nil
	}
	w := window.NewByHandle(hWindow)
	if w == nil {
		return nil
	}
	inside := func(pt *xc.POINT) bool {
		if pt == nil || !xc.XC_IsHXCGUI(hEle, xcc.XC_ELE) {
			return false
		}
		for h := hEle; h != 0; h = xc.XWidget_GetParentEle(h) {
			if !xc.XWidget_IsShow(h) {
				return false
			}
		}
		var rc xc.RECT
		xc.XEle_GetWndClientRect(hEle, &rc)
		return pt.X >= rc.Left && pt.X < rc.Right && pt.Y >= rc.Top && pt.Y < rc.Bottom
	}
	mvID := w.AddEvent_MouseMove(func(hWin int, nFlags uint, pPt *xc.POINT, pbHandled *bool) int {
		onChange(inside(pPt))
		return 0
	})
	lvID := w.AddEvent_MouseLeave(func(hWin int, pbHandled *bool) int {
		onChange(false)
		return 0
	})
	return func() {
		if !xc.XC_IsHXCGUI(hWindow, xcc.XC_WINDOW) {
			return
		}
		w := window.NewByHandle(hWindow)
		if w == nil {
			return
		}
		if mvID > 0 {
			w.RemoveEvent(xcc.WM_MOUSEMOVE, mvID)
		}
		if lvID > 0 {
			w.RemoveEvent(xcc.WM_MOUSELEAVE, lvID)
		}
	}
}

// enableHoverWatch 给卡片挂窗口级悬停监听(只挂一次)。
func (c *Card) enableHoverWatch() {
	if c == nil || c.LayoutEle == nil || c.stopHover != nil {
		return
	}
	stop := watchElementHover(c.Handle, func(in bool) {
		if c.hover == in {
			return
		}
		c.hover = in
		c.Redraw(false)
	})
	if stop == nil {
		return
	}
	c.stopHover = stop
	c.AddEvent_Destroy(func(hEle int, pbHandled *bool) int {
		if c.stopHover != nil {
			c.stopHover()
			c.stopHover = nil
		}
		return 0
	})
}

// disableHoverWatch 反注册窗口级悬停监听。
func (c *Card) disableHoverWatch() {
	if c == nil || c.stopHover == nil {
		return
	}
	c.stopHover()
	c.stopHover = nil
}

// ===== 底部操作组(actions) =====

// cardActionBarH 是操作组高度(逻辑像素): 居中排 16 图标 / 14 文本。
const cardActionBarH int32 = 44

// CardAction 是底部操作组的一项, 对应 antd Card 的 actions 子节点(图标 + 文本 + 点击回调)。
// 要用按钮 / 开关等复杂节点时改用 CardFooter 组合(见 21.3)。
type CardAction struct {
	Icon     string // lucide path / 整段 SVG, 空串 = 仅文字
	Text     string
	OnClick  func()
	Disabled bool
}

// CardActionBar 卡片底部操作组: 等宽分格 + 项间竖分隔线 + 顶边 border-t, 悬停 Accent 底.
//
// 整块一个自绘 Element(同分页/步骤条): 操作项不可聚焦(同 antd 的 span), 鼠标命中点击;
// 每格内容 = 16px 图标(可省) + 6 间距 + 14px 文本, 水平垂直居中。
type CardActionBar struct {
	*widget.Element
	card     *Card
	actions  []CardAction
	hover    int32
	pressed  int32
	onAction func(index int32)
}

// cardActionCellBounds 返回第 i 格(共 n 格)在 [left, left+width) 内的左右边界。
// 按比例取整而不是固定格宽, 除法余数摊到各格, 最后一格恰好收齐右边缘。
func cardActionCellBounds(i, n int, left, width int32) (int32, int32) {
	if n <= 0 || width <= 0 {
		return left, left
	}
	l := left + int32(int64(width)*int64(i)/int64(n))
	r := left + int32(int64(width)*int64(i+1)/int64(n))
	return l, r
}

// cardActionCellAt 把局部横坐标 x 命中到操作格下标(越界 / 0 项返回 -1)。
// 逐格对照 cardActionCellBounds 判定, 与绘制边界严格一致(不能另用 x*n/width 取整,
// 否则 width 不被 n 整除时边界上的像素会落到相邻格)。
func cardActionCellAt(x, width int32, n int) int32 {
	if n <= 0 || width <= 0 || x < 0 || x >= width {
		return -1
	}
	for i := 0; i < n; i++ {
		l, r := cardActionCellBounds(i, n, 0, width)
		if x >= l && x < r {
			return int32(i)
		}
	}
	return int32(n) - 1
}

// cardDrawText 在 rc 内画单行文本(Vcenter 中文光学上移, 超宽省略号)。
func cardDrawText(p *xui.Painter, text string, rc xc.RECT, color xui.Color, align xcc.TextFormatFlag_) {
	if text == "" || color.IsNone() {
		return
	}
	dy := textVDy(text)
	rcF := xc.RECTF{
		Left:   float32(rc.Left),
		Top:    float32(rc.Top) - dy,
		Right:  float32(rc.Right),
		Bottom: float32(rc.Bottom) - dy,
	}
	p.TextF(text, &rcF, color,
		align|xcc.TextFormatFlag_NoWrap|xcc.TextTrimming_EllipsisCharacter)
}

// Actions 创建(或更新)卡片底部操作组, 作为卡片直接子项贴底。
//
// 操作组是卡片最后一个普通子项(按创建顺序参与竖排); 加载态下操作组不隐藏(同 antd)。
// 再次调用会替换内容(保留同一个操作栏元素)。
func (c *Card) Actions(actions ...CardAction) *CardActionBar {
	if c == nil || c.LayoutEle == nil {
		return nil
	}
	if c.actionBar != nil {
		return c.actionBar.SetActions(actions...)
	}
	bar := newCardActionBar(c, actions)
	if bar == nil {
		return nil
	}
	c.actionBar = bar
	c.AdjustLayout()
	c.Redraw(false)
	return bar
}

func newCardActionBar(c *Card, actions []CardAction) *CardActionBar {
	ele := widget.NewElement(0, 0, 0, cardActionBarH, c.Handle)
	if ele == nil {
		return nil
	}
	b := &CardActionBar{Element: ele, card: c, hover: -1, pressed: -1}
	b.actions = append([]CardAction(nil), actions...)
	ele.EnableBkTransparent(true)
	ele.EnableDrawBorder(false)
	ele.EnableFocus(false)
	ele.EnableSwitchFocus(false)
	ele.LayoutItem_SetWidth(xcc.Layout_Size_Fill, 0)
	ele.LayoutItem_SetHeight(xcc.Layout_Size_Fixed, cardActionBarH)

	hit := func(pt *xc.POINT) int32 {
		if pt == nil {
			return -1
		}
		return cardActionCellAt(pt.X, ele.GetWidth(), len(b.actions))
	}
	ele.AddEvent_Paint(b.onPaint)
	ele.AddEvent_MouseMove(func(hEle int, nFlags int, pPt *xc.POINT, pbHandled *bool) int {
		b.setHover(hit(pPt))
		return 0
	})
	ele.AddEvent_MouseLeave(func(hEle, hEleStay int, pbHandled *bool) int {
		b.pressed = -1
		b.setHover(-1)
		return 0
	})
	press := func(hEle int, nFlags int, pPt *xc.POINT, pbHandled *bool) int {
		b.pressed = hit(pPt)
		b.setHover(b.pressed)
		return 0
	}
	ele.AddEvent_LButtonDown(press)
	// 连点同一位置时第二次按下是 WM_LBUTTONDBLCLK, 不接双击会丢一半点击(同 pagination)。
	ele.AddEvent_LButtonDBClick(press)
	ele.AddEvent_LButtonUp(func(hEle int, nFlags int, pPt *xc.POINT, pbHandled *bool) int {
		idx := b.pressed
		b.pressed = -1
		if idx >= 0 && idx == hit(pPt) && int(idx) < len(b.actions) && !b.actions[idx].Disabled {
			b.fire(idx)
		}
		b.Redraw(false)
		return 0
	})
	xui.AttachWindow(ele.Handle)
	return b
}

// setHover 更新悬停格并延迟重绘(过渡由 xui.HoverItem 驱动)。
func (b *CardActionBar) setHover(i int32) {
	if b == nil || b.hover == i {
		return
	}
	b.hover = i
	b.Redraw(false)
}

// fire 触发第 i 项: 先该项 OnClick, 再操作栏级 OnAction(index); 禁用项不触发。
func (b *CardActionBar) fire(i int32) {
	if b == nil || i < 0 || int(i) >= len(b.actions) {
		return
	}
	a := b.actions[i]
	if a.Disabled {
		return
	}
	if a.OnClick != nil {
		a.OnClick()
	}
	if b.onAction != nil {
		b.onAction(i)
	}
}

// OnAction 设置整栏的点击回调(参数为被点的项下标); 单项的 OnClick 先触发。
func (b *CardActionBar) OnAction(fn func(index int32)) *CardActionBar {
	if b == nil {
		return b
	}
	b.onAction = fn
	return b
}

// Add 末尾追加一项操作。
func (b *CardActionBar) Add(a CardAction) *CardActionBar {
	if b == nil || b.Element == nil {
		return b
	}
	b.actions = append(b.actions, a)
	b.Redraw(false)
	return b
}

// SetActions 整体替换操作项; 悬停 / 按下态复位。
func (b *CardActionBar) SetActions(actions ...CardAction) *CardActionBar {
	if b == nil || b.Element == nil {
		return b
	}
	b.actions = append(b.actions[:0], actions...)
	b.hover, b.pressed = -1, -1
	b.Redraw(false)
	return b
}

func (b *CardActionBar) validIndex(i int32) bool {
	return b != nil && i >= 0 && int(i) < len(b.actions)
}

// SetText 改第 i 项的文字。
func (b *CardActionBar) SetText(i int32, text string) *CardActionBar {
	if !b.validIndex(i) {
		return b
	}
	b.actions[i].Text = text
	b.Redraw(false)
	return b
}

// SetIcon 改第 i 项的图标(lucide path / 整段 SVG, 空串 = 仅文字)。
func (b *CardActionBar) SetIcon(i int32, icon string) *CardActionBar {
	if !b.validIndex(i) {
		return b
	}
	b.actions[i].Icon = icon
	b.Redraw(false)
	return b
}

// SetDisabled 设置第 i 项的禁用态(禁用项不响应悬停高亮与点击)。
func (b *CardActionBar) SetDisabled(i int32, disabled bool) *CardActionBar {
	if !b.validIndex(i) {
		return b
	}
	if b.actions[i].Disabled == disabled {
		return b
	}
	b.actions[i].Disabled = disabled
	if disabled && b.hover == i {
		b.hover = -1
	}
	b.Redraw(false)
	return b
}

// Disabled 报告第 i 项是否禁用(越界返回 false)。
func (b *CardActionBar) Disabled(i int32) bool {
	return b.validIndex(i) && b.actions[i].Disabled
}

func (b *CardActionBar) onPaint(hEle int, hDraw int, pbHandled *bool) int {
	p := xui.BeginPaint(hEle, hDraw)
	if p == nil {
		return 0
	}
	*pbHandled = true
	t := xui.Current()
	base := t.Card
	if b.card != nil {
		base = b.card.fillColor(t)
	}
	r := t.RadiusXl()
	// 只有贴卡片外缘的那一侧才收角(同 CardFooter): 操作组在页脚之后时上沿是内部边界;
	// 若操作组上面没有其它子项(只有操作组的卡片), 上沿也是卡片外缘。
	edgeTop, edgeBottom := false, true
	if b.card != nil && b.card.LayoutEle != nil {
		edgeTop = cardEdgeChild(b.card.Handle, hEle, false)
		edgeBottom = cardEdgeChild(b.card.Handle, hEle, true)
	}
	cc := xui.Corners{}
	if edgeTop {
		cc.TopLeft, cc.TopRight = r, r
	}
	if edgeBottom {
		cc.BottomLeft, cc.BottomRight = r, r
	}
	p.FillRoundCorners(&p.Rc, base, cc)

	n := len(b.actions)
	if n <= 0 {
		p.Line(p.Rc.Left, p.Rc.Top, p.Rc.Right, p.Rc.Top, t.Border, 1)
		return 0
	}

	// 悬停底色(先于分隔线与内容, 不盖住它们)
	for i := 0; i < n; i++ {
		a := b.actions[i]
		hvi := xui.HoverItem(hEle, int32(i), int32(i) == b.hover && !a.Disabled)
		if hvi <= 0 {
			continue
		}
		l, rr := cardActionCellBounds(i, n, p.Rc.Left, p.W())
		cell := xc.RECT{Left: l, Top: p.Rc.Top, Right: rr, Bottom: p.Rc.Bottom}
		cellC := xui.Corners{}
		if edgeBottom && i == 0 {
			cellC.BottomLeft = r
		}
		if edgeBottom && i == n-1 {
			cellC.BottomRight = r
		}
		if edgeTop && i == 0 {
			cellC.TopLeft = r
		}
		if edgeTop && i == n-1 {
			cellC.TopRight = r
		}
		p.FillRoundCorners(&cell, xui.Fade(base, t.Accent, hvi), cellC)
	}
	// 顶边 border-t 与项间竖分隔线
	p.Line(p.Rc.Left, p.Rc.Top, p.Rc.Right, p.Rc.Top, t.Border, 1)
	for i := 1; i < n; i++ {
		x, _ := cardActionCellBounds(i, n, p.Rc.Left, p.W())
		p.Line(x, p.Rc.Top+12, x, p.Rc.Bottom-12, t.Border, 1)
	}

	spec := t.FontDefault
	spec.Size = 14
	fontH := xui.FontHandle(spec)
	if fontH != 0 {
		p.Draw.SetFont(fontH)
	}
	const (
		iconSz = int32(16)
		gap    = int32(6)
	)
	for i := 0; i < n; i++ {
		a := b.actions[i]
		l, rr := cardActionCellBounds(i, n, p.Rc.Left, p.W())
		cw := rr - l
		hvi := xui.HoverItem(hEle, int32(i), int32(i) == b.hover && !a.Disabled)
		color := xui.Fade(t.MutedForeground, t.Foreground, hvi)
		if a.Disabled {
			color = t.MutedForeground.Mix(base, 0.5)
		}
		textW := int32(0)
		if a.Text != "" && fontH != 0 {
			textW = xui.TextWidth(a.Text, fontH)
		}
		total := textW
		if a.Icon != "" {
			total += iconSz
			if a.Text != "" {
				total += gap
			}
		}
		x := l + (cw-total)/2
		if x < l+4 {
			x = l + 4
		}
		cy := p.Rc.Top + p.H()/2
		if a.Icon != "" {
			rc := xc.RECT{Left: x, Top: cy - iconSz/2, Right: x + iconSz, Bottom: cy - iconSz/2 + iconSz}
			p.Icon(a.Icon, &rc, color, 2)
			x += iconSz + gap
		}
		if a.Text != "" {
			rc := xc.RECT{Left: x, Top: p.Rc.Top, Right: rr - 4, Bottom: p.Rc.Bottom}
			if rc.Right <= rc.Left {
				continue
			}
			cardDrawText(p, a.Text, rc, color, xcc.TextAlignFlag_Left|xcc.TextAlignFlag_Vcenter)
		}
	}
	return 0
}

// ===== Card.Meta =====

// CardMeta 卡片元信息: 左头像槽 + 右标题 / 描述两行, 对应 antd 的 Card.Meta。
//
// 放在卡片内容区(ContentStack)里; 头像槽按需启用(AvatarSlot), 启用后自动补 12 右边距并
// 在需要时重排; 文本列在横向行里是 Weight 宽嵌套布局, 其 Fill 子标签会被锁成实测 Fixed 宽
// (见 DESIGN 第八节 101)。
type CardMeta struct {
	*widget.LayoutEle
	avatar   *widget.LayoutEle // 左侧头像槽(懒启用)
	body     *widget.LayoutEle // 右侧文本列
	title    *Label
	desc     *Label
	titleTxt string
	descTxt  string
	avatarOn bool
	w        int32
	synced   map[int]bool
	pend     bool
}

// NewCardMeta 创建元信息行。title / description 是纯文本; 要富文本或多控件就直接在卡片里组合。
// 行宽已声明为 Fill(卡片内容区宽), 高度 Auto 自撑。
func NewCardMeta(x, y, cx int32, hParent int, title, description string) *CardMeta {
	row := widget.NewLayoutEle(x, y, cx, 0, hParent)
	if row == nil {
		return nil
	}
	m := &CardMeta{LayoutEle: row, titleTxt: title, descTxt: description, synced: map[int]bool{}}
	row.EnableHorizon(true)
	row.EnableLayout(true)
	row.EnableAutoWrap(false)
	row.EnableBkTransparent(true)
	row.EnableFocus(false)
	row.EnableSwitchFocus(false)
	row.SetSpace(0)
	row.SetAlignV(xcc.Layout_Align_Top)
	row.LayoutItem_SetWidth(xcc.Layout_Size_Fill, 0)
	row.LayoutItem_SetHeight(xcc.Layout_Size_Auto, 0)
	xui.AttachWindow(row.Handle)

	av := widget.NewLayoutEle(0, 0, 0, 0, row.Handle)
	av.EnableHorizon(false)
	av.EnableLayout(true)
	av.EnableAutoWrap(false)
	av.EnableBkTransparent(true)
	av.EnableFocus(false)
	av.EnableSwitchFocus(false)
	av.LayoutItem_SetWidth(xcc.Layout_Size_Auto, 0)
	av.LayoutItem_SetHeight(xcc.Layout_Size_Auto, 0)
	m.avatar = av

	body := widget.NewLayoutEle(0, 0, 0, 0, row.Handle)
	body.EnableHorizon(false)
	body.EnableLayout(true)
	body.EnableAutoWrap(false)
	body.EnableBkTransparent(true)
	body.EnableFocus(false)
	body.EnableSwitchFocus(false)
	body.SetSpace(2)
	body.LayoutItem_SetWidth(xcc.Layout_Size_Weight, 1)
	body.LayoutItem_SetHeight(xcc.Layout_Size_Auto, 0)
	body.AddEvent_Size(func(hEle int, _ xcc.AdjustLayout_, _ uint32, _ *bool) int {
		m.scheduleMetaSync()
		return 0
	})
	m.body = body

	m.title = NewLabel(0, 0, 0, 24, title, body.Handle).SetFontSize(16)
	xui.ItemFill(m.title)
	m.desc = NewLabel(0, 0, 0, 20, description, body.Handle).SetMuted()
	xui.ItemFill(m.desc)
	m.scheduleMetaSync()
	return m
}

// AvatarSlot 返回左侧头像槽(首次调用启用: 与文本列间距 12px, 并触发一次重排)。
// 把现有控件(如 Avatar / 圆图标)建在它的句柄里; 空槽不占位。
func (m *CardMeta) AvatarSlot() *widget.LayoutEle {
	if m == nil || m.avatar == nil {
		return nil
	}
	if !m.avatarOn {
		m.avatarOn = true
		m.avatar.LayoutItem_SetMargin(0, 0, 12, 0)
		m.AdjustLayout()
	}
	return m.avatar
}

// TitleLabel 返回标题标签(可用于改字号 / 颜色等属性)。
func (m *CardMeta) TitleLabel() *Label {
	if m == nil {
		return nil
	}
	return m.title
}

// DescriptionLabel 返回描述标签。
func (m *CardMeta) DescriptionLabel() *Label {
	if m == nil {
		return nil
	}
	return m.desc
}

// SetTitle 更新标题文字。
func (m *CardMeta) SetTitle(s string) *CardMeta {
	if m == nil || m.title == nil {
		return m
	}
	m.titleTxt = s
	m.title.SetText(s)
	return m
}

// SetDescription 更新描述文字。
func (m *CardMeta) SetDescription(s string) *CardMeta {
	if m == nil || m.desc == nil {
		return m
	}
	m.descTxt = s
	m.desc.SetText(s)
	return m
}

// Title 返回标题文字。
func (m *CardMeta) Title() string {
	if m == nil {
		return ""
	}
	return m.titleTxt
}

// Description 返回描述文字。
func (m *CardMeta) Description() string {
	if m == nil {
		return ""
	}
	return m.descTxt
}

// scheduleMetaSync 把文本列宽锁定推迟到下一轮消息。
func (m *CardMeta) scheduleMetaSync() {
	if m == nil || m.pend || m.body == nil {
		return
	}
	m.pend = true
	app.AfterFunc(0, func() {
		m.pend = false
		m.syncWidth()
	})
}

// syncWidth 把文本列里的标题 / 描述锁成实测 Fixed 宽(Weight 宽列里的 Fill 子项拿不到宽度, 见 DESIGN 8.101)。
func (m *CardMeta) syncWidth() {
	if m == nil || m.body == nil || !xc.XC_IsHXCGUI(m.body.Handle, xcc.XC_ELE) {
		return
	}
	w := m.body.GetWidth()
	if w <= 0 || w == m.w {
		return
	}
	m.w = w
	next := make(map[int]bool, 2)
	for _, h := range []int{m.title.Handle, m.desc.Handle} {
		if h == 0 || !xc.XC_IsHXCGUI(h, xcc.XC_ELE) {
			continue
		}
		var typ xcc.Layout_Size_
		var cv int32
		xc.XWidget_LayoutItem_GetWidth(h, &typ, &cv)
		if typ == xcc.Layout_Size_Fill || m.synced[h] {
			xc.XWidget_LayoutItem_SetWidth(h, xcc.Layout_Size_Fixed, w)
			next[h] = true
		}
	}
	m.synced = next
	m.body.AdjustLayout()
	m.AdjustLayout()
}

// ===== Card.Grid =====

// CardGrid 网格内嵌卡片容器, 对应 antd 的 Card.Grid(用作卡片直接子项, 通栏、横向自动换行)。
//
// 每格宽度 = 容器宽 / 列数(默认 3 列, 对齐 antd 的 33.33%), 容器宽度变化时排队到下一轮消息
// 重算并逐级通知祖先重排; 格子的四边内边距 = 卡片 spacing(随 SetSpacing 同步)。
type CardGrid struct {
	*widget.LayoutEle
	card  *Card
	cols  int
	cells []*CardGridCell
	lastW int32
	pend  bool
}

// Grid 创建网格容器(卡片直接子项, 通栏): 默认 3 列, 每格用 Cell() 建;
// 有网格时卡片内容区无需再留内容子项(对应 antd 的 contain-grid: 格子自带内距)。
func (c *Card) Grid() *CardGrid {
	if c == nil || c.LayoutEle == nil {
		return nil
	}
	ele := widget.NewLayoutEle(0, 0, 0, 0, c.Handle)
	if ele == nil {
		return nil
	}
	g := &CardGrid{LayoutEle: ele, card: c, cols: 3}
	ele.EnableHorizon(true)
	ele.EnableLayout(true)
	ele.EnableAutoWrap(true)
	ele.EnableBkTransparent(true)
	ele.EnableFocus(false)
	ele.EnableSwitchFocus(false)
	ele.SetSpace(0)
	ele.SetAlignV(xcc.Layout_Align_Top)
	ele.LayoutItem_SetWidth(xcc.Layout_Size_Fill, 0)
	ele.LayoutItem_SetHeight(xcc.Layout_Size_Auto, 0)
	ele.AddEvent_Size(func(hEle int, _ xcc.AdjustLayout_, _ uint32, _ *bool) int {
		g.scheduleLayout()
		return 0
	})
	xui.AttachWindow(ele.Handle)
	c.grids = append(c.grids, g)
	c.AdjustLayout()
	c.Redraw(false)
	return g
}

// SetCols 设置每行格数(默认 3, 小于 1 按 1)。
func (g *CardGrid) SetCols(n int) *CardGrid {
	if g == nil || g.LayoutEle == nil {
		return g
	}
	if n < 1 {
		n = 1
	}
	if g.cols == n {
		return g
	}
	g.cols = n
	g.lastW = 0
	g.scheduleLayout()
	return g
}

// Cols 返回每行格数。
func (g *CardGrid) Cols() int {
	if g == nil {
		return 3
	}
	return g.cols
}

// Cell 追加一个格子, 默认悬停高亮(antd Card.Grid hoverable 默认 true); 传 false 关闭。
// 格子内部是竖排布局容器, 内容直接建在返回值的句柄里(宽受格子四边内边距约束)。
func (g *CardGrid) Cell(hoverable ...bool) *CardGridCell {
	if g == nil || g.LayoutEle == nil {
		return nil
	}
	hov := true
	if len(hoverable) > 0 {
		hov = hoverable[0]
	}
	ele := widget.NewLayoutEle(0, 0, 0, 0, g.Handle)
	if ele == nil {
		return nil
	}
	cell := &CardGridCell{LayoutEle: ele, card: g.card, hoverable: hov}
	pad := cardSpacingOf(g.card)
	cell.pad = pad
	ele.EnableHorizon(false)
	ele.EnableLayout(true)
	ele.EnableAutoWrap(false)
	ele.EnableBkTransparent(true)
	ele.EnableFocus(false)
	ele.EnableSwitchFocus(false)
	ele.LayoutItem_SetWidth(xcc.Layout_Size_Fixed, 1)
	ele.LayoutItem_SetHeight(xcc.Layout_Size_Auto, 0)
	ele.SetPadding(pad, pad, pad, pad)
	ele.AddEvent_Paint(cell.onPaint)
	cell.enableHoverWatch()
	g.cells = append(g.cells, cell)
	g.lastW = 0
	g.scheduleLayout()
	return cell
}

// cardSpacingOf 返回卡片当前 spacing(未构造的 Card 按 16)。
func cardSpacingOf(c *Card) int32 {
	if c != nil && c.Padding > 0 {
		return c.Padding
	}
	return 16
}

// syncPadding 让全部格子的四边内边距跟随卡片 spacing 并重排。
func (g *CardGrid) syncPadding() {
	if g == nil || g.LayoutEle == nil {
		return
	}
	pad := cardSpacingOf(g.card)
	for _, cell := range g.cells {
		if cell == nil || cell.LayoutEle == nil || !xc.XC_IsHXCGUI(cell.Handle, xcc.XC_ELE) {
			continue
		}
		cell.pad = pad
		cell.SetPadding(pad, pad, pad, pad)
		cell.AdjustLayout()
	}
	g.scheduleLayout()
}

// scheduleLayout 把分列重算推迟到下一轮 UI 消息(尺寸事件里改子项布局会重入)。
func (g *CardGrid) scheduleLayout() {
	if g == nil || g.LayoutEle == nil || g.pend || len(g.cells) == 0 {
		return
	}
	g.pend = true
	app.AfterFunc(0, func() {
		g.pend = false
		g.layoutCells()
	})
}

// layoutCells 按容器当前宽度重写每格的 Fixed 宽并逐级通知祖先重排(自动换行可能改变高度)。
func (g *CardGrid) layoutCells() {
	if g == nil || g.LayoutEle == nil || !xc.XC_IsHXCGUI(g.Handle, xcc.XC_ELE) || len(g.cells) == 0 {
		return
	}
	w := g.GetWidth()
	if w <= 0 || w == g.lastW {
		return
	}
	g.lastW = w
	n := g.cols
	if n < 1 {
		n = 1
	}
	cw := w / int32(n)
	if cw < 1 {
		cw = 1
	}
	var old xc.RECT
	xc.XEle_GetWndClientRect(g.Handle, &old)
	for _, cell := range g.cells {
		if cell == nil || cell.LayoutEle == nil || !xc.XC_IsHXCGUI(cell.Handle, xcc.XC_ELE) {
			continue
		}
		cell.LayoutItem_SetWidth(xcc.Layout_Size_Fixed, cw)
		cell.LayoutItem_SetHeight(xcc.Layout_Size_Auto, 0)
	}
	g.AdjustLayout()
	reflowAfterResize(g.Handle, old)
}

// CardGridCell 网格里的一个格子(antd 的 Card.Grid): 自带四边内边距、悬停高亮, 内部竖排。
type CardGridCell struct {
	*widget.LayoutEle
	card      *Card
	pad       int32
	hoverable bool
	hover     bool
	stopHover func()
}

// SetHoverable 开关格子悬停高亮; 关闭时立即清除高亮并移除窗口监听。
func (cell *CardGridCell) SetHoverable(on bool) *CardGridCell {
	if cell == nil || cell.LayoutEle == nil {
		return cell
	}
	if cell.hoverable == on {
		return cell
	}
	cell.hoverable = on
	if on {
		cell.enableHoverWatch()
	} else {
		cell.disableHoverWatch()
		cell.hover = false
	}
	cell.Redraw(false)
	return cell
}

// Hoverable 报告格子是否可悬停高亮。
func (cell *CardGridCell) Hoverable() bool { return cell != nil && cell.hoverable }

func (cell *CardGridCell) enableHoverWatch() {
	if cell == nil || cell.LayoutEle == nil || cell.stopHover != nil {
		return
	}
	stop := watchElementHover(cell.Handle, func(in bool) {
		if cell.hover == in {
			return
		}
		cell.hover = in
		cell.Redraw(false)
	})
	if stop == nil {
		return
	}
	cell.stopHover = stop
	cell.AddEvent_Destroy(func(hEle int, pbHandled *bool) int {
		if cell.stopHover != nil {
			cell.stopHover()
			cell.stopHover = nil
		}
		return 0
	})
}

func (cell *CardGridCell) disableHoverWatch() {
	if cell == nil || cell.stopHover == nil {
		return
	}
	cell.stopHover()
	cell.stopHover = nil
}

func (cell *CardGridCell) onPaint(hEle int, hDraw int, pbHandled *bool) int {
	p := xui.BeginPaint(hEle, hDraw)
	if p == nil {
		return 0
	}
	*pbHandled = true
	if !cell.hoverable {
		return 0
	}
	t := xui.Current()
	base := t.Card
	if cell.card != nil {
		base = cell.card.fillColor(t)
	}
	hv := xui.Hover(hEle, cell.hover)
	// 始终铺底(悬停结束时 hv=0 也要画回卡片底色, 免得留下上一帧的高亮像素)。
	rc := p.Rc
	rc.Left += 2
	rc.Top += 2
	rc.Right -= 2
	rc.Bottom -= 2
	if rc.Right-rc.Left < 2 || rc.Bottom-rc.Top < 2 {
		return 0
	}
	ir := t.RadiusLg()
	p.FillRound(&rc, xui.Fade(base, t.Accent, hv), ir)
	return 0
}
