package ui

import (
	"github.com/twgh/xcgui/app"
	"github.com/twgh/xcgui/widget"
	"github.com/twgh/xcgui/xc"
	"github.com/twgh/xcgui/xcc"
	"github.com/twgh/xui"
)

// radioGroupGap 是 RadioGroup 的默认条目间距(gap-2 = 8)。
const radioGroupGap int32 = 8

// RadioGroup 单选组: 竖向流容器 + 一组 Radio, 对应 shadcn radio-group.tsx。
//
// 与单个 Radio 的区别:
//   - 组值语义: Value / SetValue / OnChange 用字符串值(对应 Radix 的 value/onValueChange);
//   - 跨层互斥: 条目可以放在 Field 等子容器里(Attach), 不只依赖 xcgui 的"同父容器互斥";
//   - 键盘导航: ↑/↓/←/→ 在可用项之间移动并选中(循环), Home/End 到首/末项,
//     空格选中当前项 —— 对应 Radix 的 RovingFocusGroup(loop=true);
//   - 组级禁用/校验态: SetDisabled / SetInvalid 作用于所有条目(对应 disabled / aria-invalid);
//   - 批量条目: WithRadioGroupItems / AddItems 用数据描述 options(对应 antd options);
//   - 按钮样式: WithRadioGroupOptionType(RadioOptionTypeButton) + 风格(outline/solid)/
//     尺寸档(只对按钮样式生效) + block 撑满等分(对应 antd Radio.Button / optionType / block)。
//
// 用法:
//
//	grp := ui.NewRadioGroup(card.Handle, ui.WithRadioGroupValue("all"))
//	ui.ItemFill(grp)
//	grp.AddItem("all", "所有消息")
//	grp.AddItem("mentions", "仅提及")
//	grp.OnChange(func(v string) { ... })
type RadioGroup struct {
	*widget.LayoutEle
	items          []*Radio
	spacing        int32
	horizontal     bool // 横向排列(本库扩展; 上游只有竖向)
	block          bool // 撑满父容器: 横向条目按等分并居中(对应 antd block)
	optionType     RadioOptionType
	buttonStyle    RadioButtonStyle
	size           RadioButtonSize
	disabled       bool
	invalid        bool
	readOnly       bool   // 用户不可换选(程序化 SetValue 仍生效)
	committed      string // 最近一次被接受的组值(只读/否决时据此还原)
	initial        string
	disabledOwn    map[*Radio]bool
	cb             func(value string)
	vetoes         []func(value string) bool
	applying       bool
	focusRingProxy bool
	pendingItems   []RadioItem // 构造期 WithRadioGroupItems 暂存, 组容器建好后再落位
}

// RadioItem 是 RadioGroup 批量条目的数据模型(对应 antd options 的 { label, value, disabled })。
type RadioItem struct {
	Value    string
	Text     string // 空回落 Value
	Disabled bool
}

// RadioGroupOption 单选组配置项。
type RadioGroupOption func(*RadioGroup)

// WithRadioGroupValue 设置初始值(对应 Radix 的 defaultValue)。
func WithRadioGroupValue(v string) RadioGroupOption {
	return func(g *RadioGroup) { g.initial = v }
}

// WithRadioGroupItems 用一组条目初始化单选组(对应 antd Radio.Group 的 options)。
// 与逐个 AddItem 等价; 构造时先暂存, 组容器建好后再落位。
func WithRadioGroupItems(items ...RadioItem) RadioGroupOption {
	return func(g *RadioGroup) {
		g.pendingItems = append(g.pendingItems, items...)
	}
}

// WithRadioGroupBlock 让组撑满父容器: 横向条目按等分排列且内容居中
// (对应 antd Radio.Group 的 block)。运行时切换用 SetBlock。
func WithRadioGroupBlock() RadioGroupOption {
	return func(g *RadioGroup) { g.block = true }
}

// WithRadioGroupOptionType 设置条目形态: 默认圆形指示器 / 按钮样式(对应 antd optionType)。
func WithRadioGroupOptionType(t RadioOptionType) RadioGroupOption {
	return func(g *RadioGroup) { g.optionType = t }
}

// WithRadioGroupButtonStyle 设置按钮样式选中风格: 描边(默认) / 实心(对应 antd buttonStyle)。
func WithRadioGroupButtonStyle(s RadioButtonStyle) RadioGroupOption {
	return func(g *RadioGroup) { g.buttonStyle = s }
}

