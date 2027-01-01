package ui

import (
	"math"
	"time"

	"github.com/twgh/xcgui/widget"
	"github.com/twgh/xcgui/xc"
	"github.com/twgh/xcgui/xcc"
	"github.com/twgh/xui"
	"github.com/twgh/xui/icons"
)

// SwitchSize 开关尺寸预设, 对应 shadcn switch.tsx 的 size 属性。
type SwitchSize int

const (
	SwitchDefault SwitchSize = iota // 轨道 32x18, 滑块 16
	SwitchSm                        // 轨道 24x14, 滑块 12
)

// switchSpec 是单档开关的视觉几何; loader 是 loading 时滑块内旋转图标的边长。
type switchSpec struct{ w, h, thumb, loader int32 }

var switchSpecs = map[SwitchSize]switchSpec{
	SwitchDefault: {w: 32, h: 18, thumb: 16, loader: 10}, // data-[size=default]:h-[18.4px] w-[32px], thumb size-4
	SwitchSm:      {w: 24, h: 14, thumb: 12, loader: 8},  // data-[size=sm]:h-[14px] w-[24px], thumb size-3
}

// 文案与滑块 / 轨道边缘的间距(逻辑像素)。文案区宽度 = 轨道宽 - 这些间距,
// 轨道宽按两侧较宽文案展开。
const (
	switchThumbInset  int32 = 1 // 滑块距轨道边缘(与像素填充一致)
	switchLabelGap    int32 = 4 // 文案区与滑块之间
	switchLabelFarPad int32 = 5 // 文案区与远端轨道边缘之间
)

// switchRingPad 是元素比轨道大出来的量(每边):
//   - 元素绘制被裁剪在自身客户区内, focus-visible / aria-invalid 的 ring-3 需要 3px 绘制空间;
//   - 顺带把点击热区外扩, 与 shadcn 的 after:-inset-x-3 after:-inset-y-2 等效。
const switchRingPad int32 = 3

// switchSlide 是滑块位移的过渡时长: switch.tsx 的 thumb 带 transition-transform,
// 按 tailwind 默认 150ms。过渡由运行时 PresenceOnce 驱动(每次切换一段新过渡),
// 组件不自起定时器。
const switchSlide = 150 * time.Millisecond

// Switch 自绘开关: 载体为 Button_Type_Check 类型的原生按钮(与 Checkbox 相同的行为层),
// 轨道与滑块全部由本组件绘制。
//
// 与 shadcn switch.tsx(radix-nova) 对齐:
//   - 轨道 rounded-full, 选中 bg-primary, 未选 bg-input(dark:bg-input/80), 禁用 opacity-50;
//   - 滑块 rounded-full bg-background, 选中时右移(两侧各留 1px);
//   - focus-visible: 边框变 Ring 色 + ring-3 ring-ring/50(鼠标点击不显示);
//   - aria-invalid: 边框变 destructive + ring-3 destructive/20(暗色 border /50、ring /40),
//     常驻不要求焦点; 与 focus-visible 同时成立时红色优先;
//   - 空格键切换(Radix 的 role=switch 语义, 原生 Check 按钮不响应空格, 见 DESIGN 第八节 108)。
//
// 另外吸收 antd Switch 的状态语义(几何与配色仍按上面的 shadcn 口径):
//   - checkedText / uncheckedText 状态文案(轨道按较宽文案加宽, 选中文案在左、未选在右,
//     随滑块滑入滑出);
//   - loading 加载态(滑块内旋转 loader, 暂时禁用交互, 透明度 65%);
//   - OnClick 点击回调与 Focus / Blur / OnFocus / OnBlur 焦点方法和回调。
type Switch struct {
	*widget.Button
	size     SwitchSize
	invalid  bool
	disabled bool
	loading  bool // 加载中: 滑块内转圈并暂时禁用交互(同 antd loading 合并进禁用)
	readOnly bool // 用户不可切换, 程序化 SetChecked 仍生效(对应 Base UI 的 readOnly)
	// checkedText / uncheckedText 是轨道内的状态文案(对应 antd checkedChildren /
	// unCheckedChildren): 选中时在左、未选时在右, 随滑块滑入滑出。
	checkedText   string
	uncheckedText string
	// focusRingProxy: 由外层标签/选择卡片代理键盘焦点环(同 Checkbox)。
	focusRingProxy bool
	backdrop       func(t *xui.Theme) xui.Color
	changes        []func(checked bool)
	vetoes         []func(checked bool) bool
	clicks         []func(checked bool)
	focusCb        func()
	blurCb         func()
	// thumbPos 是滑块位置的过渡插值(0 = 左端, 1 = 右端), 由 slideTo 逐帧更新;
	// 直接读它绘制, 不要按 checked 画终点(否则切换是瞬移, 见开关的 transition-transform)。
	thumbPos float64
	slideSeq uint64
}

