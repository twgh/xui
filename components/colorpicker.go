package ui

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/twgh/xcgui/app"
	"github.com/twgh/xcgui/wapi"
	"github.com/twgh/xcgui/widget"
	"github.com/twgh/xcgui/xc"
	"github.com/twgh/xcgui/xcc"
	"github.com/twgh/xui"
	"github.com/twgh/xui/icons"
)

// ColorPicker 颜色选择器: 触发区(色块 + #rrggbb + chevron) + 弹层(SV 方块 / 色相条 / 透明度条 /
// 预设色 / 编码输入区)。
//
// 交互对齐 shadcn 生态里的 color-picker 写法, 但底层是本库自己的自绘元素:
//   - SV 方块: 横轴饱和度、纵轴亮度, 按下即取色并捕获鼠标, 可以拖出元素继续调; 方向键按 1% 微调;
//   - 色相条: 0~360° 六段渐变, 点/拖都改色相; 方向键 1°, Home / End 首尾;
//   - 透明度条(WithColorPickerAlpha 开启): 棋盘格底 + 透明→当前色渐变, 百分比输入在底部输入行;
//   - 预设色: 扁平圆点或可折叠分组, 点一下跳到该颜色; 键盘 ←/→ 移动 + Enter 选中;
//   - 编码输入区: HEX / RGB / HSB 三种格式(格式下拉切换, 可锁定), 输入有效值才应用。
//
// 值一律是 hex 字符串: 未开启透明度时恒为 "#rrggbb"(与 xui.Hex 同格式), 开启后恒为 8 位
// "#rrggbbaa"; 触发区与弹层都从 xui.Current() 实时取令牌, 切主题时跟着变, 不缓存任何主题色。
const (
	colorPickerWidth   int32 = 232 // 触发区默认宽
	colorPickerPopupW  int32 = 296 // 弹层默认宽(比触发区宽: 滑块 + 预览块 + 三输入框一行, 对齐 antd 面板比例)
	colorPickerPad     int32 = 12
	colorPickerGap     int32 = 10
	colorPickerSVH     int32 = 156
	colorPickerSVR     int32 = 6  // SV 色卡圆角
	colorPickerHueH    int32 = 8  // 滑条轨道粗细(窄圆角胶囊)
	colorPickerHueBox  int32 = 22 // 滑条元素高 = 轨道 + 上下留白给圆形滑块与焦点环
	colorPickerThumbR  int32 = 7  // SV 指示圈半径
	colorPickerPresetD int32 = 20
	colorPickerPresetG int32 = 8
	colorPickerPresetN int32 = 5 // 每行预设色个数
	// colorPickerPresetPad 是预设色行上下留白: 选中环画在圆点外 4px 处,
	// 不留这圈空白, 环的上下就被元素矩形裁掉(只剩左右两段弧)。
	colorPickerPresetPad int32 = 5
	colorPickerHexH      int32 = 32

	// 仅色块紧凑触发区的默认宽度(色块 10+16 + 右侧 chevron 位 30 + 留白 8).
	colorPickerCompactW int32 = 64

	// 输入行: 格式下拉钮 + 当前格式的输入框(1 个 hex 或 3 个数值框) + 透明度百分比输入.
	colorPickerFmtBtnW       int32 = 60 // 容得下 "RGB" + 间距 + chevron 与左右留白
	colorPickerMenuW         int32 = 80 // 容得下 "RGB" + 右侧对勾与内边距
	colorPickerMenuIH        int32 = 28
	colorPickerMenuPad       int32 = 4
	colorPickerAlphaIW       int32 = 68 // 透明度百分比输入框宽(要容得下 "100" + % 后缀与内边距)
	colorPickerPreviewS      int32 = 44 // 滑块区右侧当前颜色预览块边长(色相 + 透明度两条轨道)
	colorPickerPreviewSingle int32 = 28 // 只有色相条时的预览块边长(44 在单条滑块旁太抢眼)
	colorPickerPreviewG      int32 = 10 // 滑块列与预览块间距

	// 预设色分组: 组头高 24(chevron + 标题), 组间间距 4.
	colorPickerGroupHdrH int32 = 24
	colorPickerGroupGap  int32 = 4
)

// ColorFormat 是面板输入区的颜色编码格式(对应 antd format).
// 只影响面板底部输入区的显示与解析, 值进出恒为 hex 字符串(开启透明度时为 8 位).
type ColorFormat int

const (
	ColorFormatHex ColorFormat = iota // #rrggbb(默认)
	ColorFormatRGB                    // R / G / B 三个 0~255 输入框
	ColorFormatHSB                    // H(0~359) / S(0~100) / B(0~100) 三个输入框
)

// String 返回格式名("HEX" / "RGB" / "HSB").
func (f ColorFormat) String() string {
	switch f {
	case ColorFormatRGB:
		return "RGB"
	case ColorFormatHSB:
		return "HSB"
	default:
		return "HEX"
	}
}

// ColorPickerPresetGroup 是预设色分组(对应 antd presets 条目): 组头可点击折叠 / 展开,
// DefaultOpen 为 true 时初始展开(默认折叠).
type ColorPickerPresetGroup struct {
	Label       string
	Colors      []string
	DefaultOpen bool
}

// 触发区清除钮(幽灵图标钮)的几何, 口径同 Combobox / DatePicker: 32 高用 24,
// sm 28 高缩到 20, 靠右贴边距 6 —— 替代右侧 chevron, 与箭头同中心。
const (
	colorPickerBtnEdge   int32 = 6
	colorPickerBtnMax    int32 = 24
	colorPickerBtnMin    int32 = 16
	colorPickerBtnRadius int32 = 5
	// colorPickerHoverClear 是清除钮的 hover 过渡键(同元素上的 xui.Hover 用 0 号键).
	colorPickerHoverClear int32 = 900
)

// colorPickerDefaultPresets 是内置预设色: 黑/白 + 六种主色 + 两种辅助色(与 shadcn 常见色板一致)。
var colorPickerDefaultPresets = []string{
	"#000000", "#ffffff", "#ef4444", "#f97316", "#eab308",
	"#22c55e", "#06b6d4", "#3b82f6", "#8b5cf6", "#ec4899",
}

// ColorPickerOption 颜色选择器选项。
type ColorPickerOption func(c *ColorPicker)

// WithColorPickerValue 设置初始颜色("#rgb" / "#rgba" / "#rrggbb" / "#rrggbbaa", 大小写与 # 均可省).
func WithColorPickerValue(hex string) ColorPickerOption {
	return func(c *ColorPicker) { c.value = normalizeHex(hex) }
}

// WithColorPickerOnChange 颜色变化回调(拖动时每次都回调, 松手不额外回调)。
func WithColorPickerOnChange(fn func(hex string)) ColorPickerOption {
	return func(c *ColorPicker) { c.onChange = fn }
}

// WithColorPickerOnChangeComplete 颜色变更完成回调: 拖动松手、点预设色、Hex 输入
// 有效变化时各回调一次(拖动过程中只走 OnChange).
func WithColorPickerOnChangeComplete(fn func(hex string)) ColorPickerOption {
	return func(c *ColorPicker) { c.onComplete = fn }
}

// WithColorPickerWidth 触发区宽度(默认 232; 弹层固定 296 宽, 不随触发区变)。
func WithColorPickerWidth(w int32) ColorPickerOption {
	return func(c *ColorPicker) {
		if w > 0 {
			c.width, c.widthSet = w, true
		}
	}
}

// WithColorPickerPlaceholder 未选颜色时的占位文本。
func WithColorPickerPlaceholder(s string) ColorPickerOption {
	return func(c *ColorPicker) { c.placeholder = s }
}

// WithColorPickerPresets 替换预设色列表(默认 10 个, 按每行 5 个排).
// 与 WithColorPickerPresetGroups 二选一, 后调用的那个生效.
func WithColorPickerPresets(list []string) ColorPickerOption {
	return func(c *ColorPicker) {
		ps := make([]string, 0, len(list))
		for _, s := range list {
			if v := normalizeHex(s); v != "" {
				if len(v) > 7 { // 预设色只取 RGB, 透明度由 alpha 通道单独控制
					v = v[:7]
				}
				ps = append(ps, v)
			}
		}
		if len(ps) > 0 {
			c.presets = ps
			c.groups = nil
			c.groupOpen = nil
		}
	}
}

// WithColorPickerPresetGroups 使用分组预设色(对应 antd presets 分组): 每组有标题与
// 折叠开关, DefaultOpen 控制初始是否展开(默认折叠); 点击组头折叠 / 展开并重算弹层高,
// 与扁平 WithColorPickerPresets 二选一, 后调用的那个生效.
func WithColorPickerPresetGroups(groups []ColorPickerPresetGroup) ColorPickerOption {
	return func(c *ColorPicker) {
		gs := make([]ColorPickerPresetGroup, 0, len(groups))
		opens := make([]bool, 0, len(groups))
		for _, g := range groups {
			cols := make([]string, 0, len(g.Colors))
			for _, s := range g.Colors {
				if v := normalizeHex(s); v != "" {
					if len(v) > 7 {
						v = v[:7]
					}
					cols = append(cols, v)
				}
			}
			if len(cols) == 0 {
				continue
			}
			gs = append(gs, ColorPickerPresetGroup{Label: g.Label, Colors: cols, DefaultOpen: g.DefaultOpen})
			opens = append(opens, g.DefaultOpen)
		}
		if len(gs) > 0 {
			c.groups = gs
			c.groupOpen = opens
			c.presets = nil
		}
	}
}

// WithColorPickerClear 设置触发区清除钮(对应 antd allowClear, 默认关).
// 不传参默认开启, 显式传 false 关闭: 有值且悬停 / 键盘聚焦 / 弹层打开时右侧 chevron 处显示 ×,
// 点击清空且不展开弹层, 依次回调 OnChange("") 与 OnClear.
func WithColorPickerClear(on ...bool) ColorPickerOption {
	return func(c *ColorPicker) {
		if len(on) == 0 {
			c.clear = true
			return
		}
		c.clear = on[0]
	}
}

// WithColorPickerOnOpenChange 注册弹层开合回调(打开为 true; ESC / 失焦 / 主动关闭为 false).
func WithColorPickerOnOpenChange(fn func(open bool)) ColorPickerOption {
	return func(c *ColorPicker) { c.onOpen = fn }
}

// WithColorPickerDefaultOpen 初始即展开弹层(只展开一次).
func WithColorPickerDefaultOpen() ColorPickerOption {
	return func(c *ColorPicker) { c.defaultOpen = true }
}

// WithColorPickerSize 设置尺寸档: default 32 / sm 28(同 Select / DatePicker / TimePicker 口径,
// 不做 large; 弹层几何不随尺寸变).
func WithColorPickerSize(s SelectSize) ColorPickerOption {
	return func(c *ColorPicker) { c.size = s }
}

// WithColorPickerDisabled 设置整控件禁用.
func WithColorPickerDisabled() ColorPickerOption {
	return func(c *ColorPicker) { c.disabled = true }
}

// WithColorPickerFormat 设置输入区的初始编码格式(默认 HEX; 面板底部有格式下拉可切换).
func WithColorPickerFormat(f ColorFormat) ColorPickerOption {
	return func(c *ColorPicker) { c.format = f }
}

// WithColorPickerDisabledFormat 锁定格式(对应 antd disabledFormat, 默认关):
// 不显示格式下拉, 只按 WithColorPickerFormat 指定的那一种输入.
// 不传参默认锁定, 显式传 false 关闭.
func WithColorPickerDisabledFormat(on ...bool) ColorPickerOption {
	return func(c *ColorPicker) {
		if len(on) == 0 {
			c.formatLocked = true
			return
		}
		c.formatLocked = on[0]
	}
}

// WithColorPickerOnFormatChange 注册格式切换回调(用户在下拉里换格式时触发).
func WithColorPickerOnFormatChange(fn func(ColorFormat)) ColorPickerOption {
	return func(c *ColorPicker) { c.onFormat = fn }
}

// WithColorPickerAlpha 开启透明度(对应 antd 默认的 alpha 支持; 本库默认关, 等价 disabledAlpha):
// 开启后色相条下加透明度条(棋盘格底 + 透明→当前色渐变)与百分比输入框, 值格式变为 8 位
// "#rrggbbaa"(恒为 8 位, 含 ff); 关闭时值恒为 6 位 "#rrggbb".
func WithColorPickerAlpha(on bool) ColorPickerOption {
	return func(c *ColorPicker) { c.alphaOn = on }
}

// WithColorPickerHideText 只显示色块 + chevron 的紧凑触发区(对应 antd showText=false):
// 不画文本与占位符, 默认宽度收窄到 64(弹层固定 296 宽; 显式 WithColorPickerWidth 时触发区以它为准).
func WithColorPickerHideText() ColorPickerOption {
	return func(c *ColorPicker) { c.hideText = true }
}

// WithColorPickerSide 设置弹层相对触发区的方位(默认下方; 放不下自动翻转并夹进工作区).
func WithColorPickerSide(s PopoverSide) ColorPickerOption {
	return func(c *ColorPicker) { c.side, c.sideSet = s, true }
}

// WithColorPickerAlign 设置弹层与触发区在交叉轴上的对齐方式(默认起始边对齐).
func WithColorPickerAlign(a PopoverAlign) ColorPickerOption {
	return func(c *ColorPicker) { c.align, c.alignSet = a, true }
}

// WithColorPickerSideOffset 设置弹层与触发区的间距(默认 6 逻辑像素).
func WithColorPickerSideOffset(px int32) ColorPickerOption {
	return func(c *ColorPicker) { c.sideOffset, c.sideOffsetSet = px, true }
}

// WithColorPickerOnFocus 注册获得焦点回调(禁用不触发).
func WithColorPickerOnFocus(fn func()) ColorPickerOption {
	return func(c *ColorPicker) { c.onFocus = fn }
}

// WithColorPickerOnBlur 注册失去焦点回调(禁用不触发).
func WithColorPickerOnBlur(fn func()) ColorPickerOption {
	return func(c *ColorPicker) { c.onBlur = fn }
}