// WithRadioGroupSize 设置按钮样式尺寸档(对应 antd size; 只对按钮样式生效)。
func WithRadioGroupSize(s RadioButtonSize) RadioGroupOption {
	return func(g *RadioGroup) { g.size = s }
}

// WithRadioGroupDisabled 让整组初始为禁用态。
func WithRadioGroupDisabled() RadioGroupOption {
	return func(g *RadioGroup) { g.disabled = true }
}

// WithRadioGroupInvalid 让整组初始为校验失败态(每个条目画红边框 + 红环)。
func WithRadioGroupInvalid() RadioGroupOption {
	return func(g *RadioGroup) { g.invalid = true }
}

// WithRadioGroupReadOnly 整组只读: 用户点击/方向键不再换选, 程序化 SetValue 仍生效
// (对应 Base UI RadioGroup 的 readOnly)。
func WithRadioGroupReadOnly() RadioGroupOption {
	return func(g *RadioGroup) { g.readOnly = true }
}

// WithRadioGroupSpacing 设置条目间距(逻辑像素; 默认 8 = gap-2)。
func WithRadioGroupSpacing(px int32) RadioGroupOption {
	return func(g *RadioGroup) {
		if px < 0 {
			px = 0
		}
		g.spacing = px
	}
}

// WithRadioGroupHorizontal 横向排列条目(本库扩展: 上游只给 `grid gap-2` 竖向,
// 但桌面表单里"横向二选一"很常见)。条目宽按文字自然宽, 组高自撑。
// 运行时切换用 SetHorizontal。
func WithRadioGroupHorizontal() RadioGroupOption {
	return func(g *RadioGroup) { g.horizontal = true }
}

// NewRadioGroup 创建单选组。组宽铺满、高自撑, 放进卡片内容区即可。
func NewRadioGroup(hParent int, opts ...RadioGroupOption) *RadioGroup {
	g := &RadioGroup{spacing: radioGroupGap, size: RadioButtonSizeMedium}
	for _, o := range opts {
		o(g)
	}
	ele := widget.NewLayoutEle(0, 0, 0, 0, hParent)
	if ele == nil {
		return nil
	}
	g.LayoutEle = ele
	ele.EnableHorizon(g.horizontal)
	ele.EnableLayout(true)
	ele.EnableBkTransparent(true)
	ele.EnableAutoWrap(false)
	ele.SetSpace(g.effectiveSpacing())
	ele.SetAlignH(xcc.Layout_Align_Left)
	ele.LayoutItem_SetWidth(xcc.Layout_Size_Fill, 0)
	ele.LayoutItem_SetHeight(xcc.Layout_Size_Auto, 0)
	// 横向/按钮样式的条目宽是按文字量出来的固定值, 换主题(字体/字号变了)要重新量。
	xui.OnThemeChangeFor(ele.Handle, func(*xui.Theme) {
		g.applyItemWidths()
		g.redrawItems()
	})
	xui.AttachWindow(ele.Handle)
	if len(g.pendingItems) > 0 {
		items := g.pendingItems
		g.pendingItems = nil
		g.AddItems(items...)
	}
	return g
}

// syncGroupState 把组级外观与位置写到各条目上(条目只存普通字段, 不引用组类型,
// 这样 radio 组件单独安装仍可编译)。条目加入 / 取向 / 形态 / 风格 / 尺寸变化后调用。
func (g *RadioGroup) syncGroupState() {
	if g == nil {
		return
	}
	handle := 0
	if g.LayoutEle != nil {
		handle = g.Handle
	}
	for i, it := range g.items {
		it.inGroup = true
		it.groupHandle = handle
		it.groupOptionType = g.optionType
		it.groupBlock = g.block
		it.groupHorizontal = g.horizontal
		it.groupButtonStyle = g.buttonStyle
		it.groupSize = g.size
		it.groupIndex = i
		it.groupCount = len(g.items)
	}
}

// effectiveSpacing 返回实际条目间距: 按钮样式相邻无缝(连成分段组, 对应 antd 的
// 按钮组边框折叠), 其余取调用方设定值(默认 8)。
func (g *RadioGroup) effectiveSpacing() int32 {
	if g == nil {
		return 0
	}
	if g.optionType == RadioOptionTypeButton {
		return 0
	}
	return g.spacing
}

