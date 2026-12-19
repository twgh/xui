package ui

import (
	"math"
	"sort"
	"strconv"

	"github.com/twgh/xcgui/app"
	"github.com/twgh/xcgui/wapi"
	"github.com/twgh/xcgui/widget"
	"github.com/twgh/xcgui/window"
	"github.com/twgh/xcgui/xc"
	"github.com/twgh/xcgui/xcc"
	"github.com/twgh/xui"
)

const (
	// sliderRange 是内部范围: 千分比, 对外 API 是实际值域(默认 0~100, 保留 1 位小数)。
	sliderRange int32 = 1000
	// sliderThumb 是滑块直径, shadcn 为 size-3。
	sliderThumb int32 = 12
	// sliderTrackH 是轨道高度, shadcn 为 h-1。
	sliderTrackH int32 = 4
	// sliderRingPad 是滑块 hover/active/focus-visible 时 ring-3 的宽度。
	sliderRingPad int32 = 3
	// sliderHalo 是滑块中心到 ring 外缘的距离(滑块半径 + ring 宽度)。
	// 元素沿轨道方向的两端各留出这么多: 元素自绘被裁剪在自身客户区内, 滑块位于
	// 轨道两端时需要这段余量 ring 才不会被切掉(见 DESIGN.md 第八节 10、20)。
	sliderHalo int32 = sliderThumb/2 + sliderRingPad // 9
	// sliderVerticalDefault 是垂直滑块的默认轨道长度(radix 的 data-vertical:min-h-40 = 160)。
	sliderVerticalDefault int32 = 160
	// 刻度 / 步进点 / 数值气泡的几何(逻辑像素)。
	sliderMarkH      int32 = 16  // 刻度标签行高(text-xs 12px)
	sliderMarkGap    int32 = 4   // 刻度标签与轨道区之间的间隙
	sliderMarkW      int32 = 6   // 刻度短线伸出轨道的长度(其中 2px 被 8px 步进点盖住, 露出 4px)
	sliderTickW      int32 = 2   // 刻度短线宽度(以刻度值为中心, 与步进点 / 滑块同心)
	sliderDotSize    int32 = 8   // 步进点直径(同 antd dot: 8px 圆 + 2px 描边)
	sliderDotBorder  int32 = 2   // 步进点描边宽度
	sliderDotMinGap  int32 = 12  // 步进点过密时的最小像素间距(抽稀; 8px 点之间留 4px)
	sliderTipOffset  int32 = 4   // 数值气泡与滑块之间的间距(shadcn tooltip sideOffset)
	sliderDeleteDist int32 = 130 // editable: 垂直拖出轨道这么远进入删除态(同 antd/rc 的 REMOVE_DIST)
)

// SliderThumbAlignment 滑块在值域两端时的对齐方式, 对应 Base UI Slider 的 thumbAlignment。
type SliderThumbAlignment int

const (
	// SliderThumbEdge 滑块**整体**落在轨道内(值在两端时边缘与轨道端点对齐),
	// 对齐 shadcn slider.tsx 的 `thumbAlignment="edge"`(默认)。
	SliderThumbEdge SliderThumbAlignment = iota
	// SliderThumbCenter 滑块**中心**落在轨道端点(radix 老语义, 两端会溢出半个身位)。
	SliderThumbCenter
)

// Slider 纯自绘滑动条(不使用原生 SliderBar)。
//
// 之所以不用原生 SliderBar 做载体: 其滑块是原生 Button, 默认样式在 Stay/Down/
// Focus 态会画出方块背景(BkInfo), ClearBkInfo + EnableBkTransparent +
// EnableDrawBorder/DrawFocus + 空 paint 回调都压不住(实测悬浮出灰方块、
// 拖动后出白方块、点击聚焦后又一种), 且 EnableFocus(false) 会让按钮不再上报
// Stay 状态。改用普通元素 + 自实现交互后, 组件 100% 掌控绘制, 无原生残留。
//
// 与 shadcn slider.tsx(radix-nova) 对齐:
//   - 轨道 h-1 rounded-full bg-muted; 已完成区间 bg-primary;
//   - 滑块 size-3 rounded-full border-ring bg-white;
//   - 滑块 hover / 拖动中 / focus-visible 时显示 ring-3 ring-ring/50;
//   - 整体禁用 opacity-50; 支持点击跳转、拖动、方向键(一个步进、连续时 ±5%);
//     点击时显式 SetFocus —— 普通 Element 点击不会自动获得键盘焦点, 不设焦点方向键收不到;
//   - 值以**数组**表达(radix 的 value: number[]): 一维数组长度 = 滑块数量,
//     两个值 = 范围选择, 三个及以上 = 多滑块; 相邻滑块间距受 minStepsBetweenThumbs 约束;
//   - orientation=vertical / inverted / disabled / onValueCommit 均已支持。
//
// 几何: 与 radix 一致, 滑块**中心**在轨道两端之间移动(0 → 轨道端点),
// 因此滑块会向轨道端点外沿伸出半个身位, ring 再向外扩 3px。
// 由于元素自绘无法越出自身客户区, 元素实际比轨道沿轴方向多出 sliderHalo*2(18),
// 轨道绘制在元素内缩 sliderHalo 的位置——**视觉轨道长度仍等于入参 cx(垂直为 cy)**。
type Slider struct {
	*widget.Element
	values     []float64            // 升序, 长度 = 滑块数量(radix 的 value 数组)
	min        float64              // 值域下限(radix 的 min), 默认 0
	max        float64              // 值域上限(radix 的 max), 默认 100
	step       float64              // 步进(radix 的 step), 0 = 连续取值
	largeStep  float64              // 大步进(PageUp/Down 与 Shift+方向键), 0 = step×10
	thumbAlign SliderThumbAlignment // 两端对齐方式, 默认 edge
	vertical   bool                 // orientation=vertical: 值从下往上增长
	inverted   bool                 // inverted: 反转取值方向(视觉与方向键一起反转)
	disabled   bool                 // data-disabled
	minSteps   int                  // minStepsBetweenThumbs: 相邻滑块至少相隔的步数
	active     int                  // 当前操作/键盘调整的滑块索引(焦点环画在它身上)
	drag       int                  // 拖动中的滑块索引, -1 = 未拖动
	hoverThumb int                  // 指针落在哪个滑块上(热区), -1 = 不在任何滑块上
	changes    []func([]float64)
	commits    []func([]float64)

	// ===== 键盘 / 逐滑块禁用 =====
	keyboard       bool   // keyboard: false 仍可聚焦, 但不响应键盘调值 / 删除
	disabledThumbs []bool // 逐滑块禁用(与 values 索引对齐), 空 = 无

	// ===== 刻度 / 高亮关系 =====
	marks         []SliderMark // 已归一并排序的刻度
	dots          bool         // dots: 每个有效步进位置画点
	included      bool         // included: false 时不画已选区间, marks/dots 也不着激活色
	snapMarks     bool         // 仅刻度吸附(antd step=null)
	startPoint    float64      // startPoint: 单值模式高亮起点
	hasStartPoint bool
	markExtraL    int32 // 垂直滑块左侧留给刻度文字的宽度
	markExtraB    int32 // 水平滑块下方留给刻度文字的高度
	baseW, baseH  int32 // 不含刻度留白的基础元素尺寸

	// ===== 范围高级交互 =====
	draggableTrack bool      // 已选区间整体拖拽(与 editable 互斥)
	editable       bool      // 动态增减节点
	minCount       int       // editable: 最少保留滑块数(<=1 时至少 1 个)
	maxCount       int       // editable: 最多滑块数(<=0 不限)
	trackDrag      bool      // 正在整体平移
	trackStart     []float64 // 整体平移按下时的值快照
	trackPressFrac float64   // 整体平移按下时的几何比例
	trackMoved     bool
	pressX, pressY int32 // 按下时的元素内坐标(editable 拖出删除阈值)
	dragDelete     bool  // 拖动中的滑块进入待删除态

	// ===== 数值提示 / 焦点 =====
	tipFormatter func(float64) string
	tipHidden    bool
	tipOpenSet   bool
	tipOpen      bool
	tipSide      TipSide
	tipAnchors   []*widget.Element
	tips         []*Tooltip
	tipVisible   []bool
	focusCbs     []func()
	blurCbs      []func()

	// 宿主窗口级鼠标移动兜底(ScrollArea 里的普通 Element 收不到元素级 MouseMove)
	mouseWin int
	mouseID  int
}

// SliderMark 是轨道旁的刻度标记(对应 antd marks 的单条)。
// Value 必须在 [min, max] 内, 越界刻度会被忽略; Label 为空表示只画刻度短线不写文字。
type SliderMark struct {
	Value float64
	Label string
}

// SliderOption 滑动条配置项。
type SliderOption func(*Slider)

// WithSliderRange 设置值域(对应 radix slider 的 min/max), 默认 0~100。
func WithSliderRange(min, max float64) SliderOption {
	return func(s *Slider) {
		if max > min {
			s.min, s.max = min, max
		}
	}
}

// WithSliderStep 设置步进(对应 radix 的 step), 默认 0 = 连续取值。
// 设置后取值吸附到 `min + n*step`, 键盘方向键也按一个步进移动。
func WithSliderStep(step float64) SliderOption {
	return func(s *Slider) {
		if step > 0 {
			s.step = step
		}
	}
}

// WithSliderValues 设置初始值(对应 radix 的 value / defaultValue 数组)。
// 数组长度就是滑块数量: 1 个 = 普通滑动条, 2 个 = 范围选择, 3 个及以上 = 多滑块。
func WithSliderValues(vals ...float64) SliderOption {
	return func(s *Slider) {
		s.values = append([]float64(nil), vals...)
	}
}

// WithSliderRangeValue 设置范围选择的初值(两个滑块, 便捷写法)。
func WithSliderRangeValue(from, to float64) SliderOption {
	return func(s *Slider) {
		s.values = []float64{from, to}
	}
}

// WithSliderVertical 垂直方向(对应 radix 的 orientation="vertical")。
// 此时 NewSlider 的 cy 是**可见轨道长度**, cx 是元素宽(传 0 用 18);
// cy 传 0 用 radix 的 min-h-40(160)。
func WithSliderVertical() SliderOption {
	return func(s *Slider) { s.vertical = true }
}

// WithSliderInverted 反转取值方向(对应 radix 的 inverted): 值越大越靠左/靠下。
func WithSliderInverted() SliderOption {
	return func(s *Slider) { s.inverted = true }
}

// WithSliderDisabled 初始即禁用(不可拖动/聚焦, 整体 opacity-50)。
func WithSliderDisabled() SliderOption {
	return func(s *Slider) { s.disabled = true }
}

// WithSliderMinStepsBetweenThumbs 相邻滑块之间至少相隔 n 个步进
// (对应 radix 的 minStepsBetweenThumbs, 只在多滑块/范围模式有意义)。
// step <= 0(连续)时按值域的千分之一算一格。
func WithSliderMinStepsBetweenThumbs(n int) SliderOption {
	return func(s *Slider) {
		if n > 0 {
			s.minSteps = n
		}
	}
}

// WithSliderLargeStep 设置大步进(对应 Base UI 的 largeStep): PageUp / PageDown
// 与 Shift+方向键按它移动。不设置时取 step×10(连续模式为值域的 1/2), 与旧行为一致。
func WithSliderLargeStep(step float64) SliderOption {
	return func(s *Slider) {
		if step > 0 {
			s.largeStep = step
		}
	}
}

// WithSliderThumbAlignment 设置滑块在值域两端时的对齐方式(对应 Base UI 的
// thumbAlignment)。默认 SliderThumbEdge(shadcn tsx 的 thumbAlignment="edge"),
// 传 SliderThumbCenter 回到"滑块中心贴轨道端点"的旧语义。
// 显示刻度 marks 或步进点 dots 时强制按"滑块中心贴轨道两端"定位(见 DESIGN 第八节 236):
// 轨道端点必须与首尾刻度重合, 滑块中心也正好落在刻度 / 步进点上。
func WithSliderThumbAlignment(a SliderThumbAlignment) SliderOption {
	return func(s *Slider) { s.thumbAlign = a }
}

