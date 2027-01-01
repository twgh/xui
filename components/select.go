package ui

import (
	"math"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/twgh/xcgui/widget"
	"github.com/twgh/xcgui/window"
	"github.com/twgh/xcgui/xc"
	"github.com/twgh/xcgui/xcc"
	"github.com/twgh/xui"
	"github.com/twgh/xui/icons"
)

// Select 独立下拉选择框, 对应 shadcn select.tsx(radix Select, item-aligned 定位) +
// 借鉴 Ant Design Select 的多选 / 标签 / 搜索 / 清除 / 加载 / 前后缀语义:
//   - 触发区: 与 NativeComboBox / Combobox 同一套视觉(border-input / focus-visible 环 /
//     invalid / 暗色 bg-input/30 悬停加深) + 可选 prefix 图标/文字、suffix 图标/文字、
//     清除钮(有值悬停/聚焦时替代箭头)、loading 旋转图标; 未选择时显示占位符;
//   - 多选 / 标签: 触发区 chips(可 × 移除, 超宽 / maxTagCount 折叠 +N, 退格删末尾),
//     条目右侧 check 标出全部选中项, 点击 / Enter / Space 切换且弹层保持打开;
//   - 搜索: 触发区上一枚透明原生 Edit(输入法 / 选区 / 粘贴原生), 输入即过滤(默认匹配
//     Text / Value, 可自定义 / 限定字段 / 关闭 / 排序), 空态显示"没有找到结果。";
//     搜索时弹层非激活, 焦点留在 Edit, 键盘由 Edit 处理;
//   - 弹层: 自建阴影窗(popoverPanel) + ScrollArea, 条目自绘(图标 / 禁用 / 分组标签 /
//     分隔线 / 选中 check), item-aligned 或常规锚定(side/align/offset);
//   - 焦点: Focus/Blur 方法 + OnFocus/OnBlur 逻辑焦点回调(弹层打开不算失焦)。
type Select struct {
	*widget.Button
	groups      []SelectGroup
	customs     []SelectItem // tags 模式创建的标签(参与候选 / 回显)
	flat        []*selectRow
	value       string
	values      []string // 多选值(按选择顺序)
	multiple    bool
	tags        bool
	maxCount    int
	maxTagCount int
	placeholder string
	size        SelectSize
	invalid     bool
	disabled    bool
	readOnly    bool
	valueText   func(item SelectItem) string // 触发区文字格式化, nil = 用条目文字
	// noHoverHl: 鼠标悬停不把条目高亮成"当前项"底色(Base UI Root 的 highlightItemOnHover=false)。
	noHoverHl bool
	// 弹层定位(Base UI SelectContent 的 Positioner 参数): alignItem 为 true 时走
	// item-aligned(盖住触发区、选中项对位), 为 false 时按 side/align/间距常规锚定。
	alignItem    bool
	alignItemSet bool
	side         PopoverSide
	sideSet      bool
	align        PopoverAlign
	alignSet     bool
	sideOffset   int32
	alignOffset  int32
	popupW       int32
	// 搜索 / 标签 / 分词
	search       bool
	searchSet    bool
	searchQuery  string
	filterFn     func(input string, item SelectItem) bool
	filterOff    bool
	filterProps  []string
	filterSortFn func(a, b SelectItem, search string) int
	tokenSeps    []string
	tokenizeFn   func(input string) []string
	edit         *widget.Edit
	suppressEdit bool
	rowsDirty    bool
	builtQuery   string // 当前 flat / 行控件对应的搜索词(查询变化后需重建)
	// 清除 / 加载 / 前后缀
	clearOn    bool
	hoverClear bool
	hoverChip  int32
	loading    bool
	prefixIcon string
	prefixText string
	suffixIcon string
	suffixText string
	emptyText  string
	// 高亮与键盘
	defaultActiveFirst bool
	typeBuf            string
	typeAt             time.Time
	typePrev           int32
	typeMatch          int32
	rapidCycle         bool
	hoverIdx           int32
	active             int32
	pendingScroll      int32
	// 焦点(逻辑焦点: 弹层打开期间不算失焦)
	keepFocusClose bool
	focusActive    bool
	// chips 命中块(触发区坐标)
	chipHits  []selectChipHit
	hitsW     int32
	hitsH     int32
	hitsValid bool
	// 弹层
	panel   *popoverPanel
	scroll  *ScrollArea
	rows    *widget.LayoutEle
	built   bool
	hWindow int // 挂窗口级 KeyDown 的宿主窗口(方向键不能被框架拿去切焦点)
	keyID   int
	// 回调
	changes     []func(item SelectItem)
	changeItems []func(items []SelectItem)
	selects     []func(item SelectItem)
	deselects   []func(item SelectItem)
	clears      []func()
	searches    []func(query string)
	opens       []func(open bool)
	focusCbs    []func()
	blurCbs     []func()
	activeCbs   []func(item SelectItem)
}

type selectRowKind int32

const (
	selectRowItem selectRowKind = iota
	selectRowLabel
	selectRowSep
	selectRowEmpty
)

// selectRow 弹层里的一行: 条目(自绘按钮 / Element)/分组标签/分隔线/空态。
type selectRow struct {
	kind   selectRowKind
	item   SelectItem
	btn    *widget.Button
	ele    *widget.Element
	idx    int32 // 在 flat 里的下标(悬停判定用)
	top    int32 // 相对滚动内容顶部的 y
	seq    int32 // 可聚焦条目的序号(键盘导航用), 非条目 = -1
	create bool  // tags 模式的新建行
}

// selectChipHit 是触发区里一个 chip 的矩形与移除钮命中块(value 为空 = 溢出 "+N" 标记)。
type selectChipHit struct {
	label string
	value string
	hasX  bool
	rc    xc.RECT
	x     xc.RECT
}

const (
	selectEmptyH int32 = 40
	// chips 几何(逻辑像素), 同 Combobox / Cascader:
	// chip 高 21、text-xs(12)、rounded-sm、px-1.5(6)、gap 4、× 12(命中 16)。
	selectChipH     int32 = 21
	selectChipsPad  int32 = 4
	selectChipPad   int32 = 6
	selectChipGap   int32 = 4
	selectChipXSz   int32 = 12
	selectChipXHit  int32 = 16
	selectChipTrk   int32 = 30 // 右侧箭头 / 清除钮 / 加载图标的默认预留宽
	selectSearchMin int32 = 56 // 多选搜索形态给 Edit 预留的最小输入宽
	selectClearSz   int32 = 24
)

const selectEmptyText = "没有找到结果。"

// SelectOption 下拉框配置项。
type SelectOption func(*Select)

func selectBoolOpt(on []bool, def bool) bool {
	if len(on) == 0 {
		return def
	}
	return on[0]
}

// WithSelectPlaceholder 设置未选择时的占位文本。
func WithSelectPlaceholder(s string) SelectOption {
	return func(s2 *Select) { s2.placeholder = s }
}

// WithSelectSize 设置触发区尺寸(sm = h-7 = 28)。
func WithSelectSize(s SelectSize) SelectOption {
	return func(s2 *Select) { s2.size = s }
}

// WithSelectItems 设置平铺条目(无分组)。
func WithSelectItems(items []SelectItem) SelectOption {
	return func(s2 *Select) { s2.groups = []SelectGroup{{Items: items}} }
}

// WithSelectGroups 设置分组条目(组间自动加分隔线)。
func WithSelectGroups(groups []SelectGroup) SelectOption {
	return func(s2 *Select) { s2.groups = groups }
}

// WithSelectValue 设置初始选中值(按 SelectItem.Value 匹配)。
func WithSelectValue(v string) SelectOption {
	return func(s2 *Select) { s2.value = v }
}

// WithSelectValues 设置多选初始值(多选 / 标签模式按 SelectItem.Value 匹配)。
func WithSelectValues(vs ...string) SelectOption {
	return func(s2 *Select) { s2.values = append([]string(nil), vs...) }
}

// WithSelectMultiple 多选模式: 点击条目切换选中并保持弹层打开, 触发区用 chips 展示。
func WithSelectMultiple() SelectOption {
	return func(s2 *Select) { s2.multiple = true }
}

// WithSelectTags 标签模式(隐含多选): 可在搜索框输入任意文本创建新标签。
func WithSelectTags() SelectOption {
	return func(s2 *Select) { s2.tags = true; s2.multiple = true }
}

// WithSelectMaxCount 多选最多可选条目数(<=0 不限制); 达到上限后未选项禁止选中。
func WithSelectMaxCount(n int) SelectOption {
	return func(s2 *Select) { s2.maxCount = n }
}

// WithSelectMaxTagCount 触发区最多同时显示的 chip 数(<=0 按宽度自适应); 其余折叠为 +N。
func WithSelectMaxTagCount(n int) SelectOption {
	return func(s2 *Select) { s2.maxTagCount = n }
}

// WithSelectInvalid 设置校验失败态(aria-invalid)。
func WithSelectInvalid() SelectOption {
	return func(s2 *Select) { s2.invalid = true }
}

// WithSelectDisabled 禁用触发区。
func WithSelectDisabled() SelectOption {
	return func(s2 *Select) { s2.disabled = true }
}

// WithSelectReadOnly 只读(Base UI Select Root 的 readOnly): 弹层仍可打开、条目仍可
// 高亮浏览, 但选不进去 —— 触发区不置灰, 与禁用态区分开。
func WithSelectReadOnly() SelectOption {
	return func(s2 *Select) { s2.readOnly = true }
}

// WithSelectValueText 自定义触发区显示文字(对应 Base UI 的 `<Select.Value>` 传函数):
// 用于加前缀/单位或把条目多个字段拼起来, 弹层条目本身仍显示各自的 Text。
// 传 nil 恢复默认(条目 Text, 空则回落 Value)。
func WithSelectValueText(fn func(item SelectItem) string) SelectOption {
	return func(s2 *Select) { s2.valueText = fn }
}

// WithSelectHighlightOnHover 设置鼠标悬停条目时是否把它画成"当前高亮"底色
// (对应 Base UI Select Root 的 highlightItemOnHover, 默认 true)。
//
// 关闭后鼠标悬停**不产生任何视觉反馈**(既不搬高亮也不画淡底), 高亮只由键盘与
// 初始选中项决定 —— 适合"鼠标只用来指, 选中态完全由键盘决定"的场景。
// 运行时切换用 SetHighlightOnHover。
func WithSelectHighlightOnHover(on bool) SelectOption {
	return func(s2 *Select) { s2.noHoverHl = !on }
}

// WithSelectAlignItem 设置 item-aligned 定位(对应 Base UI 的 alignItemWithTrigger):
// 弹层盖住触发区、选中项正对触发区。不可搜索的单选默认 true; 多选 / 标签 / 可搜索单选
// 默认 false(常规锚定下方起始对齐, 触发区里的搜索输入不被弹层遮挡), 显式设置优先。
// false 时按 side / align / sideOffset / alignOffset 常规锚定(下方优先、放不下翻转)。
func WithSelectAlignItem(on bool) SelectOption {
	return func(s2 *Select) { s2.alignItem = on; s2.alignItemSet = true }
}

// WithSelectSide 设置常规锚定时弹层相对触发区的方位(默认 PopoverSideBottom)。
// alignItem 为 true 时不生效。
func WithSelectSide(side PopoverSide) SelectOption {
	return func(s2 *Select) { s2.side = side; s2.sideSet = true }
}

// WithSelectAlign 设置常规锚定时弹层与触发区在交叉轴上的对齐
// (单选默认 PopoverAlignCenter, 多选 / 标签默认 PopoverAlignStart)。
// alignItem 为 true 时不生效。
func WithSelectAlign(align PopoverAlign) SelectOption {
	return func(s2 *Select) { s2.align = align; s2.alignSet = true }
}

// WithSelectSideOffset 设置常规锚定时与触发区的间距(默认 4, 对应 Base UI 的 sideOffset)。
// alignItem 为 true 时不生效。
func WithSelectSideOffset(px int32) SelectOption {
	return func(s2 *Select) { s2.sideOffset = px }
}

// WithSelectAlignOffset 设置常规锚定时沿交叉轴的偏移(默认 0, 对应 alignOffset):
// 上下方位正数向右, 左右方位正数向下。alignItem 为 true 时不生效。
func WithSelectAlignOffset(px int32) SelectOption {
	return func(s2 *Select) { s2.alignOffset = px }
}

// WithSelectPopupWidth 固定弹层宽度(px, <=0 恢复默认: max(触发区宽, 144))。
func WithSelectPopupWidth(px int32) SelectOption {
	return func(s2 *Select) { s2.popupW = px }
}

// WithSelectSearch 开启 / 关闭触发区搜索(单选默认关, 多选 / 标签默认开)。
// 不传参数 = 开启; 传 false = 显式关闭(多选 / 标签也可关掉搜索输入)。
func WithSelectSearch(on ...bool) SelectOption {
	return func(s2 *Select) { s2.search = selectBoolOpt(on, true); s2.searchSet = true }
}

// WithSelectFilter 自定义过滤函数(对应 showSearch.filterOption 函数形态):
// input 是当前搜索词, item 是候选条目, 返回 true 表示保留。
func WithSelectFilter(fn func(input string, item SelectItem) bool) SelectOption {
	return func(s2 *Select) { s2.filterFn = fn }
}

// WithSelectFilterOff 关闭内置过滤(对应 filterOption=false): 搜索不隐藏任何条目,
// 由 OnSearch + SetItems 自行决定候选。
func WithSelectFilterOff() SelectOption {
	return func(s2 *Select) { s2.filterOff = true }
}

// WithSelectOptionFilterProp 设置搜索匹配的字段(对应 showSearch.optionFilterProp):
// "label" / "text" / "children" 匹配条目显示文字, "value" 匹配条目值。
// 不传默认同时匹配 Text 与 Value。
func WithSelectOptionFilterProp(props ...string) SelectOption {
	return func(s2 *Select) { s2.filterProps = append([]string(nil), props...) }
}

// WithSelectFilterSort 搜索时对过滤结果排序(对应 showSearch.filterSort):
// 返回负数表示 a 排在 b 前。只在有关键词时对每组可见条目做稳定排序。
func WithSelectFilterSort(fn func(a, b SelectItem, search string) int) SelectOption {
	return func(s2 *Select) { s2.filterSortFn = fn }
}

// WithSelectTokenSeparators 自动分词的分隔符(仅多选 / 标签, 对应 tokenSeparators):
// 输入或粘贴含分隔符的文本时按分隔符拆成多个 token 批量选中 / 创建标签。
func WithSelectTokenSeparators(seps ...string) SelectOption {
	return func(s2 *Select) { s2.tokenSeps = append([]string(nil), seps...) }
}

// WithSelectTokenize 自定义分词函数(对应 tokenSeparators 函数形态, 6.5.0):
// 收到当前输入文本, 返回拆分后的 token 列表。
func WithSelectTokenize(fn func(input string) []string) SelectOption {
	return func(s2 *Select) { s2.tokenizeFn = fn }
}

// WithSelectDefaultActiveFirst 是否默认高亮第一个选项(对应 defaultActiveFirstOption,
// 默认 true)。关闭后无选中值时打开不高亮任何行, 由 ↓ / Home / 悬停点亮。
func WithSelectDefaultActiveFirst(on bool) SelectOption {
	return func(s2 *Select) { s2.defaultActiveFirst = on }
}