// redrawItems 重绘所有条目(组外观/尺寸/方向变化后调用)。
func (g *RadioGroup) redrawItems() {
	if g == nil {
		return
	}
	for _, it := range g.items {
		it.Redraw(false)
	}
}

// SetHorizontal 运行时切换横向/竖向排列(条目宽度与组高一起跟着变)。
func (g *RadioGroup) SetHorizontal(v bool) *RadioGroup {
	if g == nil || g.horizontal == v {
		return g
	}
	g.horizontal = v
	g.EnableHorizon(v)
	g.syncGroupState()
	g.applyItemWidths()
	g.redrawItems()
	g.relayout()
	return g
}

// Horizontal 报告是否横向排列。
func (g *RadioGroup) Horizontal() bool { return g != nil && g.horizontal }

// SetBlock 运行时切换撑满父容器(横向条目等分并居中)。
func (g *RadioGroup) SetBlock(v bool) *RadioGroup {
	if g == nil || g.block == v {
		return g
	}
	g.block = v
	g.syncGroupState()
	g.applyItemWidths()
	g.redrawItems()
	g.relayout()
	return g
}

// Block 报告是否撑满父容器。
func (g *RadioGroup) Block() bool { return g != nil && g.block }

// SetOptionType 运行时切换条目形态(默认圆形 / 按钮样式)。
func (g *RadioGroup) SetOptionType(t RadioOptionType) *RadioGroup {
	if g == nil || g.optionType == t {
		return g
	}
	g.optionType = t
	if g.LayoutEle != nil {
		g.SetSpace(g.effectiveSpacing())
	}
	g.syncGroupState()
	g.applyItemWidths()
	g.redrawItems()
	g.relayout()
	return g
}

// OptionType 返回当前条目形态。
func (g *RadioGroup) OptionType() RadioOptionType {
	if g == nil {
		return RadioOptionTypeDefault
	}
	return g.optionType
}

// SetButtonStyle 运行时切换按钮样式选中风格(描边 / 实心)。
func (g *RadioGroup) SetButtonStyle(s RadioButtonStyle) *RadioGroup {
	if g == nil || g.buttonStyle == s {
		return g
	}
	g.buttonStyle = s
	g.syncGroupState()
	g.redrawItems()
	return g
}

// ButtonStyle 返回按钮样式选中风格。
func (g *RadioGroup) ButtonStyle() RadioButtonStyle {
	if g == nil {
		return RadioButtonStyleOutline
	}
	return g.buttonStyle
}

// SetSize 运行时切换按钮样式尺寸档(只对按钮样式生效)。
func (g *RadioGroup) SetSize(s RadioButtonSize) *RadioGroup {
	if g == nil || g.size == s {
		return g
	}
	g.size = s
	g.syncGroupState()
	g.applyItemWidths()
	g.redrawItems()
	g.relayout()
	return g
}

// Size 返回按钮样式尺寸档。
func (g *RadioGroup) Size() RadioButtonSize {
	if g == nil {
		return RadioButtonSizeMedium
	}
	return g.size
}

// applyItemWidths 按当前取向/形态重排条目宽度与高度:
//   - 竖向: 条目铺满整行(上游 block 条目);
//   - 横向: 普通按文字自然宽, block 或按钮样式 block 按等分(Weight 1)并居中;
//   - 按钮样式: 相邻间距归零, 条目高度跟随尺寸档。
//
// 横向不能沿用 Fill —— 横向布局的主轴是宽度, Fill 会让每个条目独占一整行;
// 也不能不声明宽度(元素自身宽是 0)。
func (g *RadioGroup) applyItemWidths() {
	if g == nil {
		return
	}
	button := g.optionType == RadioOptionTypeButton
	height := radioButtonSpecOf(g.size).height
	for _, it := range g.items {
		// 只调整**组容器直下**的条目: 放进 Field / 选择卡片里的条目宽度由宿主决定
		// (选择卡片的指示器一旦 Fill, 会把卡片里的标题/说明列挤成 0 宽)。
		if it.GetParentEle() != g.Handle {
			continue
		}
		if g.horizontal {
			if g.block {
				xui.ItemWeight(it, 1)
			} else {
				xui.ItemWidth(it, it.naturalWidth())
			}
		} else {
			xui.ItemFill(it)
		}
		targetH := it.baseHeight
		if button {
			targetH = height
		}
		if targetH > 0 && it.GetHeight() != targetH {
			it.SetHeight(targetH)
		}
	}
	g.LayoutItem_SetHeight(xcc.Layout_Size_Auto, 0)
}

