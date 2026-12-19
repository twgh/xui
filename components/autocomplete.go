package ui

import (
	"github.com/twgh/xcgui/app"
	"github.com/twgh/xcgui/xc"
	"github.com/twgh/xcgui/xcc"
	"github.com/twgh/xui"
)

// AutoComplete 自动完成输入框 —— 带建议列表的自由文本输入框:
// 输入文字本身就是值, 下拉只作辅助输入(不要求从候选中选择); 输入即过滤、
// 选中建议回填输入框、默认高亮首项。
//
// 与 Combobox 的区别: Combobox 的输入形态要求从条目里选中(关闭 / 失焦恢复
// 已选标签), 可编辑形态接受任意文字但不做搜索; AutoComplete 兼得两者 ——
// 值始终是输入框文本, 失焦 / Esc 不回退输入, 候选只是建议。
//
// 实现复用 Combobox 的弹层 / 条目 / 滚动 / 裸 Edit 过滤(内部 suggest 分支),
// 视觉与 Combobox 输入形态 / 弹层一致, 但不画下拉箭头, 清除钮只在有文字且
// 悬停 / 聚焦时显示; 选中建议后先收起, 再次悬停 / 点击 / 输入时出现.
//
// 事件契约:
//   - 键入: OnChange(value)(文本变化时) + OnSearch(value);
//   - 选中建议(点击 / Enter): OnSelect(item) + OnChange(value)(文本变化时), 不触发 OnSearch;
//   - 清除钮: OnChange("") + OnClear, 不触发 OnSearch;
//   - SetValue 程序化写入不触发任何回调。
type AutoComplete struct {
	*Combobox
	changes  []func(value string)
	searches []func(value string)
	selects  []func(item SelectItem)
	clears   []func()
	opens    []func(open bool)
	focuses  []func()
	blurs    []func()
}

type autoCompleteConfig struct {
	groups        []SelectGroup
	value         string
	placeholder   string
	emptyText     string
	filter        func(input string, item SelectItem) bool
	filterOff     bool
	autoHighlight bool
	backfill      bool
	clear         bool
	defaultOpen   bool
	popupWidth    int32
	size          SelectSize
	invalid       bool
	disabled      bool
}

// AutoCompleteOption 自动完成配置项。
type AutoCompleteOption func(*autoCompleteConfig)

// WithAutoCompleteItems 设置平铺建议条目(复用 SelectItem: Value 是回填输入框与
// OnChange 的文本, Text 只作弹层显示, 为空回落 Value)。
func WithAutoCompleteItems(items []SelectItem) AutoCompleteOption {
	return func(c *autoCompleteConfig) {
		c.groups = []SelectGroup{{Items: items}}
	}
}

// WithAutoCompleteGroups 设置分组建议条目(候选不必填满输入框, 分组用于确定类目场景)。
func WithAutoCompleteGroups(groups []SelectGroup) AutoCompleteOption {
	return func(c *autoCompleteConfig) { c.groups = groups }
}

// WithAutoCompleteValue 设置初始文本(对应 antd 的 defaultValue / value)。
func WithAutoCompleteValue(s string) AutoCompleteOption {
	return func(c *autoCompleteConfig) { c.value = s }
}

// WithAutoCompletePlaceholder 设置占位文本。
func WithAutoCompletePlaceholder(s string) AutoCompleteOption {
	return func(c *autoCompleteConfig) { c.placeholder = s }
}

// WithAutoCompleteEmptyText 设置过滤到 0 条时的空态文案(对应 notFoundContent),
// 默认 "没有找到结果。"。
func WithAutoCompleteEmptyText(s string) AutoCompleteOption {
	return func(c *autoCompleteConfig) { c.emptyText = s }
}

// WithAutoCompleteFilter 自定义过滤规则(对应 filterOption 函数)。input 是当前原始输入,
// item 是候选; 返回 true 保留。未设置时默认大小写不敏感包含匹配 Value / Text。
func WithAutoCompleteFilter(fn func(input string, item SelectItem) bool) AutoCompleteOption {
	return func(c *autoCompleteConfig) {
		c.filter = fn
		c.filterOff = false
	}
}