// ColorPicker 颜色选择器。
type ColorPicker struct {
	*widget.Button

	panel *popoverPanel
	built bool

	value       string
	lastSynced  string  // 上次由 value 反推 HSV 时的值, 避免重复 Open 把拖动得到的精度冲掉
	h, s, v     float64 // 色相 0~360, 饱和度/亮度 0~1
	alpha       byte    // 透明度 0~255(仅 alphaOn 时生效, 默认 255)
	width       int32
	widthSet    bool // WithColorPickerWidth 显式指定过宽度
	placeholder string
	presets     []string
	groups      []ColorPickerPresetGroup
	groupOpen   []bool
	onChange    func(string)
	onComplete  func(string)
	onClear     func()
	onOpen      func(bool)
	onFormat    func(ColorFormat)
	onFocus     func()
	onBlur      func()
	syncing     bool // 回写输入框时置位, 避免 Edit_Changed 再把半成品解析成颜色

	size         SelectSize
	clear        bool // 触发区清除钮(WithColorPickerClear 开启)
	disabled     bool
	defaultOpen  bool
	format       ColorFormat
	formatLocked bool // 锁定格式(不显示下拉)
	alphaOn      bool
	hideText     bool

	side          PopoverSide
	sideSet       bool
	align         PopoverAlign
	alignSet      bool
	sideOffset    int32
	sideOffsetSet bool

	hoverClear  bool // 光标落在清除钮上(驱动悬停底色与显隐)
	pointerDown bool // 本次 BnClick 来自鼠标按下(区分键盘 Enter / Space)
	hoverFormat bool // 光标落在格式下拉钮上
	hoverGroup  int  // 悬停的预设分组头(-1 = 无)
	presetFocus int  // 键盘焦点在预设元素上的当前圆点(可见圆点序号)

	svEle      *widget.Element
	hueEle     *widget.Element
	alphaEle   *widget.Element
	previewEle *widget.Element
	presetEle  *widget.Element
	inputRow   *widget.LayoutEle
	formatBtn  *widget.Element
	fmtInputs  []*Input
	hexInput   *Input
	alphaIn    *Input

	formatMenu     *popoverPanel
	formatMenuEle  *widget.Element
	formatMenuOpen bool
	menuHover      int

	dragSV      bool
	dragHue     bool
	dragAlpha   bool
	dragChanged bool // 本次拖动改过色(松手时决定是否回调 OnChangeComplete)
}

// NewColorPicker 创建颜色选择器。
//
//	cp := ui.NewColorPicker(0, 0, 0, 0, parent.Handle,
//		ui.WithColorPickerValue("#3b82f6"),
//		ui.WithColorPickerOnChange(func(hex string) { ... }))
func NewColorPicker(x, y, cx, cy int32, hParent int, opts ...ColorPickerOption) *ColorPicker {
	c := &ColorPicker{
		width:      colorPickerWidth,
		alpha:      255,
		side:       PopoverSideBottom,
		align:      PopoverAlignStart,
		sideOffset: 6,
		presets:    append([]string(nil), colorPickerDefaultPresets...),
		hoverGroup: -1,
		menuHover:  -1,
	}
	for _, o := range opts {
		o(c)
	}
	c.value = c.normValue(c.value)
	if c.hideText && !c.widthSet {
		c.width = colorPickerCompactW
	}
	if c.placeholder == "" {
		c.placeholder = "选择颜色"
	}
	if cy <= 0 {
		if c.size == SelectSizeSm {
			cy = 28
		} else {
			cy = 32
		}
	}
	btn := widget.NewButton(x, y, cx, cy, "", hParent)
	if btn == nil {
		return nil
	}
	c.Button = btn
	if cx <= 0 {
		btn.SetWidth(c.width)
	}
	btn.EnableBkTransparent(true)
	btn.SetTextColor(0) // 文字自绘
	btn.AddEvent_Paint(c.onPaintTrigger)
	btn.AddEvent_SetFocus(func(hEle int, pbHandled *bool) int {
		if !c.disabled && c.IsEnable() {
			c.Redraw(false)
			if c.onFocus != nil {
				c.onFocus()
			}
		}
		return 0
	})
	btn.AddEvent_KillFocus(func(hEle int, pbHandled *bool) int {
		c.Redraw(false)
		if !c.disabled && c.IsEnable() && c.onBlur != nil {
			c.onBlur()
		}
		return 0
	})
	btn.AddEvent_LButtonDown(func(hEle int, nFlags int, pPt *xc.POINT, pbHandled *bool) int {
		// 标记这次点击来自鼠标: 键盘 Enter / Space 同样走 BnClick, 不能按光标位置误判成点清除钮.
		c.pointerDown = true
		return 0
	})
	btn.AddEvent_MouseMove(func(hEle int, nFlags int, pPt *xc.POINT, pbHandled *bool) int {
		hit := c.clear && c.value != "" && c.inClearRect()
		if hit != c.hoverClear {
			c.hoverClear = hit
			c.Redraw(false)
		}
		return 0
	})
	btn.AddEvent_MouseLeave(func(hEle, hEleStay int, pbHandled *bool) int {
		c.pointerDown = false // 按下后拖出元素松开不会触发 BnClick, 这里复位
		if c.hoverClear {
			c.hoverClear = false
			c.Redraw(false)
		}
		return 0
	})
	// 用 BnClick 而不是 LButtonUp: 触发区是原生 Button, 点击语义由它自己判定(按下又抬在同一
	// 元素上); 键盘 Enter/Space 也会走这里。LButtonUp 在 Button 上收不到 —— 按钮内部已经把
	// 按下/抬起消化成 BnClick, 表现为"点了没反应"。
	btn.AddEvent_BnClick(func(hEle int, pbHandled *bool) int {
		if !c.IsEnable() || c.disabled {
			return 0
		}
		mouse := c.pointerDown
		c.pointerDown = false
		xui.NotePointerPress()
		// 清除钮优先: 命中后只清值不展开弹层(键盘激活不看光标位置).
		if mouse && c.clear && c.value != "" && c.inClearRect() {
			c.clearByUser()
			return 0
		}
		// 弹层开着时点触发区: 弹层先因失焦关闭(记进了 lastClose), 这里不再重开(同 Select)
		if c.panel != nil && (c.panel.IsOpen() || c.panel.RecentlyClosed()) {
			return 0
		}
		c.Open()
		return 0
	})
	btn.AddEvent_Destroy(func(hEle int, pbHandled *bool) int {
		if c.formatMenu != nil {
			c.formatMenu.Destroy()
		}
		if c.panel != nil {
			c.panel.Destroy()
		}
		c.formatMenu, c.formatMenuEle = nil, nil
		c.panel, c.svEle, c.hueEle, c.alphaEle, c.previewEle, c.presetEle, c.inputRow, c.formatBtn = nil, nil, nil, nil, nil, nil, nil, nil
		c.fmtInputs, c.hexInput, c.alphaIn = nil, nil, nil
		return 0
	})
	c.syncFromValue()
	xui.AttachWindow(btn.Handle)
	if c.disabled {
		c.SetDisabled(true)
	}
	if c.defaultOpen {
		app.AfterFunc(0, func() {
			if c.Button != nil && xc.XC_IsHXCGUI(c.Handle, xcc.XC_ELE) {
				c.Open()
			}
		})
	}
	return c
}

// ===== 值 =====

// Value 返回当前颜色 "#rrggbb"; 从未选过时为空串。
func (c *ColorPicker) Value() string {
	if c == nil {
		return ""
	}
	return c.value
}

// SetValue 设置颜色(不触发 OnChange; 传空串表示清空)。
// 接受 "#rgb" / "#rgba" / "#rrggbb" / "#rrggbbaa"; 未开启透明度时忽略 alpha 部分,
// 开启时规整为 8 位(6 位输入补 ff).
func (c *ColorPicker) SetValue(hex string) *ColorPicker {
	if c == nil {
		return c
	}
	v := c.normValue(hex)
	if v == c.value {
		return c
	}
	c.value = v
	c.syncFromValue()
	c.syncInputs()
	c.redrawAll()
	return c
}

// Format 返回输入区当前编码格式。
func (c *ColorPicker) Format() ColorFormat {
	if c == nil {
		return ColorFormatHex
	}
	return c.format
}

// SetFormat 程序化切换输入区编码格式(不触发 OnFormatChange); 格式被锁定时仍可设置.
func (c *ColorPicker) SetFormat(f ColorFormat) *ColorPicker {
	if c == nil {
		return c
	}
	c.applyFormat(f, false)
	return c
}

// OnFormatChange 注册格式切换回调(用户在下拉里换格式时触发).
func (c *ColorPicker) OnFormatChange(fn func(ColorFormat)) *ColorPicker {
	if c != nil && fn != nil {
		c.onFormat = fn
	}
	return c
}

// Alpha 返回当前透明度(0~255); 未开启透明度时恒为 255.
func (c *ColorPicker) Alpha() int {
	if c == nil || !c.alphaOn {
		return 255
	}
	return int(c.alpha)
}

// Focus 把键盘焦点移到触发区(禁用时不动作).
func (c *ColorPicker) Focus() *ColorPicker {
	if c == nil || c.disabled || c.Button == nil || !c.IsEnable() {
		return c
	}
	xui.FocusElement(c.Handle)
	return c
}

// Blur 移除焦点(只在焦点位于本控件时归还宿主窗口).
func (c *ColorPicker) Blur() *ColorPicker {
	if c == nil || c.Button == nil || !xc.XC_IsHXCGUI(c.Handle, xcc.XC_ELE) {
		return c
	}
	hWin := xui.HostWindowOf(c.Handle)
	if hWin == 0 {
		return c
	}
	if xc.XWnd_GetFocusEle(hWin) == c.Handle {
		xc.XWnd_SetFocusEle(hWin, 0)
	}
	return c
}

// OnFocus 注册获得焦点回调(禁用不触发).
func (c *ColorPicker) OnFocus(fn func()) *ColorPicker {
	if c != nil {
		c.onFocus = fn
	}
	return c
}

// OnBlur 注册失去焦点回调(禁用不触发).
func (c *ColorPicker) OnBlur(fn func()) *ColorPicker {
	if c != nil {
		c.onBlur = fn
	}
	return c
}

// OnChange 追加颜色变化回调。
func (c *ColorPicker) OnChange(fn func(hex string)) *ColorPicker {
	if c != nil && fn != nil {
		c.onChange = fn
	}
	return c
}

// OnChangeComplete 追加颜色变更完成回调(拖动松手 / 预设点击 / Hex 有效变化时一次).
func (c *ColorPicker) OnChangeComplete(fn func(hex string)) *ColorPicker {
	if c != nil && fn != nil {
		c.onComplete = fn
	}
	return c
}

// OnClear 注册清空回调(点触发区清除钮时触发).
func (c *ColorPicker) OnClear(fn func()) *ColorPicker {
	if c != nil {
		c.onClear = fn
	}
	return c
}

// OnOpenChange 注册弹层开合回调(打开为 true; ESC / 失焦 / 主动关闭为 false).
func (c *ColorPicker) OnOpenChange(fn func(open bool)) *ColorPicker {
	if c != nil {
		c.onOpen = fn
	}
	return c
}

// SetDisabled 禁用 / 启用整个取色器(开着时一并关闭弹层); 禁用后不可点、不可聚焦.
func (c *ColorPicker) SetDisabled(v bool) *ColorPicker {
	if c == nil {
		return nil
	}
	c.disabled = v
	if c.Button != nil {
		c.Enable(!v)
		c.EnableFocus(!v)
		c.EnableSwitchFocus(!v)
	}
	if v && c.panel != nil && c.panel.IsOpen() {
		c.panel.Hide()
	}
	if c.Button != nil {
		c.Redraw(false)
	}
	return c
}

// Disabled 报告是否处于禁用态(含外部经 Enable(false) 禁用).
func (c *ColorPicker) Disabled() bool {
	if c == nil {
		return false
	}
	if c.disabled {
		return true
	}
	return c.Button != nil && !c.IsEnable()
}

// FieldValue 实现 FieldValueProvider: 返回当前颜色 "#rrggbb", 未选为空串.
func (c *ColorPicker) FieldValue() string {
	if c == nil {
		return ""
	}
	return c.value
}

// SetFieldState 实现 FieldControl: 由 Field 级联校验失败 / 禁用态.
// 取色器没有校验失败红态(antd ColorPicker 无 status), 只级联禁用(同 Slider 口径).
func (c *ColorPicker) SetFieldState(_, disabled bool) {
	c.SetDisabled(disabled)
}

// FieldDisabled 实现 FieldControl.
func (c *ColorPicker) FieldDisabled() bool { return c == nil || c.Disabled() }

// Open 打开弹层。
func (c *ColorPicker) Open() *ColorPicker {
	if c == nil || c.Button == nil || c.disabled || !c.IsEnable() || (c.panel != nil && c.panel.IsOpen()) {
		return c
	}
	if !c.built {
		c.build()
	}
	if c.panel == nil {
		return c
	}
	// 首次打开(或清空后)拿主色当起点, 让面板一出来就有个可见的当前位置
	c.syncFromValue()
	c.syncInputs()
	c.redrawAll()
	x, y := c.popupPos()
	c.panel.ShowAt(c.Handle, x, y)
	if c.panel.IsOpen() && c.onOpen != nil {
		c.onOpen(true)
	}
	return c
}

// Close 关闭弹层。
func (c *ColorPicker) Close() *ColorPicker {
	if c != nil && c.panel != nil {
		c.panel.Hide()
	}
	return c
}

// Toggle 开关弹层。
func (c *ColorPicker) Toggle() *ColorPicker {
	if c.IsOpen() {
		return c.Close()
	}
	return c.Open()
}

// IsOpen 返回弹层是否打开。
func (c *ColorPicker) IsOpen() bool { return c != nil && c.panel != nil && c.panel.IsOpen() }

// normalizeHex 把用户给的颜色规整成小写 "#rrggbb" 或 "#rrggbbaa"; 不认识返回空串.
// 接受 3 / 4 / 6 / 8 位 hex(3/4 位按 CSS 规则逐位展开, 4 位是带 alpha 的缩写).
func normalizeHex(s string) string {
	s = strings.TrimSpace(s)
	s = strings.TrimPrefix(s, "#")
	switch len(s) {
	case 3, 4:
		var b strings.Builder
		for i := 0; i < len(s); i++ {
			ch := s[i]
			if !isHexDigit(ch) {
				return ""
			}
			b.WriteByte(ch)
			b.WriteByte(ch)
		}
		return "#" + strings.ToLower(b.String())
	case 6, 8:
		for i := 0; i < len(s); i++ {
			if !isHexDigit(s[i]) {
				return ""
			}
		}
		return "#" + strings.ToLower(s)
	default:
		return ""
	}
}

func isHexDigit(ch byte) bool {
	return (ch >= '0' && ch <= '9') || (ch >= 'a' && ch <= 'f') || (ch >= 'A' && ch <= 'F')
}

// colorPickerParse 把 hex 解析成 xui.Color(6 位 alpha 视为 255, 8 位带 alpha).
func colorPickerParse(s string) (xui.Color, bool) {
	v := normalizeHex(s)
	if v == "" {
		return 0, false
	}
	hex := v[1:]
	var r, g, b, a byte = 0, 0, 0, 255
	parse2 := func(sub string) byte {
		n, _ := strconv.ParseUint(sub, 16, 8)
		return byte(n)
	}
	r, g, b = parse2(hex[0:2]), parse2(hex[2:4]), parse2(hex[4:6])
	if len(hex) == 8 {
		a = parse2(hex[6:8])
	}
	return xui.RGBA(r, g, b, a), true
}