// SwitchOption 开关配置项。
type SwitchOption func(*Switch)

// WithSwitchSize 设置尺寸预设。
func WithSwitchSize(s SwitchSize) SwitchOption { return func(sw *Switch) { sw.size = s } }

// WithSwitchChecked 设置初始选中状态。
func WithSwitchChecked(v bool) SwitchOption { return func(sw *Switch) { sw.SetCheck(v) } }

// WithSwitchDisabled 初始即禁用(不可点击/聚焦, 整体 opacity-50)。
func WithSwitchDisabled() SwitchOption { return func(sw *Switch) { sw.disabled = true } }

// WithSwitchInvalid 初始即为校验失败态(对应 shadcn 的 aria-invalid):
// 轨道描边 destructive + ring-3 destructive/20(暗色 /50、/40), 常驻不要求焦点。
func WithSwitchInvalid() SwitchOption { return func(sw *Switch) { sw.invalid = true } }

// WithSwitchReadOnly 用户不可切换, 但保留焦点与键盘可达性
// (对应 Base UI Switch Root 的 readOnly; 程序化 SetChecked 仍然生效)。
func WithSwitchReadOnly() SwitchOption { return func(sw *Switch) { sw.readOnly = true } }

// WithSwitchCheckedChildren 选中时轨道内显示的文案(对应 antd checkedChildren)。
// 纯文本自绘; 传空串 = 选中时无文案。
func WithSwitchCheckedChildren(text string) SwitchOption {
	return func(sw *Switch) { sw.checkedText = text }
}

// WithSwitchUnCheckedChildren 未选时轨道内显示的文案(对应 antd unCheckedChildren)。
// 纯文本自绘; 传空串 = 未选时无文案。
func WithSwitchUnCheckedChildren(text string) SwitchOption {
	return func(sw *Switch) { sw.uncheckedText = text }
}

// WithSwitchLoading 初始即为加载态: 滑块内显示旋转图标并暂时禁用交互
// (对应 antd loading 合并进禁用, 胶囊按 65% 透明绘制)。
func WithSwitchLoading() SwitchOption { return func(sw *Switch) { sw.loading = true } }