// WithSliderKeyboard 开关键盘操作(对应 antd keyboard, 默认开启)。
// 关闭后仍可获得焦点并显示焦点环, 但不响应方向键 / PageUp·Down / Delete 等键盘调值。
func WithSliderKeyboard(on bool) SliderOption {
	return func(s *Slider) { s.keyboard = on }
}

// WithSliderDisabledThumbs 按滑块索引禁用指定滑块(对应 antd disabled: boolean[])。
// 禁用滑块作为其他滑块的移动边界; 布尔值与 values 一一对应, 不足部分按 false。
func WithSliderDisabledThumbs(disabled ...bool) SliderOption {
	return func(s *Slider) { s.disabledThumbs = append([]bool(nil), disabled...) }
}

// WithSliderMarks 设置刻度标记(对应 antd marks)。Value 越界会被忽略, 自动按值升序去重;
// 水平滑块标签画在轨道下方, 垂直滑块标签画在轨道左侧; 点击标签把最近可用滑块移到该刻度。
func WithSliderMarks(marks ...SliderMark) SliderOption {
	return func(s *Slider) { s.marks = append([]SliderMark(nil), marks...) }
}

// WithSliderDots 在每个有效步进位置画刻度圆点(对应 antd dots), 默认开启; 传 false 关闭。
func WithSliderDots(on ...bool) SliderOption {
	return func(s *Slider) {
		v := true
		if len(on) > 0 {
			v = on[0]
		}
		s.dots = v
	}
}

// WithSliderIncluded 设置 marks 的包含关系(对应 antd included, 默认 true):
// false 表示并列 —— 不画已选区间, marks / dots 也不着激活色(不影响取值与交互)。
func WithSliderIncluded(on bool) SliderOption {
	return func(s *Slider) { s.included = on }
}

// WithSliderStartPoint 设置单滑块模式高亮轨道的起始值(对应 antd startPoint, 默认 min)。
// 只影响高亮区间与 marks / dots 的激活范围; 多滑块忽略。
func WithSliderStartPoint(v float64) SliderOption {
	return func(s *Slider) {
		s.startPoint = v
		s.hasStartPoint = true
	}
}

// WithSliderSnapMarks 开启"仅刻度吸附"(对应 antd step=null): 可选值只有 marks、min、max,
// 拖动 / 点击 / 键盘都在这些对齐值中取最近者; 未设置 marks 时无效。
func WithSliderSnapMarks(on ...bool) SliderOption {
	return func(s *Slider) {
		v := true
		if len(on) > 0 {
			v = on[0]
		}
		s.snapMarks = v
	}
}

// WithSliderTooltipFormatter 自定义数值提示文本(对应 antd tooltip.formatter), 参数为滑块值;
// 返回空串表示该滑块不显示气泡。未设置时显示当前值的数值文本。
func WithSliderTooltipFormatter(fn func(v float64) string) SliderOption {
	return func(s *Slider) { s.tipFormatter = fn }
}

// WithSliderTooltipHide 隐藏数值提示(对应 antd tooltip.formatter=null)。
func WithSliderTooltipHide() SliderOption {
	return func(s *Slider) { s.tipHidden = true }
}

// WithSliderTooltipOpen 强制数值提示常显 / 常隐(对应 antd tooltip.open):
// true 时所有可用滑块一直显示各自气泡, false 时始终不显示(即使悬停 / 拖动 / 聚焦)。
func WithSliderTooltipOpen(open bool) SliderOption {
	return func(s *Slider) {
		s.tipOpenSet = true
		s.tipOpen = open
	}
}

// WithSliderTooltipSide 设置数值提示相对滑块的方向(对应 antd tooltip.placement);
// 默认水平滑块在滑轨上方、垂直滑块在右侧。
func WithSliderTooltipSide(side TipSide) SliderOption {
	return func(s *Slider) { s.tipSide = side }
}

// WithSliderDraggableTrack 允许拖动已选区间整体平移(对应 antd range.draggableTrack):
// 按下点落在首尾滑块之间的已选区间内(不是滑块本身)即可拖动, 保持跨度并夹在值域内;
// 与 editable 互斥(同时设置时忽略整段拖拽), 仅刻度吸附模式与存在禁用滑块时不生效。
func WithSliderDraggableTrack(on ...bool) SliderOption {
	return func(s *Slider) {
		v := true
		if len(on) > 0 {
			v = on[0]
		}
		s.draggableTrack = v
	}
}

// WithSliderEditable 启用动态增减节点(对应 antd range.editable + minCount / maxCount):
// 点击轨道空白新增滑块, 把滑块沿垂直于轨道的方向拖出超过 130px 或按 Delete/Backspace 删除;
// minCount <= 1 时始终至少保留 1 个滑块, maxCount <= 0 表示不限制上限。
// 与 draggableTrack 互斥; 存在禁用滑块时整体失效。
func WithSliderEditable(minCount, maxCount int) SliderOption {
	return func(s *Slider) {
		s.editable = true
		s.minCount = minCount
		s.maxCount = maxCount
	}
}

// NewSlider 创建滑动条。cx 是**可见轨道长度**(垂直时 cy 才是轨道长度); cy 传 0
// 时使用滑块 + 焦点环所需的最小高度(18)。元素沿轨道方向会比轨道多出 18
// (滑块两端 ring 的绘制余量, 布局里精确宽度按 `轨道 + 18` 给); 设置刻度文字后,
// 水平滑块下方 / 垂直滑块左侧还会自动多出一块标签空间。
func NewSlider(x, y, cx, cy int32, hParent int, opts ...SliderOption) *Slider {
	s := &Slider{max: 100, drag: -1, hoverThumb: -1, keyboard: true, included: true}
	for _, o := range opts {
		o(s)
	}
	if s.max <= s.min {
		s.min, s.max = 0, 100
	}
	if len(s.values) == 0 {
		s.values = []float64{s.min}
	}
	s.normalize()
	s.syncDisabledLen()
	s.normalizeMarks()
	s.refreshMarkSpace(xui.Current())

	var w, h int32
	if s.vertical {
		w, h = cx, cy
		if w <= 0 {
			w = sliderThumb + sliderRingPad*2
		}
		if h <= 0 {
			h = sliderVerticalDefault
		}
		h += sliderHalo * 2
	} else {
		w, h = cx, cy
		if w <= 0 {
			w = 100
		}
		if h <= 0 {
			h = sliderThumb + sliderRingPad*2
		}
		w += sliderHalo * 2
	}
	s.baseW, s.baseH = w, h
	w += s.markExtraL
	h += s.markExtraB
	e := widget.NewElement(x, y, w, h, hParent)
	if e == nil {
		return nil
	}
	s.Element = e
	e.EnableFocus(true) // 可聚焦, 支持键盘方向键
	if s.disabled {
		// 构造期直接落禁用: Enable(false) 禁掉鼠标, EnableFocus(false) 禁掉键盘
		// (XEle_Enable 不禁鼠标聚焦, 见 DESIGN 第八节 114)。
		e.EnableFocus(false)
		e.Enable(false)
	}

	e.AddEvent_Paint(s.onPaint)
	e.AddEvent_Size(func(hEle int, nFlags xcc.AdjustLayout_, nAdjustNo uint32, pbHandled *bool) int {
		s.layoutAnchors()
		s.syncTooltip()
		return 0
	})
	e.AddEvent_MouseStay(func(hEle int, pbHandled *bool) int {
		e.Redraw(true)
		return 0
	})
	e.AddEvent_MouseLeave(func(hEle, hEleStay int, pbHandled *bool) int {
		// 元素级 MouseLeave 在指针离开元素时到达; 清掉滑块悬停态。
		if s.hoverThumb != -1 {
			s.hoverThumb = -1
			e.Redraw(true)
			s.syncTooltip()
		}
		return 0
	})
	e.AddEvent_LButtonDown(s.onLButtonDown)
	e.AddEvent_MouseMove(s.onMouseMove)
	e.AddEvent_LButtonUp(s.onLButtonUp)
	e.AddEvent_KeyDown(s.onKeyDown)
	e.AddEvent_SetFocus(func(hEle int, pbHandled *bool) int {
		if s.disabled {
			return 0
		}
		s.syncTooltip()
		for _, fn := range s.focusCbs {
			fn()
		}
		e.Redraw(false)
		return 0
	})
	e.AddEvent_KillFocus(func(hEle int, pbHandled *bool) int {
		s.syncTooltip()
		if !s.disabled {
			for _, fn := range s.blurCbs {
				fn()
			}
		}
		e.Redraw(false)
		return 0
	})
	e.AddEvent_Destroy(func(hEle int, pbHandled *bool) int {
		if s.mouseWin != 0 && s.mouseID > 0 && xc.XC_IsHXCGUI(s.mouseWin, xcc.XC_WINDOW) {
			if w := window.NewByHandle(s.mouseWin); w != nil {
				w.RemoveEvent(xcc.WM_MOUSEMOVE, s.mouseID)
			}
		}
		s.mouseID, s.mouseWin = 0, 0
		for _, tt := range s.tips {
			if tt != nil {
				tt.Hide()
			}
		}
		return 0
	})
	xui.AttachWindow(e.Handle, true)
	s.hookWindowMouse()
	if s.tipOpenSet && s.tipOpen {
		// 常显气泡: 构造完成、布局给出真实尺寸后再落位显示一次(不依赖鼠标移入)。
		app.AfterFunc(0, func() {
			if xc.XC_IsHXCGUI(s.Handle, xcc.XC_ELE) {
				s.layoutAnchors()
				s.syncTooltip()
			}
		})
	}
	return s
}

// hookWindowMouse 挂宿主窗口级鼠标移动作为悬停兜底: ScrollArea(LayoutFrame) 里的普通
// Element 收不到元素级 MouseMove/MouseStay(同 DESIGN 第八节 21/156), 只靠元素事件时
// 页面里的滑块悬停环与数值气泡不会出现; 这里用窗口坐标命中滑块元素再换算成元素内坐标。
func (s *Slider) hookWindowMouse() {
	if s == nil || s.Element == nil {
		return
	}
	hw := xui.HostWindowOf(s.Handle)
	if hw == 0 {
		return
	}
	w := window.NewByHandle(hw)
	if w == nil {
		return
	}
	s.mouseWin = hw
	s.mouseID = w.AddEvent_MouseMove(func(hWin int, nFlags uint, pPt *xc.POINT, pbHandled *bool) int {
		if pPt == nil || s.disabled || !xc.XC_IsHXCGUI(s.Handle, xcc.XC_ELE) {
			return 0
		}
		var rc xc.RECT
		xc.XEle_GetWndClientRect(s.Handle, &rc)
		inside := pPt.X >= rc.Left && pPt.X < rc.Right && pPt.Y >= rc.Top && pPt.Y < rc.Bottom &&
			!clippedByAncestor(s.Handle, pPt) && widgetVisible(s.Handle)
		lx, ly := pPt.X-rc.Left, pPt.Y-rc.Top
		// 拖动中指针拖出元素范围时, 元素级 MouseMove 不一定送达 —— 窗口级回调兜底,
		// 整段拖拽 / 滑块拖动(含 editable 的垂直拖出删除判定)都按元素内坐标继续更新。
		if s.trackDrag {
			s.updateTrackDragAt(lx, ly)
			return 0
		}
		if s.drag >= 0 && s.drag < len(s.values) {
			s.updateDragAt(lx, ly)
			return 0
		}
		idx := -1
		if inside {
			idx = s.hoverIdxAt(lx, ly)
		}
		if idx != s.hoverThumb {
			s.hoverThumb = idx
			s.Redraw(true)
			s.syncTooltip()
		}
		return 0
	})
}