// normValue 按当前透明度开关规整值: 关 = 6 位(丢 alpha), 开 = 8 位(恒带 aa).
func (c *ColorPicker) normValue(s string) string {
	col, ok := colorPickerParse(s)
	if !ok {
		return ""
	}
	r, g, b, a := col.RGBA()
	if !c.alphaOn {
		a = 255
	}
	return c.formatHex(r, g, b, a)
}

// formatHex 按当前透明度开关输出 6 位或 8 位小写 hex.
func (c *ColorPicker) formatHex(r, g, b, a byte) string {
	if !c.alphaOn {
		return fmt.Sprintf("#%02x%02x%02x", r, g, b)
	}
	return fmt.Sprintf("#%02x%02x%02x%02x", r, g, b, a)
}

// alphaByte 返回参与格式化 / 绘制的 alpha(未开启透明度恒 255).
func (c *ColorPicker) alphaByte() byte {
	if !c.alphaOn {
		return 255
	}
	return c.alpha
}

// rgbHex 返回当前颜色的不透明 RGB 6 位 hex(空值返回空串), 用于预设色选中环比对.
func (c *ColorPicker) rgbHex() string {
	if c.value == "" {
		return ""
	}
	col, ok := colorPickerParse(c.value)
	if !ok {
		return ""
	}
	r, g, b, _ := col.RGBA()
	return fmt.Sprintf("#%02x%02x%02x", r, g, b)
}

// ===== 清除 =====

// colorPickerButtonSize 返回触发区内嵌钮(清除钮)的边长: 32 高用 24, sm 28 高缩到 20,
// 上下各留 4px(环带 3px + 1px 余量, 同 DatePicker).
func colorPickerButtonSize(h int32) int32 {
	sz := h - 8
	if sz > colorPickerBtnMax {
		sz = colorPickerBtnMax
	}
	if sz < colorPickerBtnMin {
		sz = colorPickerBtnMin
	}
	return sz
}

// colorPickerClearRect 算清除钮在触发区内的矩形(视觉与命中共用): 靠右贴边距 6, 垂直居中,
// 与右侧 chevron 同中心(32 高 24×24 盖住箭头位; sm 28 高缩到 20×20).
func colorPickerClearRect(w, h int32) xc.RECT {
	sz := colorPickerButtonSize(h)
	right := w - colorPickerBtnEdge
	top := (h - sz) / 2
	return xc.RECT{Left: right - sz, Top: top, Right: right, Bottom: top + sz}
}

// clearButtonRect 返回触发区清除钮的矩形.
func (c *ColorPicker) clearButtonRect() xc.RECT {
	return colorPickerClearRect(c.GetWidth(), c.GetHeight())
}

// inClearRect 报告光标当前是否落在清除钮命中区内.
// 不用 BnClick 的坐标(它没有坐标参数), 用物理光标换算成元素逻辑坐标(同 Tabs / Sidebar 口径).
func (c *ColorPicker) inClearRect() bool {
	x, y, ok := colorPickerCursorLocal(c.Handle)
	if !ok {
		return false
	}
	rc := c.clearButtonRect()
	return x >= rc.Left && x < rc.Right && y >= rc.Top && y < rc.Bottom
}

// colorPickerCursorLocal 把物理光标位置换算成元素内逻辑坐标:
// 光标(物理屏幕) − 元素窗口客户区在屏幕上的原点(物理) − 元素物理矩形, 再除以 DPI.
func colorPickerCursorLocal(hEle int) (int32, int32, bool) {
	hwnd := xc.XWidget_GetHWND(hEle)
	if hwnd == 0 {
		return 0, 0, false
	}
	var cursor wapi.POINT
	if !wapi.GetCursorPos(&cursor) {
		return 0, 0, false
	}
	var origin wapi.POINT
	if !wapi.ClientToScreen(hwnd, &origin) {
		return 0, 0, false
	}
	var rc xc.RECT
	xc.XEle_GetWndClientRectDPI(hEle, &rc)
	scale := 1.0
	if hw := xui.HostWindowOf(hEle); hw != 0 {
		if dpi := xc.XWnd_GetDPI(hw); dpi > 0 {
			scale = float64(dpi) / 96
		}
	}
	x := float64(cursor.X-origin.X-rc.Left) / scale
	y := float64(cursor.Y-origin.Y-rc.Top) / scale
	return int32(x), int32(y), true
}

// clearByUser 是用户点触发区清除钮的动作: 清空但不展开弹层, 焦点留在触发区,
// 依次回调 OnChange("") 与 OnClear.
func (c *ColorPicker) clearByUser() {
	if c == nil || c.value == "" {
		return
	}
	c.value = ""
	c.lastSynced = ""
	c.alpha = 255
	c.hoverClear = false
	c.dragChanged = false
	c.syncFromValue()
	c.syncInputs()
	if c.panel != nil && c.panel.IsOpen() {
		c.panel.Hide()
	}
	xui.NotePointerPress()
	if c.Button != nil {
		c.SetFocus()
		c.Redraw(false)
	}
	c.emitChange()
	if c.onClear != nil {
		c.onClear()
	}
}

// paintClearButton 画清除钮: 幽灵图标钮, 悬停底色同 DatePicker / TimePicker 清除钮.
func (c *ColorPicker) paintClearButton(p *xui.Painter, t *xui.Theme, hEle int, rc xc.RECT) {
	hv := xui.HoverItem(hEle, colorPickerHoverClear, c.hoverClear)
	if hv > 0 {
		hover := t.Muted
		if t.IsDark() {
			hover = t.Muted.ScaleAlpha(0.5) // dark:hover:bg-muted/50(ghost 按钮)
		}
		p.FillRound(&rc, hover.ScaleAlpha(hv), colorPickerBtnRadius)
	}
	col := xui.Fade(t.MutedForeground, t.Foreground, hv)
	const gs = int32(14)
	ir := xc.RECT{
		Left:   rc.Left + (rc.Right-rc.Left-gs)/2,
		Top:    rc.Top + (rc.Bottom-rc.Top-gs)/2,
		Right:  rc.Left + (rc.Right-rc.Left+gs)/2,
		Bottom: rc.Top + (rc.Bottom-rc.Top+gs)/2,
	}
	p.Icon(icons.IconX, &ir, col, 2)
}

// syncFromValue 由 value 反推 HSV; 空值时用主题主色作为面板起点(不改 value)。
//
// 只在 value 真的变过时才反推: hex 只有 8 位精度, 反复反推会把拖动时得到的 h/s/v
// 磨成"四舍五入后的值" —— 拖到纯黑(亮度 0)时色相信息还会整个丢掉, 再打开面板色相条
// 会跳回红色。setHSV 自己会维护 lastSynced, 所以这里命中就直接返回。
func (c *ColorPicker) syncFromValue() {
	if c.value != "" && c.value == c.lastSynced {
		return
	}
	col := xui.Current().Primary
	if c.value != "" {
		if pc, ok := colorPickerParse(c.value); ok {
			col = pc
		}
	}
	c.h, c.s, c.v = colorToHSV(col)
	if c.alphaOn && c.value != "" {
		_, _, _, a := col.RGBA()
		c.alpha = a
	} else {
		c.alpha = 255
	}
	c.lastSynced = c.value
}

// ===== 弹层 =====

// popupWidth 返回弹层卡片宽: 固定 296(比触发区默认 232 宽, 容下滑块 + 预览块与
// "格式 + 三输入框 + 透明度输入"一行; 对齐 antd 面板与触发区各自定宽的做法).
func (c *ColorPicker) popupWidth() int32 {
	return colorPickerPopupW
}

// previewSize 返回滑块行右侧预览块边长: 只有色相条时用 28(44 在单条滑块旁太抢眼),
// 开启透明度后两条轨道并排用 44.
func (c *ColorPicker) previewSize() int32 {
	if c.alphaOn {
		return colorPickerPreviewS
	}
	return colorPickerPreviewSingle
}

// sliderRowHeight 返回色相条 / 透明度条 + 右侧预览块这一行的高度。
func (c *ColorPicker) sliderRowHeight() int32 {
	colH := colorPickerHueBox
	if c.alphaOn {
		colH += colorPickerGap + colorPickerHueBox // 两条窄轨道竖排
	}
	if s := c.previewSize(); colH < s {
		colH = s
	}
	return colH
}

// popupSize 弹层卡片尺寸(含内边距, 不含阴影带)。
func (c *ColorPicker) popupSize() (int32, int32) {
	h := colorPickerPad*2 + colorPickerSVH + colorPickerGap + c.sliderRowHeight()
	h += colorPickerGap + c.presetHeight() + colorPickerGap + colorPickerHexH
	return c.popupWidth(), h
}

// presetBlockHeight 是预设色区块的高度(含选中环需要的上下留白)。
func presetBlockHeight(rows int32) int32 {
	if rows <= 0 {
		return 0
	}
	return rows*colorPickerPresetD + (rows-1)*colorPickerPresetG + colorPickerPresetPad*2
}

// colorPickerGroupRows 返回一组预设色占几行(每行 5 个).
func colorPickerGroupRows(g ColorPickerPresetGroup) int32 {
	if len(g.Colors) == 0 {
		return 0
	}
	return int32((len(g.Colors) + int(colorPickerPresetN) - 1) / int(colorPickerPresetN))
}

// presetHeight 返回预设色区块高度(扁平列表或分组折叠后的总高).
func (c *ColorPicker) presetHeight() int32 {
	if len(c.groups) > 0 {
		var total int32
		for i, g := range c.groups {
			total += colorPickerGroupHdrH
			if i < len(c.groupOpen) && c.groupOpen[i] {
				total += presetBlockHeight(colorPickerGroupRows(g))
			}
			if i < len(c.groups)-1 {
				total += colorPickerGroupGap
			}
		}
		return total
	}
	rows := int32((len(c.presets) + int(colorPickerPresetN) - 1) / int(colorPickerPresetN))
	return presetBlockHeight(rows)
}

// popupPos 弹层左上角的屏幕逻辑坐标: 按 Side / Align / SideOffset 定位, 放不下自动翻转并夹进工作区。
func (c *ColorPicker) popupPos() (int32, int32) {
	cw, ch := c.popupSize()
	side := c.side
	align := c.align
	if !c.alignSet {
		align = PopoverAlignStart // 零值是 Center, 本组件默认口径是起始边对齐
	}
	gap := c.sideOffset
	if !c.sideOffsetSet && gap == 0 {
		gap = 6
	}
	return popupPosition(c.Handle, cw, ch, side, align, gap)
}