// NewSwitch 创建开关。元素尺寸 = 轨道(按文案加宽) + 每边 switchRingPad。
func NewSwitch(x, y int32, hParent int, opts ...SwitchOption) *Switch {
	sw := &Switch{Button: widget.NewButton(x, y, 0, 0, "", hParent)}
	if sw.Button == nil {
		return nil
	}
	for _, o := range opts {
		o(sw)
	}
	spec := switchSpecs[sw.size]
	trackW := sw.trackWidth(xui.Current(), spec)
	sw.SetRect(&xc.RECT{
		Left:   x,
		Top:    y,
		Right:  x + trackW + switchRingPad*2,
		Bottom: y + spec.h + switchRingPad*2,
	}, false, xcc.AdjustLayout_No)

	// 初始状态直接落位, 不要从"关"滑进来(构造期的初始值不是一次交互)。
	sw.thumbPos = 0
	if sw.IsCheck() {
		sw.thumbPos = 1
	}
	sw.SetTypeEx(xcc.Button_Type_Check)
	sw.EnableBkTransparent(true) // 灭掉原生外观, 交给 onPaint
	sw.AddEvent_Paint(sw.onPaint)
	xui.AttachWindow(sw.Handle)
	sw.AddEvent_LButtonDown(func(hEle int, nFlags int, pPt *xc.POINT, pbHandled *bool) int {
		xui.NotePointerPress()
		return 0
	})
	// 原生勾选不会自动失效重绘; 鼠标点击经 XE_BUTTON_CHECK 补重绘并通知监听者。
	// 原生勾选在通知到达时已经发生, 事件没有否决能力: readOnly 与 OnCheckedChange
	// 返回 false 都要在这里把状态回滚(同 Checkbox, 见 DESIGN 第八节 198)。
	sw.AddEvent_Button_Check(func(hEle int, bCheck bool, pbHandled *bool) int {
		if sw.readOnly || !sw.allowChange(bCheck) {
			sw.SetCheck(!bCheck)
			sw.slideTo(!bCheck) // 回滚也要跟着回(否则滑块停在一次没被接受的位移上)
			sw.Redraw(false)
			sw.notifyClick(bCheck) // 点击回调仍按尝试的目标态触发(对应 antd onClick)
			return 0
		}
		sw.slideTo(bCheck)
		sw.Redraw(false)
		sw.notifyChange(bCheck)
		sw.notifyClick(bCheck)
		return 0
	})
	// 原生 Check 按钮不处理空格(实测 KeyDown 能收到、状态不变), Radix 的 role=switch
	// 用空格切换, 键盘激活自己补(同 Checkbox/Radio/Toggle, 见 DESIGN 第八节 108)。
	sw.AddEvent_KeyDown(func(hEle int, wParam, lParam uintptr, pbHandled *bool) int {
		const vkSpace = 0x20
		if wParam == vkSpace && sw.IsEnable() {
			if sw.readOnly {
				sw.notifyClick(!sw.IsCheck())
			} else {
				sw.toggleNotify(true)
			}
			*pbHandled = true
		}
		return 0
	})
	// 焦点进出重绘(焦点环由 onPaint 按 StateOf 读)并转发 OnFocus / OnBlur。
	sw.AddEvent_SetFocus(func(hEle int, pbHandled *bool) int {
		sw.Redraw(false)
		if sw.focusCb != nil {
			sw.focusCb()
		}
		return 0
	})
	sw.AddEvent_KillFocus(func(hEle int, pbHandled *bool) int {
		sw.Redraw(false)
		if sw.blurCb != nil {
			sw.blurCb()
		}
		return 0
	})
	// 构造期的禁用 / 加载落到统一入口(Set* 靠字段比较短路, 先清零再应用)。
	initDisabled, initLoading := sw.disabled, sw.loading
	sw.disabled, sw.loading = false, false
	sw.syncInteraction()
	if initDisabled {
		sw.SetDisabled(true)
	}
	if initLoading {
		sw.SetLoading(true)
	}
	return sw
}

// Checked 返回选中状态。
func (s *Switch) Checked() bool { return s.IsCheck() }

// FieldValue 实现 FieldValueProvider: 打开为 "1", 关闭为空串。
func (s *Switch) FieldValue() string {
	if s == nil || !s.Checked() {
		return ""
	}
	return "1"
}

// SetChecked 设置选中状态(不触发 OnChange; 滑块位置按 transition-transform 过渡)。
func (s *Switch) SetChecked(v bool) *Switch {
	s.SetCheck(v)
	s.slideTo(v)
	s.Redraw(false)
	return s
}

// setCheckedSilently 直接落位, 不跑过渡。给"把数据刷进控件"的场景用(表格单元格
// 模板复用 / 数据刷新): 那不是一次用户交互, 让滑块在滚动时滑一下会穿帮。
func (s *Switch) setCheckedSilently(v bool) {
	if s == nil {
		return
	}
	s.SetCheck(v)
	s.slideSeq++ // 停掉进行中的过渡, 否则它还会继续写 thumbPos
	if v {
		s.thumbPos = 1
	} else {
		s.thumbPos = 0
	}
	s.Redraw(false)
}

// slideTo 让滑块从当前位置过渡到目标端(对应 switch.tsx 的 thumb transition-transform)。
//
// 用运行时 PresenceOnce: 每次切换开始一段**新键**过渡(复用键会命中已到位条目, 动画
// 只跑第一次), 到位条目由运行时自动回收; 旧过渡还没跑完时由 slideSeq 让它停止写值,
// 否则两段会同时改 thumbPos, 滑块来回跳(同 Progress.retarget)。
func (s *Switch) slideTo(on bool) {
	if s == nil {
		return
	}
	to := 0.0
	if on {
		to = 1.0
	}
	from := s.thumbPos
	s.slideSeq++
	seq := s.slideSeq
	if from == to {
		return
	}
	xui.PresenceOnce(s.Handle, true, switchSlide, func(v float64) {
		if seq != s.slideSeq {
			return
		}
		s.thumbPos = from + (to-from)*v
	}, func(float64) {
		if seq != s.slideSeq {
			return
		}
		s.thumbPos = to
		// 到位帧的重绘发生在 done 之前, 终值要再补一次(同 anim.go 的 settledNow 语义)。
		s.Redraw(false)
	})
}