// AddItem 在组内追加一个条目(直接子项)并返回它。value 是组值, text 为标签文字。
func (g *RadioGroup) AddItem(value, text string, opts ...RadioOption) *Radio {
	if g.invalid {
		opts = append(opts, WithRadioInvalid())
	}
	r := NewRadio(0, 0, 0, 0, text, g.Handle, opts...)
	if r == nil {
		return nil
	}
	return g.Attach(r, value) // 宽度由 Attach 按取向统一声明
}

// AddItems 批量追加条目(对应 antd options 数组)。Text 为空时显示 Value;
// Disabled 等价 WithRadioDisabled(); 组级禁用/校验/初始值照常级联。
func (g *RadioGroup) AddItems(items ...RadioItem) *RadioGroup {
	if g == nil {
		return g
	}
	for _, it := range items {
		var opts []RadioOption
		if it.Disabled {
			opts = append(opts, WithRadioDisabled())
		}
		text := it.Text
		if text == "" {
			text = it.Value
		}
		g.AddItem(it.Value, text, opts...)
	}
	return g
}

// Attach 把一个已创建的 Radio 纳入组语义。用于条目需要放在 Field 等子容器里的场景
// (Radio 的父级是子容器, 不再与组内其它条目同父, xcgui 的原生互斥不会生效)。
func (g *RadioGroup) Attach(r *Radio, value string) *Radio {
	if g == nil || r == nil {
		return r
	}
	r.value = value
	if g.invalid {
		r.SetInvalid(true)
	}
	if g.disabled {
		if g.disabledOwn != nil {
			g.disabledOwn[r] = r.Disabled()
		}
		r.SetDisabled(true)
	}
	if g.focusRingProxy {
		r.SetFocusRingProxy(true)
	}
	r.addChangeListener(func(on bool) { g.onItemSelected(r, on) })
	r.AddEvent_KeyDown(func(hEle int, wParam, lParam uintptr, pbHandled *bool) int {
		return g.onItemKeyDown(r, wParam, pbHandled)
	})
	g.items = append(g.items, r)
	g.syncGroupState()
	// 条目可能是在外部预先选中后接进来的; 保持组内唯一(同父项交给原生互斥)。
	if r.Selected() {
		g.applying = true
		g.syncSelection(r)
		g.applying = false
		g.committed = value
	}
	if g.initial != "" && value == g.initial {
		g.SetValue(g.initial)
		g.initial = ""
	}
	g.applyItemWidths()
	g.relayout()
	return r
}

// Value 返回当前选中项的值(没有选中时为空串)。
func (g *RadioGroup) Value() string {
	if g == nil {
		return ""
	}
	for _, it := range g.items {
		if it.Selected() {
			return it.value
		}
	}
	return ""
}

// FieldValue 实现 FieldValueProvider: 必填校验与 Field 校验器读取选中值。
func (g *RadioGroup) FieldValue() string { return g.Value() }

// SetValue 设置选中值, 不触发 OnChange。传空串清空全部。
//
// 选中目标只调用 SetSelected(true): 同父兄弟项由原生单选逻辑自动取消
// (见 onItemSelected 的说明), 逐个 SetSelected(false) 反而会把目标也取消。
func (g *RadioGroup) SetValue(value string) *RadioGroup {
	if g == nil {
		return g
	}
	var target *Radio
	if value != "" {
		for _, it := range g.items {
			if it.value == value {
				target = it
				break
			}
		}
	}
	g.applying = true
	if target != nil {
		target.SetSelected(true)
		g.syncSelection(target)
		g.committed = value
	} else {
		for _, it := range g.items {
			it.SetSelected(false)
		}
		g.committed = ""
	}
	g.applying = false
	return g
}

// OnChange 注册选中值变化回调(用户点击/空格/方向键选中时触发)。
func (g *RadioGroup) OnChange(fn func(value string)) *RadioGroup {
	if g == nil {
		return g
	}
	g.cb = fn
	return g
}