// WithSelectNotFound 设置过滤无结果时的空态文案(默认"没有找到结果。")。
func WithSelectNotFound(s string) SelectOption {
	return func(s2 *Select) { s2.emptyText = s }
}

// WithSelectClear 是否显示清除按钮(对应 allowClear, 默认关; 不传参数 = 开)。
// 有值且触发区悬停 / 键盘聚焦时右侧箭头切为 ×, 点击清空并触发 OnClear。
func WithSelectClear(on ...bool) SelectOption {
	return func(s2 *Select) { s2.clearOn = selectBoolOpt(on, true) }
}

// WithSelectLoading 加载中状态(对应 loading): 触发区右侧显示旋转的 loader-circle。
func WithSelectLoading(on ...bool) SelectOption {
	return func(s2 *Select) { s2.loading = selectBoolOpt(on, true) }
}

// WithSelectPrefixIcon 触发区内容左侧的 16px 前置图标(lucide 24 网格 path)。
func WithSelectPrefixIcon(icon string) SelectOption {
	return func(s2 *Select) { s2.prefixIcon = icon }
}

// WithSelectPrefixText 触发区内容左侧的前置文字(muted 色)。
func WithSelectPrefixText(s string) SelectOption {
	return func(s2 *Select) { s2.prefixText = s }
}

// WithSelectSuffixIcon 用自定义 16px 图标替代右侧默认 chevron-down。
func WithSelectSuffixIcon(icon string) SelectOption {
	return func(s2 *Select) { s2.suffixIcon = icon }
}

// WithSelectSuffixText 用自定义文字替代右侧默认 chevron-down。
func WithSelectSuffixText(s string) SelectOption {
	return func(s2 *Select) { s2.suffixText = s }
}

// WithSelectOnChange 初始注册 OnChange(单选选中 / 清除时回传条目; 多选请用 OnChangeItems)。
func WithSelectOnChange(fn func(item SelectItem)) SelectOption {
	return func(s2 *Select) { s2.OnChange(fn) }
}

// WithSelectOnChangeItems 初始注册 OnChangeItems(当前全部选中快照, 任意值变化都回调)。
func WithSelectOnChangeItems(fn func(items []SelectItem)) SelectOption {
	return func(s2 *Select) { s2.OnChangeItems(fn) }
}

// WithSelectOnSelect 初始注册 OnSelect。
func WithSelectOnSelect(fn func(item SelectItem)) SelectOption {
	return func(s2 *Select) { s2.OnSelect(fn) }
}

// WithSelectOnDeselect 初始注册 OnDeselect。
func WithSelectOnDeselect(fn func(item SelectItem)) SelectOption {
	return func(s2 *Select) { s2.OnDeselect(fn) }
}

// WithSelectOnClear 初始注册 OnClear。
func WithSelectOnClear(fn func()) SelectOption {
	return func(s2 *Select) { s2.OnClear(fn) }
}

// WithSelectOnSearch 初始注册 OnSearch。
func WithSelectOnSearch(fn func(query string)) SelectOption {
	return func(s2 *Select) { s2.OnSearch(fn) }
}

// WithSelectOnOpenChange 初始注册开合回调。
func WithSelectOnOpenChange(fn func(open bool)) SelectOption {
	return func(s2 *Select) { s2.OnOpenChange(fn) }
}

// WithSelectOnFocus 初始注册获得焦点回调。
func WithSelectOnFocus(fn func()) SelectOption {
	return func(s2 *Select) { s2.OnFocus(fn) }
}

// WithSelectOnBlur 初始注册失去焦点回调。
func WithSelectOnBlur(fn func()) SelectOption {
	return func(s2 *Select) { s2.OnBlur(fn) }
}

// WithSelectOnActive 初始注册高亮项变化回调。
func WithSelectOnActive(fn func(item SelectItem)) SelectOption {
	return func(s2 *Select) { s2.OnActive(fn) }
}

// selectModel 应用选项并解析默认值(拆出来便于单测; 不创建任何控件)。
func selectModel(opts ...SelectOption) *Select {
	s := &Select{
		size:               SelectSizeDefault,
		active:             -1,
		hoverIdx:           -1,
		hoverChip:          -1,
		alignItem:          true,
		side:               PopoverSideBottom,
		align:              PopoverAlignCenter,
		sideOffset:         4,
		emptyText:          selectEmptyText,
		defaultActiveFirst: true,
	}
	for _, o := range opts {
		if o != nil {
			o(s)
		}
	}
	if s.tags {
		s.multiple = true
	}
	if !s.searchSet {
		s.search = s.multiple
	}
	if !s.alignItemSet {
		// 多选 / 标签 / 可搜索: 弹层锚在触发区下方(搜索时要能看见触发区里的输入);
		// 只有不可搜索的单选保持 item-aligned(盖住触发区、选中项对位)。
		s.alignItem = !s.multiple && !s.search
	}
	if !s.alignSet && (s.multiple || s.search) && !s.alignItem {
		s.align = PopoverAlignStart
	}
	if s.maxCount < 0 {
		s.maxCount = 0
	}
	if s.maxTagCount < 0 {
		s.maxTagCount = 0
	}
	if s.emptyText == "" {
		s.emptyText = selectEmptyText
	}
	if s.multiple {
		if len(s.values) == 0 && s.value != "" {
			s.values = []string{s.value}
		}
		s.value = ""
		s.syncValues()
	} else {
		if s.value == "" && len(s.values) > 0 {
			s.value = s.values[0]
		}
		s.values = nil
		s.syncValues()
	}
	return s
}

// NewSelect 创建下拉选择框。cx/cy 传 0: cy 用尺寸档高度, cx 按内容量宽
// (放卡片里通常配 xui.ItemFill 让它铺满)。
func NewSelect(x, y, cx, cy int32, hParent int, opts ...SelectOption) *Select {
	s := selectModel(opts...)
	if cy <= 0 {
		if s.size == SelectSizeSm {
			cy = 28
		} else {
			cy = 32
		}
	}
	btn := widget.NewButton(x, y, cx, cy, "", hParent)
	if btn == nil {
		return nil
	}
	s.Button = btn
	if cx <= 0 {
		btn.SetWidth(s.naturalWidth())
	}
	btn.EnableBkTransparent(true)
	btn.EnableDrawFocus(false) // 自绘 focus-visible 环, 关掉原生蓝框
	btn.SetTextColor(0)        // 文字自绘
	btn.AddEvent_Paint(s.onPaint)
	btn.AddEvent_LButtonUp(func(hEle int, nFlags int, pPt *xc.POINT, pbHandled *bool) int {
		if !s.IsEnable() {
			return 0
		}
		xui.NotePointerPress()
		if s.multiple && !s.readOnly {
			if i := s.chipRemoveAt(pPt.X, pPt.Y); i >= 0 && i < len(s.chipHits) {
				s.removeValue(s.chipHits[i].value, true)
				return 0
			}
		}
		if s.clearVisible() && selectInRect(selectClearRect(s.triggerRect()), pPt.X, pPt.Y) {
			s.clearValues(true)
			return 0
		}
		if s.edit != nil {
			if s.IsOpen() {
				s.Close()
				return 0
			}
			if s.panel != nil && s.panel.RecentlyClosed() {
				return 0
			}
			s.Open()
			s.focusSearchEdit()
			return 0
		}
		// 弹层开着时点触发区: 弹层先因失焦关闭(更新了 lastClose), 这里不再重开 ——
		// 否则会出现"点两次才关掉"(同 datepicker)。
		if s.panel != nil && (s.panel.IsOpen() || s.panel.RecentlyClosed()) {
			return 0
		}
		s.Open()
		return 0
	})
	btn.AddEvent_KeyDown(func(hEle int, wParam, lParam uintptr, pbHandled *bool) int {
		if !s.IsEnable() || s.edit != nil {
			return 0
		}
		switch wParam {
		case xcc.VK_Down, xcc.VK_Enter, xcc.VK_Space:
			if !s.IsOpen() && (s.panel == nil || !s.panel.RecentlyClosed()) {
				s.Open()
				*pbHandled = true
			}
		case xcc.VK_Esc:
			if s.IsOpen() {
				s.Close()
				*pbHandled = true
			}
		case xcc.VK_Backspace:
			if s.multiple && !s.readOnly && s.searchQuery == "" && len(s.values) > 0 {
				s.removeValue(s.values[len(s.values)-1], true)
				*pbHandled = true
			}
		}
		return 0
	})
	btn.AddEvent_MouseMove(func(hEle int, nFlags int, pPt *xc.POINT, pbHandled *bool) int {
		s.onTriggerMouseMove(pPt.X, pPt.Y)
		return 0
	})
	btn.AddEvent_MouseLeave(func(hEle, hEleStay int, pbHandled *bool) int {
		s.onTriggerMouseLeave()
		return 0
	})
	btn.AddEvent_SetFocus(func(hEle int, pbHandled *bool) int {
		if s.edit == nil {
			s.notifyFocus(true)
		}
		s.Redraw(false)
		return 0
	})
	btn.AddEvent_KillFocus(func(hEle int, pbHandled *bool) int {
		s.Redraw(false)
		if s.edit != nil {
			return 0
		}
		if s.panel != nil && s.panel.IsOpen() {
			return 0 // 焦点暂时落在弹层条目上, 不算离开本控件
		}
		s.notifyFocus(false)
		return 0
	})
	btn.AddEvent_Destroy(func(hEle int, pbHandled *bool) int {
		xui.Spin(hEle, false)
		if s.keyID > 0 {
			if xc.XC_IsHXCGUI(s.hWindow, xcc.XC_WINDOW) {
				if w := window.NewByHandle(s.hWindow); w != nil {
					w.RemoveEvent(xcc.WM_KEYDOWN, s.keyID)
				}
			}
			s.keyID = 0
		}
		if s.panel != nil {
			s.panel.Destroy()
		}
		s.panel, s.scroll, s.rows, s.edit = nil, nil, nil, nil
		s.flat, s.chipHits = nil, nil
		s.built = false
		return 0
	})
	if s.search {
		s.setupSearchEdit()
	}
	if s.disabled {
		s.SetDisabled(true)
	}
	xui.AttachWindow(btn.Handle)
	s.installKeys()
	return s
}

// installKeys 挂窗口级 KeyDown: 可聚焦的 Button / Edit 开了 EnableSwitchFocus(Tab 才能进入)
// 之后, xcgui 会把方向键先当成"切换焦点"并在元素回调之前执行 —— 触发区焦点时按 ↑/↓
// 会把焦点甩到同窗口其他控件上(表现为别的控件冒出焦点框)。窗口级先于元素派发且此时
// 焦点还正确, 按"焦点是不是本组件"分发并置 pbHandled 即可(同 DESIGN 第八节 152)。
func (s *Select) installKeys() {
	if s == nil || s.Button == nil {
		return
	}
	s.hWindow = xui.HostWindowOf(s.Handle)
	if s.hWindow == 0 {
		return
	}
	w := window.NewByHandle(s.hWindow)
	if w == nil {
		return
	}
	// allowAddingMultiple: 同一窗口里可能有很多个 Select。
	s.keyID = w.AddEvent_KeyDown(func(hWin int, wParam, lParam uintptr, pbHandled *bool) int {
		if s == nil || !s.IsEnable() {
			return 0
		}
		fe := xc.XWnd_GetFocusEle(hWin)
		if s.edit != nil {
			if fe != s.edit.Handle {
				return 0
			}
			return s.onSearchKeyDown(wParam, pbHandled)
		}
		if fe != s.Handle {
			return 0
		}
		return s.onTriggerKeyDown(wParam, pbHandled)
	}, true)
}

// onTriggerKeyDown 非搜索形态触发区聚焦时的窗口级键盘: 方向键 / Enter / Space / Esc / Backspace。
func (s *Select) onTriggerKeyDown(wParam uintptr, pbHandled *bool) int {
	if s == nil || s.disabled {
		return 0
	}
	switch wParam {
	case xcc.VK_Up, xcc.VK_Down:
		if !s.IsOpen() && (s.panel == nil || !s.panel.RecentlyClosed()) {
			s.Open()
		}
		*pbHandled = true // 即使弹层已开着也不让框架把方向键当切焦点
	case xcc.VK_Enter, xcc.VK_Space:
		if !s.IsOpen() && (s.panel == nil || !s.panel.RecentlyClosed()) {
			s.Open()
			*pbHandled = true
		}
	case xcc.VK_Esc:
		if s.IsOpen() {
			s.Close()
			*pbHandled = true
		}
	case xcc.VK_Backspace:
		if s.multiple && !s.readOnly && s.searchQuery == "" && len(s.values) > 0 {
			s.removeValue(s.values[len(s.values)-1], true)
			*pbHandled = true
		}
	}
	return 0
}

// setupSearchEdit 在触发区上叠一枚透明原生 Edit 承载搜索词(输入法 / 选区 / 粘贴原生)。
func (s *Select) setupSearchEdit() {
	btn := s.Button
	if btn == nil {
		s.search = false
		return
	}
	// 焦点属于 Edit: 按钮自身不进 Tab 顺序(同 Combobox 输入形态), 焦点环按 Edit 画。
	btn.EnableFocus(false)
	btn.EnableSwitchFocus(false)
	e := widget.NewEdit(0, 0, 10, btn.GetHeight(), btn.Handle)
	if e == nil {
		s.search = false
		return
	}
	s.edit = e
	e.EnableMultiLine(false)
	e.EnableBkTransparent(true)
	e.EnableDrawBorder(false).EnableDrawFocus(false)
	e.EnableAutoSelAll(false)
	e.EnableAutoShowScrollBar(false)
	if h := e.GetScrollBarHObj(); h != nil {
		h.Show(false)
	}
	if v := e.GetScrollBarVObj(); v != nil {
		v.Show(false)
	}
	e.SetBorderSize(0, 0, 0, 0)
	e.SetTextAlign(xcc.Edit_TextAlign_Flag_Left | xcc.Edit_TextAlign_Flag_Center_V)
	t := xui.Current()
	if f := xui.FontHandle(t.FontDefault); f != 0 {
		e.SetFont(f)
	}
	e.SetDefaultText("")
	s.applyEditTheme(t)
	e.AddEvent_Edit_Changed(func(hEle int, pbHandled *bool) int {
		s.onSearchChanged()
		return 0
	})
	e.AddEvent_KeyDown(func(hEle int, wParam, lParam uintptr, pbHandled *bool) int {
		return s.onSearchKeyDown(wParam, pbHandled)
	})
	e.AddEvent_LButtonDown(func(hEle int, nFlags int, pPt *xc.POINT, pbHandled *bool) int {
		xui.NotePointerPress()
		if s.disabled || s.IsOpen() {
			return 0
		}
		if s.panel != nil && s.panel.RecentlyClosed() {
			return 0
		}
		s.Open()
		return 0
	})
	e.AddEvent_SetFocus(func(hEle int, pbHandled *bool) int {
		s.notifyFocus(true)
		s.Redraw(false)
		return 0
	})
	e.AddEvent_KillFocus(func(hEle int, pbHandled *bool) int {
		if s.IsOpen() || s.searchQuery != "" {
			s.Close()
		}
		s.notifyFocus(false)
		s.Redraw(false)
		e.Redraw(false)
		return 0
	})
	e.AddEvent_MouseMove(func(hEle int, nFlags int, pPt *xc.POINT, pbHandled *bool) int {
		hover := s.clearOn && !s.readOnly && s.IsEnable() && s.triggerHasValue()
		if hover != s.hoverClear || s.hoverChip != -1 {
			s.hoverClear, s.hoverChip = hover, -1
			s.Redraw(false)
		}
		return 0
	})
	e.AddEvent_MouseLeave(func(hEle, hEleStay int, pbHandled *bool) int {
		if s.hoverClear || s.hoverChip != -1 {
			s.hoverClear, s.hoverChip = false, -1
			s.Redraw(false)
		}
		return 0
	})
	btn.AddEvent_Size(func(hEle int, nFlags xcc.AdjustLayout_, nAdjustNo uint32, pbHandled *bool) int {
		s.hitsValid = false
		s.syncSearchEdit()
		return 0
	})
	// 搜索弹层非激活窗口, 收不到"弹层失焦"信号; 点宿主窗口里触发区以外的位置时手动收起。
	if hWnd := xc.XWidget_GetHWINDOW(btn.Handle); hWnd > 0 {
		if w := window.NewByHandle(hWnd); w != nil {
			w.AddEvent_LButtonDown(func(hWindow int, nFlags uint, pPt *xc.POINT, pbHandled *bool) int {
				s.closeOnOutsidePress(hWindow, pPt)
				return 0
			})
		}
	}
	xui.OnThemeChangeFor(btn.Handle, func(t *xui.Theme) {
		s.applyEditTheme(t)
		s.Redraw(false)
	})
	s.syncSearchEdit()
}