// onLButtonDown 起手: 命中滑块就拖它(禁用滑块吞掉点击); 点击刻度标签把最近滑块移到该刻度;
// 点击轨道(或可编辑时新增一个滑块)后把滑块跳到点击位置并开始拖。
func (s *Slider) onLButtonDown(hEle int, nFlags int, pPt *xc.POINT, pbHandled *bool) int {
	if s.disabled || pPt == nil {
		return 0
	}
	xui.NotePointerPress() // 鼠标操作标记焦点来源, 保持 focus-visible 语义
	// 普通 Element 点击不会自动获得键盘焦点(原生只有按钮/编辑框等控件接管),
	// 不显式置焦点的话键盘方向键永远收不到。
	s.SetFocus()
	x, y := pPt.X, pPt.Y

	// 1) 刻度标签: 把最近可用滑块移到该刻度值(可编辑时相当于在该刻度处点击轨道), 不进入拖动。
	if v, ok := s.markLabelAt(x, y); ok {
		if s.effectiveEditable() && s.tryInsertThumb(v) {
			s.notifyChange()
			s.notifyCommit()
			s.layoutAnchors()
			s.syncTooltip()
			s.Redraw(true)
			return 0
		}
		if idx := s.nearestMovableThumb(v); idx >= 0 {
			s.active = idx
			if s.setValueAtEx(idx, v, false) {
				s.notifyChange()
			}
			s.notifyCommit()
			s.syncTooltip()
			s.Redraw(true)
		}
		return 0
	}

	// 2) 命中任意滑块(含禁用): 禁用的滑块吞掉点击, 既不拖动也不触发轨道跳转。
	if idx := s.thumbAt(x, y); idx >= 0 {
		if s.thumbDisabled(idx) {
			return 0
		}
		s.beginThumbDrag(hEle, idx, x, y)
		return 0
	}

	// 刻度标签区不属于轨道, 点空白不触发跳转。
	if !s.inRailBand(x, y) {
		return 0
	}

	// 3) 已选区间整体拖拽(范围 / 多滑块, 按下点落在首尾滑块之间)。
	if s.effectiveDraggableTrack() && s.pointInActiveSpan(x, y) {
		s.beginTrackDrag(hEle, x, y)
		return 0
	}

	// 4) 点击轨道: 可编辑时先在点击位置插入新滑块(达到上限 / 间距不足时回落到移动最近滑块)。
	v := s.pointValue(x, y)
	if s.effectiveEditable() && s.tryInsertThumb(v) {
		s.notifyChange()
		s.beginThumbDrag(hEle, s.active, x, y)
		return 0
	}
	idx := s.nearestMovableThumb(v)
	if idx < 0 {
		return 0
	}
	s.active = idx
	if s.setValueAt(idx, v) {
		s.notifyChange()
	}
	s.beginThumbDrag(hEle, idx, x, y)
	return 0
}

// beginThumbDrag 开始拖动第 idx 个滑块并捕获鼠标。
func (s *Slider) beginThumbDrag(hEle int, idx int, x, y int32) {
	s.active = idx
	s.drag = idx
	s.dragDelete = false
	s.pressX, s.pressY = x, y
	s.hoverThumb = s.hoverIdxAt(x, y)
	xc.XEle_SetCapture(hEle, true) // 捕获鼠标, 拖出元素范围也能继续
	s.Redraw(true)
	s.syncTooltip()
}

// beginTrackDrag 开始整段拖拽(已选区间整体平移)。
func (s *Slider) beginTrackDrag(hEle int, x, y int32) {
	s.trackDrag = true
	s.trackMoved = false
	s.drag = -1
	s.dragDelete = false
	s.trackStart = append([]float64(nil), s.values...)
	s.trackPressFrac = s.pointGeoFrac(x, y)
	s.hoverThumb = -1
	xc.XEle_SetCapture(hEle, true)
	s.syncTooltip()
	s.Redraw(true)
}

// trackDragValues 根据当前指针位置计算整段平移后的值数组; 保持跨度、按步进对齐、两端夹进值域。
func (s *Slider) trackDragValues(x, y int32) ([]float64, bool) {
	if len(s.trackStart) < 2 {
		return s.values, false
	}
	cur := s.pointGeoFrac(x, y)
	dv := (cur - s.trackPressFrac) * (s.max - s.min)
	if s.inverted {
		dv = -dv
	}
	next := sliderShiftRange(s.trackStart, dv, s.min, s.max, s.step)
	changed := len(next) != len(s.values)
	if !changed {
		for i := range next {
			if math.Abs(next[i]-s.values[i]) > 1e-9 {
				changed = true
				break
			}
		}
	}
	return next, changed
}

// sliderShiftRange 把整段位移 dv 应用到 start 快照上: 按 step 对齐(step<=0 连续)并
// 夹住两端(起点不低于 min、终点不高于 max), 保持各滑块相对跨度不变。
func sliderShiftRange(start []float64, dv, min, max, step float64) []float64 {
	if len(start) == 0 {
		return nil
	}
	offset := dv
	if step > 0 {
		aligned := min + math.Round((start[0]+dv-min)/step)*step
		offset = aligned - start[0]
	}
	lo := min - start[0]
	hi := max - start[len(start)-1]
	if hi < lo {
		hi = lo
	}
	if offset < lo {
		offset = lo
	} else if offset > hi {
		offset = hi
	}
	out := make([]float64, len(start))
	for i, v := range start {
		out[i] = v + offset
	}
	return out
}

func (s *Slider) onMouseMove(hEle int, nFlags int, pPt *xc.POINT, pbHandled *bool) int {
	if s.disabled || pPt == nil {
		return 0
	}
	x, y := pPt.X, pPt.Y
	if s.trackDrag {
		s.updateTrackDragAt(x, y)
		return 0
	}
	if s.drag >= 0 && s.drag < len(s.values) {
		s.updateDragAt(x, y)
		return 0
	}
	// 未拖动时跟踪滑块 hover(只有指针落在滑块热区才亮光环, 同 shadcn 的 thumb:hover)
	idx := s.hoverIdxAt(x, y)
	if idx != s.hoverThumb {
		s.hoverThumb = idx
		s.Redraw(true)
		s.syncTooltip()
	}
	return 0
}

// updateTrackDragAt 按元素内坐标更新整段平移(元素级与窗口级 MouseMove 共用)。
func (s *Slider) updateTrackDragAt(x, y int32) {
	if !s.trackDrag {
		return
	}
	if vals, changed := s.trackDragValues(x, y); changed {
		s.values = vals
		s.trackMoved = true
		s.notifyChange()
		s.Redraw(true)
	}
}

// dragDeleteAt 报告拖动中的滑块在坐标 (x, y) 是否已沿垂直于轨道的方向移出删除阈值。
// 释放时也要再判一次: 最后一次位移可能随 mouseup 直接到达(没有中间的 MouseMove)，
// 只靠 MouseMove 更新会漏掉刚好越过阈值的情况。
func (s *Slider) dragDeleteAt(x, y int32) bool {
	if s.drag < 0 || s.drag >= len(s.values) {
		return false
	}
	if !s.effectiveEditable() || len(s.values) <= s.minKeepThumbs() || s.thumbDisabled(s.drag) {
		return false
	}
	if s.vertical {
		return sliderAbs32(x-s.pressX) > sliderDeleteDist
	}
	return sliderAbs32(y-s.pressY) > sliderDeleteDist
}

// updateDragAt 按元素内坐标更新拖动中的滑块(元素级与窗口级 MouseMove 共用):
// 可编辑模式下沿垂直于轨道的方向拖出超过阈值时进入待删除态(期间不改值)。
func (s *Slider) updateDragAt(x, y int32) {
	if s.drag < 0 || s.drag >= len(s.values) {
		return
	}
	del := s.dragDeleteAt(x, y)
	if del != s.dragDelete {
		s.dragDelete = del
		s.Redraw(true)
		s.syncTooltip()
	}
	if s.dragDelete {
		return
	}
	if s.setValueAt(s.drag, s.pointValue(x, y)) {
		s.notifyChange()
	}
	s.hoverThumb = s.hoverIdxAt(x, y)
	s.Redraw(true)
	s.syncTooltip()
}

func (s *Slider) onLButtonUp(hEle int, nFlags int, pPt *xc.POINT, pbHandled *bool) int {
	var x, y int32
	if pPt != nil {
		x, y = pPt.X, pPt.Y
	}
	if s.trackDrag {
		s.trackDrag = false
		s.trackStart = nil
		xc.XEle_SetCapture(hEle, false)
		s.hoverThumb = s.hoverIdxAt(x, y)
		if s.trackMoved {
			s.notifyCommit()
		}
		s.trackMoved = false
		s.Redraw(true)
		s.syncTooltip()
		return 0
	}
	if s.drag >= 0 {
		idx := s.drag
		del := s.dragDelete || s.dragDeleteAt(x, y)
		s.drag = -1
		s.dragDelete = false
		xc.XEle_SetCapture(hEle, false)
		if del {
			s.deleteThumbAt(idx, true)
			return 0
		}
		// 松手时滑块停在指针下, 补一次 hover 同步(shadcn 的 thumb:hover 此时仍成立);
		// 拖动结束如果不再触发 Move/Stay, hoverThumb 还是拖动前的值, 环会直接消失。
		s.hoverThumb = s.hoverIdxAt(x, y)
		s.Redraw(true)
		s.syncTooltip()
		s.notifyCommit()
	}
	return 0
}

// onKeyDown 键盘交互(radix 语义): 水平 ←→、垂直 ↑↓ 移动一个步进(连续时 ±5%),
// PageUp/PageDown 与 Shift+方向走大步进, Home/End 到两端; inverted 时方向反向;
// 仅刻度吸附模式下方向键/翻页在 marks、min、max 之间移动; 可编辑时 Delete/Backspace 删除当前滑块。
func (s *Slider) onKeyDown(hEle int, wParam, lParam uintptr, pbHandled *bool) int {
	if s.disabled || !s.keyboard || len(s.values) == 0 {
		return 0
	}
	const (
		vkShift    = 0x10
		vkHome     = 0x24
		vkEnd      = 0x23
		vkLeft     = 0x25
		vkUp       = 0x26
		vkRight    = 0x27
		vkDown     = 0x28
		vkPageUp   = 0x21
		vkPageDown = 0x22
		vkBack     = 0x08
		vkDelete   = 0x2E
	)
	if wParam == vkBack || wParam == vkDelete {
		if s.effectiveEditable() && s.deleteThumbAt(s.active, true) {
			*pbHandled = true
		}
		return 0
	}
	idx := s.movableActive()
	if idx < 0 {
		return 0
	}
	if s.active != idx {
		s.active = idx
		s.Redraw(true)
		s.syncTooltip()
	}
	cur := s.values[idx]

	dir := 0
	switch wParam {
	case vkLeft:
		if !s.vertical {
			dir = -1
		}
	case vkRight:
		if !s.vertical {
			dir = 1
		}
	case vkUp:
		if s.vertical {
			dir = 1
		}
	case vkDown:
		if s.vertical {
			dir = -1
		}
	case vkPageUp:
		dir = 1
	case vkPageDown:
		dir = -1
	}
	if dir != 0 && s.inverted {
		dir = -dir
	}

	snapMode := s.snapMarks && len(s.marks) > 0
	target := math.NaN()
	switch wParam {
	case vkHome:
		target = s.min
	case vkEnd:
		target = s.max
	default:
		if dir == 0 {
			return 0
		}
		if snapMode {
			lower, upper, ok := s.thumbBounds(idx)
			if !ok {
				return 0
			}
			v, ok := s.nextSnapValue(cur, dir, lower, upper)
			if !ok {
				return 0
			}
			target = v
		} else if wParam == vkPageUp || wParam == vkPageDown {
			target = cur + float64(dir)*s.largeStepValue()
		} else {
			step := s.normalStep()
			if wapi.GetAsyncKeyState(vkShift) < 0 {
				step = s.largeStepValue()
			}
			if step <= 0 {
				return 0
			}
			target = cur + float64(dir)*step
		}
	}
	if math.IsNaN(target) {
		return 0
	}
	if s.setValueAtEx(idx, target, !snapMode) {
		s.Redraw(true)
		s.notifyChange()
		s.notifyCommit()
		s.syncTooltip()
	}
	return 0
}