// OnValueChangeVeto 注册"可否决"的换选回调(对应 Base UI onValueChange 的
// eventDetails.cancel()): 在组值落地**之前**调用, 返回 false 即取消这次换选并还原
// 到上一个被接受的值。鼠标、空格与方向键走同一条路径; SetValue 不经过否决。
func (g *RadioGroup) OnValueChangeVeto(fn func(value string) bool) *RadioGroup {
	if g == nil || fn == nil {
		return g
	}
	g.vetoes = append(g.vetoes, fn)
	return g
}

// SetReadOnly 设置整组只读: 用户点击/空格/方向键都不再换选, 程序化 SetValue 仍生效。
func (g *RadioGroup) SetReadOnly(v bool) *RadioGroup {
	if g == nil || g.readOnly == v {
		return g
	}
	g.readOnly = v
	return g
}

// ReadOnly 报告整组是否只读。
func (g *RadioGroup) ReadOnly() bool { return g != nil && g.readOnly }

// allowChange 依次询问换选否决回调。
func (g *RadioGroup) allowChange(value string) bool {
	for _, fn := range g.vetoes {
		if !fn(value) {
			return false
		}
	}
	return true
}

// restoreCommitted 把组值还原到最近一次被接受的值(去掉刚被用户选中、但未被接受的项)。
// 同父项的互斥由原生逻辑处理, 这里只需要"重新选回原值"。
func (g *RadioGroup) restoreCommitted(item *Radio) {
	g.applying = true
	if item != nil {
		item.SetSelected(false)
	}
	if g.committed != "" {
		g.SetValue(g.committed)
	} else {
		for _, it := range g.items {
			it.SetSelected(false)
		}
	}
	g.applying = false
}

// SetDisabled 禁用/启用整组。禁用时记下组内条目各自原有的禁用状态, 重新启用后恢复
// (单独禁用的条目不会被组级启用误开)。
func (g *RadioGroup) SetDisabled(v bool) *RadioGroup {
	if g == nil || g.disabled == v {
		return g
	}
	g.disabled = v
	if v {
		g.disabledOwn = make(map[*Radio]bool, len(g.items))
		for _, it := range g.items {
			g.disabledOwn[it] = it.Disabled()
			it.SetDisabled(true)
		}
		return g
	}
	for _, it := range g.items {
		it.SetDisabled(g.disabledOwn[it])
	}
	g.disabledOwn = nil
	return g
}

// Disabled 返回整组是否禁用。
func (g *RadioGroup) Disabled() bool { return g != nil && g.disabled }

// SetInvalid 设置/清除整组的校验失败态(对每个条目生效)。
func (g *RadioGroup) SetInvalid(v bool) *RadioGroup {
	if g == nil || g.invalid == v {
		return g
	}
	g.invalid = v
	for _, it := range g.items {
		it.SetInvalid(v)
	}
	return g
}

// Invalid 返回整组是否处于校验失败态。
func (g *RadioGroup) Invalid() bool { return g != nil && g.invalid }

// SetFieldState 实现 FieldControl: 由 Field 级联校验失败/禁用态。
func (g *RadioGroup) SetFieldState(invalid, disabled bool) {
	g.SetInvalid(invalid)
	g.SetDisabled(disabled)
}

// FieldDisabled 实现 FieldControl。
func (g *RadioGroup) FieldDisabled() bool { return g.Disabled() }

// SetFocusRingProxy 让组内所有条目的键盘焦点环由外层包裹元素代理。
func (g *RadioGroup) SetFocusRingProxy(v bool) *RadioGroup {
	if g == nil {
		return g
	}
	g.focusRingProxy = v
	for _, it := range g.items {
		it.SetFocusRingProxy(v)
	}
	return g
}

// SetSpacing 运行时修改条目间距(逻辑像素)。
func (g *RadioGroup) SetSpacing(px int32) *RadioGroup {
	if g == nil {
		return g
	}
	if px < 0 {
		px = 0
	}
	if g.spacing == px {
		return g
	}
	g.spacing = px
	g.SetSpace(g.effectiveSpacing())
	g.relayout()
	return g
}