// WithAutoCompleteFilterOff 关闭内置过滤(对应 filterOption=false): 候选由 OnSearch /
// SetItems 决定, 适合返回与输入无关的精确类目。
func WithAutoCompleteFilterOff() AutoCompleteOption {
	return func(c *autoCompleteConfig) {
		c.filterOff = true
		c.filter = nil
	}
}

// WithAutoCompleteAutoHighlight 打开 / 过滤后是否默认高亮首项(对应
// defaultActiveFirstOption, 默认 true)。关闭后不预亮, 由 ↓ / 悬停点亮。
func WithAutoCompleteAutoHighlight(on bool) AutoCompleteOption {
	return func(c *autoCompleteConfig) { c.autoHighlight = on }
}

// WithAutoCompleteBackfill 开启 backfill(默认 false): 键盘 ↑↓ 高亮时把该条目的 Value
// 临时回填进输入框(不触发回调、不重过滤); Enter 才落值, Esc / 关闭恢复原输入。
func WithAutoCompleteBackfill() AutoCompleteOption {
	return func(c *autoCompleteConfig) { c.backfill = true }
}

// WithAutoCompleteClear 显示清除钮(对应 allowClear, 默认 false): 有文字且悬停 /
// 聚焦时显示 ×, 选中建议后先收起直到再次悬停 / 点击 / 输入; 点击清空文字、收起弹层,
// 焦点留在输入框。
func WithAutoCompleteClear() AutoCompleteOption {
	return func(c *autoCompleteConfig) { c.clear = true }
}

// WithAutoCompleteDefaultOpen 初始即展开建议(对应 defaultOpen)。
func WithAutoCompleteDefaultOpen() AutoCompleteOption {
	return func(c *autoCompleteConfig) { c.defaultOpen = true }
}

// WithAutoCompletePopupWidth 固定弹层宽度(像素; 对应 popupMatchSelectWidth 传数值)。
// 0 表示默认: 不低于触发区宽(至少 200), 内容更宽则加宽。
func WithAutoCompletePopupWidth(px int32) AutoCompleteOption {
	return func(c *autoCompleteConfig) { c.popupWidth = px }
}

// WithAutoCompleteSize 设置输入框尺寸档(默认 32 / sm 28)。
func WithAutoCompleteSize(s SelectSize) AutoCompleteOption {
	return func(c *autoCompleteConfig) { c.size = s }
}

// WithAutoCompleteInvalid 初始即校验失败态(destructive 边框 + 红环)。
func WithAutoCompleteInvalid() AutoCompleteOption {
	return func(c *autoCompleteConfig) { c.invalid = true }
}

// WithAutoCompleteDisabled 初始即禁用。
func WithAutoCompleteDisabled() AutoCompleteOption {
	return func(c *autoCompleteConfig) { c.disabled = true }
}

// NewAutoComplete 创建自动完成输入框。cy 传 0 用尺寸档高度(32 / 28);
// cx 传 0 按最小宽 200 起(可用 FitWidth 按内容重新量宽)。
func NewAutoComplete(x, y, cx, cy int32, hParent int, opts ...AutoCompleteOption) *AutoComplete {
	cfg := &autoCompleteConfig{
		autoHighlight: true,
		emptyText:     comboboxEmptyText,
	}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	cbOpts := []ComboboxOption{
		WithComboboxInput(),
		WithComboboxPlaceholder(cfg.placeholder),
		WithComboboxEmptyText(cfg.emptyText),
		WithComboboxAutoHighlight(cfg.autoHighlight),
		WithComboboxSize(cfg.size),
	}
	if cfg.groups != nil {
		cbOpts = append(cbOpts, WithComboboxGroups(cfg.groups))
	}
	if cfg.invalid {
		cbOpts = append(cbOpts, WithComboboxInvalid())
	}
	if cfg.disabled {
		cbOpts = append(cbOpts, WithComboboxDisabled())
	}
	if cfg.clear {
		cbOpts = append(cbOpts, WithComboboxClear())
	}
	cb := NewCombobox(x, y, cx, cy, hParent, cbOpts...)
	if cb == nil {
		return nil
	}
	cb.suggest = true
	cb.watchSuggestHost()
	cb.suggestFilter = cfg.filter
	cb.suggestFilterOff = cfg.filterOff
	cb.suggestBackfill = cfg.backfill
	cb.suggestPopupW = cfg.popupWidth
	cb.placeholder = cfg.placeholder

	ac := &AutoComplete{Combobox: cb}
	cb.suggestOnChange = ac.emitChange
	cb.suggestOnSearch = ac.emitSearch
	cb.suggestOnSelect = ac.emitSelect
	cb.suggestOnClear = ac.emitClear
	cb.suggestOnOpenChange = ac.emitOpenChange
	cb.suggestOnFocus = ac.emitFocus
	cb.suggestOnBlur = ac.emitBlur

	// 初始文本在 suggest 模式生效之后写, 不触发回调 / 过滤。
	cb.suggestValue = cfg.value
	cb.query = cfg.value
	cb.suggestSetEditText(cfg.value)
	cb.invalidateTriggerHits()
	cb.Redraw(false)
	if cx <= 0 {
		ac.FitWidth()
	}
	if cfg.defaultOpen {
		app.AfterFunc(0, func() {
			if cb != nil && xc.XC_IsHXCGUI(cb.Handle, xcc.XC_ELE) {
				ac.Open()
			}
		})
	}
	return ac
}