// build 构建弹层(内容固定, 仅 Destroy 会清空重建; 折叠分组 / 切格式在弹层内就地重排)。
func (c *ColorPicker) build() {
	c.built = true
	if c.formatMenu != nil {
		c.formatMenu.Destroy()
	}
	if c.panel != nil {
		c.panel.Destroy()
	}
	c.formatMenu, c.formatMenuEle = nil, nil
	c.panel, c.svEle, c.hueEle, c.alphaEle, c.previewEle, c.presetEle, c.inputRow, c.formatBtn = nil, nil, nil, nil, nil, nil, nil, nil
	c.fmtInputs, c.hexInput, c.alphaIn = nil, nil, nil
	c.formatMenuOpen = false

	cw, ch := c.popupSize()
	// layoutBody=true: 走布局容器, 内容区四边内边距由它给(见 8.129, 不能用子项外边距)
	panel := newPopoverPanelEx(cw, ch, c.Handle, true, true)
	if panel == nil {
		return
	}
	c.panel = panel
	panel.OnEsc = func() { c.SetFocus() }
	panel.OnKeyDown = func(wParam uintptr) bool {
		if c.formatMenuOpen && wParam == xcc.VK_Esc {
			c.hideFormatMenu()
			return true
		}
		// 面板内自绘元素开了 EnableSwitchFocus(Tab 才进得来)后, 框架会把方向键先当"切换焦点"
		// 吃掉, 元素级 KeyDown 拦不住(见 DESIGN 第八节 152);
		// 所以在窗口级按当前焦点元素分派, 处理过置 pbHandled。
		return c.handlePanelKey(wParam)
	}
	panel.OnHide = func() {
		c.hideFormatMenu()
		c.dragSV, c.dragHue, c.dragAlpha = false, false, false
		c.dragChanged = false
		c.hoverClear = false
		c.hoverFormat = false
		c.hoverGroup = -1
		if c.Button != nil {
			c.Redraw(false)
		}
		if c.onOpen != nil {
			c.onOpen(false)
		}
	}
	// 点面板内除格式钮以外的任何位置都先收起格式下拉(下拉是非激活小窗, 不会自己失焦关闭)。
	if panel.win != nil {
		panel.win.AddEvent_WindProc(func(hWindow int, message uint32, wParam, lParam uintptr, pbHandled *bool) int {
			const wm_LButtonDown = 0x0201
			if message == wm_LButtonDown && c.formatMenuOpen && !c.inFormatBtnWindowRect(lParam) {
				c.hideFormatMenu()
			}
			return 0
		})
	}
	content := panel.LayoutContent(colorPickerPad, colorPickerGap)
	if content == nil {
		return
	}

	// SV 方块
	sv := widget.NewElement(0, 0, 0, colorPickerSVH, content.Handle)
	if sv == nil {
		return
	}
	sv.EnableBkTransparent(true)
	sv.EnableDrawBorder(false)
	sv.EnableFocus(true)
	sv.EnableSwitchFocus(true)
	sv.EnableDrawFocus(false)
	xui.ItemFill(sv)
	xui.ItemHeight(sv, colorPickerSVH)
	sv.AddEvent_Paint(c.onPaintSV)
	sv.AddEvent_LButtonDown(c.onSVDown)
	sv.AddEvent_MouseMove(c.onSVMove)
	sv.AddEvent_LButtonUp(c.onSVUp)
	sv.AddEvent_SetFocus(func(hEle int, pbHandled *bool) int { sv.Redraw(false); return 0 })
	sv.AddEvent_KillFocus(func(hEle int, pbHandled *bool) int { sv.Redraw(false); return 0 })
	sv.AddEvent_MouseLeave(func(hEle int, hEleStay int, pbHandled *bool) int {
		if !c.dragSV {
			sv.Redraw(true)
		}
		return 0
	})
	xui.AttachWindow(sv.Handle, true)
	c.svEle = sv

	// 滑块行: 左侧竖列 = 色相条 + 透明度行(开启时), 右侧 = 当前颜色预览块
	// (面板里直接看得到当前所选颜色, 不用低头看触发区)
	colH := colorPickerHueBox
	if c.alphaOn {
		colH += colorPickerGap + colorPickerHueBox
	}
	srow := widget.NewLayoutEle(0, 0, 0, c.sliderRowHeight(), content.Handle)
	if srow == nil {
		return
	}
	srow.EnableHorizon(true)
	srow.EnableLayout(true)
	srow.EnableAutoWrap(false)
	srow.EnableBkTransparent(true)
	srow.EnableDrawBorder(false)
	srow.SetAlignV(xcc.Layout_Align_Center)
	srow.SetSpace(colorPickerPreviewG)
	xui.ItemFill(srow)
	xui.ItemHeight(srow, c.sliderRowHeight())

	col := widget.NewLayoutEle(0, 0, 0, colH, srow.Handle)
	if col == nil {
		return
	}
	col.EnableHorizon(false)
	col.EnableLayout(true)
	col.EnableAutoWrap(false)
	col.EnableBkTransparent(true)
	col.EnableDrawBorder(false)
	col.SetSpace(colorPickerGap)
	xui.ItemWeight(col, 1)
	xui.ItemHeight(col, colH)

	// 色相条: 元素比条本身高, 圆形滑块才不会被上下裁掉
	hue := widget.NewElement(0, 0, 0, colorPickerHueBox, col.Handle)
	if hue == nil {
		return
	}
	hue.EnableBkTransparent(true)
	hue.EnableDrawBorder(false)
	hue.EnableFocus(true)
	hue.EnableSwitchFocus(true)
	hue.EnableDrawFocus(false)
	xui.ItemFill(hue)
	xui.ItemHeight(hue, colorPickerHueBox)
	hue.AddEvent_Paint(c.onPaintHue)
	hue.AddEvent_LButtonDown(c.onHueDown)
	hue.AddEvent_MouseMove(c.onHueMove)
	hue.AddEvent_LButtonUp(c.onHueUp)
	hue.AddEvent_SetFocus(func(hEle int, pbHandled *bool) int { hue.Redraw(false); return 0 })
	hue.AddEvent_KillFocus(func(hEle int, pbHandled *bool) int { hue.Redraw(false); return 0 })
	xui.AttachWindow(hue.Handle, true)
	c.hueEle = hue

	// 透明度条(开启 WithColorPickerAlpha 时): 与色相条同宽同高, 竖排在滑块列里
	if c.alphaOn {
		al := widget.NewElement(0, 0, 0, colorPickerHueBox, col.Handle)
		if al == nil {
			return
		}
		al.EnableBkTransparent(true)
		al.EnableDrawBorder(false)
		al.EnableFocus(true)
		al.EnableSwitchFocus(true)
		al.EnableDrawFocus(false)
		xui.ItemFill(al)
		xui.ItemHeight(al, colorPickerHueBox)
		al.AddEvent_Paint(c.onPaintAlpha)
		al.AddEvent_LButtonDown(c.onAlphaDown)
		al.AddEvent_MouseMove(c.onAlphaMove)
		al.AddEvent_LButtonUp(c.onAlphaUp)
		al.AddEvent_SetFocus(func(hEle int, pbHandled *bool) int { al.Redraw(false); return 0 })
		al.AddEvent_KillFocus(func(hEle int, pbHandled *bool) int { al.Redraw(false); return 0 })
		xui.AttachWindow(al.Handle, true)
		c.alphaEle = al
	}

	// 当前颜色预览块: 纯展示(不参与焦点 / 点击)
	pvS := c.previewSize()
	pv := widget.NewElement(0, 0, 0, pvS, srow.Handle)
	if pv == nil {
		return
	}
	pv.EnableBkTransparent(true)
	pv.EnableDrawBorder(false)
	pv.EnableFocus(false)
	pv.EnableDrawFocus(false)
	pv.EnableSwitchFocus(false)
	pv.EnableMouseThrough(true)
	xui.ItemWidth(pv, pvS)
	xui.ItemHeight(pv, pvS)
	pv.AddEvent_Paint(c.onPaintPreview)
	c.previewEle = pv

	// 预设色(扁平圆点 或 分组折叠)
	presetH := c.presetHeight()
	if presetH > 0 {
		ps := widget.NewElement(0, 0, 0, presetH, content.Handle)
		if ps == nil {
			return
		}
		ps.EnableBkTransparent(true)
		ps.EnableDrawBorder(false)
		ps.EnableFocus(true)
		ps.EnableSwitchFocus(true)
		ps.EnableDrawFocus(false)
		xui.ItemFill(ps)
		xui.ItemHeight(ps, presetH)
		ps.AddEvent_Paint(c.onPaintPresets)
		ps.AddEvent_LButtonUp(c.onPresetUp)
		ps.AddEvent_MouseMove(c.onPresetMove)
		ps.AddEvent_MouseLeave(func(hEle, hEleStay int, pbHandled *bool) int {
			if c.hoverGroup != -1 {
				c.hoverGroup = -1
				ps.Redraw(false)
			}
			return 0
		})
		ps.AddEvent_SetFocus(func(hEle int, pbHandled *bool) int {
			c.syncPresetFocus()
			ps.Redraw(false)
			return 0
		})
		ps.AddEvent_KillFocus(func(hEle int, pbHandled *bool) int {
			ps.Redraw(false)
			return 0
		})
		xui.AttachWindow(ps.Handle, true)
		c.presetEle = ps
	}

	// 输入行: 格式下拉钮(未锁定时) + 当前格式的输入框
	row := widget.NewLayoutEle(0, 0, 0, colorPickerHexH, content.Handle)
	if row == nil {
		return
	}
	row.EnableHorizon(true)
	row.EnableLayout(true)
	row.EnableAutoWrap(false)
	row.EnableBkTransparent(true)
	row.EnableDrawBorder(false)
	row.SetAlignV(xcc.Layout_Align_Center)
	row.SetSpace(4)
	xui.ItemFill(row)
	xui.ItemHeight(row, colorPickerHexH)
	c.inputRow = row

	if !c.formatLocked {
		fb := widget.NewElement(0, 0, colorPickerFmtBtnW, colorPickerHexH, row.Handle)
		if fb == nil {
			return
		}
		fb.EnableBkTransparent(true)
		fb.EnableDrawBorder(false)
		fb.EnableFocus(false)
		fb.EnableDrawFocus(false)
		fb.EnableSwitchFocus(false)
		xui.ItemWidth(fb, colorPickerFmtBtnW)
		xui.ItemHeight(fb, colorPickerHexH)
		fb.AddEvent_Paint(c.onPaintFormatBtn)
		fb.AddEvent_LButtonUp(func(hEle int, nFlags int, pPt *xc.POINT, pbHandled *bool) int {
			*pbHandled = true
			xui.NotePointerPress()
			c.toggleFormatMenu()
			return 0
		})
		fb.AddEvent_MouseMove(func(hEle int, nFlags int, pPt *xc.POINT, pbHandled *bool) int {
			if !c.hoverFormat {
				c.hoverFormat = true
				fb.Redraw(false)
			}
			return 0
		})
		fb.AddEvent_MouseLeave(func(hEle, hEleStay int, pbHandled *bool) int {
			if c.hoverFormat {
				c.hoverFormat = false
				fb.Redraw(false)
			}
			return 0
		})
		c.formatBtn = fb
	}
	c.rebuildInputs()
}

// rebuildInputs 按当前格式重建输入行里的输入框(hex 1 个 / RGB·HSB 3 个)与透明度百分比输入。
func (c *ColorPicker) rebuildInputs() {
	if c.inputRow == nil {
		return
	}
	for _, in := range c.fmtInputs {
		if in != nil {
			in.Destroy()
		}
	}
	if c.alphaIn != nil {
		c.alphaIn.Destroy()
		c.alphaIn = nil
	}
	c.fmtInputs = nil
	c.hexInput = nil
	mk := func(ph string, opts ...InputOption) *Input {
		in := NewInput(0, 0, 0, colorPickerHexH, c.inputRow.Handle, opts...)
		if in == nil {
			return nil
		}
		xui.ItemWeight(in, 1)
		xui.ItemHeight(in, colorPickerHexH)
		c.fmtInputs = append(c.fmtInputs, in)
		return in
	}
	switch c.format {
	case ColorFormatRGB:
		for _, ph := range []string{"R", "G", "B"} {
			idx := len(c.fmtInputs)
			in := mk(ph, WithPlaceholder(ph), withInputPadX(5))
			if in != nil {
				in.OnChange(func(text string) {
					if !c.syncing {
						c.onComponentInput(idx, text)
					}
				})
			}
		}
	case ColorFormatHSB:
		for _, ph := range []string{"H", "S", "B"} {
			idx := len(c.fmtInputs)
			in := mk(ph, WithPlaceholder(ph), withInputPadX(5))
			if in != nil {
				in.OnChange(func(text string) {
					if !c.syncing {
						c.onComponentInput(idx, text)
					}
				})
			}
		}
	default:
		in := mk("rrggbb", WithPlaceholder("rrggbb"), WithPrefixText("#"))
		if in != nil {
			in.OnChange(func(text string) {
				if !c.syncing {
					c.onHexInput(text)
				}
			})
			c.hexInput = in
		}
	}
	// 透明度百分比输入放输入行末尾(对齐 antd 的 HEX / RGB·HSB 输入 + 100% 同行)
	if c.alphaOn {
		ai := NewInput(0, 0, 0, colorPickerHexH, c.inputRow.Handle, WithSuffixText("%"), WithPlaceholder("100"))
		if ai != nil {
			xui.ItemWidth(ai, colorPickerAlphaIW)
			xui.ItemHeight(ai, colorPickerHexH)
			ai.OnChange(func(text string) {
				if !c.syncing {
					c.onAlphaInput(text)
				}
			})
			c.alphaIn = ai
		}
	}
	c.syncInputs()
}

// syncInputs 把当前颜色回写给输入区(hex / rgb / hsb 与透明度百分比), 带 syncing 保护.
func (c *ColorPicker) syncInputs() {
	c.syncing = true
	defer func() { c.syncing = false }()
	setIfChanged := func(in *Input, s string) {
		if in != nil && in.Value() != s {
			in.SetValue(s)
		}
	}
	has := c.value != ""
	var r, g, b byte
	if has {
		if col, ok := colorPickerParse(c.value); ok {
			r, g, b, _ = col.RGBA()
		} else {
			has = false
		}
	}
	switch c.format {
	case ColorFormatRGB:
		vals := [3]string{"", "", ""}
		if has {
			vals = [3]string{strconv.Itoa(int(r)), strconv.Itoa(int(g)), strconv.Itoa(int(b))}
		}
		for i, in := range c.fmtInputs {
			if i < 3 {
				setIfChanged(in, vals[i])
			}
		}
	case ColorFormatHSB:
		vals := [3]string{"", "", ""}
		if has {
			vals = [3]string{
				strconv.Itoa(int(math.Round(c.h)) % 360),
				strconv.Itoa(int(math.Round(c.s * 100))),
				strconv.Itoa(int(math.Round(c.v * 100))),
			}
		}
		for i, in := range c.fmtInputs {
			if i < 3 {
				setIfChanged(in, vals[i])
			}
		}
	default:
		val := ""
		if has {
			val = fmt.Sprintf("%02x%02x%02x", r, g, b)
		}
		setIfChanged(c.hexInput, val)
	}
	if c.alphaIn != nil {
		setIfChanged(c.alphaIn, strconv.Itoa(int(math.Round(float64(c.alpha)*100/255))))
	}
}

// onHexInput 输入区 Hex 变化: 只改 RGB, 保留当前透明度.
func (c *ColorPicker) onHexInput(text string) {
	col, ok := colorPickerParse(text)
	if !ok {
		return
	}
	r, g, b, _ := col.RGBA()
	c.applyRGB(r, g, b)
}

// onComponentInput 处理 RGB / HSB 的单个数值框: 三个框都合法才应用.
func (c *ColorPicker) onComponentInput(idx int, text string) {
	n, err := strconv.Atoi(strings.TrimSpace(text))
	if err != nil || idx < 0 || idx >= 3 || len(c.fmtInputs) < 3 {
		return
	}
	vals := [3]int{}
	for i := 0; i < 3; i++ {
		if i == idx {
			vals[i] = n
			continue
		}
		v, err := strconv.Atoi(strings.TrimSpace(c.fmtInputs[i].Value()))
		if err != nil {
			return
		}
		vals[i] = v
	}
	if c.format == ColorFormatRGB {
		for _, v := range vals {
			if v < 0 || v > 255 {
				return
			}
		}
		c.applyRGB(byte(vals[0]), byte(vals[1]), byte(vals[2]))
		return
	}
	// HSB: H 0~359, S / B 0~100
	if vals[0] < 0 || vals[0] > 359 || vals[1] < 0 || vals[1] > 100 || vals[2] < 0 || vals[2] > 100 {
		return
	}
	c.setHSV(float64(vals[0]), float64(vals[1])/100, float64(vals[2])/100, true)
	c.endDrag()
}

// applyRGB 应用新的 RGB(保留当前透明度)并回调变化 / 完成事件.
func (c *ColorPicker) applyRGB(r, g, b byte) {
	nv := c.formatHex(r, g, b, c.alphaByte())
	if nv == c.value {
		return
	}
	c.value = nv
	c.syncFromValue()
	c.syncInputs()
	c.redrawAll()
	c.emitChange()
	c.emitComplete()
}

// onAlphaInput 透明度百分比输入(0~100).
func (c *ColorPicker) onAlphaInput(text string) {
	if !c.alphaOn {
		return
	}
	n, err := strconv.Atoi(strings.TrimSpace(text))
	if err != nil {
		return
	}
	if n < 0 {
		n = 0
	}
	if n > 100 {
		n = 100
	}
	a := byte(math.Round(float64(n) * 255 / 100))
	if a != c.alpha {
		c.setAlpha(a, true)
		c.endDrag()
		return
	}
	c.syncInputs() // 夹取 / 前导零等规整回显
}

// applyFormat 切换输入区格式(notify=true 时触发 OnFormatChange).
func (c *ColorPicker) applyFormat(f ColorFormat, notify bool) {
	if f != ColorFormatRGB && f != ColorFormatHSB {
		f = ColorFormatHex
	}
	if f == c.format {
		return
	}
	c.format = f
	if c.inputRow != nil {
		c.rebuildInputs()
		if c.panel != nil && c.panel.bodyLayout != nil {
			c.panel.bodyLayout.AdjustLayout()
		}
		if c.inputRow != nil {
			c.inputRow.AdjustLayout()
		}
		c.redrawAll()
	}
	if notify && c.onFormat != nil {
		c.onFormat(f)
	}
}