// Values 返回全部滑块的值(升序副本)。
func (s *Slider) Values() []float64 {
	return append([]float64(nil), s.values...)
}

// Value 返回第一个滑块的值(单滑块场景就是唯一值; 默认值域 0~100)。
func (s *Slider) Value() float64 {
	if len(s.values) == 0 {
		return s.min
	}
	return s.values[0]
}

// FieldValue 实现 FieldValueProvider: 返回第一个滑块的数值文本。
func (s *Slider) FieldValue() string {
	if s == nil {
		return ""
	}
	return strconv.FormatFloat(s.Value(), 'f', -1, 64)
}

// ValueAt 返回第 i 个滑块的值(越界返回 s.min)。
func (s *Slider) ValueAt(i int) float64 {
	if i < 0 || i >= len(s.values) {
		return s.min
	}
	return s.values[i]
}

// SetValue 设置第一个滑块的值, v 会被夹取到值域/相邻滑块之间并按步进吸附。
func (s *Slider) SetValue(v float64) *Slider {
	if len(s.values) == 0 {
		s.values = []float64{v}
	}
	if s.setValueAt(0, v) {
		s.Redraw(true)
	}
	s.layoutAnchors()
	s.syncTooltip()
	return s
}

// SetValues 设置全部滑块的值(数量可以变化, 数量变化即重建滑块)。
// 传入值会被排序、夹取到值域并按 minStepsBetweenThumbs 拉开间距; 不触发回调。
func (s *Slider) SetValues(vals ...float64) *Slider {
	if len(vals) == 0 {
		return s
	}
	s.values = append([]float64(nil), vals...)
	s.normalize()
	s.syncDisabledLen()
	if s.active >= len(s.values) {
		s.active = len(s.values) - 1
	}
	if s.active < 0 {
		s.active = 0
	}
	if s.drag >= len(s.values) {
		s.drag = -1
	}
	if s.hoverThumb >= len(s.values) {
		s.hoverThumb = -1
	}
	s.layoutAnchors()
	s.syncTooltip()
	s.Redraw(true)
	return s
}

// SetValueAt 设置第 i 个滑块的值(越界忽略); 不触发回调。
func (s *Slider) SetValueAt(i int, v float64) *Slider {
	if i < 0 || i >= len(s.values) {
		return s
	}
	if s.setValueAt(i, v) {
		s.Redraw(true)
	}
	s.syncTooltip()
	return s
}

// SetDisabled 设置禁用态(对应 radix 的 disabled): 不可拖动、不可聚焦, 整体 opacity-50。
func (s *Slider) SetDisabled(v bool) *Slider {
	if s.disabled == v {
		return s
	}
	s.disabled = v
	s.Enable(!v)
	s.EnableFocus(!v)
	if v {
		if s.Element != nil && xc.XC_IsHXCGUI(s.Handle, xcc.XC_ELE) {
			xc.XEle_SetCapture(s.Handle, false)
		}
		s.drag = -1
		s.dragDelete = false
		s.trackDrag = false
		s.trackStart = nil
		s.hoverThumb = -1
	}
	s.Redraw(false)
	s.syncTooltip()
	return s
}

// Disabled 返回是否禁用。
func (s *Slider) Disabled() bool { return s.disabled }

// SetFieldState 实现 FieldControl: 滑块没有校验失败态, 只级联禁用。
func (s *Slider) SetFieldState(_, disabled bool) {
	s.SetDisabled(disabled)
}

// FieldDisabled 实现 FieldControl。
func (s *Slider) FieldDisabled() bool { return s == nil || s.Disabled() }

// SetThumbDisabled 禁用 / 启用指定索引的滑块(对应 antd disabled 数组)。
// 禁用滑块作为其他滑块的移动边界; 存在禁用滑块时 editable 自动失效。
func (s *Slider) SetThumbDisabled(index int, disabled bool) *Slider {
	if s == nil || index < 0 || index >= len(s.values) {
		return s
	}
	for len(s.disabledThumbs) < len(s.values) {
		s.disabledThumbs = append(s.disabledThumbs, false)
	}
	if s.disabledThumbs[index] == disabled {
		return s
	}
	s.disabledThumbs[index] = disabled
	if disabled {
		if s.drag == index {
			s.drag = -1
			s.dragDelete = false
			if s.Element != nil && xc.XC_IsHXCGUI(s.Handle, xcc.XC_ELE) {
				xc.XEle_SetCapture(s.Handle, false)
			}
		}
		if s.hoverThumb == index {
			s.hoverThumb = -1
		}
	}
	s.Redraw(true)
	s.syncTooltip()
	return s
}

// ThumbDisabled 报告第 index 个滑块是否被单独禁用。
func (s *Slider) ThumbDisabled(index int) bool {
	return s != nil && s.thumbDisabled(index)
}

// SetMarks 替换刻度标记(对应 antd marks): 越界忽略、按值升序去重; 刻度空间变化时
// 自动调整元素尺寸并通知父级布局重排。
func (s *Slider) SetMarks(marks ...SliderMark) *Slider {
	if s == nil {
		return s
	}
	s.marks = append([]SliderMark(nil), marks...)
	s.normalizeMarks()
	s.applyMarkSpace()
	s.layoutAnchors()
	s.syncTooltip()
	s.Redraw(true)
	return s
}

// Marks 返回刻度标记的副本(按值升序)。
func (s *Slider) Marks() []SliderMark {
	if s == nil {
		return nil
	}
	return append([]SliderMark(nil), s.marks...)
}

// OnFocus 注册获得焦点时的回调(对应 antd onFocus; 禁用时不触发)。
func (s *Slider) OnFocus(fn func()) *Slider {
	if s != nil && fn != nil {
		s.focusCbs = append(s.focusCbs, fn)
	}
	return s
}

// OnBlur 注册失去焦点时的回调(对应 antd onBlur; 禁用时不触发)。
func (s *Slider) OnBlur(fn func()) *Slider {
	if s != nil && fn != nil {
		s.blurCbs = append(s.blurCbs, fn)
	}
	return s
}

// Focus 把焦点移到滑块(对应 antd focus(); 禁用时不动作)。活动滑块无效或被禁用时
// 自动落到最近的可移动滑块上。
func (s *Slider) Focus() *Slider {
	if s == nil || s.disabled || s.Element == nil || !s.IsEnable() {
		return s
	}
	if idx := s.movableActive(); idx >= 0 && idx != s.active {
		s.active = idx
		s.Redraw(false)
	}
	if !xc.XC_IsHXCGUI(s.Handle, xcc.XC_ELE) {
		return s
	}
	xui.FocusElement(s.Handle)
	return s
}

// Blur 移除焦点(对应 antd blur(); 只在焦点位于本控件时归还宿主窗口)。
func (s *Slider) Blur() *Slider {
	if s == nil || s.Element == nil || !xc.XC_IsHXCGUI(s.Handle, xcc.XC_ELE) {
		return s
	}
	hWin := xui.HostWindowOf(s.Handle)
	if hWin == 0 {
		return s
	}
	if xc.XWnd_GetFocusEle(hWin) == s.Handle {
		xc.XWnd_SetFocusEle(hWin, 0)
	}
	return s
}

// OnChange 注册值变化回调(v 为**第一个**滑块的值), 拖动过程中会连续触发。
// 多滑块请用 OnValuesChange。为兼容旧 API 保留单值签名。
func (s *Slider) OnChange(fn func(v float64)) *Slider {
	if fn == nil {
		return s
	}
	s.changes = append(s.changes, func(vals []float64) { fn(vals[0]) })
	return s
}

// OnValuesChange 注册值变化回调(对应 radix 的 onValueChange), 拖动/键盘过程中连续触发。
func (s *Slider) OnValuesChange(fn func(vals []float64)) *Slider {
	if fn == nil {
		return s
	}
	s.changes = append(s.changes, fn)
	return s
}

// OnValuesCommit 注册"操作结束"回调(对应 radix 的 onValueCommit):
// 拖拽松手、键盘调整后各触发一次, 适合做提交/请求。
func (s *Slider) OnValuesCommit(fn func(vals []float64)) *Slider {
	if fn == nil {
		return s
	}
	s.commits = append(s.commits, fn)
	return s
}

func (s *Slider) notifyChange() {
	if len(s.changes) == 0 {
		return
	}
	vals := append([]float64(nil), s.values...)
	for _, fn := range s.changes {
		fn(vals)
	}
}

func (s *Slider) notifyCommit() {
	if len(s.commits) == 0 {
		return
	}
	vals := append([]float64(nil), s.values...)
	for _, fn := range s.commits {
		fn(vals)
	}
}

// thumbDisabled 报告第 i 个滑块是否被逐滑块禁用(越界返回 false)。
func (s *Slider) thumbDisabled(i int) bool {
	return i >= 0 && i < len(s.disabledThumbs) && s.disabledThumbs[i]
}

// hasDisabledThumb 报告是否存在被逐滑块禁用的滑块。
func (s *Slider) hasDisabledThumb() bool {
	for i := range s.values {
		if s.thumbDisabled(i) {
			return true
		}
	}
	return false
}

// syncDisabledLen 让逐滑块禁用标志与 values 数量对齐(不足补 false, 超出截断)。
func (s *Slider) syncDisabledLen() {
	if len(s.disabledThumbs) == 0 {
		return
	}
	if len(s.disabledThumbs) < len(s.values) {
		s.disabledThumbs = append(s.disabledThumbs, make([]bool, len(s.values)-len(s.disabledThumbs))...)
	} else if len(s.disabledThumbs) > len(s.values) {
		s.disabledThumbs = s.disabledThumbs[:len(s.values)]
	}
}

// minKeepThumbs 是动态增减节点时至少保留的滑块数量。
func (s *Slider) minKeepThumbs() int {
	if s.minCount > 1 {
		return s.minCount
	}
	return 1
}

// effectiveEditable 报告可编辑增减是否生效: 存在任何被禁用的滑块时整体关闭
// (同 antd: 任一 handle 禁用时 editable 自动禁用)。
func (s *Slider) effectiveEditable() bool {
	return s.editable && !s.hasDisabledThumb()
}

// effectiveDraggableTrack 报告整段拖拽是否生效: 与 editable 互斥(同时开启时忽略整段拖拽),
// 仅刻度吸附模式与存在禁用滑块时不生效(同 antd/rc)。
func (s *Slider) effectiveDraggableTrack() bool {
	return s.draggableTrack && !s.editable && !s.snapMarks && len(s.values) >= 2 && !s.hasDisabledThumb()
}

// movableActive 返回当前可用于键盘操作的滑块索引: active 有效且未禁用时原样返回,
// 否则取离 active 最近的可移动滑块(-1 = 全部禁用或没有滑块)。
func (s *Slider) movableActive() int {
	n := len(s.values)
	if n == 0 {
		return -1
	}
	if s.active >= 0 && s.active < n && !s.thumbDisabled(s.active) {
		return s.active
	}
	best, bestD := -1, math.Inf(1)
	cur := s.min
	if s.active >= 0 && s.active < n {
		cur = s.values[s.active]
	}
	for i := range s.values {
		if s.thumbDisabled(i) {
			continue
		}
		if d := math.Abs(s.values[i] - cur); d < bestD {
			best, bestD = i, d
		}
	}
	return best
}