// Toggle 切换选中状态并触发 OnChange(与点击/空格同一路径, 但不触发 OnClick)。
// 禁用、加载中或只读时为空操作。
func (s *Switch) Toggle() *Switch {
	if s == nil || s.disabled || s.loading || s.readOnly {
		return s
	}
	s.toggleNotify(false)
	return s
}

// toggleNotify 键盘/Toggle 的统一路径: 先问否决回调, 放行后写状态并通知监听者。
// userClick=true 时(空格)在未通过否决的情况下也补一次 OnClick(对应 antd onClick
// 总是响应点击), 回传本次尝试的目标态。
func (s *Switch) toggleNotify(userClick bool) {
	next := !s.IsCheck()
	if !s.allowChange(next) {
		if userClick {
			s.notifyClick(next)
		}
		return
	}
	s.SetCheck(next)
	s.slideTo(next)
	s.Redraw(false)
	s.notifyChange(next)
	if userClick {
		s.notifyClick(next)
	}
}

// OnClick 注册点击回调(对应 antd onClick): 鼠标点击或空格激活时触发, 参数为本次
// 尝试的目标选中态; 在 OnChange 之后触发(被否决 / 只读回滚时 OnChange 不触发,
// 但点击回调仍按尝试值触发); 禁用 / 加载中以及程序化 SetChecked / Toggle 不触发。
func (s *Switch) OnClick(fn func(checked bool)) *Switch {
	if s == nil || fn == nil {
		return s
	}
	s.clicks = append(s.clicks, fn)
	return s
}

func (s *Switch) notifyClick(checked bool) {
	for _, fn := range s.clicks {
		fn(checked)
	}
}

// SetReadOnly 设置只读: 用户点击/空格不再切换, 焦点与 Tab 可达性保留;
// 程序化 SetChecked 仍然生效(同 Base UI 的 readOnly)。
func (s *Switch) SetReadOnly(v bool) *Switch {
	if s == nil || s.readOnly == v {
		return s
	}
	s.readOnly = v
	s.Redraw(false)
	return s
}

// ReadOnly 报告用户是否被禁止切换。
func (s *Switch) ReadOnly() bool { return s != nil && s.readOnly }

// SetDisabled 设置禁用态(对应 radix 的 disabled): 不可点击、不可聚焦, 轨道与滑块一起乘 50%。
// 加载中时保持禁用(解禁要等 SetLoading(false))。
func (s *Switch) SetDisabled(v bool) *Switch {
	if s == nil || s.disabled == v {
		return s
	}
	s.disabled = v
	s.syncInteraction()
	return s
}

// Disabled 返回是否禁用。
func (s *Switch) Disabled() bool { return s.disabled }

// SetLoading 设置加载态(对应 antd loading): 滑块中心显示旋转 loader 并暂时禁用
// 交互(点击 / 空格 / Toggle / 焦点), 关闭后按当前禁用状态恢复。关闭时显式停掉
// 旋转定时器(不等下一次绘制)。
func (s *Switch) SetLoading(v bool) *Switch {
	if s == nil || s.loading == v {
		return s
	}
	s.loading = v
	if !v && s.Button != nil {
		xui.Spin(s.Handle, false)
	}
	s.syncInteraction()
	return s
}

// Loading 返回是否处于加载态。
func (s *Switch) Loading() bool { return s != nil && s.loading }

// syncInteraction 按禁用 / 加载合并状态刷新元素可交互性、焦点、光标与重绘。
func (s *Switch) syncInteraction() {
	if s == nil || s.Button == nil {
		return
	}
	blocked := s.disabled || s.loading
	s.Enable(!blocked)
	s.EnableFocus(!blocked)
	s.EnableSwitchFocus(!blocked)
	s.SetCursor(controlCursor(blocked))
	s.Redraw(false)
}

// SetCheckedChildren 设置选中时的轨道文案(见 WithSwitchCheckedChildren)。
// 立即按新文案重量元素宽度并沿父链重排(同行兄弟不会原地留残影)。
func (s *Switch) SetCheckedChildren(text string) *Switch {
	if s == nil || s.checkedText == text {
		return s
	}
	s.checkedText = text
	return s.FitWidth()
}

// SetUnCheckedChildren 设置未选时的轨道文案(见 WithSwitchUnCheckedChildren)。
func (s *Switch) SetUnCheckedChildren(text string) *Switch {
	if s == nil || s.uncheckedText == text {
		return s
	}
	s.uncheckedText = text
	return s.FitWidth()
}

// CheckedChildren 返回选中时的轨道文案。
func (s *Switch) CheckedChildren() string {
	if s == nil {
		return ""
	}
	return s.checkedText
}