// onItemSelected 处理条目被用户选中: 取消其它条目并通知组回调。
// 取消选中(false)事件不触发组回调(Radix 的 onValueChange 只在值变化时触发)。
//
// 同父容器里的兄弟项**不要手动取消**: 原生单选的互斥逻辑在收到"取消 B"时会
// 连带把刚选中的 A 也取消(探针实测事件 A:true → A:false, 最终全不选)。
// 只处理跨父级的条目(例如放在 Field 子容器里的项), 那边原生互斥管不到。
func (g *RadioGroup) onItemSelected(item *Radio, on bool) {
	if g.applying || !on {
		return
	}
	// 只读与否决: 原生已经先把勾选位改掉了(同父项还把上一项取消了), 这里统一还原。
	if g.readOnly || !g.allowChange(item.value) {
		g.restoreCommitted(item)
		return
	}
	g.committed = item.value
	g.syncSelection(item)
	if g.cb != nil {
		g.cb(item.value)
	}
}

// syncSelection 保证组内只有 keep 处于选中: 同父项已由原生互斥处理,
// 只把**其它父级**里仍然选中的条目取消。
func (g *RadioGroup) syncSelection(keep *Radio) {
	if keep == nil {
		return
	}
	keepParent := xc.XWidget_GetParentEle(keep.Handle)
	for _, it := range g.items {
		if it != keep && it.Selected() && xc.XWidget_GetParentEle(it.Handle) != keepParent {
			it.SetSelected(false)
		}
	}
}

// onItemKeyDown 处理组内键盘导航(条目自己的 KeyDown 只负责空格)。
func (g *RadioGroup) onItemKeyDown(item *Radio, wParam uintptr, pbHandled *bool) int {
	if g.disabled || item == nil || !item.IsEnable() {
		return 0
	}
	const (
		vkHome  = 0x24
		vkEnd   = 0x23
		vkLeft  = 0x25
		vkUp    = 0x26
		vkRight = 0x27
		vkDown  = 0x28
	)
	var next int
	switch wParam {
	case vkLeft, vkUp:
		next = g.nextEnabled(g.index(item), -1)
	case vkRight, vkDown:
		next = g.nextEnabled(g.index(item), 1)
	case vkHome:
		next = g.nextEnabled(-1, 1)
	case vkEnd:
		next = g.nextEnabled(len(g.items), -1)
	default:
		return 0
	}
	if next < 0 || next >= len(g.items) {
		return 0
	}
	*pbHandled = true
	xui.NoteKeyboard() // 方向键搬过去的焦点要画焦点框
	// 只读: 方向键只搬焦点, 不改组值(上游 readOnly 的语义是不让选, 焦点仍可移动)
	if !g.readOnly {
		g.items[next].setSelectedNotify(true)
	}
	focusRadio(g.items[next].Handle)
	return 0
}

func (g *RadioGroup) index(r *Radio) int {
	for i, it := range g.items {
		if it == r {
			return i
		}
	}
	return -1
}

func (g *RadioGroup) nextEnabled(from, dir int) int {
	enabled := make([]bool, len(g.items))
	for i, it := range g.items {
		enabled[i] = it.IsEnable()
	}
	return radioNextEnabled(enabled, from, dir)
}

func (g *RadioGroup) relayout() {
	if g == nil {
		return
	}
	if p := g.GetParentEle(); p != 0 {
		xc.XEle_AdjustLayout(p)
	} else {
		g.AdjustLayout()
	}
}

// radioNextEnabled 在 enabled 里从 from 出发按 dir 找下一个可用项(循环)。
// from 允许越界: -1 表示从第一项之前开始, len 表示从最后一项之后开始(反向)。
func radioNextEnabled(enabled []bool, from, dir int) int {
	n := len(enabled)
	if n == 0 || dir == 0 {
		return -1
	}
	idx := from
	if idx < 0 {
		idx = -1
	} else if idx >= n {
		idx = n
	}
	for i := 0; i < n; i++ {
		idx = ((idx+dir)%n + n) % n
		if enabled[idx] {
			return idx
		}
	}
	return -1
}

// focusRadio 把键盘焦点搬到条目上。必须推迟到消息循环: 在 KeyDown 回调里同步
// SetFocusEle 会被当前按键的默认焦点导航覆盖(实测落到下一个条目上, 同 Menubar)。
func focusRadio(hEle int) {
	if hEle == 0 {
		return
	}
	app.AfterFunc(0, func() {
		if hWindow := xc.XWidget_GetHWINDOW(hEle); hWindow != 0 {
			xc.XWnd_SetFocusEle(hWindow, hEle)
		}
	})
}