func (ac *AutoComplete) emitChange(v string) {
	if ac == nil {
		return
	}
	for _, fn := range ac.changes {
		fn(v)
	}
}

func (ac *AutoComplete) emitSearch(v string) {
	if ac == nil {
		return
	}
	for _, fn := range ac.searches {
		fn(v)
	}
}

func (ac *AutoComplete) emitSelect(it SelectItem) {
	if ac == nil {
		return
	}
	for _, fn := range ac.selects {
		fn(it)
	}
}

func (ac *AutoComplete) emitClear() {
	if ac == nil {
		return
	}
	for _, fn := range ac.clears {
		fn()
	}
}

func (ac *AutoComplete) emitOpenChange(open bool) {
	if ac == nil {
		return
	}
	for _, fn := range ac.opens {
		fn(open)
	}
}

func (ac *AutoComplete) emitFocus() {
	if ac == nil {
		return
	}
	for _, fn := range ac.focuses {
		fn()
	}
}

func (ac *AutoComplete) emitBlur() {
	if ac == nil {
		return
	}
	for _, fn := range ac.blurs {
		fn()
	}
}

// Value 返回当前输入框文本(自由输入值)。
func (ac *AutoComplete) Value() string {
	if ac == nil || ac.Combobox == nil {
		return ""
	}
	return ac.Combobox.suggestValue
}

// SetValue 程序化设置输入文本, 不触发 OnChange / OnSearch / OnSelect。
func (ac *AutoComplete) SetValue(s string) *AutoComplete {
	if ac != nil && ac.Combobox != nil {
		ac.Combobox.suggestApplyValue(s)
	}
	return ac
}

// SetItems 替换为平铺建议条目(丢弃旧行并重建; 弹层开着时保持打开并重算)。
func (ac *AutoComplete) SetItems(items []SelectItem) *AutoComplete {
	if ac != nil && ac.Combobox != nil {
		ac.Combobox.SetItems(items)
	}
	return ac
}

// SetGroups 替换为分组建议条目。
func (ac *AutoComplete) SetGroups(groups []SelectGroup) *AutoComplete {
	if ac != nil && ac.Combobox != nil {
		ac.Combobox.SetGroups(groups)
	}
	return ac
}

// Open 打开建议弹层。原始候选为空时为空操作(同 antd AutoComplete FAQ)。
func (ac *AutoComplete) Open() *AutoComplete {
	if ac != nil && ac.Combobox != nil {
		ac.Combobox.Open()
	}
	return ac
}

// Close 关闭建议弹层(保留输入文本; backfill 临时回填会还原)。
func (ac *AutoComplete) Close() *AutoComplete {
	if ac != nil && ac.Combobox != nil {
		ac.Combobox.Close()
	}
	return ac
}