// applyEditTheme 把主题字体 / 文字色 / 占位符色 / 插入符色下发给透明 Edit(原生 API 不吃令牌)。
func (s *Select) applyEditTheme(t *xui.Theme) {
	if s == nil || s.edit == nil || t == nil {
		return
	}
	col := t.Foreground
	ph := t.MutedForeground
	if s.disabled {
		col = col.Mix(t.Card, 0.5)
		ph = ph.Mix(t.Card, 0.5)
	}
	s.edit.SetDefaultTextColor(uint32(ph))
	s.edit.SetTextColor(uint32(col))
	s.edit.SetCaretColor(uint32(t.Primary))
}

// closeOnOutsidePress 宿主窗口按下鼠标: 点触发区之外则收起搜索弹层并清空搜索词。
func (s *Select) closeOnOutsidePress(hWindow int, pt *xc.POINT) {
	if s == nil || pt == nil || s.edit == nil || s.Button == nil {
		return
	}
	if !xc.XC_IsHXCGUI(s.Handle, xcc.XC_ELE) || xc.XWidget_GetHWINDOW(s.Handle) != hWindow {
		return
	}
	var rc xc.RECT
	xc.XEle_GetWndClientRect(s.Handle, &rc)
	if pt.X >= rc.Left && pt.X < rc.Right && pt.Y >= rc.Top && pt.Y < rc.Bottom {
		return
	}
	if s.IsOpen() || s.searchQuery != "" {
		s.Close()
	}
}

// ===== 数据 / 值 =====

// SetItems 替换为平铺条目(重建弹层内容), 保持原值(匹配不上就清空)。
func (s *Select) SetItems(items []SelectItem) *Select {
	return s.SetGroups([]SelectGroup{{Items: items}})
}

// SetGroups 替换分组条目(清空 tags 模式创建的自定义标签)。
func (s *Select) SetGroups(groups []SelectGroup) *Select {
	if s == nil {
		return s
	}
	s.groups = groups
	s.customs = nil
	s.built = false
	s.hoverIdx = -1
	s.hoverChip = -1
	if s.panel != nil {
		s.panel.Destroy()
		s.panel, s.scroll, s.rows = nil, nil, nil
	}
	s.flat = nil
	s.active = -1
	if s.multiple {
		// 数据替换: 丢弃新数据里不存在的值(tags 也不把它们重新变回自定义标签)。
		kept := s.values[:0]
		for _, v := range s.values {
			if _, ok := s.itemByValue(v); ok {
				kept = append(kept, v)
			}
		}
		s.values = kept
	}
	s.syncValues()
	s.afterModelChange()
	return s
}

// SetPlaceholder 运行时替换占位文本(搜索形态同步更新 Edit 占位符)。
func (s *Select) SetPlaceholder(v string) *Select {
	if s == nil || s.placeholder == v {
		return s
	}
	s.placeholder = v
	s.syncSearchEdit()
	s.Redraw(false)
	return s
}

// Value 返回当前选中的 SelectItem.Value; 多选返回第一个选中值, 未选中为空串。
func (s *Select) Value() string {
	if s == nil {
		return ""
	}
	if s.multiple {
		if len(s.values) > 0 {
			return s.values[0]
		}
		return ""
	}
	return s.value
}

// Values 返回多选的全部选中值(按选择顺序); 单选返回 0 或 1 个。
func (s *Select) Values() []string {
	if s == nil {
		return nil
	}
	if s.multiple {
		return append([]string(nil), s.values...)
	}
	if s.value != "" {
		return []string{s.value}
	}
	return nil
}

// FieldValue 实现 FieldValueProvider: 必填校验与 Field 校验器读取选中值
// (多选用逗号连接, 空选为空串)。
func (s *Select) FieldValue() string {
	if s == nil {
		return ""
	}
	if s.multiple {
		return strings.Join(s.values, ",")
	}
	return s.Value()
}

// itemByValue 按 Value 查条目(数据组 + tags 自定义标签)。
func (s *Select) itemByValue(v string) (SelectItem, bool) {
	if s == nil || v == "" {
		return SelectItem{}, false
	}
	for _, g := range s.groups {
		for _, it := range g.Items {
			if it.Value == v {
				return it, true
			}
		}
	}
	for _, it := range s.customs {
		if it.Value == v {
			return it, true
		}
	}
	return SelectItem{}, false
}

// Selected 返回当前选中条目; 没有匹配(ok=false)时返回零值。
// 多选返回第一个选中项。直接查源数据(数据组 + 自定义标签)而不是 flat。
func (s *Select) Selected() (SelectItem, bool) {
	if s == nil {
		return SelectItem{}, false
	}
	if s.multiple {
		items := s.SelectedItems()
		if len(items) > 0 {
			return items[0], true
		}
		return SelectItem{}, false
	}
	if s.value == "" {
		return SelectItem{}, false
	}
	return s.itemByValue(s.value)
}

// SelectedItems 返回全部选中条目(多选按选择顺序; 单选 0 或 1 个)。
func (s *Select) SelectedItems() []SelectItem {
	if s == nil {
		return nil
	}
	if s.multiple {
		out := make([]SelectItem, 0, len(s.values))
		for _, v := range s.values {
			if it, ok := s.itemByValue(v); ok {
				out = append(out, it)
			}
		}
		return out
	}
	if it, ok := s.Selected(); ok {
		return []SelectItem{it}
	}
	return nil
}

// syncValues 清理非法 / 重复值; tags 模式把未知值保留为自定义标签。
func (s *Select) syncValues() {
	if s == nil {
		return
	}
	if s.multiple {
		out := s.values[:0]
		seen := map[string]bool{}
		for _, v := range s.values {
			if v == "" || seen[v] {
				continue
			}
			if _, ok := s.itemByValue(v); !ok {
				if s.tags {
					s.customs = append(s.customs, SelectItem{Value: v, Text: v})
				} else {
					continue
				}
			}
			seen[v] = true
			out = append(out, v)
		}
		s.values = out
		return
	}
	if s.value != "" {
		if _, ok := s.itemByValue(s.value); !ok {
			s.value = ""
		}
	}
}

// SetValue 按值设置值(不触发回调); 多选模式等价于 SetValues(v) (空串清空)。
func (s *Select) SetValue(v string) *Select {
	if s == nil {
		return s
	}
	if s.multiple {
		if v == "" {
			return s.SetValues()
		}
		return s.SetValues(v)
	}
	s.value = v
	s.syncValues()
	s.afterModelChange()
	return s
}

// SetValues 设置多选值(不触发回调; 单选模式取第一个值)。
func (s *Select) SetValues(vs ...string) *Select {
	if s == nil {
		return s
	}
	if !s.multiple {
		first := ""
		if len(vs) > 0 {
			first = vs[0]
		}
		return s.SetValue(first)
	}
	s.values = append([]string(nil), vs...)
	s.syncValues()
	s.afterModelChange()
	return s
}

// afterModelChange 值 / 数据变化后的统一刷新: 同步搜索 Edit(占位符 / 位置 / 文本)、
// 重绘条目与触发区。
func (s *Select) afterModelChange() {
	if s == nil {
		return
	}
	s.hitsValid = false
	s.syncSearchEdit()
	s.redrawRows()
	if s.Button != nil {
		s.Redraw(false)
	}
}

// OnChange 注册选中变化回调(单选选中 / 清除时触发; SetValue 不触发)。
func (s *Select) OnChange(fn func(item SelectItem)) *Select {
	if s == nil || fn == nil {
		return s
	}
	s.changes = append(s.changes, fn)
	return s
}

// OnChangeItems 注册全量选中变化回调(单选 / 多选通用, 回传当前全部选中条目快照)。
func (s *Select) OnChangeItems(fn func(items []SelectItem)) *Select {
	if s == nil || fn == nil {
		return s
	}
	s.changeItems = append(s.changeItems, fn)
	return s
}

// OnSelect 注册选中一条目时的回调(多选 / 标签切换选中时也触发)。
func (s *Select) OnSelect(fn func(item SelectItem)) *Select {
	if s == nil || fn == nil {
		return s
	}
	s.selects = append(s.selects, fn)
	return s
}

// OnDeselect 注册取消选中一条目时的回调(多选点击已选项 / 移除 chip / 退格)。
func (s *Select) OnDeselect(fn func(item SelectItem)) *Select {
	if s == nil || fn == nil {
		return s
	}
	s.deselects = append(s.deselects, fn)
	return s
}

// OnClear 注册清除钮清空内容时的回调(对应 onClear)。
func (s *Select) OnClear(fn func()) *Select {
	if s == nil || fn == nil {
		return s
	}
	s.clears = append(s.clears, fn)
	return s
}

// OnSearch 注册搜索词变化回调(键入 / 删除导致搜索词变化时触发)。
func (s *Select) OnSearch(fn func(query string)) *Select {
	if s == nil || fn == nil {
		return s
	}
	s.searches = append(s.searches, fn)
	return s
}

// OnFocus 注册获得焦点回调(逻辑焦点: 弹层打开期间不算失焦)。
func (s *Select) OnFocus(fn func()) *Select {
	if s == nil || fn == nil {
		return s
	}
	s.focusCbs = append(s.focusCbs, fn)
	return s
}

// OnBlur 注册失去焦点回调(逻辑焦点: 点外部 / 切走时触发)。
func (s *Select) OnBlur(fn func()) *Select {
	if s == nil || fn == nil {
		return s
	}
	s.blurCbs = append(s.blurCbs, fn)
	return s
}

// OnActive 注册高亮条目变化回调(对应 onActive)。
func (s *Select) OnActive(fn func(item SelectItem)) *Select {
	if s == nil || fn == nil {
		return s
	}
	s.activeCbs = append(s.activeCbs, fn)
	return s
}

// SetInvalid 设置/清除校验失败态。
func (s *Select) SetInvalid(v bool) *Select {
	if s == nil || s.invalid == v {
		return s
	}
	s.invalid = v
	s.Redraw(false)
	return s
}

// Invalid 返回当前是否处于校验失败态。
func (s *Select) Invalid() bool { return s != nil && s.invalid }

// SetDisabled 禁用/启用触发区(开着时一并关闭弹层; 搜索形态同步禁用 Edit)。
func (s *Select) SetDisabled(v bool) *Select {
	if s == nil {
		return s
	}
	s.disabled = v
	s.Enable(!v)
	if s.edit != nil && xc.XC_IsHXCGUI(s.edit.Handle, xcc.XC_ELE) {
		s.edit.Enable(!v)
		s.applyEditTheme(xui.Current())
	}
	if v && s.panel != nil {
		s.panel.Hide()
	}
	if v && s.loading && s.Button != nil {
		xui.Spin(s.Handle, false)
	}
	s.Redraw(false)
	return s
}

// Disabled 返回触发区是否禁用。
func (s *Select) Disabled() bool { return s != nil && s.disabled }

// SetReadOnly 设置只读: 仍可打开弹层浏览, 但选中不落值、不触发 OnChange。
// 与 SetDisabled 的区别是外观不灰、可聚焦、可展开。
func (s *Select) SetReadOnly(v bool) *Select {
	if s == nil || s.readOnly == v {
		return s
	}
	s.readOnly = v
	s.Redraw(false)
	return s
}

// ReadOnly 返回是否只读。
func (s *Select) ReadOnly() bool { return s != nil && s.readOnly }

// SetLoading 设置加载中状态(触发区右侧显示旋转图标)。
func (s *Select) SetLoading(v bool) *Select {
	if s == nil || s.loading == v {
		return s
	}
	s.loading = v
	if !v && s.Button != nil {
		xui.Spin(s.Handle, false)
	}
	if s.Button != nil {
		s.Redraw(false)
	}
	return s
}

// Loading 返回是否处于加载中状态。
func (s *Select) Loading() bool { return s != nil && s.loading }

// SetMaxCount 运行时设置多选最多可选数量(<=0 不限)。
func (s *Select) SetMaxCount(n int) *Select {
	if s == nil {
		return s
	}
	if n < 0 {
		n = 0
	}
	if s.maxCount == n {
		return s
	}
	s.maxCount = n
	s.redrawRows()
	return s
}

// SetHighlightOnHover 运行时切换"悬停即高亮"(语义同 WithSelectHighlightOnHover)。
func (s *Select) SetHighlightOnHover(on bool) *Select {
	if s == nil {
		return s
	}
	s.noHoverHl = !on
	// 切回默认模式时指针可能正停在某条目上(MouseStay 已经记过 hoverIdx): 立刻把
	// 高亮搬过去, 否则要等下一次鼠标移动才追上。
	if on && s.hoverIdx >= 0 && int(s.hoverIdx) < len(s.flat) && s.rowSelectable(s.flat[s.hoverIdx]) {
		s.setActive(s.hoverIdx, false)
	}
	s.redrawRows()
	return s
}

// HighlightOnHover 报告悬停是否会把条目高亮成当前项底色。
func (s *Select) HighlightOnHover() bool { return s != nil && !s.noHoverHl }

// SetValueText 运行时替换触发区文字格式化(语义同 WithSelectValueText)。
func (s *Select) SetValueText(fn func(item SelectItem) string) *Select {
	if s == nil {
		return s
	}
	s.valueText = fn
	s.syncSearchEdit()
	s.Redraw(false)
	return s
}

// displayText 返回条目在**触发区**显示的文字: 自定义格式化优先, 否则 Text 空时回落 Value。
// 弹层条目不用它 —— 上游 `<Select.Value>` 只改触发区。
func (s *Select) displayText(it SelectItem) string {
	if s.valueText != nil {
		return s.valueText(it)
	}
	return selectItemLabel(it)
}

// SetFieldState 实现 FieldControl: 由 Field 级联校验失败/禁用态。
func (s *Select) SetFieldState(invalid, disabled bool) {
	if s == nil {
		return
	}
	s.SetInvalid(invalid)
	s.SetDisabled(disabled)
}