// UnCheckedChildren 返回未选时的轨道文案。
func (s *Switch) UnCheckedChildren() string {
	if s == nil {
		return ""
	}
	return s.uncheckedText
}

// FitWidth 按当前文案重新量测元素宽度并沿父链重排(主题字体变化后也可手动调用)。
func (s *Switch) FitWidth() *Switch {
	if s == nil || s.Button == nil {
		return s
	}
	w := s.trackWidth(xui.Current(), switchSpecs[s.size]) + switchRingPad*2
	var oldRc xc.RECT
	xc.XEle_GetWndClientRect(s.Handle, &oldRc)
	if oldRc.Right-oldRc.Left == w {
		s.Redraw(false)
		return s
	}
	s.SetWidth(w)
	reflowAfterResize(s.Handle, oldRc)
	return s
}

// Focus 把键盘焦点移到开关(禁用或加载中时不动作)。
func (s *Switch) Focus() *Switch {
	if s == nil || s.Button == nil || s.disabled || s.loading {
		return s
	}
	xui.FocusElement(s.Handle)
	return s
}

// Blur 移除焦点(对应 antd blur())。只在焦点确实在本控件上时动手, 避免误清别的控件。
func (s *Switch) Blur() *Switch {
	if s == nil || s.Button == nil {
		return s
	}
	if hWindow := xui.HostWindowOf(s.Handle); hWindow != 0 &&
		xc.XWnd_GetFocusEle(hWindow) == s.Handle {
		xc.XWnd_SetFocusEle(hWindow, 0)
	}
	return s
}

// OnFocus 注册获得焦点时的回调(对应 antd onFocus)。
func (s *Switch) OnFocus(fn func()) *Switch {
	if s != nil {
		s.focusCb = fn
	}
	return s
}

// OnBlur 注册失去焦点时的回调(对应 antd onBlur)。
func (s *Switch) OnBlur(fn func()) *Switch {
	if s != nil {
		s.blurCb = fn
	}
	return s
}

// 文案几何与配色助手 -----------------------------------------------------------------

// labelFontSize 返回轨道文案的字号(default 11px / sm 10px, 与滑块比例协调)。
func (s *Switch) labelFontSize() int32 {
	if s.size == SwitchSm {
		return 10
	}
	return 11
}

// labelFont 返回轨道文案字体句柄(每次绘制实时取主题, 不缓存)。
func (s *Switch) labelFont(t *xui.Theme) int {
	return xui.FontHandle(xui.FontSpec{Family: t.FontDefault.Family, Size: s.labelFontSize()})
}

// trackWidth 返回轨道宽度: 无文案时取基础宽, 有文案时按两侧较宽者加宽。
func (s *Switch) trackWidth(t *xui.Theme, spec switchSpec) int32 {
	if s.checkedText == "" && s.uncheckedText == "" {
		return spec.w
	}
	f := s.labelFont(t)
	textW := xui.TextWidth(s.checkedText, f)
	if u := xui.TextWidth(s.uncheckedText, f); u > textW {
		textW = u
	}
	return switchTrackWidth(spec, textW)
}

// switchTrackWidth 是纯几何计算: 文案宽 textW 时轨道需要多宽才能放下滑块与文案区。
func switchTrackWidth(spec switchSpec, textW int32) int32 {
	if textW <= 0 {
		return spec.w
	}
	need := switchThumbInset + spec.thumb + switchLabelGap + textW + switchLabelFarPad
	if need < spec.w {
		return spec.w
	}
	return need
}

// switchLabelRegions 返回选中 / 未选文案各自的裁剪与绘制区域:
// 选中在左(滑块到右端时的对侧), 未选在右(滑块到左端时的对侧), 宽度都为较宽文案宽。
func switchLabelRegions(track xc.RECT, spec switchSpec) (checkedRc, uncheckedRc xc.RECT) {
	checkedRc = xc.RECT{
		Left:   track.Left + switchLabelFarPad,
		Top:    track.Top,
		Right:  track.Right - switchThumbInset - spec.thumb - switchLabelGap,
		Bottom: track.Bottom,
	}
	uncheckedRc = xc.RECT{
		Left:   track.Left + switchThumbInset + spec.thumb + switchLabelGap,
		Top:    track.Top,
		Right:  track.Right - switchLabelFarPad,
		Bottom: track.Bottom,
	}
	return checkedRc, uncheckedRc
}