// hoverIdxAt 返回截图热区内的可悬停滑块索引(禁用滑块不算悬停)。
func (s *Slider) hoverIdxAt(x, y int32) int {
	idx := s.thumbAt(x, y)
	if idx >= 0 && s.thumbDisabled(idx) {
		return -1
	}
	return idx
}

// insertIndex 返回新滑块可插入的位置; 与相邻滑块间距小于 minGap 时拒绝。
func (s *Slider) insertIndex(v float64) (int, bool) {
	gap := s.minGap()
	k := sort.SearchFloat64s(s.values, v)
	if k > 0 && v-s.values[k-1] < gap-1e-9 {
		return 0, false
	}
	if k < len(s.values) && s.values[k]-v < gap-1e-9 {
		return 0, false
	}
	return k, true
}

// tryInsertThumb 在可编辑模式下按值 v 插入一个新滑块; 成功时更新 active 并返回 true
// (不触发回调, 由调用方决定 notifyChange / notifyCommit 的时机)。
func (s *Slider) tryInsertThumb(v float64) bool {
	if !s.effectiveEditable() || len(s.values) == 0 {
		return false
	}
	if s.maxCount > 0 && len(s.values) >= s.maxCount {
		return false
	}
	v = s.clampRange(v)
	for _, cur := range s.values {
		if math.Abs(cur-v) < 1e-9 {
			return false
		}
	}
	k, ok := s.insertIndex(v)
	if !ok {
		return false
	}
	s.values = append(s.values, 0)
	copy(s.values[k+1:], s.values[k:])
	s.values[k] = v
	if len(s.disabledThumbs) > 0 {
		s.disabledThumbs = append(s.disabledThumbs, false)
		copy(s.disabledThumbs[k+1:], s.disabledThumbs[k:])
		s.disabledThumbs[k] = false
	}
	s.active = k
	return true
}

// deleteThumbAt 删除第 i 个滑块(受 minKeepThumbs 限制, 可编辑时生效)。
// 删除后触发 OnValuesChange, commit 为 true 时再触发 OnValuesCommit。
func (s *Slider) deleteThumbAt(i int, commit bool) bool {
	if i < 0 || i >= len(s.values) || !s.effectiveEditable() || len(s.values) <= s.minKeepThumbs() {
		return false
	}
	if s.thumbDisabled(i) {
		return false
	}
	s.values = append(s.values[:i], s.values[i+1:]...)
	if len(s.disabledThumbs) > i {
		s.disabledThumbs = append(s.disabledThumbs[:i], s.disabledThumbs[i+1:]...)
	}
	next := i - 1
	if next < 0 {
		next = 0
	}
	if next >= len(s.values) {
		next = len(s.values) - 1
	}
	s.active = next
	s.drag = -1
	s.dragDelete = false
	s.hoverThumb = -1
	s.notifyChange()
	if commit {
		s.notifyCommit()
	}
	s.layoutAnchors()
	s.syncTooltip()
	s.Redraw(true)
	return true
}

// normalizeMarks 过滤越界刻度、按值升序并去重。
func (s *Slider) normalizeMarks() {
	if len(s.marks) == 0 {
		return
	}
	out := make([]SliderMark, 0, len(s.marks))
	for _, m := range s.marks {
		if m.Value < s.min-1e-9 || m.Value > s.max+1e-9 {
			continue
		}
		out = append(out, m)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Value < out[j].Value })
	dedup := out[:0]
	for _, m := range out {
		if len(dedup) > 0 && math.Abs(dedup[len(dedup)-1].Value-m.Value) < 1e-9 {
			continue
		}
		dedup = append(dedup, m)
	}
	s.marks = dedup
}

// sliderMarkFont 返回刻度标签的字体(12px, 同 text-xs)。
func sliderMarkFont(t *xui.Theme) int {
	return xui.FontHandle(xui.FontSpec{Family: t.FontDefault.Family, Size: 12})
}

// refreshMarkSpace 计算刻度文字需要的额外空间: 水平在轨道下方留标签高度,
// 垂直在轨道左侧留最大标签宽度; 没有文字标签时不占空间。
func (s *Slider) refreshMarkSpace(t *xui.Theme) {
	hasLabel := false
	for _, m := range s.marks {
		if m.Label != "" {
			hasLabel = true
			break
		}
	}
	s.markExtraL, s.markExtraB = 0, 0
	if !hasLabel {
		return
	}
	if s.vertical {
		f := sliderMarkFont(t)
		maxW := int32(0)
		for _, m := range s.marks {
			if m.Label == "" {
				continue
			}
			if w := xui.TextWidth(m.Label, f); w > maxW {
				maxW = w
			}
		}
		s.markExtraL = maxW + sliderMarkGap
		return
	}
	s.markExtraB = sliderMarkGap + sliderMarkH
}

// applyMarkSpace 在刻度变化后重新计算留白并同步元素尺寸。
func (s *Slider) applyMarkSpace() {
	s.refreshMarkSpace(xui.Current())
	if s.Element == nil {
		return
	}
	w := s.baseW + s.markExtraL
	h := s.baseH + s.markExtraB
	if w > 0 && h > 0 && (s.GetWidth() != w || s.GetHeight() != h) {
		s.SetWidth(w)
		s.SetHeight(h)
		if p := xc.XWidget_GetParentEle(s.Handle); p != 0 {
			xc.XEle_AdjustLayout(p)
		}
	}
}

// normalStep 是一个方向键的步长: 有 step 用 step, 连续模式沿用值域的 ±5%。
func (s *Slider) normalStep() float64 {
	if s.step > 0 {
		return s.step
	}
	return (s.max - s.min) / 20
}

// largeStepValue 是大步步长(PageUp/Pagedown 与 Shift+方向键):
// 显式 largeStep 优先, 否则 step×10(连续模式即值域的一半), 与旧行为一致。
func (s *Slider) largeStepValue() float64 {
	if s.largeStep > 0 {
		return s.largeStep
	}
	if v := s.normalStep() * 10; v > 0 {
		return v
	}
	return 0
}

// unitStep 是一格的大小: 有 step 用 step, 连续时用值域的千分之一。
func (s *Slider) unitStep() float64 {
	if s.step > 0 {
		return s.step
	}
	return (s.max - s.min) / float64(sliderRange)
}

// minGap 是相邻滑块之间允许的最小差值(minStepsBetweenThumbs)。
func (s *Slider) minGap() float64 {
	if s.minSteps <= 0 {
		return 0
	}
	return s.unitStep() * float64(s.minSteps)
}

// normalize 排序 + 夹取到值域 + 按最小间距拉开(构造与 SetValues 共用)。
func (s *Slider) normalize() {
	if len(s.values) == 0 {
		s.values = []float64{s.min}
	}
	for i := range s.values {
		s.values[i] = s.clampRange(s.values[i])
	}
	sort.Float64s(s.values)
	gap := s.minGap()
	for i := 1; i < len(s.values); i++ {
		if minV := s.values[i-1] + gap; s.values[i] < minV {
			s.values[i] = minV
		}
	}
	// 末端被顶出值域时从后往前回推
	for i := len(s.values) - 1; i >= 0; i-- {
		upper := s.max
		if i < len(s.values)-1 {
			upper = s.values[i+1] - gap
		}
		if s.values[i] > upper {
			s.values[i] = upper
		}
		if s.values[i] < s.min {
			s.values[i] = s.min
		}
	}
}

func (s *Slider) clampRange(v float64) float64 {
	if v < s.min {
		return s.min
	}
	if v > s.max {
		return s.max
	}
	return v
}

// thumbBounds 返回第 i 个滑块当前可移动的上下界(相邻滑块 + minGap 夹出)。
func (s *Slider) thumbBounds(i int) (lower, upper float64, ok bool) {
	if i < 0 || i >= len(s.values) {
		return 0, 0, false
	}
	gap := s.minGap()
	lower, upper = s.min, s.max
	if i > 0 {
		lower = s.values[i-1] + gap
	}
	if i < len(s.values)-1 {
		upper = s.values[i+1] - gap
	}
	return lower, upper, lower <= upper
}

// setValueAt 写入第 i 个滑块的值: 夹进"相邻滑块的间距"之间并吸附到步进(或刻度)。
// 返回是否真的发生了变化。
func (s *Slider) setValueAt(i int, v float64) bool {
	return s.setValueAtEx(i, v, true)
}

// setValueAtEx 是 setValueAt 的带开关版本: doSnap 为 false 时只夹取不吸附
// (刻度标签点击 / 仅刻度吸附模式下的候选值已对齐, 不能再被步进网格拉走)。
func (s *Slider) setValueAtEx(i int, v float64, doSnap bool) bool {
	if i < 0 || i >= len(s.values) {
		return false
	}
	lower, upper, ok := s.thumbBounds(i)
	if !ok { // 空间不足(值域比间距还小): 保持原值
		return false
	}
	v = s.clampRange(v)
	if v < lower {
		v = lower
	} else if v > upper {
		v = upper
	}
	if doSnap {
		v = s.snap(v)
		if v < lower {
			v = lower
		} else if v > upper {
			v = upper
		}
	}
	if v == s.values[i] {
		return false
	}
	s.values[i] = v
	return true
}

// snap 按步进吸附(step <= 0 时原样返回); 仅刻度吸附模式下取 marks、min、max 中最近者。
func (s *Slider) snap(v float64) float64 {
	if s.snapMarks && len(s.marks) > 0 {
		v = s.clampRange(v)
		best := s.clampRange(v)
		bestD := math.Inf(1)
		try := func(c float64) {
			c = s.clampRange(c)
			if d := math.Abs(v - c); d < bestD {
				best, bestD = c, d
			}
		}
		try(s.min)
		try(s.max)
		for _, m := range s.marks {
			try(m.Value)
		}
		return best
	}
	if s.step <= 0 {
		return v
	}
	v = s.min + math.Round((v-s.min)/s.step)*s.step
	return s.clampRange(v)
}

// nextSnapValue 仅刻度吸附模式下, 在 marks ∪ {min, max} 中按值轴方向 dir 找下一个候选值,
// 候选值必须落在 [lower, upper] 内(相邻滑块 / 间距夹出的活动范围)。
func (s *Slider) nextSnapValue(cur float64, dir int, lower, upper float64) (float64, bool) {
	if dir == 0 {
		return 0, false
	}
	cands := make([]float64, 0, len(s.marks)+2)
	cands = append(cands, s.clampRange(s.min), s.clampRange(s.max))
	for _, m := range s.marks {
		cands = append(cands, s.clampRange(m.Value))
	}
	sort.Float64s(cands)
	if dir > 0 {
		for _, c := range cands {
			if c > cur+1e-9 && c >= lower-1e-9 && c <= upper+1e-9 {
				return c, true
			}
		}
		return 0, false
	}
	for i := len(cands) - 1; i >= 0; i-- {
		c := cands[i]
		if c < cur-1e-9 && c >= lower-1e-9 && c <= upper+1e-9 {
			return c, true
		}
	}
	return 0, false
}

// geoFrac 把值换算成**几何比例**(水平: 从左到右; 垂直: 从下到上), 已处理 inverted。
func (s *Slider) geoFrac(v float64) float64 {
	span := s.max - s.min
	if span <= 0 {
		return 0
	}
	f := (v - s.min) / span
	if s.inverted {
		f = 1 - f
	}
	if f < 0 {
		f = 0
	} else if f > 1 {
		f = 1
	}
	return f
}

// valueOfGeo 是 geoFrac 的反变换。
func (s *Slider) valueOfGeo(f float64) float64 {
	if s.inverted {
		f = 1 - f
	}
	return s.min + f*(s.max-s.min)
}