// inFormatBtnWindowRect 报告 WM_LBUTTONDOWN 的窗口客户区坐标(物理像素)是否落在格式下拉钮上.
func (c *ColorPicker) inFormatBtnWindowRect(lParam uintptr) bool {
	if c.formatBtn == nil || !xc.XC_IsHXCGUI(c.formatBtn.Handle, xcc.XC_ELE) {
		return false
	}
	var rc xc.RECT
	xc.XEle_GetWndClientRectDPI(c.formatBtn.Handle, &rc)
	x := int32(int16(lParam & 0xFFFF))
	y := int32(int16((lParam >> 16) & 0xFFFF))
	return x >= rc.Left && x < rc.Right && y >= rc.Top && y < rc.Bottom
}

// toggleFormatMenu 开关格式下拉(点格式钮时调用).
func (c *ColorPicker) toggleFormatMenu() {
	if c.formatMenuOpen {
		c.hideFormatMenu()
		return
	}
	c.showFormatMenu()
}

// showFormatMenu 弹出格式下拉(非激活小窗, 不抢面板焦点).
func (c *ColorPicker) showFormatMenu() {
	if c.formatBtn == nil || !xc.XC_IsHXCGUI(c.formatBtn.Handle, xcc.XC_ELE) {
		return
	}
	mh := int32(3)*colorPickerMenuIH + colorPickerMenuPad*2
	if c.formatMenu == nil || !c.formatMenu.alive() {
		p := newPopoverPanelEx(colorPickerMenuW, mh, c.formatBtn.Handle, false, false)
		if p == nil {
			return
		}
		ele := widget.NewElement(0, 0, colorPickerMenuW, mh, p.body.Handle)
		if ele == nil {
			p.Destroy()
			return
		}
		ele.EnableBkTransparent(true)
		ele.EnableDrawBorder(false)
		ele.EnableFocus(false)
		ele.EnableDrawFocus(false)
		ele.EnableSwitchFocus(false)
		ele.AddEvent_Paint(c.onPaintFormatMenu)
		ele.AddEvent_MouseMove(func(hEle int, nFlags int, pPt *xc.POINT, pbHandled *bool) int {
			idx := colorPickerMenuItemAt(pPt.X, pPt.Y)
			if idx != c.menuHover {
				c.menuHover = idx
				ele.Redraw(false)
			}
			return 0
		})
		ele.AddEvent_MouseLeave(func(hEle, hEleStay int, pbHandled *bool) int {
			if c.menuHover != -1 {
				c.menuHover = -1
				ele.Redraw(false)
			}
			return 0
		})
		ele.AddEvent_LButtonUp(func(hEle int, nFlags int, pPt *xc.POINT, pbHandled *bool) int {
			idx := colorPickerMenuItemAt(pPt.X, pPt.Y)
			if idx < 0 {
				return 0
			}
			*pbHandled = true
			xui.NotePointerPress()
			c.hideFormatMenu()
			c.applyFormat(ColorFormat(idx), true)
			return 0
		})
		p.OnHide = func() {
			c.formatMenuOpen = false
			c.menuHover = -1
		}
		c.formatMenu = p
		c.formatMenuEle = ele
	}
	c.formatMenuOpen = true
	c.menuHover = -1
	x, y := popupPosition(c.formatBtn.Handle, colorPickerMenuW, mh, PopoverSideBottom, PopoverAlignStart, 4)
	c.formatMenu.ShowAt(c.formatBtn.Handle, x, y)
	if c.formatMenuEle != nil {
		c.formatMenuEle.Redraw(false)
	}
}

// hideFormatMenu 收起格式下拉.
func (c *ColorPicker) hideFormatMenu() {
	if c.formatMenu != nil {
		c.formatMenu.Hide()
	}
	c.formatMenuOpen = false
	c.menuHover = -1
}

// colorPickerMenuItemAt 格式下拉条目命中(高 28, 上下内边距 4).
func colorPickerMenuItemAt(x, y int32) int {
	if y < colorPickerMenuPad {
		return -1
	}
	idx := int((y - colorPickerMenuPad) / colorPickerMenuIH)
	if idx < 0 || idx >= 3 || y >= colorPickerMenuPad+int32(3)*colorPickerMenuIH {
		return -1
	}
	return idx
}

// onPaintFormatMenu 画格式下拉条目(悬停底色 + 当前项对勾).
func (c *ColorPicker) onPaintFormatMenu(hEle int, hDraw int, pbHandled *bool) int {
	p := xui.BeginPaint(hEle, hDraw)
	if p == nil {
		return 0
	}
	*pbHandled = true
	t := xui.Current()
	if f := xui.FontHandle(t.FontDefault); f != 0 {
		p.Draw.SetFont(f)
	}
	for i := 0; i < 3; i++ {
		rc := xc.RECT{
			Left:   p.Rc.Left + colorPickerMenuPad,
			Top:    p.Rc.Top + colorPickerMenuPad + int32(i)*colorPickerMenuIH,
			Right:  p.Rc.Right - colorPickerMenuPad,
			Bottom: p.Rc.Top + colorPickerMenuPad + int32(i+1)*colorPickerMenuIH,
		}
		if i == c.menuHover {
			p.FillRound(&rc, t.Accent, 4)
		}
		label := ColorFormat(i).String()
		dy := textVDy(label)
		trc := xc.RECTF{
			Left:   float32(rc.Left + 8),
			Top:    float32(rc.Top) - dy,
			Right:  float32(rc.Right - 20),
			Bottom: float32(rc.Bottom) - dy,
		}
		p.TextF(label, &trc, t.Foreground, xcc.TextAlignFlag_Left|xcc.TextAlignFlag_Vcenter|xcc.TextFormatFlag_NoWrap)
		if ColorFormat(i) == c.format {
			ir := xc.RECT{
				Left:   rc.Right - 18,
				Top:    rc.Top + (rc.Bottom-rc.Top-12)/2,
				Right:  rc.Right - 6,
				Bottom: rc.Top + (rc.Bottom-rc.Top+12)/2,
			}
			p.Icon(icons.IconCheck, &ir, t.Foreground, 2)
		}
	}
	return 0
}

// onPaintFormatBtn 画格式下拉钮(无边框文字样式, 对齐 antd 的 "HEX ⌄": 悬停 / 展开时
// 才铺一层 Muted 圆角底, 不与输入框抢边框).
func (c *ColorPicker) onPaintFormatBtn(hEle int, hDraw int, pbHandled *bool) int {
	p := xui.BeginPaint(hEle, hDraw)
	if p == nil {
		return 0
	}
	*pbHandled = true
	t := xui.Current()
	if c.hoverFormat || c.formatMenuOpen {
		p.FillRound(&p.Rc, t.Muted, t.RadiusMd())
	}
	label := c.format.String()
	if f := xui.FontHandle(t.FontDefault); f != 0 {
		p.Draw.SetFont(f)
	}
	dy := textVDy(label)
	trc := xc.RECTF{
		Left:   float32(p.Rc.Left + 6),
		Top:    float32(p.Rc.Top) - dy,
		Right:  float32(p.Rc.Right - 18),
		Bottom: float32(p.Rc.Bottom) - dy,
	}
	p.TextF(label, &trc, t.MutedForeground, xcc.TextAlignFlag_Left|xcc.TextAlignFlag_Vcenter|xcc.TextFormatFlag_NoWrap)
	icon := xc.RECT{
		Left:   p.Rc.Right - 16,
		Top:    p.Rc.Top + (p.H()-12)/2,
		Right:  p.Rc.Right - 4,
		Bottom: p.Rc.Top + (p.H()+12)/2,
	}
	p.Icon(icons.IconChevronDown, &icon, t.MutedForeground, 2)
	return 0
}

// redrawAll 重绘触发区与面板里的自绘区 / 输入框(面板窗口是独立的, 要单独重绘)。
func (c *ColorPicker) redrawAll() {
	if c.Button != nil {
		c.Redraw(false)
	}
	if !c.panelAlive() {
		return
	}
	if c.svEle != nil {
		c.svEle.Redraw(false)
	}
	if c.hueEle != nil {
		c.hueEle.Redraw(false)
	}
	if c.alphaEle != nil {
		c.alphaEle.Redraw(false)
	}
	if c.previewEle != nil {
		c.previewEle.Redraw(false)
	}
	if c.presetEle != nil {
		c.presetEle.Redraw(false)
	}
	if c.formatBtn != nil {
		c.formatBtn.Redraw(false)
	}
	for _, in := range c.fmtInputs {
		if in != nil {
			in.Redraw(false)
		}
	}
	if c.alphaIn != nil {
		c.alphaIn.Redraw(false)
	}
}

func (c *ColorPicker) panelAlive() bool {
	return c.panel != nil && c.panel.IsOpen()
}

// emitChange 触发颜色变化回调。
func (c *ColorPicker) emitChange() {
	if c.onChange != nil {
		c.onChange(c.value)
	}
}

// emitComplete 触发颜色变更完成回调。
func (c *ColorPicker) emitComplete() {
	if c.onComplete != nil {
		c.onComplete(c.value)
	}
}

// endDrag 在拖动松手时收尾: 本次拖动改过色才回调一次 OnChangeComplete。
func (c *ColorPicker) endDrag() {
	if c.dragChanged {
		c.dragChanged = false
		c.emitComplete()
	}
}

// setHSV 应用新的 HSV(夹取到合法区间), 更新 value/输入框并回调。
func (c *ColorPicker) setHSV(h, s, v float64, fire bool) {
	h = math.Mod(h, 360)
	if h < 0 {
		h += 360
	}
	c.h, c.s, c.v = h, clamp01(s), clamp01(v)
	r, g, b, _ := hsvToColor(c.h, c.s, c.v).RGBA()
	nv := c.formatHex(r, g, b, c.alphaByte())
	changed := nv != c.value
	c.value = nv
	c.lastSynced = c.value
	c.syncInputs()
	c.redrawAll()
	if fire {
		if changed {
			c.dragChanged = true
		}
		c.emitChange()
	}
}