// switchBlend 把 fg 以 alpha(再乘 fg 自身透明度)叠在不透明 bg 上的等效实色。
// 用于禁用 / 加载时给文案与加载图标做"按底色预混", 避免文字直接叠 alpha 二次透底。
func switchBlend(fg, bg xui.Color, alpha float64) xui.Color {
	fr, fgG, fb, fa := fg.RGBA()
	br, bgG, bb, _ := bg.RGBA()
	a := float64(fa) / 255 * alpha
	if a < 0 {
		a = 0
	}
	if a > 1 {
		a = 1
	}
	mixCh := func(f, b byte) byte {
		return byte(float64(f)*a + float64(b)*(1-a) + 0.5)
	}
	return xui.RGBA(mixCh(fr, br), mixCh(fgG, bgG), mixCh(fb, bb), 255)
}

// loaderColor 返回加载图标的基础色: 选中取主色(轨道色), 未选在亮色主题用弱化前景、
// 暗色主题用背景色 —— 都与其所在滑块(亮色主题白 / 暗色主题前景或反色)形成明显对比。
func (s *Switch) loaderColor(t *xui.Theme, checked bool) xui.Color {
	if checked {
		return t.Primary
	}
	if t.IsDark() {
		return t.Background
	}
	return t.MutedForeground
}

// SetFieldState 实现 FieldControl: 由 Field 级联校验失败/禁用态。
func (s *Switch) SetFieldState(invalid, disabled bool) {
	s.SetInvalid(invalid)
	s.SetDisabled(disabled)
}

// FieldDisabled 实现 FieldControl。
func (s *Switch) FieldDisabled() bool { return s.Disabled() }

// SetFocusRingProxy 由外层包裹元素代理键盘焦点环, 本控件不再画自己的环。
func (s *Switch) SetFocusRingProxy(v bool) *Switch {
	if s == nil || s.focusRingProxy == v {
		return s
	}
	s.focusRingProxy = v
	s.Redraw(false)
	return s
}

// FocusRingProxy 返回是否由外层代理键盘焦点环。
func (s *Switch) FocusRingProxy() bool { return s != nil && s.focusRingProxy }

// SetBackdrop 指定绘制开头铺的宿主底色(默认按"放在 Card 上"用 t.Card)。
// 组件是自绘的局部形状, 重绘不擦底, 必须先铺宿主底色; 放进有底色的容器
// (例如选中态 bg-accent 的选择卡片)时必须跟随, 否则元素矩形会留下一个异色块。
func (s *Switch) SetBackdrop(fn func(t *xui.Theme) xui.Color) *Switch {
	if s == nil {
		return s
	}
	s.backdrop = fn
	s.Redraw(false)
	return s
}

// SetInvalid 设置/清除校验失败态(见 WithSwitchInvalid)。
func (s *Switch) SetInvalid(v bool) *Switch {
	if s.invalid == v {
		return s
	}
	s.invalid = v
	s.Redraw(false)
	return s
}

// Invalid 返回当前是否处于校验失败态。
func (s *Switch) Invalid() bool { return s.invalid }

// OnChange 注册选中状态变化回调(鼠标点击/空格切换时触发)。
func (s *Switch) OnChange(fn func(checked bool)) *Switch {
	if fn == nil {
		return s
	}
	s.changes = append(s.changes, fn)
	return s
}

// OnCheckedChange 注册"可否决"的选中变化回调(对应 Base UI Switch 的 onCheckedChange):
// 在状态落地**之前**调用, 任一回调返回 false 即取消本次切换; 全部放行后状态照常写入
// 并继续触发 OnChange。鼠标、空格与 Toggle 走同一条路径。
// 程序化 SetChecked 不触发否决(同受控组件的 setState 语义)。
func (s *Switch) OnCheckedChange(fn func(checked bool) bool) *Switch {
	if s == nil || fn == nil {
		return s
	}
	s.vetoes = append(s.vetoes, fn)
	return s
}

func (s *Switch) allowChange(next bool) bool {
	for _, fn := range s.vetoes {
		if !fn(next) {
			return false
		}
	}
	return true
}

func (s *Switch) notifyChange(checked bool) {
	for _, fn := range s.changes {
		fn(checked)
	}
}