// trackLen 返回元素内可见轨道的长度(沿轴, 逻辑像素)。
func (s *Slider) trackLen() int32 {
	if s.vertical {
		return s.GetHeight() - sliderHalo*2
	}
	return s.GetWidth() - sliderHalo*2
}

// alignEdge 报告 thumbAlign 是否选择了"滑块整体落在轨道内"的 edge 语义(默认)。
func (s *Slider) alignEdge() bool { return s.thumbAlign != SliderThumbCenter }

// useEdgeAlignment 报告沿轴定位是否内缩半个滑块: 无刻度 / 步进点时跟随 thumbAlign
// (默认 edge, 对齐 shadcn); 显示 marks / dots 时改用"滑块中心贴轨道两端"的口径 ——
// 此时轨道端点就是 min / max 的刻度与步进点位置, 滑块中心也正好落在上面, 轨道不会
// 比首尾刻度多出半个滑块(见 DESIGN 第八节 236)。
func (s *Slider) useEdgeAlignment() bool {
	if len(s.marks) > 0 || s.dots {
		return false
	}
	return s.alignEdge()
}

// axisSpan 返回滑块中心的取值区间(元素坐标, 沿轴): start = 值域下限对应的中心坐标,
// length = 从下限到上限的位移。
func (s *Slider) axisSpan() (start, length int32) {
	if s.vertical {
		return sliderAxisSpan(s.GetHeight(), true, s.useEdgeAlignment())
	}
	return sliderAxisSpan(s.GetWidth(), false, s.useEdgeAlignment())
}

// sliderAxisSpan 是轴区间的纯计算部分(total = 元素沿轴长度, 便于单元测试)。
// edge 对齐时两端各内缩半个滑块 —— 值在 min/max 时滑块的**边缘**与轨道端点对齐
// (上游 thumbAlignment="edge" 的语义), 不会溢出轨道; center 时中心贴端点。
func sliderAxisSpan(total int32, vertical, edge bool) (start, length int32) {
	length = total - sliderHalo*2
	if vertical {
		start = total - sliderHalo
		if edge {
			start -= sliderThumb / 2
			length -= sliderThumb
		}
	} else {
		start = sliderHalo
		if edge {
			start += sliderThumb / 2
			length -= sliderThumb
		}
	}
	if length < 0 {
		length = 0
	}
	return start, length
}

// railCenterX / railCenterY 返回轨道中线的横 / 纵坐标(元素坐标): 刻度文字占用的留白
// 只加在一侧(垂直在左、水平在下), 不能直接用元素中心。
func (s *Slider) railCenterX(rc xc.RECT) int32 {
	return rc.Left + s.markExtraL + (rc.Right-rc.Left-s.markExtraL)/2
}

func (s *Slider) railCenterY(rc xc.RECT) int32 {
	return rc.Top + (rc.Bottom-rc.Top-s.markExtraB)/2
}

// trackRect 返回轨道矩形与沿轴长度(元素坐标)。轨道沿轴两端内缩 sliderHalo。
func (s *Slider) trackRect(rc xc.RECT) (track xc.RECT, trackLen int32) {
	if s.vertical {
		x := s.railCenterX(rc) - sliderTrackH/2
		track = xc.RECT{
			Left:   x,
			Top:    rc.Top + sliderHalo,
			Right:  x + sliderTrackH,
			Bottom: rc.Bottom - sliderHalo,
		}
		trackLen = track.Bottom - track.Top
	} else {
		y := s.railCenterY(rc) - sliderTrackH/2
		track = xc.RECT{
			Left:   rc.Left + sliderHalo,
			Top:    y,
			Right:  rc.Right - sliderHalo,
			Bottom: y + sliderTrackH,
		}
		trackLen = track.Right - track.Left
	}
	if trackLen < 0 {
		trackLen = 0
	}
	return track, trackLen
}

// hasMarkAt 报告 marks 里是否有值等于 v 的刻度。
func (s *Slider) hasMarkAt(v float64) bool {
	for _, m := range s.marks {
		if math.Abs(m.Value-v) < 1e-9 {
			return true
		}
	}
	return false
}

// trackDrawRect 返回**绘制轨道**用的矩形: 有刻度短线的端点沿轴外扩半个短线宽(1px),
// 让轨道两端落在刻度线的**外缘**而不是中心线(刻度短线、步进点与滑块中心仍以
// valueAxisPos 为准, 不随之移动; 无刻度的端点不动)。只外扩轨道与已选区间, 不改
// trackRect —— 它是值轴口径, 区间比例、步进点间距与刻度定位都按它算。
func (s *Slider) trackDrawRect(track xc.RECT) xc.RECT {
	half := sliderTickW / 2
	// 几何起点(水平左 / 垂直下)对应 f=0, inverted 时对应 max。
	startVal, endVal := s.min, s.max
	if s.inverted {
		startVal, endVal = s.max, s.min
	}
	if s.hasMarkAt(startVal) {
		if s.vertical {
			track.Bottom += half
		} else {
			track.Left -= half
		}
	}
	if s.hasMarkAt(endVal) {
		if s.vertical {
			track.Top -= half
		} else {
			track.Right += half
		}
	}
	return track
}

// activeInterval 返回已选区间在轨道上的几何比例范围(已排序 f0 <= f1)。
// included=false 或没有滑块时不激活; 单值模式起点取 startPoint(默认 min), 多滑块取首尾滑块。
func (s *Slider) activeInterval() (f0, f1 float64, ok bool) {
	if !s.included || len(s.values) == 0 {
		return 0, 0, false
	}
	if len(s.values) == 1 {
		start := s.min
		if s.hasStartPoint {
			start = s.clampRange(s.startPoint)
		}
		f0, f1 = s.geoFrac(start), s.geoFrac(s.values[0])
	} else {
		f0, f1 = s.geoFrac(s.values[0]), s.geoFrac(s.values[len(s.values)-1])
	}
	if f0 > f1 {
		f0, f1 = f1, f0
	}
	return f0, f1, true
}

// pointGeoFrac 把元素客户区坐标换算成几何比例(未取值 / 未吸附)。
func (s *Slider) pointGeoFrac(px, py int32) float64 {
	start, length := s.axisSpan()
	if length <= 0 {
		return 0
	}
	var f float64
	if s.vertical {
		f = float64(start-py) / float64(length)
	} else {
		f = float64(px-start) / float64(length)
	}
	if f < 0 {
		f = 0
	} else if f > 1 {
		f = 1
	}
	return f
}

// pointValue 把元素客户区坐标换算成值(拖动/点击轨道用)。
func (s *Slider) pointValue(px, py int32) float64 {
	_, length := s.axisSpan()
	if length <= 0 {
		return s.Value()
	}
	f := s.pointGeoFrac(px, py)
	return s.snap(s.clampRange(s.valueOfGeo(f)))
}

// pointInActiveSpan 报告坐标沿轴是否落在首尾滑块之间的已选区间内(整段拖拽起手用)。
func (s *Slider) pointInActiveSpan(px, py int32) bool {
	if len(s.values) < 2 {
		return false
	}
	f0, f1 := s.geoFrac(s.values[0]), s.geoFrac(s.values[len(s.values)-1])
	if f0 > f1 {
		f0, f1 = f1, f0
	}
	f := s.pointGeoFrac(px, py)
	return f >= f0-1e-6 && f <= f1+1e-6
}

// inRailBand 报告坐标是否落在轨道所在的那条带内(不含刻度标签区)。
func (s *Slider) inRailBand(px, py int32) bool {
	rc := xc.RECT{Right: s.GetWidth(), Bottom: s.GetHeight()}
	if s.vertical {
		cx := s.railCenterX(rc)
		return px >= cx-sliderHalo && px <= cx+sliderHalo
	}
	cy := s.railCenterY(rc)
	return py >= cy-sliderHalo && py <= cy+sliderHalo
}

// sliderAxisPos 是沿轴坐标的纯计算部分: f 为几何比例(0 = 轴起点, 水平左 / 垂直下),
// 返回对应滑块中心沿轴的像素坐标(元素坐标)。
func sliderAxisPos(total int32, vertical, edge bool, f float64) int32 {
	start, length := sliderAxisSpan(total, vertical, edge)
	if vertical {
		return start - int32(math.Round(f*float64(length)))
	}
	return start + int32(math.Round(f*float64(length)))
}

// axisPosByFrac 返回几何比例 f 对应的沿轴坐标(元素坐标), 与滑块中心同口径。
func (s *Slider) axisPosByFrac(f float64) int32 {
	if s.vertical {
		return sliderAxisPos(s.GetHeight(), true, s.useEdgeAlignment(), f)
	}
	return sliderAxisPos(s.GetWidth(), false, s.useEdgeAlignment(), f)
}

// valueAxisPos 返回值 v 对应的滑块中心沿轴坐标(元素坐标)。刻度 / 步进点 / 高亮区间
// 都用它定位: 必须与滑块真的能停的位置一致, 否则值 10 的滑块会落在 10 的刻度点旁边
// (edge 对齐下 edge 两端内缩半个滑块, 轨道百分比位置与滑块中心位置最多差半个滑块)。
func (s *Slider) valueAxisPos(v float64) int32 {
	return s.axisPosByFrac(s.geoFrac(v))
}

// thumbAxis 返回第 i 个滑块中心沿轴的坐标(水平 = x, 垂直 = y)。
func (s *Slider) thumbAxis(i int) int32 {
	if i < 0 || i >= len(s.values) {
		return s.valueAxisPos(s.min)
	}
	return s.valueAxisPos(s.values[i])
}

// thumbAt 返回指针命中的滑块索引(-1 = 未命中)。热区是滑块中心 ± (半径 + 2px) 的方形,
// 对应 shadcn 滑块上的 `after:-inset-2`; 含被禁用的滑块(由调用方决定是否接受)。
func (s *Slider) thumbAt(px, py int32) int {
	const pad = sliderThumb/2 + 2
	rc := xc.RECT{Right: s.GetWidth(), Bottom: s.GetHeight()}
	best, bestD := -1, pad+1
	for i := range s.values {
		c := s.thumbPoint(rc, i)
		dx, dy := px-c.X, py-c.Y
		if dx < 0 {
			dx = -dx
		}
		if dy < 0 {
			dy = -dy
		}
		if dx > pad || dy > pad {
			continue
		}
		d := dx
		if s.vertical {
			d = dy
		}
		if best < 0 || d < bestD {
			best, bestD = i, d
		}
	}
	return best
}

// nearestMovableThumb 返回离目标值最近、且不在禁用滑块另一侧的可用滑块索引
// (-1 = 全部禁用或目标落在被禁用边界隔开的无效段内)。
func (s *Slider) nearestMovableThumb(v float64) int {
	best, bestD := -1, math.Inf(1)
	for i := range s.values {
		if s.thumbDisabled(i) {
			continue
		}
		lo, hi := s.min, s.max
		for j := i - 1; j >= 0; j-- {
			if s.thumbDisabled(j) {
				lo = s.values[j]
				break
			}
		}
		for j := i + 1; j < len(s.values); j++ {
			if s.thumbDisabled(j) {
				hi = s.values[j]
				break
			}
		}
		if v < lo-1e-9 || v > hi+1e-9 {
			continue
		}
		if d := math.Abs(s.values[i] - v); d <= bestD {
			best, bestD = i, d
		}
	}
	return best
}

// nearestThumb 返回值方向上离指针最近的滑块索引(保留旧名称, 内部走可用滑块口径)。
func (s *Slider) nearestThumb(px, py int32) int {
	return s.nearestMovableThumb(s.valueOfGeo(s.pointGeoFrac(px, py)))
}

func sliderAbs32(v int32) int32 {
	if v < 0 {
		return -v
	}
	return v
}

// sliderMarkGeom 是单个刻度在元素内的几何(刻度短线与标签矩形)。
type sliderMarkGeom struct {
	value     float64
	labelText string
	tick      xc.RECT
	label     xc.RECT
	hasLabel  bool
	active    bool
}