// IsOpen 返回建议弹层是否打开。
func (ac *AutoComplete) IsOpen() bool {
	return ac != nil && ac.Combobox != nil && ac.Combobox.IsOpen()
}

// OnChange 注册文本变化回调(键入 / 选中回填 / 清除导致值实际变化时)。
func (ac *AutoComplete) OnChange(fn func(value string)) *AutoComplete {
	if ac != nil && fn != nil {
		ac.changes = append(ac.changes, fn)
	}
	return ac
}

// OnSearch 注册搜索词回调: 只在用户键入时触发(选中建议 / 清空不触发)。
func (ac *AutoComplete) OnSearch(fn func(value string)) *AutoComplete {
	if ac != nil && fn != nil {
		ac.searches = append(ac.searches, fn)
	}
	return ac
}

// OnSelect 注册选中建议回调(点击或 Enter 选中).
func (ac *AutoComplete) OnSelect(fn func(item SelectItem)) *AutoComplete {
	if ac != nil && fn != nil {
		ac.selects = append(ac.selects, fn)
	}
	return ac
}

// OnClear 注册点击清除钮的回调(不触发 OnSearch).
func (ac *AutoComplete) OnClear(fn func()) *AutoComplete {
	if ac != nil && fn != nil {
		ac.clears = append(ac.clears, fn)
	}
	return ac
}

// OnOpenChange 注册建议弹层开合回调(只在状态真正变化时触发).
func (ac *AutoComplete) OnOpenChange(fn func(open bool)) *AutoComplete {
	if ac != nil && fn != nil {
		ac.opens = append(ac.opens, fn)
	}
	return ac
}

// OnFocus 注册获得焦点回调.
func (ac *AutoComplete) OnFocus(fn func()) *AutoComplete {
	if ac != nil && fn != nil {
		ac.focuses = append(ac.focuses, fn)
	}
	return ac
}

// OnBlur 注册失去焦点回调.
func (ac *AutoComplete) OnBlur(fn func()) *AutoComplete {
	if ac != nil && fn != nil {
		ac.blurs = append(ac.blurs, fn)
	}
	return ac
}

// SetInvalid 设置/清除校验失败态.
func (ac *AutoComplete) SetInvalid(v bool) *AutoComplete {
	if ac != nil && ac.Combobox != nil {
		ac.Combobox.SetInvalid(v)
	}
	return ac
}

// Invalid 返回当前是否处于校验失败态.
func (ac *AutoComplete) Invalid() bool {
	return ac != nil && ac.Combobox != nil && ac.Combobox.Invalid()
}

// SetDisabled 禁用/启用输入框(禁用时一并收起弹层).
func (ac *AutoComplete) SetDisabled(v bool) *AutoComplete {
	if ac != nil && ac.Combobox != nil {
		ac.Combobox.SetDisabled(v)
	}
	return ac
}

// Disabled 返回是否禁用.
func (ac *AutoComplete) Disabled() bool {
	return ac == nil || ac.Combobox == nil || ac.Combobox.Disabled()
}

// SetFieldState 实现 FieldControl: 由 Field 级联校验失败 / 禁用态.
func (ac *AutoComplete) SetFieldState(invalid, disabled bool) {
	if ac == nil || ac.Combobox == nil {
		return
	}
	ac.Combobox.SetInvalid(invalid)
	ac.Combobox.SetDisabled(disabled)
}

// FieldDisabled 实现 FieldControl.
func (ac *AutoComplete) FieldDisabled() bool { return ac.Disabled() }

// FieldValue 实现 FieldValueProvider: 返回当前输入文本(空串判空).
func (ac *AutoComplete) FieldValue() string { return ac.Value() }

// FitWidth 按当前文字 / 占位符重新量宽(最小 200).
func (ac *AutoComplete) FitWidth() *AutoComplete {
	if ac == nil || ac.Combobox == nil {
		return ac
	}
	t := xui.Current()
	text := ac.Value()
	if text == "" {
		text = ac.placeholder
	}
	w := comboboxInputPadL + comboboxInputPadR + xui.TextWidth(text, xui.FontHandle(t.FontDefault))
	if w < 200 {
		w = 200
	}
	ac.SetWidth(w)
	ac.Redraw(false)
	return ac
}