func (s *Switch) onPaint(hEle int, hDraw int, pbHandled *bool) int {
	p := xui.BeginPaint(hEle, hDraw)
	if p == nil {
		return 0
	}
	*pbHandled = true // 轨道与滑块全部自绘
	t := xui.Current()
	st := xui.StateOf(hEle)
	checked := s.IsCheck()
	// 禁用 / 加载的透明口径: 显式禁用(含外部 Enable(false))→50%(shadcn disabled);
	// 仅加载→65%(antd loading 的 opacityLoading), 两者都同时禁用交互。
	userDisabled := s.disabled || (!s.loading && st.Disabled)
	blocked := userDisabled || s.loading
	alpha := 1.0
	if userDisabled {
		alpha = 0.5
	} else if s.loading {
		alpha = 0.65
	}

	// 先铺宿主底色(整元素): 透明元素重绘**不擦底**(见 DESIGN 第八节 28) —— 暗色下
	// 未选轨道是半透明令牌(dark:data-unchecked:bg-input/80), 不铺底会透出上一帧的实心
	// 轨道/滑块, 键盘焦点环消失后也会把灰环留在画布上。组件按"放在 Card 上"设计,
	// 异色容器(选择卡片选中态)用 SetBackdrop 跟随。
	host := t.Card
	if s.backdrop != nil {
		host = s.backdrop(t)
	}
	p.FillRound(&p.Rc, host, 0)

	// 轨道在元素内居中(四周留出 switchRingPad 给焦点环/校验环); 有文案时按较宽文案加宽
	spec := switchSpecs[s.size]
	trackW := s.trackWidth(t, spec)
	left := p.Rc.Left + (p.W()-trackW)/2
	top := p.Rc.Top + (p.H()-spec.h)/2
	track := xc.RECT{Left: left, Top: top, Right: left + trackW, Bottom: top + spec.h}
	radius := spec.h / 2

	invalid := s.invalid && !blocked
	focusRing := st.Focused && !blocked && !s.focusRingProxy && xui.FocusedByKeyboard()

	// aria-invalid:ring-3 ring-destructive/20(dark /40) / focus-visible:ring-3 ring-ring/50
	if invalid || focusRing {
		halo := xc.RECT{
			Left:   track.Left - switchRingPad,
			Top:    track.Top - switchRingPad,
			Right:  track.Right + switchRingPad,
			Bottom: track.Bottom + switchRingPad,
		}
		ring := t.Ring.WithAlpha(128)
		if invalid {
			ring = t.Destructive.WithAlpha(51)
			if t.IsDark() {
				ring = t.Destructive.WithAlpha(102)
			}
		}
		p.FillRound(&halo, ring, radius+switchRingPad)
	}

	// 轨道: data-checked:bg-primary / data-unchecked:bg-input(dark 下 input/80)
	trackColor := t.Input
	if t.IsDark() {
		trackColor = t.Input.ScaleAlpha(0.8)
	}
	if checked {
		trackColor = t.Primary
	}
	// 暗色 input 令牌自带 alpha(白 15%), 禁用是"再乘 50%"而不是覆盖(实测覆盖会变成
	// 不透明白色, 未选开关看着像一块白饼)
	p.FillRound(&track, trackColor.ScaleAlpha(alpha), radius)
	// aria-invalid:border-destructive / focus-visible:border-ring(坑: 轨道 border 默认 transparent)
	if invalid {
		border := t.Destructive
		if t.IsDark() {
			border = t.Destructive.WithAlpha(128) // dark:aria-invalid:border-destructive/50
		}
		p.StrokeRound(&track, border, radius, 1)
	} else if focusRing {
		p.StrokeRound(&track, t.Ring, radius, 1)
	}

	// 禁用 / 加载时轨道叠在宿主上的有效实色, 给文案与加载图标做预混底色
	effTrack := switchBlend(trackColor, host, alpha)

	// 状态文案(对应 antd checkedChildren / unCheckedChildren): 选中在左(滑块在右时的
	// 对侧)、未选在右; 随滑块位置从各自区域的左 / 右外侧滑入滑出, 裁剪在自身区域内,
	// 切换中两段文案不会重叠。文案颜色按轨道有效底色预混, 不在文字上叠 alpha(同禁用口径)。
	if s.checkedText != "" || s.uncheckedText != "" {
		checkedRc, uncheckedRc := switchLabelRegions(track, spec)
		if s.checkedText != "" {
			regionW := checkedRc.Right - checkedRc.Left
			dx := -int32(math.Round(float64(regionW) * (1 - s.thumbPos)))
			s.drawLabel(p, t, s.checkedText, checkedRc, dx,
				switchBlend(t.PrimaryForeground, effTrack, alpha))
		}
		if s.uncheckedText != "" {
			regionW := uncheckedRc.Right - uncheckedRc.Left
			dx := int32(math.Round(float64(regionW) * s.thumbPos))
			s.drawLabel(p, t, s.uncheckedText, uncheckedRc, dx,
				switchBlend(t.MutedForeground, effTrack, alpha))
		}
	}

	// 滑块: 从"左端(两侧各留 1px)"按 thumbPos 插值到右端(过渡见 slideTo)。
	// 不要直接按 checked 画终点 —— 那样切换是瞬移, 与上游的 transition-transform 不符。
	thumb := spec.thumb
	offX := track.Left + switchThumbInset
	onX := track.Right - thumb - switchThumbInset
	x := offX
	if d := onX - offX; d != 0 {
		x = offX + int32(math.Round(float64(d)*s.thumbPos))
	}
	y := track.Top + (spec.h-thumb)/2
	trc := xc.RECT{Left: x, Top: y, Right: x + thumb, Bottom: y + thumb}
	// 滑块跟随组级透明: disabled:opacity-50 是作用在整个开关上的, 滑块同样要变淡
	// (只淡轨道的话, 暗色下禁用开关会剩一颗扎眼的全亮白圆)
	thumbColor := s.thumbColor(t, checked)
	thumbDraw := thumbColor
	if alpha < 1 {
		thumbDraw = thumbColor.ScaleAlpha(alpha)
	}
	p.Draw.SetBrushColor(uint32(thumbDraw))
	p.Draw.FillEllipse(&trc)

	// 加载态: 滑块中心按墙钟 1s/圈旋转的 loader(对应 antd loading 的 LoadingOutlined);
	// 只在加载中调用 Spin(运行时动画), 关闭加载时由 SetLoading 显式停表。
	if s.loading {
		thumbEff := switchBlend(thumbColor, effTrack, alpha)
		loaderCol := switchBlend(s.loaderColor(t, checked), thumbEff, alpha)
		sz := spec.loader
		cx, cy := (trc.Left+trc.Right)/2, (trc.Top+trc.Bottom)/2
		iconRc := xc.RECT{Left: cx - sz/2, Top: cy - sz/2, Right: cx - sz/2 + sz, Bottom: cy - sz/2 + sz}
		phase := xui.Spin(hEle, true)
		p.IconRotated(icons.IconLoaderCircle, &iconRc, loaderCol, 2, phase*2*math.Pi)
	}
	return 0
}