// sliderTickRect 是刻度短线几何的纯计算部分(track = 轨道矩形, pos = 值对应的滑块
// 中心沿轴坐标)。三条规则保证刻度与轨道 / 步进点贴合:
//  1. 短线以 pos 为**中心**画 2px 宽: 滑块中心与步进点中心都落在整数 pos 上,
//     1px 宽的 [pos, pos+1] 中心偏右半像素, 150% DPI 下取整后看起来压在圆点右缘
//     (见 DESIGN 第八节 238); 2px 宽的 [pos-1, pos+1] 在任意 DPI 下都与圆点同心;
//  2. 沿轴位置夹进轨道 [起点, 终点]: 值在 min / max 时 pos 正好是轨道端点,
//     短线仍以端点为中心, 不会整条掉到轨道外面;
//  3. 横向一直画到轨道**中线**(垂直: Right = track.Left+2; 水平: Top = track.Top+2),
//     且刻度先画、轨道后画: 落在轨道内的部分被轨道盖住(不切进轨道), 端点刻度落在
//     胶囊圆角处时能顶进圆角里 —— 只叠 1px 够不到圆角向内收的弧线, 会在圆角外留缝
//     (垂直刻度顶部"高"的短线悬空就是这条, 见 DESIGN 第八节 237/238)。
func sliderTickRect(track xc.RECT, pos int32, vertical bool) xc.RECT {
	if vertical {
		y := pos
		if y > track.Bottom {
			y = track.Bottom
		}
		if y < track.Top {
			y = track.Top
		}
		return xc.RECT{Left: track.Left - sliderMarkW, Top: y - sliderTickW/2, Right: track.Left + sliderTrackH/2, Bottom: y + sliderTickW/2}
	}
	x := pos
	if x > track.Right {
		x = track.Right
	}
	if x < track.Left {
		x = track.Left
	}
	return xc.RECT{Left: x - sliderTickW/2, Top: track.Top + sliderTrackH/2, Right: x + sliderTickW/2, Bottom: track.Bottom + sliderMarkW}
}

// markGeoms 计算全部刻度的绘制几何与命中矩形; 相邻标签重叠时跳过靠后的标签(短线保留)。
func (s *Slider) markGeoms(rc xc.RECT, t *xui.Theme) []sliderMarkGeom {
	if len(s.marks) == 0 {
		return nil
	}
	track, _ := s.trackRect(rc)
	f0, f1, hasActive := s.activeInterval()
	font := sliderMarkFont(t)
	out := make([]sliderMarkGeom, 0, len(s.marks))
	for _, m := range s.marks {
		f := s.geoFrac(m.Value)
		g := sliderMarkGeom{value: m.Value, labelText: m.Label}
		g.active = hasActive && f >= f0-1e-9 && f <= f1+1e-9
		if s.vertical {
			pos := s.valueAxisPos(m.Value)
			g.tick = sliderTickRect(track, pos, true)
			if m.Label != "" {
				lw := xui.TextWidth(m.Label, font)
				right := rc.Left + s.markExtraL - sliderMarkGap
				if right > rc.Right {
					right = rc.Right
				}
				left := right - lw
				if left < rc.Left {
					left = rc.Left
				}
				top := pos - sliderMarkH/2
				if top < rc.Top+1 {
					top = rc.Top + 1
				}
				if top+sliderMarkH > rc.Bottom {
					top = rc.Bottom - sliderMarkH
				}
				g.label = xc.RECT{Left: left, Top: top, Right: right, Bottom: top + sliderMarkH}
				g.hasLabel = right > left
			}
		} else {
			pos := s.valueAxisPos(m.Value)
			g.tick = sliderTickRect(track, pos, false)
			if m.Label != "" {
				lw := xui.TextWidth(m.Label, font)
				top := rc.Bottom - s.markExtraB + sliderMarkGap
				left := pos - lw/2
				if left < rc.Left {
					left = rc.Left
				}
				if left+lw > rc.Right {
					left = rc.Right - lw
				}
				if left < rc.Left {
					left = rc.Left
				}
				right := left + lw
				if right > rc.Right {
					right = rc.Right
				}
				g.label = xc.RECT{Left: left, Top: top, Right: right, Bottom: top + sliderMarkH}
				g.hasLabel = right > left
			}
		}
		out = append(out, g)
	}
	// 相邻标签重叠时按位置跳过靠后的标签。
	var idx []int
	for i := range out {
		if out[i].hasLabel {
			idx = append(idx, i)
		}
	}
	if len(idx) > 1 {
		if s.vertical {
			sort.SliceStable(idx, func(a, b int) bool { return out[idx[a]].label.Top < out[idx[b]].label.Top })
			lastBottom := int32(math.MinInt32)
			for _, k := range idx {
				if out[k].label.Top < lastBottom+2 {
					out[k].hasLabel = false
					continue
				}
				lastBottom = out[k].label.Bottom
			}
		} else {
			sort.SliceStable(idx, func(a, b int) bool { return out[idx[a]].label.Left < out[idx[b]].label.Left })
			lastRight := int32(math.MinInt32)
			for _, k := range idx {
				if out[k].label.Left < lastRight+4 {
					out[k].hasLabel = false
					continue
				}
				lastRight = out[k].label.Right
			}
		}
	}
	return out
}

// markLabelAt 返回坐标命中的刻度标签值(未命中或标签被避让跳过时 ok = false)。
// 命中判定与 markGeoms 共用同一套矩形, 保证画在哪就点在哪。
func (s *Slider) markLabelAt(px, py int32) (float64, bool) {
	if len(s.marks) == 0 {
		return 0, false
	}
	rc := xc.RECT{Right: s.GetWidth(), Bottom: s.GetHeight()}
	for _, g := range s.markGeoms(rc, xui.Current()) {
		if !g.hasLabel {
			continue
		}
		if px >= g.label.Left && px < g.label.Right && py >= g.label.Top && py < g.label.Bottom {
			return g.value, true
		}
	}
	return 0, false
}

func (s *Slider) onPaint(hEle int, hDraw int, pbHandled *bool) int {
	p := xui.BeginPaint(hEle, hDraw)
	if p == nil {
		return 0
	}
	*pbHandled = true // 全部自绘
	t := xui.Current()
	st := xui.StateOf(hEle)

	// 先铺宿主底色: 本组件不整体填充(轨道/滑块都是局部形状), 若不铺底,
	// 上一帧的 ring/滑块像素会残留在画布上(实测 hover 离开/点击聚焦后灰环不消失)。
	// 默认用 Card(组件通常放在卡片上); 放在其他底色上请改窗口主题或自行调整。
	p.FillRound(&p.Rc, t.Card, 0)

	disabled := s.disabled || st.Disabled
	// data-disabled:opacity-50 作用在整个 Control 上: 轨道 / 已选区间 / 滑块叠好之后
	// 整组再与宿主底色对半合成。逐层各自加 alpha 做不到这个效果 —— 下层的区间会从
	// 半透明的滑块里透出来, 禁用滑块看起来像一个空心透明圈。这里直接取整组合成的
	// 结果: 每层都与宿主底色 Card 对半预混成不透明色(同 DESIGN 第八节 61 的合成规则)。
	blend := func(c xui.Color) xui.Color {
		if disabled {
			return c.Mix(t.Card, 0.5)
		}
		return c
	}

	track, trackLen := s.trackRect(p.Rc)
	rail := s.trackDrawRect(track)

	// 刻度标记(marks): 先于轨道画 —— 刻度短线从轨道外侧一直伸到轨道中线, 后画的
	// 轨道会盖住落在轨道内的部分, 端点刻度能顶进胶囊圆角里不露缝(见 DESIGN 第八节 238)。
	if len(s.marks) > 0 {
		s.paintMarks(p, t, blend)
	}

	// 轨道: h-1 rounded-full bg-muted; 端点有刻度短线时 rail 外扩 1px, 让轨道两端
	// 落在刻度线的外缘而不是中心线(见 DESIGN 第八节 238)。
	p.FillRound(&rail, blend(t.Muted), sliderTrackH/2)

	// 已完成区间: 单滑块 = 起点(startPoint 或 min)到滑块; 多滑块 = 第一个到最后一个
	// (radix 的 Range 语义); included=false 时不画。端点按**轨道**比例定位:
	// 无刻度 / 步进点的普通滑块保留 shadcn edge 对齐(滑块中心两端内缩半个滑块),
	// 区间起点必须从轨道左 / 下端画起, 否则滑块之外会露出一截灰色轨道(见 236);
	// 区间终点落在滑块中心附近, 由滑块盖住; 有 marks / dots 时轨道比例与滑块中心同口径。
	f0, f1, hasActive := s.activeInterval()
	if hasActive && len(s.values) > 0 && trackLen > 0 && f1 > f0 {
		var rangeRc xc.RECT
		if s.vertical {
			top := track.Bottom - int32(math.Round(f1*float64(trackLen)))
			bottom := track.Bottom - int32(math.Round(f0*float64(trackLen)))
			// 区间够到值轴端点且该端有刻度短线时, 跟随轨道外扩到短线外缘。
			if f1 >= 1-1e-9 && rail.Top < track.Top {
				top = rail.Top
			}
			if f0 <= 1e-9 && rail.Bottom > track.Bottom {
				bottom = rail.Bottom
			}
			rangeRc = xc.RECT{Left: rail.Left, Top: top, Right: rail.Right, Bottom: bottom}
		} else {
			left := track.Left + int32(math.Round(f0*float64(trackLen)))
			right := track.Left + int32(math.Round(f1*float64(trackLen)))
			if f0 <= 1e-9 && rail.Left < track.Left {
				left = rail.Left
			}
			if f1 >= 1-1e-9 && rail.Right > track.Right {
				right = rail.Right
			}
			rangeRc = xc.RECT{Left: left, Top: rail.Top, Right: right, Bottom: rail.Bottom}
		}
		p.FillRound(&rangeRc, blend(t.Primary), sliderTrackH/2)
	}

	// 步进点(dots): 仅刻度吸附模式下由 marks 承担刻度, 不再按 step 画点。
	// 在轨道 / 区间之后画, 盖住刻度短线靠近轨道的一段(见 DESIGN 第八节 238)。
	if s.dots && s.step > 0 && !(s.snapMarks && len(s.marks) > 0) && trackLen > 0 {
		s.paintDots(p, t, track, trackLen, f0, f1, hasActive, blend)
	}

	// 逐滑块绘制(hover / 拖动 / 键盘焦点各自带 ring, 过渡走运行时 HoverItem)
	focusedByKey := st.Focused && !disabled && xui.FocusedByKeyboard()
	for i := range s.values {
		center := s.thumbPoint(p.Rc, i)
		tdisabled := s.thumbDisabled(i)
		deleting := s.dragDelete && s.drag == i
		haloOn := !disabled && !tdisabled && !deleting &&
			(s.drag == i || s.hoverThumb == i || (focusedByKey && s.active == i))
		if hv := xui.HoverItem(hEle, int32(i), haloOn); hv > 0 {
			halo := xc.RECT{
				Left:   center.X - sliderHalo,
				Top:    center.Y - sliderHalo,
				Right:  center.X + sliderHalo,
				Bottom: center.Y + sliderHalo,
			}
			p.FillRound(&halo, t.Ring.WithAlpha(128).ScaleAlpha(hv), sliderHalo)
		}

		// 滑块本体: border-ring bg-white(shadcn 里滑块底色是字面量 white, 两个主题都一样)
		thumb := xc.RECT{
			Left:   center.X - sliderThumb/2,
			Top:    center.Y - sliderThumb/2,
			Right:  center.X + sliderThumb/2,
			Bottom: center.Y + sliderThumb/2,
		}
		white := xui.RGBA(255, 255, 255, 255)
		// data-disabled:opacity-50 是组级透明: 白底与 border-ring 描边都随整组与 Card
		// 对半预混(必须不透明, 否则区间会从滑块里透出来)。整体禁用、逐滑块禁用与
		// 待删除态沿用同一口径的淡化。
		fill, ring := white, t.Ring
		if disabled || tdisabled || deleting {
			fill = white.Mix(t.Card, 0.5)
			ring = t.Ring.Mix(t.Card, 0.5)
		}
		p.Draw.SetLineWidth(1)
		p.Draw.SetBrushColor(uint32(fill))
		p.Draw.FillEllipse(&thumb)
		p.Draw.SetBrushColor(uint32(ring))
		p.Draw.DrawEllipse(&thumb)
	}
	return 0
}