// FieldDisabled 实现 FieldControl。
func (s *Select) FieldDisabled() bool { return s == nil || s.Disabled() }

// FitWidth 按当前内容重新量宽(仅 cx 传 0 创建的触发区)。
func (s *Select) FitWidth() *Select {
	if s == nil || s.Button == nil {
		return s
	}
	s.SetWidth(s.naturalWidth())
	s.syncSearchEdit()
	s.Redraw(false)
	return s
}

// Focus 获取焦点(对应 antd focus()): 搜索形态聚焦触发区 Edit, 否则聚焦触发区。
func (s *Select) Focus() *Select {
	if s == nil || s.disabled {
		return s
	}
	s.focusTrigger()
	return s
}

// Blur 失去焦点(对应 antd blur()): 关闭弹层并把焦点交还宿主窗口。
func (s *Select) Blur() *Select {
	if s == nil {
		return s
	}
	if s.IsOpen() {
		if s.edit == nil {
			s.keepFocusClose = true
		}
		s.Close()
		if s.edit == nil {
			s.keepFocusClose = false
		}
	}
	hWindow := xui.HostWindowOf(s.Handle)
	if hWindow != 0 {
		target := s.Handle
		if s.edit != nil {
			target = s.edit.Handle
		}
		if xc.XWnd_GetFocusEle(hWindow) == target {
			xc.XWnd_SetFocusEle(hWindow, 0)
		}
	}
	return s
}

// refocusAfterClose 关闭弹层后把焦点交回触发区 / 搜索 Edit。
func (s *Select) refocusAfterClose() {
	if s == nil || s.disabled {
		return
	}
	s.focusTrigger()
}

// focusTrigger 把焦点交给搜索 Edit(若存在)或触发区按钮自身。
func (s *Select) focusTrigger() {
	if s == nil || s.disabled {
		return
	}
	if s.edit != nil && xc.XC_IsHXCGUI(s.edit.Handle, xcc.XC_ELE) {
		s.focusSearchEdit()
		return
	}
	s.SetFocus()
}

func (s *Select) focusSearchEdit() {
	if s == nil || s.edit == nil || !xc.XC_IsHXCGUI(s.edit.Handle, xcc.XC_ELE) || !s.IsEnable() {
		return
	}
	// 不能用 xui.StateOf(Edit).Focused 守卫: 选中条目关闭弹层 / 挪动 Edit 矩形后焦点会丢,
	// 而状态标志可能还没来得及翻, 不强制要一次焦点时后续键入就落到宿主窗口上。
	s.edit.SetFocus()
}

func (s *Select) notifyFocus(on bool) {
	if s == nil || s.focusActive == on {
		return
	}
	s.focusActive = on
	if on {
		for _, fn := range s.focusCbs {
			fn()
		}
	} else {
		for _, fn := range s.blurCbs {
			fn()
		}
	}
}

// ScrollTo 把可见选项中第 index 个(从 0 起, 顺序与数据 / 过滤后下拉一致)滚到视口顶部。
func (s *Select) ScrollTo(index int32) *Select {
	if s == nil || s.Button == nil {
		return s
	}
	if !s.built || s.panel == nil {
		s.build()
	}
	if s.scroll == nil {
		return s
	}
	n := int32(0)
	for _, r := range s.flat {
		if r.kind != selectRowItem || r.create {
			continue
		}
		if n == index {
			s.scroll.ScrollPosYV(r.top)
			return s
		}
		n++
	}
	return s
}

// ===== 搜索 / 编辑同步 =====

func (s *Select) triggerRect() xc.RECT {
	var rc xc.RECT
	if s != nil && s.Button != nil {
		xc.XEle_GetClientRect(s.Handle, &rc)
	}
	return rc
}

func (s *Select) triggerHasValue() bool {
	if s == nil {
		return false
	}
	if s.multiple {
		return len(s.values) > 0
	}
	return s.value != ""
}

func (s *Select) triggerFocused() bool {
	if s == nil || s.Button == nil {
		return false
	}
	if s.edit != nil && xc.XC_IsHXCGUI(s.edit.Handle, xcc.XC_ELE) {
		return xui.StateOf(s.edit.Handle).Focused
	}
	return xui.StateOf(s.Handle).Focused
}

func (s *Select) clearVisible() bool {
	if s == nil || !s.clearOn || s.readOnly || s.disabled || !s.triggerHasValue() {
		return false
	}
	if s.hoverClear {
		return true
	}
	if !s.triggerFocused() {
		return false
	}
	if s.edit != nil {
		return true
	}
	return xui.FocusedByKeyboard()
}

func selectInRect(rc xc.RECT, x, y int32) bool {
	return x >= rc.Left && x < rc.Right && y >= rc.Top && y < rc.Bottom
}

func selectClearRect(rc xc.RECT) xc.RECT {
	h := rc.Bottom - rc.Top
	return xc.RECT{
		Left:   rc.Right - 30,
		Top:    rc.Top + (h-selectClearSz)/2,
		Right:  rc.Right - 6,
		Bottom: rc.Top + (h+selectClearSz)/2,
	}
}

func (s *Select) setEditTextSilent(text string) {
	if s == nil || s.edit == nil || !xc.XC_IsHXCGUI(s.edit.Handle, xcc.XC_ELE) {
		return
	}
	if s.edit.GetText() == text {
		return
	}
	s.suppressEdit = true
	s.edit.SetText(text)
	s.edit.MoveEnd()
	s.edit.Redraw(false)
	s.suppressEdit = false
}

// syncSearchEdit 同步搜索 Edit 的占位符 / 文本 / 位置(值或查询变化后调用)。
func (s *Select) syncSearchEdit() {
	if s == nil || s.edit == nil || s.Button == nil {
		return
	}
	if !xc.XC_IsHXCGUI(s.edit.Handle, xcc.XC_ELE) {
		s.edit = nil
		return
	}
	ph := ""
	if !s.triggerHasValue() && s.searchQuery == "" {
		ph = s.placeholder
	}
	if s.edit == nil {
		return
	}
	s.edit.SetDefaultText(ph)
	s.applyEditTheme(xui.Current())
	if s.edit.GetText() != s.searchQuery {
		s.setEditTextSilent(s.searchQuery)
	}
	s.syncSearchRect()
	s.edit.Redraw(false)
}

// syncSearchRect 把透明 Edit 摆到内容区(去除前缀与右侧保留区; 多选有 chips 时排在末尾 chip 后)。
func (s *Select) syncSearchRect() {
	if s == nil || s.edit == nil || s.Button == nil {
		return
	}
	var rc xc.RECT
	xc.XEle_GetClientRect(s.Handle, &rc)
	w, h := rc.Right-rc.Left, rc.Bottom-rc.Top
	if w <= 0 || h <= 0 {
		return
	}
	t := xui.Current()
	er := s.searchEditRect(t, rc)
	wEdit := er.Right - er.Left
	if wEdit < 12 {
		wEdit = 12
	}
	s.edit.SetRectEx(er.Left, rc.Top, wEdit, h, false, xcc.AdjustLayout_No)
}

func (s *Select) prefixWidth(t *xui.Theme) int32 {
	if s.prefixIcon != "" {
		return 16 + 6
	}
	if s.prefixText != "" {
		return xui.TextWidth(s.prefixText, xui.FontHandle(t.FontDefault)) + 6
	}
	return 0
}

func (s *Select) trailingWidth(t *xui.Theme) int32 {
	if s.suffixText != "" {
		w := xui.TextWidth(s.suffixText, xui.FontHandle(t.FontDefault)) + 10 + 8
		if w < selectChipTrk {
			w = selectChipTrk
		}
		return w
	}
	return selectChipTrk
}

// searchEditRect 计算透明 Edit 的矩形(与触发区同坐标系)。
func (s *Select) searchEditRect(t *xui.Theme, rc xc.RECT) xc.RECT {
	left := rc.Left + 10 + s.prefixWidth(t)
	right := rc.Right - s.trailingWidth(t)
	if right < left+12 {
		right = left + 12
	}
	if s.multiple && len(s.values) > 0 {
		hits := s.layoutChipHits(t, rc)
		if len(hits) > 0 {
			left = hits[len(hits)-1].rc.Right + selectChipGap
		}
		if left > right-16 {
			left = right - 16
		}
		if left < rc.Left+10 {
			left = rc.Left + 10
		}
	}
	if !s.multiple && s.searchQuery == "" {
		// 空搜索词时触发区画选中项文字/图标, 光标放到它们后面, 不压在图标上。
		if it, ok := s.Selected(); ok {
			text := s.displayText(it)
			tx := left
			if it.Icon != "" {
				tx += 16
				if text != "" {
					tx += 6
				}
			}
			tx += xui.TextWidth(text, xui.FontHandle(t.FontDefault))
			left = tx + 2
			if left > right-12 {
				left = right - 12
			}
			if left < rc.Left+10 {
				left = rc.Left + 10
			}
		}
	}
	return xc.RECT{Left: left, Top: rc.Top, Right: right, Bottom: rc.Bottom}
}

func (s *Select) onTriggerMouseMove(x, y int32) {
	hover := s.clearOn && !s.readOnly && s.IsEnable() && s.triggerHasValue()
	chip := int32(-1)
	if s.multiple && !s.readOnly {
		if i := s.chipRemoveAt(x, y); i >= 0 {
			chip = int32(i)
		}
	}
	if hover != s.hoverClear || chip != s.hoverChip {
		s.hoverClear, s.hoverChip = hover, chip
		s.Redraw(false)
	}
}

func (s *Select) onTriggerMouseLeave() {
	if s.hoverClear || s.hoverChip != -1 {
		s.hoverClear, s.hoverChip = false, -1
		s.Redraw(false)
	}
}

// ===== 搜索交互 =====

func (s *Select) onSearchChanged() {
	if s == nil || s.edit == nil || s.suppressEdit {
		return
	}
	text := s.edit.GetText()
	if s.multiple && s.maybeTokenize(text) {
		return
	}
	old := s.searchQuery
	s.searchQuery = text
	if old != text {
		for _, fn := range s.searches {
			fn(text)
		}
	}
	s.syncSearchEdit()
	if text != "" && !s.IsOpen() {
		if s.panel != nil && s.panel.RecentlyClosed() {
			return
		}
		s.Open()
		return
	}
	if s.IsOpen() {
		s.refreshFilterRows()
	}
	s.Redraw(false)
}

func (s *Select) onSearchKeyDown(wParam uintptr, pbHandled *bool) int {
	if s == nil || !s.IsEnable() {
		return 0
	}
	switch wParam {
	case xcc.VK_Down:
		if !s.IsOpen() {
			if s.panel == nil || !s.panel.RecentlyClosed() {
				s.Open()
			}
		} else {
			s.moveActive(1)
		}
		*pbHandled = true
	case xcc.VK_Up:
		if s.IsOpen() {
			s.moveActive(-1)
		} else if s.panel == nil || !s.panel.RecentlyClosed() {
			s.Open()
		}
		*pbHandled = true
	case xcc.VK_Enter:
		if !s.IsOpen() {
			s.Open()
			*pbHandled = true
			return 0
		}
		s.activateActive()
		*pbHandled = true
	case xcc.VK_Esc:
		if s.IsOpen() {
			s.Close()
			*pbHandled = true
		} else if s.searchQuery != "" {
			s.clearSearchState()
			s.searchQuery = ""
			s.setEditTextSilent("")
			s.syncSearchEdit()
			s.Redraw(false)
			*pbHandled = true
		}
	case xcc.VK_Backspace:
		if s.multiple && !s.readOnly && s.searchQuery == "" && len(s.values) > 0 {
			s.removeValue(s.values[len(s.values)-1], true)
			*pbHandled = true
		}
	}
	return 0
}

func (s *Select) activateActive() {
	if s == nil {
		return
	}
	if s.active >= 0 && int(s.active) < len(s.flat) {
		r := s.flat[s.active]
		if r.kind == selectRowItem && !s.rowDisabled(r) {
			s.choose(r)
			return
		}
	}
	if s.tags && strings.TrimSpace(s.searchQuery) != "" {
		s.createTagFromQuery()
		return
	}
}

func (s *Select) clearSearchState() {
	if s == nil {
		return
	}
	if s.searchQuery != "" {
		s.searchQuery = ""
		s.rowsDirty = true
	}
}

// maybeTokenize 多选 / 标签模式下按分隔符或自定义分词函数把文本拆成 token 批量提交。
func (s *Select) maybeTokenize(text string) bool {
	if s == nil || !s.multiple || (len(s.tokenSeps) == 0 && s.tokenizeFn == nil) {
		return false
	}
	sepHit := false
	for _, sep := range s.tokenSeps {
		if sep != "" && strings.Contains(text, sep) {
			sepHit = true
			break
		}
	}
	if !sepHit && s.tokenizeFn == nil {
		return false
	}
	var toks []string
	if s.tokenizeFn != nil {
		toks = s.tokenizeFn(text)
	} else {
		toks = selectSplitTokens(text, s.tokenSeps)
	}
	if len(toks) == 0 {
		return false
	}
	if !sepHit && s.tokenizeFn != nil && len(toks) == 1 && strings.TrimSpace(toks[0]) == strings.TrimSpace(text) {
		// 自定义分词函数没拆开文本: 按普通搜索继续
		return false
	}
	s.searchQuery = ""
	s.setEditTextSilent("")
	if s.readOnly {
		s.refreshFilterRows()
		s.Redraw(false)
		return true
	}
	var newly []SelectItem
	for _, tok := range toks {
		tok = strings.TrimSpace(tok)
		if tok == "" {
			continue
		}
		if it, ok := s.findItemByText(tok); ok {
			if it.Disabled || s.isSelected(it.Value) || !s.canSelectItem(it) {
				continue
			}
			s.values = append(s.values, it.Value)
			newly = append(newly, it)
			continue
		}
		if s.tags && !s.hasExactItem(tok) {
			if s.maxCount > 0 && len(s.values) >= s.maxCount {
				continue
			}
			item := SelectItem{Value: tok, Text: tok}
			s.customs = append(s.customs, item)
			s.values = append(s.values, item.Value)
			newly = append(newly, item)
		}
	}
	if s.built && s.panel != nil {
		s.refreshFilterRows()
	}
	s.afterModelChange()
	for _, it := range newly {
		s.emitSelect(it)
	}
	if len(newly) > 0 {
		s.emitChangeItems()
	}
	if s.IsOpen() {
		s.setActive(s.initialActive(), false)
	}
	return true
}