// drawLabel 在 region 内绘制一行轨道文案: rc 按 dx 水平偏移后居中绘制并裁剪在 region。
// dx 到边界(整段滑出区域)时直接跳过, 避免无意义的文字排版。
func (s *Switch) drawLabel(p *xui.Painter, t *xui.Theme, text string, region xc.RECT, dx int32, color xui.Color) {
	rc := region
	rc.Left += dx
	rc.Right += dx
	if rc.Right <= region.Left || rc.Left >= region.Right {
		return
	}
	clip := region
	p.Draw.SetClipRect(&clip)
	if f := s.labelFont(t); f != 0 {
		p.Draw.SetFont(f)
	}
	p.Text(text, &rc, color, xcc.TextAlignFlag_Center|xcc.TextAlignFlag_Vcenter|xcc.TextFormatFlag_NoWrap)
	p.Draw.ClearClip()
}

// thumbColor 按 shadcn 的滑块配色规则取色(switch.tsx 的 thumb 类):
// 亮色主题固定 bg-background; 暗色主题选中 primary-foreground、未选 foreground。
func (s *Switch) thumbColor(t *xui.Theme, checked bool) xui.Color {
	if !t.IsDark() {
		return t.Background
	}
	if checked {
		return t.PrimaryForeground
	}
	return t.Foreground
}

// ===== FieldChoiceCard 适配(接口方法不导出, 只有内置控件能当选择卡片指示器) =====

func (s *Switch) choiceCardHandle() int                            { return s.Handle }
func (s *Switch) choiceCardToggle()                                { s.Toggle() }
func (s *Switch) choiceCardActive() bool                           { return s.Checked() }
func (s *Switch) choiceCardOnChange(fn func(bool))                 { s.OnChange(fn) }
func (s *Switch) choiceCardFocusProxy()                            { s.SetFocusRingProxy(true) }
func (s *Switch) choiceCardBackdrop(fn func(*xui.Theme) xui.Color) { s.SetBackdrop(fn) }
func (s *Switch) choiceCardSize() (int32, int32)                   { return 0, 0 } // 轨道尺寸固定, 不锁 24