// setAlpha 应用新的透明度(仅开启 WithColorPickerAlpha 时生效), 更新 value/输入框并回调。
func (c *ColorPicker) setAlpha(a byte, fire bool) {
	if !c.alphaOn {
		return
	}
	c.alpha = a
	r, g, b, _ := hsvToColor(c.h, c.s, c.v).RGBA()
	nv := c.formatHex(r, g, b, a)
	changed := nv != c.value
	c.value = nv
	c.lastSynced = c.value
	c.syncInputs()
	c.redrawAll()
	if fire {
		if changed {
			c.dragChanged = true
		}
		c.emitChange()
	}
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

// ===== 拖动 =====

func (c *ColorPicker) onSVDown(hEle int, nFlags int, pPt *xc.POINT, pbHandled *bool) int {
	if c.svEle == nil {
		return 0
	}
	*pbHandled = true
	xui.NotePointerPress()
	xui.FocusElement(hEle) // 点一下就能直接用方向键微调(焦点环仍只键盘来源才画)
	c.dragSV = true
	xc.XEle_SetCapture(hEle, true) // 拖出方块也能继续调(同 Slider)
	c.applySVPoint(pPt)
	return 0
}

// onSVKeyDown SV 方块键盘: 方向键按 1% 调饱和度 / 亮度(↑ 变亮, ↓ 变暗).
// handlePanelKey 面板窗口级键盘分派: 按当前焦点元素把方向键 / Home / End / Enter 交给
// 对应自绘元素处理, 返回 true 表示已处理(置 pbHandled 挡住框架的方向键切焦点)。
func (c *ColorPicker) handlePanelKey(wParam uintptr) bool {
	if c.panel == nil || c.panel.win == nil {
		return false
	}
	hFocus := xc.XWnd_GetFocusEle(c.panel.win.Handle)
	var handled bool
	switch {
	case c.svEle != nil && hFocus == c.svEle.Handle:
		c.onSVKeyDown(hFocus, wParam, 0, &handled)
	case c.hueEle != nil && hFocus == c.hueEle.Handle:
		c.onHueKeyDown(hFocus, wParam, 0, &handled)
	case c.alphaEle != nil && hFocus == c.alphaEle.Handle:
		c.onAlphaKeyDown(hFocus, wParam, 0, &handled)
	case c.presetEle != nil && hFocus == c.presetEle.Handle:
		c.onPresetKeyDown(hFocus, wParam, 0, &handled)
	}
	return handled
}

func (c *ColorPicker) onSVKeyDown(hEle int, wParam, lParam uintptr, pbHandled *bool) int {
	const (
		vkLeft  = 0x25
		vkUp    = 0x26
		vkRight = 0x27
		vkDown  = 0x28
	)
	const step = 0.01
	ns, nv := c.s, c.v
	switch wParam {
	case vkLeft:
		ns -= step
	case vkRight:
		ns += step
	case vkUp:
		nv += step
	case vkDown:
		nv -= step
	default:
		return 0
	}
	*pbHandled = true
	c.setHSV(c.h, ns, nv, true)
	c.endDrag()
	return 0
}

func (c *ColorPicker) onSVMove(hEle int, nFlags int, pPt *xc.POINT, pbHandled *bool) int {
	if !c.dragSV {
		return 0
	}
	*pbHandled = true
	c.applySVPoint(pPt)
	return 0
}

func (c *ColorPicker) onSVUp(hEle int, nFlags int, pPt *xc.POINT, pbHandled *bool) int {
	if c.dragSV {
		// 最后一段移动可能被系统合并进 mouseup 前(见 DESIGN 第八节 236): 释放点再应用一次,
		// 但值没变就不重复回调 OnChange(拖动松手不额外回调的约定不变)。
		w, h := c.svEle.GetWidth(), c.svEle.GetHeight()
		if w > 0 && h > 0 {
			s := sliderFraction(pPt.X, w)
			v := 1 - sliderFraction(pPt.Y, h)
			if math.Abs(s-c.s) > 0.0005 || math.Abs(v-c.v) > 0.0005 {
				c.setHSV(c.h, s, v, true)
			}
		}
		c.dragSV = false
		xc.XEle_SetCapture(hEle, false)
		c.endDrag()
	}
	return 0
}

// applySVPoint 把元素内坐标换算成(饱和度, 亮度)并应用。
func (c *ColorPicker) applySVPoint(pPt *xc.POINT) {
	w, h := c.svEle.GetWidth(), c.svEle.GetHeight()
	if w <= 0 || h <= 0 {
		return
	}
	s := sliderFraction(pPt.X, w)
	v := 1 - sliderFraction(pPt.Y, h)
	c.setHSV(c.h, s, v, true)
}

func (c *ColorPicker) onHueDown(hEle int, nFlags int, pPt *xc.POINT, pbHandled *bool) int {
	if c.hueEle == nil {
		return 0
	}
	*pbHandled = true
	xui.NotePointerPress()
	xui.FocusElement(hEle)
	c.dragHue = true
	xc.XEle_SetCapture(hEle, true)
	c.applyHuePoint(pPt)
	return 0
}

// onHueKeyDown 色相条键盘: ←/→ 步进 1°, Home/End 到 0° / 359°.
func (c *ColorPicker) onHueKeyDown(hEle int, wParam, lParam uintptr, pbHandled *bool) int {
	const (
		vkEnd   = 0x23
		vkHome  = 0x24
		vkLeft  = 0x25
		vkRight = 0x27
	)
	nh := c.h
	switch wParam {
	case vkLeft:
		nh--
	case vkRight:
		nh++
	case vkHome:
		nh = 0
	case vkEnd:
		nh = 359
	default:
		return 0
	}
	if nh < 0 {
		nh = 0
	}
	if nh > 359 {
		nh = 359
	}
	*pbHandled = true
	c.setHSV(nh, c.s, c.v, true)
	c.endDrag()
	return 0
}

// onAlphaDown 透明度条按下: 聚焦 + 捕获并应用位置对应透明度.
func (c *ColorPicker) onAlphaDown(hEle int, nFlags int, pPt *xc.POINT, pbHandled *bool) int {
	if c.alphaEle == nil {
		return 0
	}
	*pbHandled = true
	xui.NotePointerPress()
	xui.FocusElement(hEle)
	c.dragAlpha = true
	xc.XEle_SetCapture(hEle, true)
	c.applyAlphaPoint(pPt)
	return 0
}

func (c *ColorPicker) onAlphaMove(hEle int, nFlags int, pPt *xc.POINT, pbHandled *bool) int {
	if !c.dragAlpha {
		return 0
	}
	*pbHandled = true
	c.applyAlphaPoint(pPt)
	return 0
}

func (c *ColorPicker) onAlphaUp(hEle int, nFlags int, pPt *xc.POINT, pbHandled *bool) int {
	if c.dragAlpha {
		// 同 SV: 释放点补应用最后一次移动(可能被合并进 mouseup), 值没变不重复回调。
		if w := c.alphaEle.GetWidth(); w > 0 {
			if a := byte(math.Round(sliderFraction(pPt.X, w) * 255)); a != c.alpha {
				c.setAlpha(a, true)
			}
		}
		c.dragAlpha = false
		xc.XEle_SetCapture(hEle, false)
		c.endDrag()
	}
	return 0
}

func (c *ColorPicker) applyAlphaPoint(pPt *xc.POINT) {
	if c.alphaEle == nil {
		return
	}
	w := c.alphaEle.GetWidth()
	if w <= 0 {
		return
	}
	c.setAlpha(byte(math.Round(sliderFraction(pPt.X, w)*255)), true)
}

// onAlphaKeyDown 透明度条键盘: ←/→ 步进 1%, Home/End 到 0% / 100%.
func (c *ColorPicker) onAlphaKeyDown(hEle int, wParam, lParam uintptr, pbHandled *bool) int {
	const (
		vkEnd   = 0x23
		vkHome  = 0x24
		vkLeft  = 0x25
		vkRight = 0x27
	)
	pct := int(math.Round(float64(c.alpha) * 100 / 255))
	switch wParam {
	case vkLeft:
		pct--
	case vkRight:
		pct++
	case vkHome:
		pct = 0
	case vkEnd:
		pct = 100
	default:
		return 0
	}
	if pct < 0 {
		pct = 0
	}
	if pct > 100 {
		pct = 100
	}
	*pbHandled = true
	c.setAlpha(byte(math.Round(float64(pct)*255/100)), true)
	c.endDrag()
	return 0
}

func (c *ColorPicker) onHueMove(hEle int, nFlags int, pPt *xc.POINT, pbHandled *bool) int {
	if !c.dragHue {
		return 0
	}
	*pbHandled = true
	c.applyHuePoint(pPt)
	return 0
}

func (c *ColorPicker) onHueUp(hEle int, nFlags int, pPt *xc.POINT, pbHandled *bool) int {
	if c.dragHue {
		if w := c.hueEle.GetWidth(); w > 0 {
			if nh := sliderFraction(pPt.X, w) * 359; math.Abs(nh-c.h) > 0.5 {
				c.setHSV(nh, c.s, c.v, true)
			}
		}
		c.dragHue = false
		xc.XEle_SetCapture(hEle, false)
		c.endDrag()
	}
	return 0
}

func (c *ColorPicker) applyHuePoint(pPt *xc.POINT) {
	w := c.hueEle.GetWidth()
	if w <= 0 {
		return
	}
	// 先把位置夹进条内: 指针拖出右边界时 x>w 会算出 h>360, setHSV 里的 Mod 会把它折回
	// 0 附近 —— 表现为"拖到最右端, 滑块突然从最左边继续拖"(左边同理折到最右)。
	// 最右端映射到 359° 而不是 360°(360 会被 Mod 成 0)。
	c.setHSV(sliderFraction(pPt.X, w)*359, c.s, c.v, true)
}

// onPresetUp 点预设色 / 组头: 命中圆点跳到该色, 命中组头折叠 / 展开该组。
func (c *ColorPicker) onPresetUp(hEle int, nFlags int, pPt *xc.POINT, pbHandled *bool) int {
	kind, gi, ci := c.presetHit(pPt.X, pPt.Y)
	if kind == 0 {
		return 0
	}
	*pbHandled = true
	xui.NotePointerPress()
	if kind == 1 {
		c.togglePresetGroup(gi)
		return 0
	}
	var hex string
	if gi >= 0 {
		if gi < len(c.groups) && ci < len(c.groups[gi].Colors) {
			hex = c.groups[gi].Colors[ci]
		}
	} else if ci < len(c.presets) {
		hex = c.presets[ci]
	}
	if hex == "" {
		return 0
	}
	c.selectPresetColor(hex)
	return 0
}

// selectPresetColor 选中预设色: 写值并回调变化 / 完成事件(开启透明度时 alpha 复位 255).
func (c *ColorPicker) selectPresetColor(hex string) {
	nv := c.normValue(hex)
	if nv == "" {
		return
	}
	c.value = nv
	c.lastSynced = ""
	c.syncFromValue()
	c.syncInputs()
	c.redrawAll()
	c.emitChange()
	c.emitComplete()
}

// onPresetMove 悬停分组头时高亮该组头.
func (c *ColorPicker) onPresetMove(hEle int, nFlags int, pPt *xc.POINT, pbHandled *bool) int {
	gi := c.groupHeaderAt(pPt.X, pPt.Y)
	if gi != c.hoverGroup {
		c.hoverGroup = gi
		if c.presetEle != nil {
			c.presetEle.Redraw(false)
		}
	}
	return 0
}

// onPresetKeyDown 预设色键盘: ←/→ 在可见圆点间移动, Home/End 到首尾, Enter / Space 选中.
func (c *ColorPicker) onPresetKeyDown(hEle int, wParam, lParam uintptr, pbHandled *bool) int {
	const (
		vkReturn = 0x0D
		vkSpace  = 0x20
		vkEnd    = 0x23
		vkHome   = 0x24
		vkLeft   = 0x25
		vkRight  = 0x27
	)
	colors := c.visiblePresets()
	if len(colors) == 0 {
		return 0
	}
	idx := c.presetFocus
	if idx < 0 || idx >= len(colors) {
		idx = 0
	}
	switch wParam {
	case vkLeft:
		idx = (idx - 1 + len(colors)) % len(colors)
		c.presetFocus = idx
		*pbHandled = true
		c.presetEle.Redraw(false)
	case vkRight:
		idx = (idx + 1) % len(colors)
		c.presetFocus = idx
		*pbHandled = true
		c.presetEle.Redraw(false)
	case vkHome:
		c.presetFocus = 0
		*pbHandled = true
		c.presetEle.Redraw(false)
	case vkEnd:
		c.presetFocus = len(colors) - 1
		*pbHandled = true
		c.presetEle.Redraw(false)
	case vkReturn, vkSpace:
		*pbHandled = true
		c.selectPresetColor(colors[idx])
	}
	return 0
}

// syncPresetFocus 让键盘圆点落在当前颜色上(找不到则夹回可见范围).
func (c *ColorPicker) syncPresetFocus() {
	colors := c.visiblePresets()
	if len(colors) == 0 {
		c.presetFocus = 0
		return
	}
	cur := c.rgbHex()
	for i, h := range colors {
		if h == cur {
			c.presetFocus = i
			return
		}
	}
	if c.presetFocus < 0 || c.presetFocus >= len(colors) {
		c.presetFocus = 0
	}
}

// visiblePresets 返回当前可见的预设色(扁平列表, 或展开的分组按序拼接).
func (c *ColorPicker) visiblePresets() []string {
	if len(c.groups) > 0 {
		var out []string
		for i, g := range c.groups {
			if i < len(c.groupOpen) && c.groupOpen[i] {
				out = append(out, g.Colors...)
			}
		}
		return out
	}
	return c.presets
}

// togglePresetGroup 折叠 / 展开第 gi 组并重算弹层高、重新贴回触发区.
func (c *ColorPicker) togglePresetGroup(gi int) {
	if gi < 0 || gi >= len(c.groups) || gi >= len(c.groupOpen) {
		return
	}
	c.groupOpen[gi] = !c.groupOpen[gi]
	c.syncPresetFocus()
	if c.presetEle != nil {
		xui.ItemHeight(c.presetEle, c.presetHeight())
	}
	if c.panel != nil && c.panel.IsOpen() {
		w, h := c.popupSize()
		c.panel.resize(w, h)
		x, y := c.popupPos()
		c.panel.Relocate(c.Handle, x, y)
	}
	if c.presetEle != nil {
		c.presetEle.Redraw(false)
	}
}

// presetHit 命中测试: 返回 (kind, 组号, 色号); kind 0=无 1=组头 2=圆点(扁平时组号 -1).
func (c *ColorPicker) presetHit(x, y int32) (kind, gi, ci int) {
	if c.presetEle == nil {
		return 0, -1, -1
	}
	w := c.presetEle.GetWidth()
	if len(c.groups) > 0 {
		yy := int32(0)
		for i, g := range c.groups {
			if y >= yy && y < yy+colorPickerGroupHdrH {
				return 1, i, -1
			}
			yy += colorPickerGroupHdrH
			if i < len(c.groupOpen) && c.groupOpen[i] {
				blockH := presetBlockHeight(colorPickerGroupRows(g))
				if y >= yy && y < yy+blockH {
					if idx := presetDotAt(w, x, y-yy, len(g.Colors)); idx >= 0 {
						return 2, i, idx
					}
					return 0, -1, -1
				}
				yy += blockH
			}
			if i < len(c.groups)-1 {
				yy += colorPickerGroupGap
			}
		}
		return 0, -1, -1
	}
	if idx := presetDotAt(w, x, y, len(c.presets)); idx >= 0 {
		return 2, -1, idx
	}
	return 0, -1, -1
}

// groupHeaderAt 返回坐标落在哪个分组头(不在组头或扁平模式返回 -1).
func (c *ColorPicker) groupHeaderAt(x, y int32) int {
	if len(c.groups) == 0 || c.presetEle == nil {
		return -1
	}
	yy := int32(0)
	for i := range c.groups {
		if y >= yy && y < yy+colorPickerGroupHdrH {
			return i
		}
		yy += colorPickerGroupHdrH
		if i < len(c.groupOpen) && c.groupOpen[i] {
			yy += presetBlockHeight(colorPickerGroupRows(c.groups[i]))
		}
		if i < len(c.groups)-1 {
			yy += colorPickerGroupGap
		}
	}
	return -1
}

// presetDotAt 在宽 w 的圆点区块里做圆内命中(局部 y 从区块顶算起):
// 每行 colorPickerPresetN 个, 单元格内居中的圆点才算命中.
func presetDotAt(w, x, y int32, n int) int {
	if n <= 0 {
		return -1
	}
	cellW := float64(w) / float64(colorPickerPresetN)
	if cellW <= 0 {
		return -1
	}
	col := int32(float64(x) / cellW)
	row := (y - colorPickerPresetPad) / (colorPickerPresetD + colorPickerPresetG)
	if col < 0 || col >= colorPickerPresetN || row < 0 {
		return -1
	}
	idx := int(row*colorPickerPresetN + col)
	if idx < 0 || idx >= n {
		return -1
	}
	// 圆点在单元格内居中: 只有落在圆内才算命中, 免得整块空白都能点
	// (圆心算法必须和绘制那边一致, 否则圆点看着在那儿、点上去却没反应)
	cx := int32(float64(col)*cellW + cellW/2 + 0.5)
	cy := colorPickerPresetPad + row*(colorPickerPresetD+colorPickerPresetG) + colorPickerPresetD/2
	dx, dy := x-cx, y-cy
	if dx*dx+dy*dy > (colorPickerPresetD/2+2)*(colorPickerPresetD/2+2) {
		return -1
	}
	return idx
}

// ===== 绘制 =====

// colorPickerOver 把前景 fg(可带透明度)叠到不透明底 bg 上, 返回不透明合成色.
func colorPickerOver(bg, fg xui.Color) xui.Color {
	r, g, b, _ := bg.RGBA()
	fr, fg2, fb, fa := fg.RGBA()
	if fa == 255 {
		return fg
	}
	a := float64(fa) / 255
	return xui.RGBA(
		byte(float64(r)*(1-a)+float64(fr)*a),
		byte(float64(g)*(1-a)+float64(fg2)*a),
		byte(float64(b)*(1-a)+float64(fb)*a),
		255,
	)
}

// onPaintTrigger 触发区: 圆角底 + 16×16 色块 + hex 文本 + 右侧 chevron(或清除钮 ×)。
func (c *ColorPicker) onPaintTrigger(hEle int, hDraw int, pbHandled *bool) int {
	p := xui.BeginPaint(hEle, hDraw)
	if p == nil {
		return 0
	}
	*pbHandled = true
	t := xui.Current()
	st := xui.StateOf(hEle)

	bg, border := t.Card, t.Input
	if st.Disabled {
		// disabled:opacity-50 是整组半透明: 底色保持 Card, 边框乘 50%;
		// 用 WithAlpha 覆盖会把暗色的"白 15%"拉成亮灰(见 DESIGN 第八节 61)。
		border = t.Input.ScaleAlpha(0.5)
	}
	radius := t.RadiusLg()
	if c.size == SelectSizeSm {
		// sm 档圆角 min(--radius-md, 10px), 与 Select / DatePicker / TimePicker 同口径
		if md := t.RadiusMd(); md < 10 {
			radius = md
		} else {
			radius = 10
		}
	}
	corners := xui.UniformCorners(radius)
	switch {
	case st.Focused && !st.Disabled && xui.FocusedByKeyboard():
		p.FocusFrameCorners(t.Ring, bg, corners)
	default:
		p.FillRoundCorners(&p.Rc, bg, corners)
		if t.IsDark() && !st.Disabled {
			a := 0.3 * xui.Hover(hEle, st.Hover && !st.Pressed)
			p.FillRoundCorners(&p.Rc, t.Input.ScaleAlpha(0.3+a), corners)
		}
		p.StrokeRoundCorners(&p.Rc, border, corners, 1)
	}

	// 色块: 未选过用 muted 底, 免得占位状态下画出一块黑。
	// 边框分三步: 先铺边框色圆角底(半径 4), 再铺比边框更圆的色芯(半径 6), 最后 StrokeRound
	// 画 1px 边框 —— 色芯半径小于等于边框半径时, 四角会从描边圆弧外漏出填充色杂边(见
	// DESIGN 第八节 241); 色芯放大到 6 后退进描边内侧, 四角只剩抗锯齿。
	// 不用"外圈 + 内缩 1px 色芯"两次 FillRound: 150% DPI 下 1px = 1.5 物理像素, 整数矩形
	// 会把内芯四边各自取整成左 1 右 2 的偏心边框(用户看到"右边上边有灰框, 左侧下侧没有",
	// 见第八节 10 的相位取整)。
	sw := xc.RECT{
		Left:   p.Rc.Left + 10, // pl-2.5
		Top:    p.Rc.Top + (p.H()-16)/2,
		Right:  p.Rc.Left + 10 + 16,
		Bottom: p.Rc.Top + (p.H()-16)/2 + 16,
	}
	swatch := t.Muted
	hasColor := false
	if c.value != "" {
		if col, ok := colorPickerParse(c.value); ok {
			swatch, hasColor = col, true
		}
	}
	opaque := swatch
	if hasColor {
		opaque = swatch.WithAlpha(255)
	}
	borderCol := colorPickerOver(opaque, t.Border)
	p.FillRound(&sw, borderCol, 4)
	if c.alphaOn && hasColor && c.alpha < 255 {
		// 半透明色块: 棋盘格底 + 带 alpha 的色芯, 一眼看出透明度。
		// 棋盘格只铺内缩 2px 的矩形 —— 它的四角落在色芯圆角(半径 6)内, 不会从圆角外露出来。
		inner := xc.RECT{Left: sw.Left + 2, Top: sw.Top + 2, Right: sw.Right - 2, Bottom: sw.Bottom - 2}
		colorPickerCheckerRect(p, inner, 3, t.Background, t.Muted)
		p.FillRound(&sw, swatch.WithAlpha(c.alpha), 6)
	} else {
		p.FillRound(&sw, opaque, 6)
	}
	p.StrokeRound(&sw, borderCol, 4, 1)

	if !c.hideText {
		x := sw.Right + 8 // 色块 16 + 间距 8
		fore := t.Foreground
		text := c.value
		if c.value == "" {
			fore, text = t.MutedForeground, c.placeholder
		}
		if st.Disabled {
			fore = fore.Mix(t.Card, 0.5) // disabled:opacity-50 的文字预混
		}
		f := xui.FontHandle(t.FontDefault)
		if f != 0 {
			p.Draw.SetFont(f)
		}
		dy := textVDy(text)
		rc := xc.RECTF{
			Left:   float32(x),
			Top:    float32(p.Rc.Top) - dy,
			Right:  float32(p.Rc.Right - 30),
			Bottom: float32(p.Rc.Bottom) - dy,
		}
		// NoWrap: 窄列(表格单元格)里不让 "#rrggbb" 折成两行 —— 触发区只显示一行文本。
		p.TextF(text, &rc, fore, xcc.TextAlignFlag_Left|xcc.TextAlignFlag_Vcenter|xcc.TextFormatFlag_NoWrap)
	}

	// 右侧: 清除钮与 chevron 同位置, 有值且悬停 / 键盘聚焦 / 弹层打开 / 按在清除钮上时替代箭头
	// (口径同 Combobox / DatePicker; 按下态也保持显示, 免得点下去的瞬间 × 闪回箭头).
	focused := st.Focused && !st.Disabled && xui.FocusedByKeyboard()
	showClear := c.clear && c.value != "" && !st.Disabled &&
		(st.Hover || st.Pressed || focused || c.IsOpen() || c.hoverClear)
	if showClear {
		c.paintClearButton(p, t, hEle, c.clearButtonRect())
	} else {
		icon := xc.RECT{
			Left:   p.Rc.Right - 26,
			Top:    p.Rc.Top + (p.H()-16)/2,
			Right:  p.Rc.Right - 10,
			Bottom: p.Rc.Top + (p.H()-16)/2 + 16,
		}
		iconCol := t.MutedForeground
		if st.Disabled {
			iconCol = iconCol.Mix(t.Card, 0.5)
		}
		p.Icon(icons.IconChevronDown, &icon, iconCol, 2)
	}
	return 0
}

// onPaintSV 画 SV 方块: 底色 = 纯色相, 再叠"左白→右透明"与"上透明→下黑"两层渐变。
//
// 用 alpha 渐变而不是"白→纯色""纯色→黑"两组实色: 后者在中段会出现灰调偏移,
// 与标准 HSV 方块的取色值对不上。
func (c *ColorPicker) onPaintSV(hEle int, hDraw int, pbHandled *bool) int {
	p := xui.BeginPaint(hEle, hDraw)
	if p == nil {
		return 0
	}
	*pbHandled = true
	base := hsvToColor(c.h, 1, 1)
	rc := p.Rc
	p.FillRound(&rc, base, 0)
	p.Draw.GradientFill2(&rc, uint32(xui.RGBA(255, 255, 255, 255)),
		uint32(xui.RGBA(255, 255, 255, 0)), xcc.GRADIENT_FILL_RECT_H)
	p.Draw.GradientFill2(&rc, uint32(xui.RGBA(0, 0, 0, 0)),
		uint32(xui.RGBA(0, 0, 0, 255)), xcc.GRADIENT_FILL_RECT_V)

	t := xui.Current()
	// XDraw 没有圆角裁剪: 先把矩形渐变四角外的小角用面板底色盖掉, 再描圆角边框。
	// 蒙版与边框都走 D2D 几何同一条边界, 不和 xcgui StrokeRound 的圆角错位(见 DESIGN 第八节 244)。
	fillPolygonsSmooth(p, hEle, t.Popover, colorPickerCornerFigures(rc, colorPickerSVR))
	if !strokeRoundRectSmooth(p, hEle, rc, float32(colorPickerSVR), 1, t.Border) {
		p.StrokeRound(&rc, t.Border, colorPickerSVR, 1)
	}

	// 当前位置: 白圈 + 内侧暗圈, 深浅背景上都看得见
	cx := rc.Left + int32(c.s*float64(rc.Right-rc.Left))
	cy := rc.Top + int32((1-c.v)*float64(rc.Bottom-rc.Top))
	cx = clampI32(cx, rc.Left+colorPickerThumbR, rc.Right-colorPickerThumbR)
	cy = clampI32(cy, rc.Top+colorPickerThumbR, rc.Bottom-colorPickerThumbR)
	p.Draw.SetLineWidth(2)
	p.Draw.SetBrushColor(uint32(xui.RGBA(0, 0, 0, 90)))
	p.Draw.DrawEllipse(&xc.RECT{Left: cx - colorPickerThumbR - 1, Top: cy - colorPickerThumbR - 1,
		Right: cx + colorPickerThumbR + 1, Bottom: cy + colorPickerThumbR + 1})
	p.Draw.SetBrushColor(uint32(xui.RGBA(255, 255, 255, 255)))
	p.Draw.DrawEllipse(&xc.RECT{Left: cx - colorPickerThumbR, Top: cy - colorPickerThumbR,
		Right: cx + colorPickerThumbR, Bottom: cy + colorPickerThumbR})
	if xui.StateOf(hEle).Focused && xui.FocusedByKeyboard() {
		fr := xc.RECT{Left: rc.Left + 1, Top: rc.Top + 1, Right: rc.Right - 1, Bottom: rc.Bottom - 1}
		r := colorPickerSVR - 1
		if r < 0 {
			r = 0
		}
		if !strokeRoundRectSmooth(p, hEle, fr, float32(r), 2, t.Ring) {
			p.StrokeRound(&fr, t.Ring, r, 2)
		}
	}
	return 0
}

// colorPickerCornerFigures 返回 rc 四角圆角(radius)之外四个小角的多边形(逻辑坐标),
// 配合 fillPolygonsSmooth 用面板底色盖掉, 把矩形渐变裁成圆角(XDraw 没有圆角裁剪)。
func colorPickerCornerFigures(rc xc.RECT, radius int32) [][]float32 {
	l, t := float32(rc.Left), float32(rc.Top)
	r, b := float32(rc.Right), float32(rc.Bottom)
	rad := float32(radius)
	if rad <= 0 {
		return nil
	}
	arc := func(ccx, ccy, a0, a1 float32) []float32 {
		const steps = 8
		out := make([]float32, 0, (steps+1)*2)
		for i := 0; i <= steps; i++ {
			a := a0 + (a1-a0)*float32(i)/float32(steps)
			out = append(out, ccx+rad*float32(math.Cos(float64(a))), ccy+rad*float32(math.Sin(float64(a))))
		}
		return out
	}
	mk := func(cornerX, cornerY, sx, sy, ex, ey, ccx, ccy, a0, a1 float32) []float32 {
		pts := make([]float32, 0, 22)
		pts = append(pts, cornerX, cornerY, sx, sy)
		pts = append(pts, arc(ccx, ccy, a0, a1)...)
		pts = append(pts, ex, ey)
		return pts
	}
	return [][]float32{
		mk(l, t, l+rad, t, l, t+rad, l+rad, t+rad, 1.5*math.Pi, math.Pi), // 左上
		mk(r, t, r, t+rad, r-rad, t, r-rad, t+rad, 0, -0.5*math.Pi),      // 右上
		mk(r, b, r-rad, b, r, b-rad, r-rad, b-rad, 0.5*math.Pi, 0),       // 右下
		mk(l, b, l, b-rad, l+rad, b, l+rad, b-rad, math.Pi, 0.5*math.Pi), // 左下
	}
}

// onPaintHue 画色相条: 六段 60° 渐变 + 当前色相位置的圆形滑块。
func (c *ColorPicker) onPaintHue(hEle int, hDraw int, pbHandled *bool) int {
	p := xui.BeginPaint(hEle, hDraw)
	if p == nil {
		return 0
	}
	*pbHandled = true
	w := p.W()
	if w <= 0 {
		return 0
	}
	// 条比元素矮(元素上下多留的空给圆形滑块), 条在元素内垂直居中
	barRc := xc.RECT{
		Left:   p.Rc.Left,
		Top:    p.Rc.Top + (p.H()-colorPickerHueH)/2,
		Right:  p.Rc.Right,
		Bottom: p.Rc.Top + (p.H()+colorPickerHueH)/2,
	}
	t := xui.Current()
	radius := colorPickerHueH / 2
	// 窄圆角胶囊轨道: 两端圆帽用纯红(色相环首尾都是红), 中间内缩 radius 的矩形铺六段渐变
	// (矩形四角正好落在圆帽切点上, 不会溢出圆角; XDraw 没有圆角裁剪, 见 DESIGN 第八节 243)
	if !fillRoundRectSmooth(p, hEle, barRc, float32(radius), hsvToColor(0, 1, 1)) {
		p.FillRound(&barRc, hsvToColor(0, 1, 1), radius)
	}
	innerL, innerR := barRc.Left+radius, barRc.Right-radius
	innerW := float64(innerR - innerL)
	if innerW > 0 {
		const segs = 6
		hueAt := func(x int32) float64 { return sliderFraction(x-barRc.Left, w) * 359 }
		for i := int32(0); i < segs; i++ {
			x0 := innerL + int32(math.Round(innerW*float64(i)/segs))
			x1 := innerL + int32(math.Round(innerW*float64(i+1)/segs))
			right := x1
			if i < segs-1 {
				right = x1 + 1 // +1 掩盖相邻段的抗锯齿缝
			}
			seg := xc.RECT{Left: x0, Top: barRc.Top, Right: right, Bottom: barRc.Bottom}
			c1 := hsvToColor(hueAt(x0), 1, 1)
			c2 := hsvToColor(hueAt(x1), 1, 1)
			p.Draw.GradientFill2(&seg, uint32(c1), uint32(c2), xcc.GRADIENT_FILL_RECT_H)
		}
	}
	if !strokeRoundRectSmooth(p, hEle, barRc, float32(radius), 1, t.Border) {
		p.StrokeRound(&barRc, t.Border, radius, 1)
	}
	if xui.StateOf(hEle).Focused && xui.FocusedByKeyboard() {
		fr := xc.RECT{Left: barRc.Left - 3, Top: barRc.Top - 3, Right: barRc.Right + 3, Bottom: barRc.Bottom + 3}
		if !strokeRoundRectSmooth(p, hEle, fr, float32(radius+3), 2, t.Ring) {
			p.StrokeRound(&fr, t.Ring, radius+3, 2)
		}
	}

	// 滑块: 白圆 + border-ring 1px 边 —— 和 Slider 的 thumb 同一套观感(白底是 shadcn 的
	// 字面量, 两个主题都一样), 圆心对齐当前色相。
	//
	// 两层实心圆而不是"胶囊 + 描边": 描边落在半像素上会让圆边毛糙, 胶囊形态还会出现
	// 左右黑边一会儿 1px 一会儿 2px 的假象。
	const thumbR, edgeR = int32(8), int32(7)
	cx := barRc.Left + int32(c.h/360*float64(w)+0.5)
	cx = clampI32(cx, barRc.Left+thumbR, barRc.Right-thumbR)
	cy := (barRc.Top + barRc.Bottom) / 2
	p.Draw.SetBrushColor(uint32(t.Ring))
	p.Draw.FillEllipse(&xc.RECT{Left: cx - thumbR, Top: cy - thumbR, Right: cx + thumbR, Bottom: cy + thumbR})
	p.Draw.SetBrushColor(uint32(xui.RGBA(255, 255, 255, 255)))
	p.Draw.FillEllipse(&xc.RECT{Left: cx - edgeR, Top: cy - edgeR, Right: cx + edgeR, Bottom: cy + edgeR})
	return 0
}

// onPaintPresets 画预设色圆点(扁平列表 或 分组折叠); 与当前颜色相同的那个加一圈 ring,
// 键盘聚焦时在当前圆点外再画一圈 1px 焦点环。
func (c *ColorPicker) onPaintPresets(hEle int, hDraw int, pbHandled *bool) int {
	p := xui.BeginPaint(hEle, hDraw)
	if p == nil {
		return 0
	}
	*pbHandled = true
	t := xui.Current()
	w := p.W()
	// 单元格宽度按浮点算再四舍五入: 宽度除不尽 5 时(272/5), 用整数截断会让每列的圆心
	// 累计左移零点几像素, 放大看就是"圆点没在环中心"。
	cellWF := float64(w) / float64(colorPickerPresetN)
	if cellWF <= 0 {
		return 0
	}
	r := colorPickerPresetD / 2
	showFocus := xui.StateOf(hEle).Focused && xui.FocusedByKeyboard()
	cur := c.rgbHex()
	paintDot := func(cx, cy int32, hex string, focused bool) {
		if focused {
			// 焦点环: 圆点外 1px Ring 圆环(半径 r+5, 内挖 r+4), 与选中环之间留 1px 缝
			rf := r + 5
			p.Draw.SetBrushColor(uint32(t.Ring))
			p.Draw.FillEllipse(&xc.RECT{Left: cx - rf, Top: cy - rf, Right: cx + rf, Bottom: cy + rf})
			ri := r + 4
			p.Draw.SetBrushColor(uint32(t.Popover))
			p.Draw.FillEllipse(&xc.RECT{Left: cx - ri, Top: cy - ri, Right: cx + ri, Bottom: cy + ri})
		}
		if hex == cur {
			// 选中环: 外圆 ring 色 + 内圆面板底色挖洞, 与圆点之间留 1px 缝。
			//
			// 缝不能去掉: 环色和选中的色块经常同色(比如选中蓝、主色也是蓝), 无缝时环和圆
			// 粘成一坨, 只剩圆点那圈 border 淡边, 看着像"双圈甜甜圈"。
			rr := r + 3
			p.Draw.SetBrushColor(uint32(t.Ring))
			p.Draw.FillEllipse(&xc.RECT{Left: cx - rr, Top: cy - rr, Right: cx + rr, Bottom: cy + rr})
			ri := r + 1
			p.Draw.SetBrushColor(uint32(t.Popover))
			p.Draw.FillEllipse(&xc.RECT{Left: cx - ri, Top: cy - ri, Right: cx + ri, Bottom: cy + ri})
		}
		// 圆点: 外圆 border 色 + 内圆纯色 = 1px 描边。
		// 白色预设色在浅色面板上没有描边就"消失", 但 1px 椭圆描边(StrokeRound)会毛糙,
		// 所以同样用两层实心圆来造边。
		p.Draw.SetBrushColor(uint32(t.Border))
		p.Draw.FillEllipse(&xc.RECT{Left: cx - r, Top: cy - r, Right: cx + r, Bottom: cy + r})
		rin := r - 1
		col := xui.Color(0)
		if pc, ok := colorPickerParse(hex); ok {
			col = pc.WithAlpha(255)
		}
		p.Draw.SetBrushColor(uint32(col))
		p.Draw.FillEllipse(&xc.RECT{Left: cx - rin, Top: cy - rin, Right: cx + rin, Bottom: cy + rin})
	}
	drawDots := func(top int32, colors []string, flatStart int) int {
		flat := flatStart
		for i, hex := range colors {
			col := int32(i) % colorPickerPresetN
			row := int32(i) / colorPickerPresetN
			cx := p.Rc.Left + int32(float64(col)*cellWF+cellWF/2+0.5)
			cy := p.Rc.Top + top + colorPickerPresetPad + row*(colorPickerPresetD+colorPickerPresetG) + r
			paintDot(cx, cy, hex, showFocus && flat == c.presetFocus)
			flat++
		}
		return flat
	}

	if len(c.groups) > 0 {
		if f := xui.FontHandle(t.FontDefault); f != 0 {
			p.Draw.SetFont(f)
		}
		y := int32(0)
		flat := 0
		for gi, g := range c.groups {
			header := xc.RECT{
				Left:   p.Rc.Left,
				Top:    p.Rc.Top + y,
				Right:  p.Rc.Right,
				Bottom: p.Rc.Top + y + colorPickerGroupHdrH,
			}
			if gi == c.hoverGroup {
				p.FillRound(&header, t.Muted, 4)
			}
			iconRc := xc.RECT{
				Left:   header.Left + 4,
				Top:    header.Top + (colorPickerGroupHdrH-14)/2,
				Right:  header.Left + 18,
				Bottom: header.Top + (colorPickerGroupHdrH-14)/2 + 14,
			}
			icon := icons.IconChevronRight
			open := gi < len(c.groupOpen) && c.groupOpen[gi]
			if open {
				icon = icons.IconChevronDown
			}
			p.Icon(icon, &iconRc, t.MutedForeground, 2)
			dy := textVDy(g.Label)
			trc := xc.RECTF{
				Left:   float32(header.Left + 22),
				Top:    float32(header.Top) - dy,
				Right:  float32(header.Right - 4),
				Bottom: float32(header.Bottom) - dy,
			}
			p.TextF(g.Label, &trc, t.Foreground, xcc.TextAlignFlag_Left|xcc.TextAlignFlag_Vcenter|xcc.TextFormatFlag_NoWrap)
			y += colorPickerGroupHdrH
			if open {
				flat = drawDots(y, g.Colors, flat)
				y += presetBlockHeight(colorPickerGroupRows(g))
			}
			if gi < len(c.groups)-1 {
				y += colorPickerGroupGap
			}
		}
		return 0
	}
	drawDots(0, c.presets, 0)
	return 0
}

// onPaintAlpha 画透明度条: 棋盘格底 + 透明→当前色渐变 + 1px 边框 + 圆形滑块.
func (c *ColorPicker) onPaintAlpha(hEle int, hDraw int, pbHandled *bool) int {
	p := xui.BeginPaint(hEle, hDraw)
	if p == nil {
		return 0
	}
	*pbHandled = true
	w := p.W()
	if w <= 0 {
		return 0
	}
	barRc := xc.RECT{
		Left:   p.Rc.Left,
		Top:    p.Rc.Top + (p.H()-colorPickerHueH)/2,
		Right:  p.Rc.Right,
		Bottom: p.Rc.Top + (p.H()+colorPickerHueH)/2,
	}
	t := xui.Current()
	radius := colorPickerHueH / 2
	// 窄圆角胶囊轨道: 圆角浅底 + 中间直段棋盘格与透明→当前色渐变 + 右圆帽不透明当前色
	// (左圆帽保留浅底, 近似 alpha 0 的棋盘格; 与色相条同一套三段拼法, 见 DESIGN 第八节 243)
	if !fillRoundRectSmooth(p, hEle, barRc, float32(radius), t.Background) {
		p.FillRound(&barRc, t.Background, radius)
	}
	innerL, innerR := barRc.Left+radius, barRc.Right-radius
	col := hsvToColor(c.h, c.s, c.v)
	if innerR > innerL {
		inner := xc.RECT{Left: innerL, Top: barRc.Top, Right: innerR, Bottom: barRc.Bottom}
		colorPickerCheckerRect(p, inner, 4, t.Background, t.Muted)
		a0 := byte(math.Round(sliderFraction(innerL-barRc.Left, w) * 255))
		a1 := byte(math.Round(sliderFraction(innerR-1-barRc.Left, w) * 255))
		p.Draw.GradientFill2(&inner, uint32(col.WithAlpha(a0)), uint32(col.WithAlpha(a1)), xcc.GRADIENT_FILL_RECT_H)
	}
	cy := (barRc.Top + barRc.Bottom) / 2
	capRc := xc.RECT{Left: innerR - radius, Top: cy - radius, Right: innerR + radius, Bottom: cy + radius}
	if !fillRoundRectSmooth(p, hEle, capRc, float32(radius), col.WithAlpha(255)) {
		p.Draw.SetBrushColor(uint32(col.WithAlpha(255)))
		p.Draw.FillEllipse(&capRc)
	}
	if !strokeRoundRectSmooth(p, hEle, barRc, float32(radius), 1, t.Border) {
		p.StrokeRound(&barRc, t.Border, radius, 1)
	}
	if xui.StateOf(hEle).Focused && xui.FocusedByKeyboard() {
		fr := xc.RECT{Left: barRc.Left - 3, Top: barRc.Top - 3, Right: barRc.Right + 3, Bottom: barRc.Bottom + 3}
		if !strokeRoundRectSmooth(p, hEle, fr, float32(radius+3), 2, t.Ring) {
			p.StrokeRound(&fr, t.Ring, radius+3, 2)
		}
	}
	// 透明度滑块比色相滑块小一圈(对齐 antd 的两档 thumb)
	const thumbR, edgeR = int32(6), int32(5)
	cx := barRc.Left + int32(float64(c.alpha)/255*float64(w)+0.5)
	cx = clampI32(cx, barRc.Left+thumbR, barRc.Right-thumbR)
	p.Draw.SetBrushColor(uint32(t.Ring))
	p.Draw.FillEllipse(&xc.RECT{Left: cx - thumbR, Top: cy - thumbR, Right: cx + thumbR, Bottom: cy + thumbR})
	p.Draw.SetBrushColor(uint32(xui.RGBA(255, 255, 255, 255)))
	p.Draw.FillEllipse(&xc.RECT{Left: cx - edgeR, Top: cy - edgeR, Right: cx + edgeR, Bottom: cy + edgeR})
	return 0
}

// sliderFraction 把自绘滑条上的指针位置(元素本地逻辑坐标 0..w-1)换算成 0..1。
// 分母必须是 w-1: 用 w 时拖到最右端只能到 1-1/w(255 变 253 = 99%, 饱和度 99%),
// 最右一列像素对应的满值永远取不到(见 DESIGN 第八节 242)。
func sliderFraction(x, w int32) float64 {
	if w <= 1 {
		return 0
	}
	return float64(clampI32(x, 0, w-1)) / float64(w-1)
}

// onPaintPreview 画滑块区右侧的当前颜色预览块(棋盘格底 + 当前色; 空值 muted).
func (c *ColorPicker) onPaintPreview(hEle int, hDraw int, pbHandled *bool) int {
	p := xui.BeginPaint(hEle, hDraw)
	if p == nil {
		return 0
	}
	*pbHandled = true
	t := xui.Current()
	rc := p.Rc
	radius := int32(8)
	if rc.Right-rc.Left <= colorPickerPreviewSingle {
		radius = 6 // 小预览块用更小的圆角, 比例才不显臃肿
	}
	swatch := t.Muted
	hasColor := false
	if c.value != "" {
		if col, ok := colorPickerParse(c.value); ok {
			swatch, hasColor = col, true
		}
	}
	opaque := swatch
	if hasColor {
		opaque = swatch.WithAlpha(255)
	}
	borderCol := colorPickerOver(opaque, t.Border)
	if !fillRoundRectSmooth(p, hEle, rc, float32(radius), borderCol) {
		p.FillRound(&rc, borderCol, radius)
	}
	if c.alphaOn && hasColor && c.alpha < 255 {
		// 棋盘格内缩 3px: 四角落在色芯圆角(半径 radius+2)内, 不会从圆角外露出来
		inner := xc.RECT{Left: rc.Left + 3, Top: rc.Top + 3, Right: rc.Right - 3, Bottom: rc.Bottom - 3}
		colorPickerCheckerRect(p, inner, 4, t.Background, t.Muted)
		if !fillRoundRectSmooth(p, hEle, rc, float32(radius+2), swatch.WithAlpha(c.alpha)) {
			p.FillRound(&rc, swatch.WithAlpha(c.alpha), radius+2)
		}
	} else if !fillRoundRectSmooth(p, hEle, rc, float32(radius+2), opaque) {
		p.FillRound(&rc, opaque, radius+2)
	}
	if !strokeRoundRectSmooth(p, hEle, rc, float32(radius), 1, borderCol) {
		p.StrokeRound(&rc, borderCol, radius, 1)
	}
	return 0
}

// colorPickerCheckerRect 在矩形 rc 内铺棋盘格(透明底的视觉标记), 单元格边长 cell.
func colorPickerCheckerRect(p *xui.Painter, rc xc.RECT, cell int32, c1, c2 xui.Color) {
	if p == nil || cell <= 0 || rc.Right <= rc.Left || rc.Bottom <= rc.Top {
		return
	}
	for y := rc.Top; y < rc.Bottom; y += cell {
		for x := rc.Left; x < rc.Right; x += cell {
			c := c1
			if ((x-rc.Left)/cell+(y-rc.Top)/cell)%2 == 1 {
				c = c2
			}
			cr := xc.RECT{Left: x, Top: y, Right: x + cell, Bottom: y + cell}
			if cr.Right > rc.Right {
				cr.Right = rc.Right
			}
			if cr.Bottom > rc.Bottom {
				cr.Bottom = rc.Bottom
			}
			p.Draw.SetBrushColor(uint32(c))
			p.Draw.FillRect(&cr)
		}
	}
}

// ===== HSV 工具 =====

// colorToHSV 把颜色转成(色相 0~360, 饱和度 0~1, 亮度 0~1)。
func colorToHSV(c xui.Color) (h, s, v float64) {
	r, g, b, _ := c.RGBA()
	rf, gf, bf := float64(r)/255, float64(g)/255, float64(b)/255
	mx := math.Max(rf, math.Max(gf, bf))
	mn := math.Min(rf, math.Min(gf, bf))
	d := mx - mn
	v = mx
	if mx > 0 {
		s = d / mx
	}
	if d == 0 {
		return 0, s, v
	}
	switch {
	case mx == rf:
		h = math.Mod((gf-bf)/d, 6)
	case mx == gf:
		h = (bf-rf)/d + 2
	default:
		h = (rf-gf)/d + 4
	}
	h *= 60
	if h < 0 {
		h += 360
	}
	return h, s, v
}

// hsvToColor 把 HSV 转成颜色。
func hsvToColor(h, s, v float64) xui.Color {
	h = math.Mod(h, 360)
	if h < 0 {
		h += 360
	}
	ch := v * s
	x := ch * (1 - math.Abs(math.Mod(h/60, 2)-1))
	m := v - ch
	var r, g, b float64
	switch {
	case h < 60:
		r, g, b = ch, x, 0
	case h < 120:
		r, g, b = x, ch, 0
	case h < 180:
		r, g, b = 0, ch, x
	case h < 240:
		r, g, b = 0, x, ch
	case h < 300:
		r, g, b = x, 0, ch
	default:
		r, g, b = ch, 0, x
	}
	return xui.RGBA(byte8(r+m), byte8(g+m), byte8(b+m), 255)
}

// byte8 把 0~1 的分量转成 0~255(四舍五入 + 夹取, 防止浮点误差溢出成 0)。
func byte8(f float64) byte {
	n := int(f*255 + 0.5)
	if n < 0 {
		n = 0
	}
	if n > 255 {
		n = 255
	}
	return byte(n)
}

func clampI32(v, lo, hi int32) int32 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