// paintDots 在轨道上按步进画圆点(对应 antd dots): 直径 8px、2px 描边, 内芯用宿主
// 表面色(Card)填充 —— 已选区间内描边取 Ring(primary 的中间色, 与滑块描边同色),
// 区间外取 Border(淡灰), 与 antd 的"白底 + 激活 primaryBorder / 未激活 borderSecondary"
// 同构(见 DESIGN 第八节 238)。点过密时按最小像素间距抽稀。
func (s *Slider) paintDots(p *xui.Painter, t *xui.Theme, track xc.RECT, trackLen int32, f0, f1 float64, hasActive bool, blend func(xui.Color) xui.Color) {
	span := s.max - s.min
	if span <= 0 || s.step <= 0 {
		return
	}
	nSteps := int(math.Floor(span/s.step + 1e-9))
	if nSteps <= 0 {
		return
	}
	gapPx := float64(trackLen) * (s.step / span)
	stride := 1
	if gapPx > 0 && gapPx < float64(sliderDotMinGap) {
		stride = int(math.Ceil(float64(sliderDotMinGap) / gapPx))
	}
	ringIdle := blend(t.Border)
	ringActive := blend(t.Ring)
	fill := blend(t.Card)
	half := sliderDotSize / 2
	innerHalf := half - sliderDotBorder
	cx0 := (track.Left + track.Right) / 2
	cy0 := (track.Top + track.Bottom) / 2
	for k := 0; k <= nSteps; k += stride {
		v := s.min + float64(k)*s.step
		if v > s.max+1e-9 {
			break
		}
		vn := s.clampRange(v)
		f := s.geoFrac(vn)
		var cx, cy int32
		// 与滑块中心同口径: 已选点上滑块中心正好压在圆点上。
		if s.vertical {
			cx, cy = cx0, s.valueAxisPos(vn)
		} else {
			cx, cy = s.valueAxisPos(vn), cy0
		}
		ring := ringIdle
		if hasActive && f >= f0-1e-9 && f <= f1+1e-9 {
			ring = ringActive
		}
		// 圆点 = 8px 描边色实心圆 + 内缩 2px 的 4px 填充圆(描边在圆内, 同 CSS border-box)。
		outer := xc.RECT{Left: cx - half, Top: cy - half, Right: cx + half, Bottom: cy + half}
		p.Draw.SetBrushColor(uint32(ring))
		p.Draw.FillEllipse(&outer)
		if innerHalf > 0 {
			inner := xc.RECT{Left: cx - innerHalf, Top: cy - innerHalf, Right: cx + innerHalf, Bottom: cy + innerHalf}
			p.Draw.SetBrushColor(uint32(fill))
			p.Draw.FillEllipse(&inner)
		}
	}
}

// paintMarks 画刻度短线与刻度文字(对应 antd marks); 落在已选区间内的刻度用激活色。
func (s *Slider) paintMarks(p *xui.Painter, t *xui.Theme, blend func(xui.Color) xui.Color) {
	geoms := s.markGeoms(p.Rc, t)
	if len(geoms) == 0 {
		return
	}
	if f := sliderMarkFont(t); f != 0 {
		p.Draw.SetFont(f)
	}
	tickIdle := blend(t.MutedForeground.ScaleAlpha(0.5))
	tickActive := blend(t.Foreground.ScaleAlpha(0.6))
	labelIdle := blend(t.MutedForeground)
	labelActive := blend(t.Foreground)
	for _, g := range geoms {
		tc := tickIdle
		if g.active {
			tc = tickActive
		}
		// 刻度短线与轨道同走 XDraw 的 FillRound(整逻辑像素取整), 不要用 D2D 的
		// FillRectColorF: 两者在 150% DPI 下取整不同, 轨道端点与刻度之间会露出 1~2px 缝。
		p.FillRound(&g.tick, tc, 0)
		if !g.hasLabel || g.labelText == "" {
			continue
		}
		lc := labelIdle
		if g.active {
			lc = labelActive
		}
		align := xcc.TextAlignFlag_Center
		if s.vertical {
			align = xcc.TextAlignFlag_Right
		}
		p.Text(g.labelText, &g.label, lc, align|xcc.TextAlignFlag_Vcenter|xcc.TextFormatFlag_NoWrap|xcc.TextTrimming_EllipsisCharacter)
	}
}

// thumbPoint 返回第 i 个滑块中心的元素坐标(水平 = 轨道中线, 垂直 = 轨道中线)。
// 轴上的活动区间与 axisSpan 同口径(edge 对齐时两端内缩半个滑块)。
func (s *Slider) thumbPoint(rc xc.RECT, i int) xc.POINT {
	var f float64
	if i >= 0 && i < len(s.values) {
		f = s.geoFrac(s.values[i])
	}
	if s.vertical {
		length := (rc.Bottom - rc.Top) - sliderHalo*2
		start := rc.Bottom - sliderHalo
		if s.useEdgeAlignment() {
			start -= sliderThumb / 2
			length -= sliderThumb
		}
		if length < 0 {
			length = 0
		}
		return xc.POINT{
			X: s.railCenterX(rc),
			Y: start - int32(math.Round(f*float64(length))),
		}
	}
	length := (rc.Right - rc.Left) - sliderHalo*2
	start := rc.Left + sliderHalo
	if s.useEdgeAlignment() {
		start += sliderThumb / 2
		length -= sliderThumb
	}
	if length < 0 {
		length = 0
	}
	return xc.POINT{
		X: start + int32(math.Round(f*float64(length))),
		Y: s.railCenterY(rc),
	}
}

// ===== 数值 Tooltip =====

// tooltipText 返回第 i 个滑块的提示文本; 空串表示不显示气泡。
func (s *Slider) tooltipText(i int) string {
	if i < 0 || i >= len(s.values) {
		return ""
	}
	v := s.values[i]
	if s.tipFormatter != nil {
		return s.tipFormatter(v)
	}
	// 连续取值会产生很长的小数(如 55.85106...), 默认气泡保留两位小数并去掉末尾 0。
	return strconv.FormatFloat(math.Round(v*100)/100, 'f', -1, 64)
}

// tooltipSideForLayout 返回当前布局下的默认气泡方向(水平上方 / 垂直右侧)。
func (s *Slider) tooltipSideForLayout() TipSide {
	if s.tipSide != TipAuto {
		return s.tipSide
	}
	if s.vertical {
		return TipRight
	}
	return TipTop
}

// desiredTooltipThumbs 返回此刻应该显示气泡的滑块索引: 常显模式全部可用滑块,
// 常隐模式为空; 自动模式只显示当前活动的一个(拖动 > 悬停 > 键盘焦点), 拖整段时不显示。
func (s *Slider) desiredTooltipThumbs(st xui.State) []int {
	if s.disabled || st.Disabled || s.tipHidden || len(s.values) == 0 {
		return nil
	}
	showable := func(i int) bool {
		if i < 0 || i >= len(s.values) || s.thumbDisabled(i) {
			return false
		}
		return s.tooltipText(i) != ""
	}
	if s.tipOpenSet {
		if !s.tipOpen {
			return nil
		}
		out := make([]int, 0, len(s.values))
		for i := range s.values {
			if showable(i) {
				out = append(out, i)
			}
		}
		return out
	}
	if s.trackDrag || s.dragDelete {
		return nil
	}
	idx := -1
	if s.drag >= 0 {
		idx = s.drag
	} else if s.hoverThumb >= 0 {
		idx = s.hoverThumb
	} else if st.Focused && xui.FocusedByKeyboard() {
		idx = s.active
	}
	if !showable(idx) {
		return nil
	}
	return []int{idx}
}

// ensureTipAnchor 按需为第 i 个滑块创建透明的提示锚点元素与独立 Tooltip 实例
// (每个滑块一个实例, 常显模式下才能同时显示多条气泡)。
func (s *Slider) ensureTipAnchor(i int) bool {
	if i < 0 || s.Element == nil {
		return false
	}
	for len(s.tipAnchors) <= i {
		a := widget.NewElement(0, 0, sliderThumb, sliderThumb, s.Handle)
		if a == nil {
			return false
		}
		a.EnableBkTransparent(true)
		a.EnableDrawBorder(false)
		a.EnableMouseThrough(true)
		a.EnableFocus(false)
		a.EnableDrawFocus(false)
		a.EnableSwitchFocus(false)
		s.tipAnchors = append(s.tipAnchors, a)
		s.tips = append(s.tips, NewTooltip())
		s.tipVisible = append(s.tipVisible, false)
	}
	return i < len(s.tipAnchors)
}

// layoutAnchors 把提示锚点挪到对应滑块中心(锚点 = 滑块外接正方形, 气泡箭头指向中心)。
func (s *Slider) layoutAnchors() {
	if len(s.tipAnchors) == 0 || s.Element == nil || !xc.XC_IsHXCGUI(s.Handle, xcc.XC_ELE) {
		return
	}
	rc := xc.RECT{Right: s.GetWidth(), Bottom: s.GetHeight()}
	for i, a := range s.tipAnchors {
		if a == nil || !xc.XC_IsHXCGUI(a.Handle, xcc.XC_ELE) {
			continue
		}
		if i >= len(s.values) {
			a.Show(false)
			continue
		}
		a.Show(true)
		c := s.thumbPoint(rc, i)
		a.SetRectEx(c.X-sliderThumb/2, c.Y-sliderThumb/2, sliderThumb, sliderThumb, false, xcc.AdjustLayout_No)
	}
}

// syncTooltip 按当前状态显示 / 隐藏 / 更新数值气泡(位置随锚点, 文案随值)。
func (s *Slider) syncTooltip() {
	if s == nil || s.Element == nil || !xc.XC_IsHXCGUI(s.Handle, xcc.XC_ELE) {
		return
	}
	want := s.desiredTooltipThumbs(xui.StateOf(s.Handle))
	for _, i := range want {
		if !s.ensureTipAnchor(i) {
			break
		}
	}
	if len(s.tipAnchors) == 0 {
		return
	}
	s.layoutAnchors()
	inWant := func(i int) bool {
		for _, w := range want {
			if w == i {
				return true
			}
		}
		return false
	}
	for i := range s.tipAnchors {
		if s.tipVisible[i] && !inWant(i) {
			if s.tips[i] != nil {
				s.tips[i].Hide()
			}
			s.tipVisible[i] = false
		}
	}
	if len(want) == 0 {
		return
	}
	opts := []TipOption{
		withTipManual(),
		WithTipSide(s.tooltipSideForLayout()),
		WithTipAlign(TipAlignCenter),
		WithTipOffset(sliderTipOffset),
	}
	for _, i := range want {
		if i < 0 || i >= len(s.tipAnchors) {
			continue
		}
		a, tt := s.tipAnchors[i], s.tips[i]
		if a == nil || tt == nil || !xc.XC_IsHXCGUI(a.Handle, xcc.XC_ELE) {
			continue
		}
		tt.BindTip(a.Handle, s.tooltipText(i), opts...)
		tt.Show(a.Handle)
		s.tipVisible[i] = true
	}
}