// selectSplitTokens 按分隔符集合把文本拆成 token(多字符分隔符也支持)。
func selectSplitTokens(text string, seps []string) []string {
	parts := []string{text}
	for _, sep := range seps {
		if sep == "" {
			continue
		}
		var next []string
		for _, part := range parts {
			next = append(next, strings.Split(part, sep)...)
		}
		parts = next
	}
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

// hasExactItem 是否已有同值 / 同显示文字的条目(忽略大小写)。
func (s *Select) hasExactItem(text string) bool {
	_, ok := s.findItemByText(text)
	return ok
}

// findItemByText 按 Value 或显示文字(不区分大小写)查找条目。
func (s *Select) findItemByText(text string) (SelectItem, bool) {
	text = strings.TrimSpace(text)
	if text == "" {
		return SelectItem{}, false
	}
	for _, g := range s.groups {
		for _, it := range g.Items {
			if strings.EqualFold(it.Value, text) || strings.EqualFold(selectItemLabel(it), text) {
				return it, true
			}
		}
	}
	for _, it := range s.customs {
		if strings.EqualFold(it.Value, text) || strings.EqualFold(selectItemLabel(it), text) {
			return it, true
		}
	}
	return SelectItem{}, false
}

// createTagFromQuery 标签模式回车: 把当前搜索词创建成标签并选中。
func (s *Select) createTagFromQuery() {
	if s == nil || !s.tags {
		return
	}
	q := strings.TrimSpace(s.searchQuery)
	if q == "" {
		return
	}
	if it, ok := s.findItemByText(q); ok {
		if !s.isSelected(it.Value) {
			s.chooseItem(it)
		} else {
			s.searchQuery = ""
			s.setEditTextSilent("")
			if s.built && s.panel != nil {
				s.refreshFilterRows()
			}
			s.afterModelChange()
		}
		return
	}
	if s.readOnly {
		return
	}
	if s.maxCount > 0 && len(s.values) >= s.maxCount {
		return
	}
	item := SelectItem{Value: q, Text: q}
	s.customs = append(s.customs, item)
	s.values = append(s.values, item.Value)
	s.searchQuery = ""
	s.setEditTextSilent("")
	if s.built && s.panel != nil {
		s.refreshFilterRows()
	}
	s.afterModelChange()
	s.emitSelect(item)
	s.emitChangeItems()
	if s.IsOpen() {
		if idx := s.rowOfExactValue(item.Value); idx >= 0 {
			s.setActive(idx, false)
		}
	}
}

func (s *Select) emitSelect(it SelectItem) {
	for _, fn := range s.selects {
		fn(it)
	}
}

func (s *Select) emitDeselect(it SelectItem) {
	for _, fn := range s.deselects {
		fn(it)
	}
}

func (s *Select) emitChangeItems() {
	if len(s.changeItems) == 0 {
		return
	}
	items := s.SelectedItems()
	for _, fn := range s.changeItems {
		fn(items)
	}
}

func (s *Select) emitClear() {
	for _, fn := range s.clears {
		fn()
	}
}

// ===== 选中 / 取消 =====

func (s *Select) isSelected(v string) bool {
	if s == nil || v == "" {
		return false
	}
	if s.multiple {
		for _, x := range s.values {
			if x == v {
				return true
			}
		}
		return false
	}
	return s.value == v
}

func (s *Select) canSelectItem(it SelectItem) bool {
	if it.Disabled {
		return false
	}
	if s.multiple && s.maxCount > 0 && !s.isSelected(it.Value) && len(s.values) >= s.maxCount {
		return false
	}
	return true
}

func (s *Select) rowDisabled(r *selectRow) bool {
	if r == nil || r.kind != selectRowItem {
		return true
	}
	if r.create {
		return false
	}
	return !s.canSelectItem(r.item)
}

func (s *Select) rowSelectable(r *selectRow) bool {
	return r != nil && r.kind == selectRowItem && !s.rowDisabled(r)
}

// closeKeepFocus 关闭弹层但不把逻辑焦点算成失焦(单选选中 / 清除后焦点留在控件上)。
func (s *Select) closeKeepFocus() {
	if s == nil {
		return
	}
	if s.edit == nil {
		s.keepFocusClose = true
	}
	s.Close()
	if s.edit == nil {
		s.keepFocusClose = false
	}
	s.refocusAfterClose()
}

// choose 选中文档中的一行: tags 新建行创建标签, 多选切换并保持打开, 单选落值关闭。
func (s *Select) choose(r *selectRow) {
	if r == nil || r.kind != selectRowItem {
		return
	}
	if r.create {
		if s.readOnly {
			if !s.multiple {
				s.closeKeepFocus()
			}
			return
		}
		s.createFromRow(r)
		return
	}
	s.chooseItem(r.item)
}

func (s *Select) createFromRow(r *selectRow) {
	q := strings.TrimSpace(r.item.Value)
	if q == "" {
		return
	}
	if it, ok := s.findItemByText(q); ok {
		s.chooseItem(it)
		return
	}
	if s.maxCount > 0 && len(s.values) >= s.maxCount {
		return
	}
	item := SelectItem{Value: q, Text: q}
	s.customs = append(s.customs, item)
	s.values = append(s.values, item.Value)
	s.searchQuery = ""
	s.setEditTextSilent("")
	if s.built && s.panel != nil {
		s.refreshFilterRows()
	}
	s.afterModelChange()
	s.emitSelect(item)
	s.emitChangeItems()
	if s.IsOpen() {
		if idx := s.rowOfExactValue(item.Value); idx >= 0 {
			s.setActive(idx, false)
		}
	}
}

func (s *Select) chooseItem(it SelectItem) {
	if it.Disabled {
		return
	}
	if s.readOnly {
		if !s.multiple {
			s.closeKeepFocus()
		}
		return
	}
	if s.multiple {
		if s.isSelected(it.Value) {
			s.removeMatchingValue(it)
			return
		}
		if s.maxCount > 0 && len(s.values) >= s.maxCount {
			return
		}
		s.values = append(s.values, it.Value)
		if s.searchQuery != "" {
			s.searchQuery = ""
			s.setEditTextSilent("")
			if s.built && s.panel != nil {
				s.refreshFilterRows()
			}
		}
		s.afterModelChange()
		s.emitSelect(it)
		s.emitChangeItems()
		if s.IsOpen() {
			if idx := s.rowOfExactValue(it.Value); idx >= 0 {
				s.setActive(idx, false)
			}
		}
		return
	}
	// 单选
	s.value = it.Value
	if s.searchQuery != "" {
		s.searchQuery = ""
		s.setEditTextSilent("")
	}
	s.closeKeepFocus()
	s.afterModelChange()
	s.emitSelect(it)
	for _, fn := range s.changes {
		fn(it)
	}
	s.emitChangeItems()
	s.refocusAfterClose()
}

func (s *Select) removeMatchingValue(it SelectItem) {
	if s == nil || !s.multiple {
		return
	}
	idx := -1
	for i, v := range s.values {
		if v == it.Value {
			idx = i
			break
		}
	}
	if idx < 0 {
		return
	}
	s.values = append(s.values[:idx], s.values[idx+1:]...)
	if s.searchQuery != "" {
		s.searchQuery = ""
		s.setEditTextSilent("")
		if s.built && s.panel != nil {
			s.refreshFilterRows()
		}
	}
	s.afterModelChange()
	s.emitDeselect(it)
	s.emitChangeItems()
}

// removeValue 多选移除单个值(chip × / Backspace 等): 触发 OnDeselect + OnChangeItems。
func (s *Select) removeValue(v string, notify bool) {
	if s == nil || !s.multiple || v == "" {
		return
	}
	idx := -1
	for i, x := range s.values {
		if x == v {
			idx = i
			break
		}
	}
	if idx < 0 {
		return
	}
	it, ok := s.itemByValue(v)
	if !ok {
		it = SelectItem{Value: v, Text: v}
	}
	s.values = append(s.values[:idx], s.values[idx+1:]...)
	s.afterModelChange()
	if notify {
		s.emitDeselect(it)
		s.emitChangeItems()
	}
}

// clearValues 清空全部选中值(清除钮): 关闭弹层、清空搜索词、按文档顺序回调。
func (s *Select) clearValues(notify bool) {
	if s == nil {
		return
	}
	wasSingle := !s.multiple
	hadValue := s.triggerHasValue()
	if !hadValue && s.searchQuery == "" {
		return
	}
	empty := SelectItem{}
	if s.multiple {
		s.values = nil
	} else {
		s.value = ""
	}
	s.searchQuery = ""
	s.setEditTextSilent("")
	s.closeKeepFocus()
	s.afterModelChange()
	if !notify {
		return
	}
	if wasSingle {
		for _, fn := range s.changes {
			fn(empty)
		}
		s.emitChangeItems()
		s.emitClear()
	} else {
		s.emitChangeItems()
		s.emitClear()
	}
}

// ===== 弹层 =====

// Open 打开弹层(内容按需构建/重建)。
func (s *Select) Open() *Select {
	if s == nil || s.disabled || (s.panel != nil && s.panel.IsOpen()) {
		return s
	}
	if !s.built || s.panel == nil {
		s.built = true
		s.build()
	} else if s.rowsDirty || s.builtQuery != s.searchQuery {
		s.rebuildRowsOnly()
		s.rowsDirty = false
	}
	if s.panel == nil {
		return s
	}
	s.hoverIdx = -1 // 每次打开从"没有悬停"开始(行元素可能已重建)
	s.hoverClear = false
	s.hoverChip = -1
	s.resetTypeahead()
	var x, y int32
	if s.alignItem {
		x, y = s.itemAlignedPos()
	} else {
		// 常规锚定: 与 Popover / Menu 共用同一套 side/align/翻转/夹工作区几何。
		s.pendingScroll = 0
		cw, ch := s.popupSize()
		x, y = popupPositionOffset(s.Handle, cw, ch, s.side, s.align, s.sideOffset, s.alignOffset)
	}
	// 打开时把高亮/行焦点在弹层显示**之前**摆好(窗口还隐藏, 重绘不可见):
	// 否则上一次残留的焦点行会先亮一帧再被清掉, 看起来像"闪烁"。
	target := s.initialActiveAfterFilter()
	if s.edit == nil && s.panel.win != nil && xc.XC_IsHXCGUI(s.panel.win.Handle, xcc.XC_WINDOW) {
		xc.XWnd_SetFocusEle(s.panel.win.Handle, 0)
	}
	s.active = -1
	s.redrawRows()
	if target >= 0 && target < int32(len(s.flat)) {
		s.active = target
		if s.edit == nil {
			if r := s.flat[target]; r.btn != nil {
				r.btn.SetFocus()
			}
		}
	}
	s.redrawRows()
	s.panel.ShowAt(s.Handle, x, y)
	// item-aligned: 内容超高时把选中项滚到触发区中心(radix 的滚动对位)
	if s.pendingScroll > 0 && s.scroll != nil {
		s.scroll.ScrollPosYV(s.pendingScroll)
	}
	if target >= 0 && target < int32(len(s.flat)) && s.edit == nil {
		if r := s.flat[target]; r.btn != nil && !xui.StateOf(r.btn.Handle).Focused {
			r.btn.SetFocus()
			r.btn.Redraw(false)
		}
	}
	if s.edit != nil {
		s.focusSearchEdit()
	}
	if s.edit != nil && s.searchQuery == "" {
		s.syncSearchEdit()
	}
	s.notifyOpen(true)
	s.Redraw(false)
	return s
}

// Close 关闭弹层(并清空搜索词 / 还原触发区显示)。
func (s *Select) Close() *Select {
	if s == nil {
		return s
	}
	hadQuery := s.searchQuery != "" || (s.edit != nil && s.edit.GetText() != "")
	if s.panel != nil {
		s.panel.Hide()
	}
	s.hoverIdx = -1
	s.resetTypeahead()
	s.hoverClear = false
	s.hoverChip = -1
	if s.edit != nil && hadQuery {
		s.searchQuery = ""
		s.setEditTextSilent("")
		s.rowsDirty = true
	}
	if s.panel == nil && hadQuery {
		s.rowsDirty = true
	}
	if s.edit != nil {
		s.syncSearchEdit()
	}
	if s.Button != nil {
		s.Redraw(false)
	}
	return s
}

// IsOpen 返回弹层是否打开。
func (s *Select) IsOpen() bool { return s != nil && s.panel != nil && s.panel.IsOpen() }

// OnOpenChange 注册开合回调(对应 Base UI Select Root 的 onOpenChange):
// Open 后通知 true; ESC / 失焦 / 点外部 / Close 关闭后通知 false(四条路径统一走弹层的 OnHide)。
func (s *Select) OnOpenChange(fn func(open bool)) *Select {
	if s == nil || fn == nil {
		return s
	}
	s.opens = append(s.opens, fn)
	return s
}

// notifyOpen 广播开合状态。
func (s *Select) notifyOpen(open bool) {
	if s == nil {
		return
	}
	for _, fn := range s.opens {
		fn(open)
	}
}

func (s *Select) onPanelHide() {
	if s == nil {
		return
	}
	s.hoverIdx = -1
	s.resetTypeahead()
	hadQuery := s.searchQuery != "" || (s.edit != nil && s.edit.GetText() != "")
	if hadQuery {
		s.searchQuery = ""
		s.setEditTextSilent("")
		s.rowsDirty = true
	}
	if s.keepFocusClose {
		s.keepFocusClose = false
	} else if s.edit == nil && !s.triggerFocused() {
		s.notifyFocus(false)
	}
	s.notifyOpen(false)
	if s.edit != nil {
		s.syncSearchEdit()
	}
	if s.Button != nil {
		s.Redraw(false)
	}
}

// build 构建弹层窗口 + 行(数据变化后 built=false, 下次 Open 重建)。
func (s *Select) build() {
	s.built = true
	s.syncValues()
	s.prepareRows()
	if s.panel != nil {
		s.detachRowWidgets()
		s.panel.Destroy()
		s.panel, s.scroll, s.rows = nil, nil, nil
	}
	cw, ch := s.popupSize()
	// 搜索形态通过触发区 Edit 接收键盘: 弹层必须非激活, 否则抢走 Edit 焦点。
	panel := newPopoverPanelEx(cw, ch, s.Handle, false, s.edit == nil)
	if panel == nil {
		return
	}
	s.panel = panel
	// 关闭统一走弹层的 OnHide(ESC / 失焦 / 点外部 / Close 都会走), 在这里补开合/焦点通知。
	panel.OnHide = func() { s.onPanelHide() }
	panel.OnEsc = func() {
		if s.edit != nil {
			s.focusSearchEdit()
		} else {
			s.SetFocus()
		}
	}
	if s.edit == nil {
		panel.OnKeyDown = func(wParam uintptr) bool { return s.panelKeyDown(wParam) }
	}

	// 视口内缩 p-1(4): 条目高亮距卡片边缘 4px(同 Content 的 p-1 组内边距)
	s.scroll = NewScrollArea(selectPad, selectPad, cw-selectPad*2, ch-selectPad*2, panel.Content())
	if s.scroll == nil {
		return
	}
	xui.ItemSize(s.scroll, cw-selectPad*2, ch-selectPad*2)
	s.rows = s.scroll.ContentStack(0)
	s.attachRowWidgets()
	if s.rows != nil {
		s.rows.AdjustLayout()
	}
	s.scroll.AdjustLayout()
}

// panelKeyDown 非搜索形态的弹层键盘(弹层激活, 焦点在条目按钮上)。
func (s *Select) panelKeyDown(wParam uintptr) bool {
	if wParam == xcc.VK_Esc {
		s.keepFocusClose = true
		return false // 交给 popup 默认的 ESC 关闭, 再走 OnEsc 还焦点
	}
	if s.typeaheadKey(wParam) {
		return true
	}
	switch wParam {
	case xcc.VK_Up:
		s.moveActive(-1)
		return true
	case xcc.VK_Down:
		s.moveActive(1)
		return true
	case xcc.VK_Home:
		s.setActive(s.firstEnabled(0, 1), true)
		return true
	case xcc.VK_End:
		s.setActive(s.firstEnabled(int32(len(s.flat))-1, -1), true)
		return true
	case xcc.VK_Enter, xcc.VK_Space:
		if s.active >= 0 && int(s.active) < len(s.flat) && s.rowSelectable(s.flat[s.active]) {
			s.choose(s.flat[s.active])
		}
		return true
	case xcc.VK_Backspace:
		if s.multiple && !s.readOnly && len(s.values) > 0 {
			s.removeValue(s.values[len(s.values)-1], true)
			return true
		}
	}
	return false
}

// prepareRows 按当前数据与搜索词生成可见行并计算 top。
func (s *Select) prepareRows() {
	s.flat = s.visibleRows()
	s.layoutRows()
	s.builtQuery = s.searchQuery
}

// visibleRows 过滤 / 排序当前条目(分组标签随可见组显隐, tags 模式追加新建行, 空结果空态行)。
func (s *Select) visibleRows() []*selectRow {
	qRaw := s.searchQuery
	q := strings.ToLower(strings.TrimSpace(qRaw))
	filtering := q != ""
	combined := make([]SelectGroup, 0, len(s.groups)+1)
	combined = append(combined, s.groups...)
	if len(s.customs) > 0 {
		combined = append(combined, SelectGroup{Items: s.customs})
	}
	var rows []*selectRow
	firstGroup := true
	for _, g := range combined {
		var vis []SelectItem
		if filtering {
			for _, it := range g.Items {
				if s.filterOff || s.matchQuery(it, qRaw, q) {
					vis = append(vis, it)
				}
			}
			if len(vis) == 0 {
				continue
			}
			if s.filterSortFn != nil && len(vis) > 1 {
				sort.SliceStable(vis, func(i, j int) bool {
					return s.filterSortFn(vis[i], vis[j], qRaw) < 0
				})
			}
		} else {
			vis = append([]SelectItem(nil), g.Items...)
			if len(vis) == 0 && g.Label == "" {
				continue
			}
		}
		if !firstGroup {
			rows = append(rows, &selectRow{kind: selectRowSep})
		}
		firstGroup = false
		if g.Label != "" {
			rows = append(rows, &selectRow{kind: selectRowLabel, item: SelectItem{Text: g.Label}})
		}
		for _, it := range vis {
			rows = append(rows, &selectRow{kind: selectRowItem, item: it, seq: -1})
		}
	}
	if s.tags && q != "" {
		trimmed := strings.TrimSpace(qRaw)
		if trimmed != "" && !s.hasExactItem(trimmed) {
			rows = append(rows, &selectRow{
				kind:   selectRowItem,
				item:   SelectItem{Value: trimmed, Text: trimmed},
				create: true,
				seq:    -1,
			})
		}
	}
	if len(rows) == 0 {
		rows = append(rows, &selectRow{kind: selectRowEmpty, item: SelectItem{Text: s.emptyText}})
	}
	seq := int32(0)
	for _, r := range rows {
		if r.kind == selectRowItem {
			r.seq = seq
			seq++
		}
	}
	return rows
}

// matchQuery 单个条目是否匹配搜索词。
func (s *Select) matchQuery(it SelectItem, raw, q string) bool {
	if s.filterFn != nil {
		return s.filterFn(raw, it)
	}
	fields := s.filterProps
	if len(fields) == 0 {
		fields = []string{"label", "value"}
	}
	for _, f := range fields {
		var v string
		switch strings.ToLower(strings.TrimSpace(f)) {
		case "value":
			v = it.Value
		case "label", "text", "children":
			v = selectItemLabel(it)
		default:
			v = selectItemLabel(it)
		}
		if strings.Contains(strings.ToLower(v), q) {
			return true
		}
	}
	return false
}

// detachRowWidgets 销毁弹层里现有的行控件(重建前调用)。
func (s *Select) detachRowWidgets() {
	for _, r := range s.flat {
		if r.btn != nil && xc.XC_IsHXCGUI(r.btn.Handle, xcc.XC_ELE) {
			r.btn.Destroy()
		}
		if r.ele != nil && xc.XC_IsHXCGUI(r.ele.Handle, xcc.XC_ELE) {
			r.ele.Destroy()
		}
		r.btn, r.ele = nil, nil
	}
}

// attachRowWidgets 按当前 flat 创建行控件。
func (s *Select) attachRowWidgets() {
	if s.rows == nil {
		return
	}
	for i, r := range s.flat {
		r := r
		r.idx = int32(i)
		r.btn, r.ele = nil, nil
		switch r.kind {
		case selectRowItem:
			idx := i
			if s.edit != nil {
				// 搜索形态: 行用普通 Element(不抢 Edit 焦点), 点击走 LButtonUp。
				ele := widget.NewElement(0, 0, 0, 0, s.rows.Handle)
				if ele == nil {
					continue
				}
				r.ele = ele
				ele.EnableBkTransparent(true)
				ele.EnableDrawBorder(false)
				ele.EnableFocus(false)
				ele.EnableDrawFocus(false)
				ele.EnableSwitchFocus(false)
				xui.ItemFill(ele)
				ele.LayoutItem_SetHeight(xcc.Layout_Size_Fixed, selectItemH)
				ele.AddEvent_Paint(func(hEle int, hDraw int, pbHandled *bool) int {
					s.paintItem(r, hEle, hDraw, pbHandled)
					return 0
				})
				ele.AddEvent_MouseMove(func(hEle int, nFlags int, pPt *xc.POINT, pbHandled *bool) int {
					s.setHover(int32(idx))
					return 0
				})
				ele.AddEvent_MouseStay(func(hEle int, pbHandled *bool) int {
					s.setHover(int32(idx))
					return 0
				})
				ele.AddEvent_MouseLeave(func(hEle, hEleStay int, pbHandled *bool) int {
					s.setHover(-1)
					return 0
				})
				ele.AddEvent_LButtonUp(func(hEle int, nFlags int, pPt *xc.POINT, pbHandled *bool) int {
					xui.NotePointerPress()
					s.choose(r)
					return 0
				})
				continue
			}
			btn := widget.NewButton(0, 0, 0, 0, "", s.rows.Handle)
			if btn == nil {
				continue
			}
			r.btn = btn
			btn.EnableBkTransparent(true)
			btn.EnableDrawFocus(false)
			btn.SetTextColor(0)
			btn.Enable(s.rowSelectable(r))
			xui.ItemFill(btn)
			btn.LayoutItem_SetHeight(xcc.Layout_Size_Fixed, selectItemH)
			btn.AddEvent_Paint(func(hEle int, hDraw int, pbHandled *bool) int {
				s.paintItem(r, hEle, hDraw, pbHandled)
				return 0
			})
			btn.AddEvent_BnClick(func(hEle int, pbHandled *bool) int {
				s.choose(r)
				return 0
			})
			btn.AddEvent_MouseStay(func(hEle int, pbHandled *bool) int {
				s.setHover(int32(idx))
				return 0
			})
			btn.AddEvent_MouseLeave(func(hEle int, hEleStay int, pbHandled *bool) int {
				s.setHover(-1)
				return 0
			})
		case selectRowLabel:
			ele := widget.NewElement(0, 0, 0, 0, s.rows.Handle)
			if ele == nil {
				continue
			}
			r.ele = ele
			ele.EnableBkTransparent(true)
			ele.EnableDrawBorder(false)
			ele.EnableMouseThrough(true)
			ele.EnableFocus(false)
			ele.EnableDrawFocus(false)
			ele.EnableSwitchFocus(false)
			xui.ItemFill(ele)
			ele.LayoutItem_SetHeight(xcc.Layout_Size_Fixed, selectLabelH)
			label := r.item.Text
			ele.AddEvent_Paint(func(hEle int, hDraw int, pbHandled *bool) int {
				p := xui.BeginPaint(hEle, hDraw)
				if p == nil {
					return 0
				}
				*pbHandled = true
				t := xui.Current()
				p.FillRound(&p.Rc, t.Popover, 0) // 擦底(透明元素重绘不擦底)
				f := xui.FontHandle(xui.FontSpec{Family: t.FontDefault.Family, Size: 12})
				if f != 0 {
					p.Draw.SetFont(f)
				}
				// px-2: 组标签的左内距与条目内容(pl-1.5 + 图标列)对齐, 不能贴视口边框
				rc := p.Rc
				rc.Left += 6
				p.Text(label, &rc, t.MutedForeground, xcc.TextAlignFlag_Left|xcc.TextAlignFlag_Vcenter)
				return 0
			})
		case selectRowSep:
			ele := widget.NewElement(0, 0, 0, 0, s.rows.Handle)
			if ele == nil {
				continue
			}
			r.ele = ele
			ele.EnableBkTransparent(true)
			ele.EnableDrawBorder(false)
			ele.EnableMouseThrough(true)
			ele.EnableFocus(false)
			ele.EnableDrawFocus(false)
			ele.EnableSwitchFocus(false)
			xui.ItemFill(ele)
			ele.LayoutItem_SetHeight(xcc.Layout_Size_Fixed, 1)
			// my-1: 上下各 8px 外边距(shadcn 分隔线 -mx-1 my-1; 负水平外边距没有
			// 对应物, 分隔线只到视口内缘, 差 4px 不可感知)
			xc.XWidget_LayoutItem_SetMargin(ele.Handle, 0, 8, 0, 8)
			ele.AddEvent_Paint(func(hEle int, hDraw int, pbHandled *bool) int {
				p := xui.BeginPaint(hEle, hDraw)
				if p == nil {
					return 0
				}
				*pbHandled = true
				t := xui.Current()
				p.FillRound(&p.Rc, t.Border, 0)
				return 0
			})
		case selectRowEmpty:
			ele := widget.NewElement(0, 0, 0, 0, s.rows.Handle)
			if ele == nil {
				continue
			}
			r.ele = ele
			ele.EnableBkTransparent(true)
			ele.EnableDrawBorder(false)
			ele.EnableMouseThrough(true)
			ele.EnableFocus(false)
			ele.EnableDrawFocus(false)
			ele.EnableSwitchFocus(false)
			xui.ItemFill(ele)
			ele.LayoutItem_SetHeight(xcc.Layout_Size_Fixed, selectEmptyH)
			text := r.item.Text
			ele.AddEvent_Paint(func(hEle int, hDraw int, pbHandled *bool) int {
				p := xui.BeginPaint(hEle, hDraw)
				if p == nil {
					return 0
				}
				*pbHandled = true
				t := xui.Current()
				p.FillRound(&p.Rc, t.Popover, 0)
				f := xui.FontHandle(xui.FontSpec{Family: t.FontDefault.Family, Size: 14})
				if f != 0 {
					p.Draw.SetFont(f)
				}
				dy := textVDy(text)
				rc := p.Rc
				rc.Left += 8
				rc.Right -= 8
				rcf := xc.RECTF{
					Left:   float32(rc.Left),
					Top:    float32(rc.Top) - dy,
					Right:  float32(rc.Right),
					Bottom: float32(rc.Bottom) - dy,
				}
				p.TextF(text, &rcf, t.MutedForeground,
					xcc.TextAlignFlag_Center|xcc.TextAlignFlag_Vcenter|xcc.TextFormatFlag_NoWrap)
				return 0
			})
		}
	}
}

// rebuildRowsOnly 按当前数据 / 查询重建弹层行(不改变开合状态)。
func (s *Select) rebuildRowsOnly() {
	if s == nil || !s.built || s.panel == nil || s.rows == nil {
		return
	}
	wasOpen := s.panel.IsOpen()
	s.detachRowWidgets()
	s.active = -1
	s.hoverIdx = -1
	s.hoverChip = -1
	s.prepareRows()
	s.attachRowWidgets()
	if s.rows != nil {
		s.rows.AdjustLayout()
	}
	s.layoutPopup(wasOpen)
	if wasOpen {
		s.setActive(s.initialActiveAfterFilter(), false)
	}
}

// refreshFilterRows 查询变化后重建行、重算弹层尺寸并重定位(弹层开着时保持打开)。
func (s *Select) refreshFilterRows() {
	if s == nil || !s.built || s.panel == nil || s.rows == nil {
		return
	}
	wasOpen := s.panel.IsOpen()
	s.rebuildRowsOnly()
	if wasOpen && s.scroll != nil {
		s.scroll.ScrollPosYV(0)
		if s.active >= 0 {
			s.revealRow(s.active)
		}
	}
	s.redrawRows()
}

// layoutPopup 按当前行数重算弹层尺寸并重排滚动容器(relocate=true 且已打开时贴回锚点)。
func (s *Select) layoutPopup(relocate bool) {
	if s == nil || s.panel == nil || s.scroll == nil {
		return
	}
	cw, ch := s.popupSize()
	s.panel.resize(cw, ch)
	// ScrollArea 是 LayoutFrame: 除了元素矩形还要同步布局项尺寸, 否则弹层变高后
	// 滚动视口仍停留在首建时的高度(多出来的行被裁在视口外, 卡片下方一片空白)。
	xui.ItemSize(s.scroll, cw-selectPad*2, ch-selectPad*2)
	s.scroll.SetRectEx(selectPad, selectPad, cw-selectPad*2, ch-selectPad*2, false, xcc.AdjustLayout_No)
	if s.rows != nil {
		s.rows.AdjustLayout()
	}
	s.scroll.AdjustLayout()
	if relocate && s.panel.IsOpen() {
		var x, y int32
		if s.alignItem {
			x, y = s.itemAlignedPos()
		} else {
			x, y = popupPositionOffset(s.Handle, cw, ch, s.side, s.align, s.sideOffset, s.alignOffset)
		}
		s.panel.Relocate(s.Handle, x, y)
	}
}

// rowHeight 各类行的占位高度。
func selectRowHeight(k selectRowKind) int32 {
	switch k {
	case selectRowItem:
		return selectItemH
	case selectRowLabel:
		return selectLabelH
	case selectRowEmpty:
		return selectEmptyH
	default:
		return selectSepH
	}
}

// layoutRows 计算各行 top(滚动内容坐标系)与弹层内容总高。
func (s *Select) layoutRows() {
	y := int32(0)
	for _, r := range s.flat {
		r.top = y
		y += selectRowHeight(r.kind)
	}
}

// contentHeight 全部可见行的内容总高(不含 p-1)。
func (s *Select) contentHeight() int32 {
	h := int32(0)
	for _, r := range s.flat {
		h += selectRowHeight(r.kind)
	}
	return h
}

// popupSize 弹层卡片尺寸: 宽 = 固定宽或 max(触发区宽, min-w-36), 高 = 内容高(有上限)。
func (s *Select) popupSize() (int32, int32) {
	cw := s.popupW
	if cw <= 0 {
		if s.Button != nil {
			cw = s.GetWidth()
		}
		if cw < selectMinW {
			cw = selectMinW
		}
	}
	ch := s.contentHeight() + selectPad*2
	if ch > selectMaxH {
		ch = selectMaxH
	}
	if ch < selectPad*2 {
		ch = selectPad * 2
	}
	return cw, ch
}

// rowOfExactValue 返回 value 匹配且可选的可见条目行索引(-1 = 无)。
func (s *Select) rowOfExactValue(v string) int32 {
	if v == "" {
		return -1
	}
	for i, r := range s.flat {
		if r.kind == selectRowItem && !r.create && r.item.Value == v && s.rowSelectable(r) {
			return int32(i)
		}
	}
	return -1
}

// initialActive 打开时的初始高亮: 选中项优先, 否则按 defaultActiveFirst 落到首个可用项。
func (s *Select) initialActive() int32 {
	if s.multiple {
		for _, v := range s.values {
			if idx := s.rowOfExactValue(v); idx >= 0 {
				return idx
			}
		}
	} else if idx := s.rowOfExactValue(s.value); idx >= 0 {
		return idx
	}
	if !s.defaultActiveFirst {
		return -1
	}
	return s.firstEnabled(0, 1)
}

// initialActiveAfterFilter 过滤后初始高亮: 有关键词时按 defaultActiveFirst 落首项,
// 无关键词时回到选中项 / 首项。
func (s *Select) initialActiveAfterFilter() int32 {
	if strings.TrimSpace(s.searchQuery) != "" {
		if !s.defaultActiveFirst {
			return -1
		}
		return s.firstEnabled(0, 1)
	}
	return s.initialActive()
}

// firstEnabled 从 from 起按 dir(+1/-1)找第一个可聚焦条目行。
func (s *Select) firstEnabled(from int32, dir int32) int32 {
	for i := from; i >= 0 && i < int32(len(s.flat)); i += dir {
		if r := s.flat[i]; s.rowSelectable(r) {
			return i
		}
	}
	return -1
}

// ===== typeahead(Base UI useTypeahead 的桌面等价实现) =====

// selectTypeaheadReset 是键入前缀的保留窗口(同 Base UI 的 resetMs 默认 750ms)。
const selectTypeaheadReset = 750 * time.Millisecond

// resetTypeahead 清空键入会话(打开/关闭弹层时)。
func (s *Select) resetTypeahead() {
	if s == nil {
		return
	}
	s.typeBuf = ""
	s.typeAt = time.Time{}
}

// typeaheadKey 处理可打印字符。空格只在已有前缀时续接(单独按空格不算 typeahead)。
func (s *Select) typeaheadKey(wParam uintptr) bool {
	ch, ok := selectTypeaheadChar(wParam)
	if !ok || (ch == ' ' && s.typeBuf == "") {
		return false
	}
	s.typeahead(ch)
	return true
}

// typeahead 把字符追加到前缀并从"会话起点后一位"开始找首个匹配条目,
// 找到就搬高亮并滚动到可视区(同 Base UI: 无障碍条目跳过)。
func (s *Select) typeahead(ch byte) {
	if s == nil || len(s.flat) == 0 {
		return
	}
	now := time.Now()
	if !s.typeAt.IsZero() && now.Sub(s.typeAt) > selectTypeaheadReset {
		s.typeBuf = ""
	}
	key := string(ch)
	if s.typeBuf == "" {
		s.typePrev = s.active
	}
	// 没有"前两个字母相同"的条目时, 同字符连按视为循环而不是前缀增长
	// (否则 "aa" 永远匹配不到, 原生 select 与 Base UI 都按循环处理)。
	if s.rapidCycle && s.typeBuf == key {
		s.typeBuf = ""
		s.typePrev = s.typeMatch
	}
	s.typeBuf += key
	s.typeAt = now
	idx := selectPrefixMatch(s.flat, s.typeBuf, s.typePrev+1)
	if idx >= 0 {
		s.typeMatch = idx
		s.setActive(idx, true)
		return
	}
	if ch != ' ' {
		s.typeBuf = ""
	}
}

// selectTypeaheadChar 把虚拟键码映射成可打印字符(A-Z / 0-9 / 小键盘数字 / 空格)。
func selectTypeaheadChar(vk uintptr) (byte, bool) {
	switch {
	case vk >= 'A' && vk <= 'Z':
		return byte(vk), true
	case vk >= '0' && vk <= '9':
		return byte(vk), true
	case vk >= 0x60 && vk <= 0x69: // VK_NUMPAD0..VK_NUMPAD9
		return byte('0' + vk - 0x60), true
	case vk == 0x20: // VK_SPACE
		return ' ', true
	}
	return 0, false
}

// selectPrefixMatch 从 start 起循环查找第一个可用条目, 其标签以 prefix 开头
// (大小写不敏感)。start 可以越界/为负, 内部按环形取模。
func selectPrefixMatch(rows []*selectRow, prefix string, start int32) int32 {
	n := int32(len(rows))
	if n == 0 || prefix == "" {
		return -1
	}
	p := strings.ToLower(prefix)
	for off := int32(0); off < n; off++ {
		i := (start + off) % n
		if i < 0 {
			i += n
		}
		r := rows[i]
		if r == nil || r.kind != selectRowItem || r.item.Disabled {
			continue
		}
		if strings.HasPrefix(strings.ToLower(selectItemLabel(r.item)), p) {
			return i
		}
	}
	return -1
}

// selectAllowRapidCycle 报告条目是否允许"同字符连按循环": 只要有任一条目的
// 前两个字符相同(如 llama / aaron), 就必须按前缀匹配, 不能再把连按当循环。
func selectAllowRapidCycle(rows []*selectRow) bool {
	for _, r := range rows {
		if r == nil || r.kind != selectRowItem || r.item.Disabled {
			continue
		}
		label := []rune(selectItemLabel(r.item))
		if len(label) >= 2 && unicodeLower(label[0]) == unicodeLower(label[1]) {
			return false
		}
	}
	return true
}

func unicodeLower(r rune) rune {
	if r >= 'A' && r <= 'Z' {
		return r + ('a' - 'A')
	}
	return r
}

// setActive 设置键盘高亮条目: 非搜索形态焦点落到它的按钮上(bg-accent 随焦点走);
// 搜索形态焦点留在 Edit, 只重绘高亮行。
func (s *Select) setActive(idx int32, reveal bool) {
	if s == nil {
		return
	}
	if idx < 0 || idx >= int32(len(s.flat)) {
		s.clearActive()
		return
	}
	prev := s.active
	s.active = idx
	// 高亮随焦点走, 焦点 change 不一定让旧行重绘(原生按钮只有状态变化才刷), 显式补两笔
	if prev != idx && prev >= 0 && int(prev) < len(s.flat) {
		s.redrawRow(s.flat[prev])
	}
	r := s.flat[idx]
	if s.edit != nil {
		s.redrawRow(r)
	} else if r.btn != nil {
		r.btn.SetFocus()
		r.btn.Redraw(false)
	}
	if reveal {
		s.revealRow(idx)
	}
	if prev != idx && r.kind == selectRowItem {
		it := r.item
		for _, fn := range s.activeCbs {
			fn(it)
		}
	}
}

// clearActive 清除当前高亮与非搜索形态弹层的行焦点(默认不高亮时打开不能残留上次的行焦点)。
func (s *Select) clearActive() {
	if s == nil {
		return
	}
	prev := s.active
	s.active = -1
	if s.edit == nil && s.panel != nil && s.panel.win != nil &&
		xc.XC_IsHXCGUI(s.panel.win.Handle, xcc.XC_WINDOW) {
		xc.XWnd_SetFocusEle(s.panel.win.Handle, 0)
	}
	if prev >= 0 && int(prev) < len(s.flat) {
		s.redrawRow(s.flat[prev])
	}
	s.redrawRows()
}

func (s *Select) redrawRow(r *selectRow) {
	if r == nil {
		return
	}
	if r.btn != nil && xc.XC_IsHXCGUI(r.btn.Handle, xcc.XC_ELE) {
		r.btn.Redraw(false)
	}
	if r.ele != nil && xc.XC_IsHXCGUI(r.ele.Handle, xcc.XC_ELE) {
		r.ele.Redraw(true)
	}
}

func (s *Select) redrawRows() {
	if s == nil {
		return
	}
	for _, r := range s.flat {
		s.redrawRow(r)
	}
}

// setHover 记录鼠标悬停的条目下标(-1 = 离开), 并重绘受影响的两行。
//
// 默认模式下同时把"当前高亮"搬过去(setActive): 原生按钮的悬停不改焦点, 不搬的话
// 打开时高亮的选中项/首项会一直亮着, 而悬停行也亮, 看起来像两项都处于悬停态。
func (s *Select) setHover(idx int32) {
	if s == nil || s.hoverIdx == idx {
		return
	}
	prev := s.hoverIdx
	s.hoverIdx = idx
	if prev >= 0 && int(prev) < len(s.flat) {
		s.redrawRow(s.flat[prev])
	}
	if idx < 0 || int(idx) >= len(s.flat) {
		return
	}
	r := s.flat[idx]
	s.redrawRow(r)
	if !s.noHoverHl && s.rowSelectable(r) {
		s.setActive(idx, false)
	}
}

// moveActive 按 dir(+1/-1)移动高亮, 跳过禁用 / 超限 / 非条目行。
func (s *Select) moveActive(dir int32) {
	if len(s.flat) == 0 {
		return
	}
	i := s.active
	if i < 0 {
		if dir > 0 {
			i = -1
		} else {
			i = int32(len(s.flat))
		}
	}
	for {
		i += dir
		if i < 0 || i >= int32(len(s.flat)) {
			return
		}
		if s.rowSelectable(s.flat[i]) {
			s.setActive(i, true)
			return
		}
	}
}

// revealRow 把行滚进可视区(视口 = 弹层高 - 上下 p-1)。
func (s *Select) revealRow(idx int32) {
	if s.panel == nil || s.scroll == nil || !s.panel.IsOpen() || idx < 0 || idx >= int32(len(s.flat)) {
		return
	}
	r := s.flat[idx]
	vh := s.panel.ch - selectPad*2
	pos := xc.XSView_GetViewPosV(s.scroll.Handle) // 当前滚动位(像素)
	if r.top < pos {
		s.scroll.ScrollPosYV(r.top)
	} else if r.top+selectRowHeight(r.kind) > pos+vh {
		s.scroll.ScrollPosYV(r.top + selectRowHeight(r.kind) - vh)
	}
}

// itemAlignedPos 计算 item-aligned 弹层位置(radix SelectContent position=默认):
// 选中项正对触发区(两种盒子高度不同, 按**中心**对齐, 同 alignComboPopup 的推导),
// 水平居中于触发区; 返回逻辑像素, 原点 = 宿主窗口矩形原点(同 popoverPanel.Show)。
// 内容超出弹层高时顺带算出"选中项对到触发区中心"的滚动位(pendingScroll), Open 落位后应用。
func (s *Select) itemAlignedPos() (int32, int32) {
	var trig xc.RECT
	xc.XEle_GetWndClientRect(s.Handle, &trig)
	hWnd := xc.XWidget_GetHWINDOW(s.Handle)
	if hWnd <= 0 {
		return 0, 0
	}
	var wr xc.RECT
	xc.XWnd_GetRect(hWnd, &wr)

	cw, ch := s.popupSize()
	trigH := trig.Bottom - trig.Top
	trigW := trig.Right - trig.Left
	selRow := s.initialActive()
	selTop := int32(0)
	if selRow >= 0 {
		selTop = s.flat[selRow].top
	}
	// 弹层顶 = 触发区顶 - 选中项偏移: 选中项在弹层内容里的 y = pad + top - scroll,
	// 要它落在触发区中心 (trigH-条目高)/2 处。
	s.pendingScroll = selTop + selectPad - (trigH-selectItemH)/2
	content := selectPad*2 + s.contentHeight()
	if s.pendingScroll > content-ch {
		s.pendingScroll = content - ch
	}
	if s.pendingScroll < 0 {
		s.pendingScroll = 0
	}
	x := wr.Left + trig.Left + (trigW-cw)/2
	y := wr.Top + trig.Top - (selTop + selectPad - s.pendingScroll) + (trigH-selectItemH)/2
	return x, y
}

// ===== 触发区绘制 =====

// naturalWidth 量出 w-fit 触发区宽: pl-2.5 + 前缀 + 内容 + 尾部保留 + 2。
func (s *Select) naturalWidth() int32 {
	t := xui.Current()
	f := xui.FontHandle(t.FontDefault)
	w := int32(10) + s.prefixWidth(t) + s.trailingWidth(t) + 2
	if s.multiple && len(s.values) > 0 {
		cf := selectChipFont(t)
		w += selectChipsPad
		for i, it := range s.chipEntries() {
			if i > 0 {
				w += selectChipGap
			}
			w += selectChipWidth(s.displayText(it), cf, true)
		}
		if s.edit != nil {
			w += selectChipGap + selectSearchMin
		}
		return w
	}
	if s.multiple {
		if s.placeholder != "" {
			w += xui.TextWidth(s.placeholder, f)
		} else {
			w += 24
		}
		return w
	}
	if it, ok := s.Selected(); ok {
		text := s.displayText(it)
		if it.Icon != "" {
			w += 16
			if text != "" {
				w += 6
			}
		}
		w += xui.TextWidth(text, f)
	} else if s.placeholder != "" {
		w += xui.TextWidth(s.placeholder, f)
	} else {
		w += 24 // 空触发区的最小可视宽
	}
	return w
}

// onPaint 触发区: 与 NativeComboBox.onPaint 同一套规则(border-input / focus-visible 环 /
// aria-invalid / 暗色 bg-input/30 悬停加深 / disabled) + 前后缀 / chips / 清除 / 加载。
func (s *Select) onPaint(hEle int, hDraw int, pbHandled *bool) int {
	p := xui.BeginPaint(hEle, hDraw)
	if p == nil {
		return 0
	}
	*pbHandled = true
	t := xui.Current()
	st := xui.StateOf(hEle)
	if s.edit != nil && xc.XC_IsHXCGUI(s.edit.Handle, xcc.XC_ELE) {
		// 输入区在透明 Edit 上: 焦点/悬停状态以 Edit 为准(文本输入聚焦即算 focus-visible)。
		es := xui.StateOf(s.edit.Handle)
		st.Focused = es.Focused
		st.Hover = st.Hover || es.Hover
		st.Pressed = st.Pressed || es.Pressed
	}

	bg, border := t.Card, t.Input
	if st.Disabled {
		bg = t.Input.WithAlpha(128) // disabled:bg-input/50(同 NativeComboBox)
		border = xui.None
	}
	radius := t.RadiusLg()
	if s.size == SelectSizeSm {
		if md := t.RadiusMd(); md < 10 {
			radius = md
		} else {
			radius = 10
		}
	}
	corners := xui.UniformCorners(radius)
	const inset = int32(3)
	switch {
	case s.invalid && !st.Disabled:
		halo, borderColor := t.Destructive.WithAlpha(51), t.Destructive
		if t.IsDark() {
			halo, borderColor = t.Destructive.WithAlpha(102), t.Destructive.WithAlpha(128)
		}
		p.RingFrameCorners(halo, bg, corners)
		inner := xc.RECT{
			Left:   p.Rc.Left + inset,
			Top:    p.Rc.Top + inset,
			Right:  p.Rc.Right - inset,
			Bottom: p.Rc.Bottom - inset,
		}
		if inner.Right-inner.Left > 4 && inner.Bottom-inner.Top > 4 {
			p.StrokeRoundCorners(&inner, borderColor, corners.Inset(inset), 1)
		}
	case st.Focused && !st.Disabled && (s.edit != nil || xui.FocusedByKeyboard()):
		p.FocusFrameCorners(t.Ring, bg, corners)
	default:
		p.FillRoundCorners(&p.Rc, bg, corners)
		// dark:hover:bg-input/50: 暗色触发区有常驻 bg-input/30 底, 悬停加深到 /50
		if t.IsDark() && !st.Disabled {
			a := 0.3 * xui.Hover(hEle, st.Hover && !st.Pressed)
			p.FillRoundCorners(&p.Rc, t.Input.ScaleAlpha(0.3+a), corners)
		}
		p.StrokeRoundCorners(&p.Rc, border, corners, 1)
	}

	// 文字
	fore := t.Foreground
	muted := t.MutedForeground
	if st.Disabled {
		fore = fore.Mix(t.Card, 0.5) // disabled:opacity-50 的文字预混
		muted = muted.Mix(t.Card, 0.5)
	}
	f := xui.FontHandle(t.FontDefault)
	if f != 0 {
		p.Draw.SetFont(f)
	}
	rc := p.Rc
	x := rc.Left + 10 // pl-2.5
	if s.prefixIcon != "" {
		box := xc.RECT{Left: x, Top: rc.Top + (p.H()-16)/2, Right: x + 16, Bottom: rc.Top + (p.H()-16)/2 + 16}
		icol := muted
		if st.Disabled {
			icol = muted
		}
		p.Icon(s.prefixIcon, &box, icol, 2)
		x += 16 + 6
	} else if s.prefixText != "" {
		pw := xui.TextWidth(s.prefixText, f)
		selectDrawText(p, s.prefixText, x, x+pw+2, rc.Top, rc.Bottom, muted)
		x += pw + 6
	}
	contentLeft := x
	contentRight := rc.Right - s.trailingWidth(t)

	if s.multiple && len(s.values) > 0 {
		var client xc.RECT
		xc.XEle_GetClientRect(s.Handle, &client)
		if client.Right <= client.Left {
			client = rc
		}
		s.paintChips(p, t, hEle, client)
	} else {
		show := true
		if s.edit != nil && s.searchQuery != "" {
			show = false // 搜索词由上层 Edit 绘制, 触发区不再画选中项 / 占位符
		}
		if show {
			if s.multiple {
				if s.edit == nil && s.placeholder != "" {
					selectDrawText(p, s.placeholder, contentLeft, contentRight, rc.Top, rc.Bottom, muted)
				}
			} else if it, ok := s.Selected(); ok {
				tx := contentLeft
				if it.Icon != "" {
					box := xc.RECT{Left: tx, Top: rc.Top + (p.H()-16)/2, Right: tx + 16, Bottom: rc.Top + (p.H()-16)/2 + 16}
					p.Icon(it.Icon, &box, fore, 2)
					tx += 16
					if it.Text != "" {
						tx += 6
					}
				}
				text := s.displayText(it)
				if text != "" {
					selectDrawText(p, text, tx, contentRight, rc.Top, rc.Bottom, fore)
				}
			} else if s.edit == nil && s.placeholder != "" {
				selectDrawText(p, s.placeholder, contentLeft, contentRight, rc.Top, rc.Bottom, muted)
			}
		}
	}

	// 右侧: 清除钮 > 加载 > suffix > 默认箭头
	iconRC := xc.RECT{
		Left:   rc.Right - 26,
		Top:    rc.Top + (p.H()-16)/2,
		Right:  rc.Right - 10,
		Bottom: rc.Top + (p.H()-16)/2 + 16,
	}
	iconCol := muted
	switch {
	case s.clearVisible():
		p.Icon(icons.IconX, &iconRC, iconCol, 2)
	case s.loading:
		p.IconRotated(icons.IconLoaderCircle, &iconRC, iconCol, 2, xui.Spin(hEle, true)*2*math.Pi)
	case s.suffixIcon != "":
		p.Icon(s.suffixIcon, &iconRC, iconCol, 2)
	case s.suffixText != "":
		sw := xui.TextWidth(s.suffixText, f)
		selectDrawTextRight(p, s.suffixText, rc.Right-10-sw, rc.Right-10, rc.Top, rc.Bottom, iconCol)
	default:
		p.Icon(icons.IconChevronDown, &iconRC, iconCol, 2)
	}
	return 0
}

// selectDrawText 在 [left,right] 内左对齐垂直居中画单行文字。
func selectDrawText(p *xui.Painter, text string, left, right, top, bottom int32, col xui.Color) {
	if text == "" || right <= left {
		return
	}
	dy := textVDy(text)
	rc := xc.RECTF{
		Left:   float32(left),
		Top:    float32(top) - dy,
		Right:  float32(right),
		Bottom: float32(bottom) - dy,
	}
	p.TextF(text, &rc, col, xcc.TextAlignFlag_Left|xcc.TextAlignFlag_Vcenter|xcc.TextFormatFlag_NoWrap)
}

func selectDrawTextRight(p *xui.Painter, text string, left, right, top, bottom int32, col xui.Color) {
	if text == "" || right <= left {
		return
	}
	dy := textVDy(text)
	rc := xc.RECTF{
		Left:   float32(left),
		Top:    float32(top) - dy,
		Right:  float32(right),
		Bottom: float32(bottom) - dy,
	}
	p.TextF(text, &rc, col, xcc.TextAlignFlag_Right|xcc.TextAlignFlag_Vcenter|xcc.TextFormatFlag_NoWrap)
}

// ===== chips =====

func selectChipFont(t *xui.Theme) int {
	if t == nil {
		return 0
	}
	return xui.FontHandle(xui.FontSpec{Family: t.FontDefault.Family, Size: 12})
}

func selectChipWidth(label string, f int, remove bool) int32 {
	w := selectChipPad*2 + xui.TextWidth(label, f)
	if remove {
		w += selectChipGap + selectChipXHit + 2
	}
	return w
}

func selectChipCenter(rc xc.RECT, sz int32) xc.RECT {
	cx, cy := (rc.Left+rc.Right)/2, (rc.Top+rc.Bottom)/2
	return xc.RECT{Left: cx - sz/2, Top: cy - sz/2, Right: cx - sz/2 + sz, Bottom: cy - sz/2 + sz}
}

func (s *Select) chipEntries() []SelectItem {
	if s == nil {
		return nil
	}
	out := make([]SelectItem, 0, len(s.values))
	for _, v := range s.values {
		if it, ok := s.itemByValue(v); ok {
			out = append(out, it)
		} else {
			out = append(out, SelectItem{Value: v, Text: v})
		}
	}
	return out
}

// layoutChipHits 按触发区矩形排 chip: 数量受 maxTagCount 限制, 宽度放不下的折叠成 +N;
// 搜索形态在最右预留最小 Edit 输入区(约 56px)。
func (s *Select) layoutChipHits(t *xui.Theme, rc xc.RECT) []selectChipHit {
	entries := s.chipEntries()
	if len(entries) == 0 {
		return nil
	}
	f := selectChipFont(t)
	h := selectChipH
	y := rc.Top + (rc.Bottom-rc.Top-h)/2
	right := rc.Right - s.trailingWidth(t)
	if s.edit != nil {
		right -= selectSearchMin
	}
	x := rc.Left + selectChipsPad
	if right < x {
		right = x
	}
	limit := len(entries)
	if s.maxTagCount > 0 && s.maxTagCount < limit {
		limit = s.maxTagCount
	}
	hits := make([]selectChipHit, 0, limit+1)
	for i, it := range entries {
		if i >= limit {
			break
		}
		label := s.displayText(it)
		cw := selectChipWidth(label, f, true)
		need := cw
		if rest := len(entries) - i; rest > 1 {
			need += selectChipGap + selectChipWidth("+"+strconv.Itoa(rest), f, false)
		}
		if x+need > right {
			break
		}
		hit := selectChipHit{
			label: label,
			value: it.Value,
			hasX:  true,
			rc:    xc.RECT{Left: x, Top: y, Right: x + cw, Bottom: y + h},
		}
		hit.x = xc.RECT{
			Left:   hit.rc.Right - 2 - selectChipXHit,
			Top:    hit.rc.Top + (h-selectChipXHit)/2,
			Right:  hit.rc.Right - 2,
			Bottom: hit.rc.Top + (h-selectChipXHit)/2 + selectChipXHit,
		}
		hits = append(hits, hit)
		x = hit.rc.Right + selectChipGap
	}
	if hidden := len(entries) - len(hits); hidden > 0 {
		label := "+" + strconv.Itoa(hidden)
		cw := selectChipWidth(label, f, false)
		if x+cw > right {
			cw = right - x
		}
		if cw > 0 {
			hits = append(hits, selectChipHit{
				label: label,
				rc:    xc.RECT{Left: x, Top: y, Right: x + cw, Bottom: y + h},
			})
		}
	}
	return hits
}

// ensureChipHits 在命中块缺失 / 触发区尺寸变化时按当前客户区重算。
func (s *Select) ensureChipHits() {
	if s == nil || !s.multiple || s.Button == nil {
		return
	}
	var rc xc.RECT
	xc.XEle_GetClientRect(s.Handle, &rc)
	w, h := rc.Right-rc.Left, rc.Bottom-rc.Top
	if w <= 0 || h <= 0 {
		return
	}
	if s.hitsValid && w == s.hitsW && h == s.hitsH {
		return
	}
	s.chipHits = s.layoutChipHits(xui.Current(), rc)
	s.hitsW, s.hitsH, s.hitsValid = w, h, true
}

// chipRemoveAt 返回命中的 chip × 下标(仅带移除钮的 chip; 溢出 "+N" 无移除钮)。
func (s *Select) chipRemoveAt(x, y int32) int {
	if s == nil || !s.multiple {
		return -1
	}
	s.ensureChipHits()
	for i := range s.chipHits {
		h := &s.chipHits[i]
		if h.hasX && selectInRect(h.x, x, y) {
			return i
		}
	}
	return -1
}

// paintChips 画触发区 chips: bg-muted + rounded-sm + text-xs; × 默认半透明, 悬停到全色。
func (s *Select) paintChips(p *xui.Painter, t *xui.Theme, hEle int, rc xc.RECT) {
	hits := s.layoutChipHits(t, rc)
	s.chipHits = hits
	s.hitsW = rc.Right - rc.Left
	s.hitsH = rc.Bottom - rc.Top
	s.hitsValid = true
	if len(hits) == 0 {
		return
	}
	f := selectChipFont(t)
	if f != 0 {
		p.Draw.SetFont(f)
	}
	disabled := !s.IsEnable()
	chipBg := t.Muted
	if t.IsDark() {
		// 暗色触发区自带 input/30 叠加底, 与 Muted 几乎同色; 掺一点前景色把 chip 底抬亮一档。
		chipBg = t.Muted.Mix(t.Foreground, 0.08)
	}
	fore := t.Foreground
	xBase := fore.ScaleAlpha(0.5) // × 的 opacity-50
	if disabled {
		chipBg = chipBg.Mix(t.Card, 0.5)
		fore = fore.Mix(t.Card, 0.5)
		xBase = xBase.Mix(t.Card, 0.5)
	}
	for i, hit := range hits {
		hv := xui.HoverItem(hEle, int32(i), !disabled && s.hoverChip == int32(i))
		p.FillRound(&hit.rc, chipBg, t.RadiusSm())
		tr := xc.RECT{
			Left:   hit.rc.Left + selectChipPad,
			Top:    hit.rc.Top,
			Right:  hit.rc.Right - selectChipPad,
			Bottom: hit.rc.Bottom,
		}
		if hit.hasX {
			tr.Right = hit.x.Left - 4
		}
		if hit.label != "" && tr.Right > tr.Left {
			dy := textVDy(hit.label)
			trf := xc.RECTF{
				Left:   float32(tr.Left),
				Top:    float32(tr.Top) - dy,
				Right:  float32(tr.Right),
				Bottom: float32(tr.Bottom) - dy,
			}
			p.TextF(hit.label, &trf, fore, xcc.TextAlignFlag_Left|xcc.TextAlignFlag_Vcenter)
		}
		if hit.hasX {
			glyph := selectChipCenter(hit.x, selectChipXSz)
			p.Icon(icons.IconX, &glyph, xui.Fade(xBase, fore, hv), 2)
		}
	}
	// 画笔字体是接着这个 hDraw 用的, 不还原会把原生绘制也带成 12px。
	if f := xui.FontHandle(t.FontDefault); f != 0 {
		p.Draw.SetFont(f)
	}
}

// ===== 弹层条目绘制 =====

// paintItem 自绘条目行: 高亮 rounded-md bg-accent(键盘/初始选中项; 默认模式下悬停
// 也会把高亮搬过来), 选中右侧 check, 禁用 / 超限 50% 预混。文字/图标颜色实时取令牌。
func (s *Select) paintItem(r *selectRow, hEle int, hDraw int, pbHandled *bool) {
	p := xui.BeginPaint(hEle, hDraw)
	if p == nil {
		return
	}
	*pbHandled = true
	t := xui.Current()
	st := xui.StateOf(hEle)

	p.FillRound(&p.Rc, t.Popover, 0) // 擦底(透明元素重绘不擦底)
	disabled := s.rowDisabled(r)
	// highlightItemOnHover=false 是"纯悬停完全不画反馈"(上游语义): 只有高亮一种笔画。
	var lit bool
	if s.edit != nil {
		lit = s.active == r.idx
		if !s.noHoverHl && s.hoverIdx == r.idx {
			lit = true
		}
	} else {
		lit = st.Focused || s.active == r.idx || (!s.noHoverHl && s.hoverIdx == r.idx)
	}
	if disabled {
		lit = false
	}
	if hv := xui.Hover(hEle, lit); hv > 0 {
		p.FillRound(&p.Rc, t.Accent.ScaleAlpha(hv), t.RadiusSm())
	}

	fore := t.PopoverForeground
	if disabled {
		fore = fore.Mix(t.Popover, 0.5) // data-disabled:opacity-50
	}
	f := xui.FontHandle(t.FontDefault)
	if f != 0 {
		p.Draw.SetFont(f)
	}
	x := p.Rc.Left + 6 // pl-1.5
	if r.item.Icon != "" && !r.create {
		rc := xc.RECT{Left: x, Top: (p.Rc.Top + p.Rc.Bottom - 16) / 2,
			Right: x + 16, Bottom: (p.Rc.Top + p.Rc.Bottom + 16) / 2}
		p.Icon(r.item.Icon, &rc, fore, 2)
		x += 16
		if r.item.Text != "" {
			x += 6
		}
	}
	if r.item.Text != "" {
		dy := textVDy(r.item.Text)
		rc := xc.RECTF{
			Left:   float32(x),
			Top:    float32(p.Rc.Top) - dy,
			Right:  float32(p.Rc.Right - 24), // pr-8: 给 check 留位
			Bottom: float32(p.Rc.Bottom) - dy,
		}
		p.TextF(r.item.Text, &rc, fore, xcc.TextAlignFlag_Left|xcc.TextAlignFlag_Vcenter)
	}
	if !r.create && s.isSelected(r.item.Value) && !r.item.Disabled {
		// 选中项右侧 check(absolute right-2 size-4)
		rc := xc.RECT{
			Left:   p.Rc.Right - 24,
			Top:    (p.Rc.Top + p.Rc.Bottom - 16) / 2,
			Right:  p.Rc.Right - 8,
			Bottom: (p.Rc.Top + p.Rc.Bottom + 16) / 2,
		}
		col := t.PopoverForeground
		if disabled {
			col = col.Mix(t.Popover, 0.5)
		}
		p.Icon(icons.IconCheck, &rc, col, 2)
	}
}
