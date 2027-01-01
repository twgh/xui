package ui

import (
	"math"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/twgh/xcgui/drawx"
	"github.com/twgh/xcgui/widget"
	"github.com/twgh/xcgui/window"
	"github.com/twgh/xcgui/xc"
	"github.com/twgh/xcgui/xcc"
	"github.com/twgh/xui"
	"github.com/twgh/xui/icons"
)

// TreeSelect 树选择框(桌面扩展, 借鉴 Ant Design TreeSelect 的交互语义; shadcn 没有官方 tree-select):
// 触发区 / 搜索 / chips / 清除与 Select 同一套壳体, 弹层是一棵按展开集拍平的自绘树。
//   - 单选: 点节点标题选中并关闭, 父节点也能选(Unselectable 除外), 触发区显示 Title;
//   - 多选(WithTreeSelectMultiple): 节点互不关联, 点击标题切换, 触发区 chips 展示;
//   - 复选(WithTreeSelectCheckable): 行首复选框三态, 父子级联, 值 = 已选叶子集合(树序),
//     chips 按 ShowParent(默认) / ShowChild / ShowAll 回填; CheckStrictly 下父子不关联;
//   - 搜索: 触发区透明原生 Edit 输入即过滤, 保留命中节点及其祖先并全部展开;
//   - 展开: 点 chevron 展开 / 收起, 打开时自动展开已选节点的祖先, 动态加载按节点异步;
//   - 弹层: popoverPanel + ScrollArea, 常规锚定(side / align / offset), 展开收起后变高变矮;
//   - 焦点: Focus / Blur + OnFocus / OnBlur 逻辑焦点(弹层打开不算失焦)。
//
// 弹层行不用原生 Tree 做载体: 原生 Tree 的项模板只在"可见时的排版"才实例化, 放进按需显示的
// 弹层小窗会踩"首次只有行底没有文字"的坑(见 DESIGN 第八节 51), 且它与弹层非激活窗口的
// 焦点模型相冲; 这里按展开集拍平成普通 Element 行, 高亮由组件状态驱动。
type TreeSelect struct {
	*widget.Button
	nodes         []*TreeNode
	byValue       map[string]*TreeNode
	parentOf      map[*TreeNode]*TreeNode
	depthOf       map[*TreeNode]int32
	value         string
	values        []string           // 普通多选(按选择顺序)
	checked       map[*TreeNode]bool // 复选: 级联模式含全选父节点, strictly 独立
	checkState    map[*TreeNode]uint8
	multiple      bool
	checkable     bool
	strict        bool
	strategy      TreeSelectShowStrategy
	maxCount      int
	maxTagCount   int
	maxTagLen     int
	placeholder   string
	displayTextFn func(node *TreeNode) string // 触发区 / chip 文字格式化, nil = Title(空回落 Value)
	size          SelectSize
	invalid       bool
	disabled      bool
	readOnly      bool
	// 展开 / 动态加载
	expanded       map[string]bool
	expandAllDef   bool
	expandDefaults []string
	expandAction   TreeSelectExpandAction
	loadData       func(node *TreeNode, done func([]*TreeNode))
	loading        map[*TreeNode]bool
	loadIntent     map[*TreeNode]byte // bit0 = 加载后展开, bit1 = 加载后勾选
	// 搜索
	search          bool
	searchSet       bool
	searchQuery     string
	filterFn        func(input string, node *TreeNode) bool
	filterOff       bool
	filterProps     []string
	autoClearSearch bool
	edit            *widget.Edit
	suppressEdit    bool
	rowsDirty       bool
	builtQuery      string // 当前 flat 对应的搜索词(查询变化后需重建)
	// 清除 / 悬停 / 前后缀
	clearOn    bool
	hoverClear bool
	hoverChip  int32
	prefixIcon string
	prefixText string
	suffixIcon string
	suffixText string
	emptyText  string
	// 高亮 / 键盘
	active         *TreeNode
	hoverIdx       int32
	typeBuf        string
	typeAt         time.Time
	typePrev       *TreeNode
	typeMatch      *TreeNode
	rapidCycle     bool
	lastClick      *TreeNode
	lastClickAt    time.Time
	keepFocusClose bool
	focusActive    bool
	// chips 命中块(触发区坐标)
	chipHits  []treeSelectChipHit
	hitsW     int32
	hitsH     int32
	hitsValid bool
	// 弹层
	side        PopoverSide
	align       PopoverAlign
	sideOffset  int32
	alignOffset int32
	popupW      int32
	panel       *popoverPanel
	scroll      *ScrollArea
	rows        *widget.LayoutEle
	flat        []*treeSelectRow
	built       bool
	hWindow     int // 挂窗口级 KeyDown 的宿主窗口(方向键不能被框架拿去切焦点)
	keyID       int
	// 回调
	changes   []func(nodes []*TreeNode, values []string)
	selects   []func(node *TreeNode, selected bool)
	clears    []func()
	searches  []func(query string)
	expands   []func(keys []string)
	opens     []func(open bool)
	focusCbs  []func()
	blurCbs   []func()
	activeCbs []func(node *TreeNode)
}

// 行内命中区(按横坐标判定)。
const (
	treeSelectZoneTitle = iota
	treeSelectZoneChevron
	treeSelectZoneCheck
)

// TreeSelectOption 树选择配置项。
type TreeSelectOption func(*TreeSelect)

// treeSelectBoolOpt 解析"可选 bool 参数"的选项: 不传 = 默认值。
func treeSelectBoolOpt(on []bool, def bool) bool {
	if len(on) == 0 {
		return def
	}
	return on[0]
}

// WithTreeSelectNodes 设置树数据(Value 全树唯一; 重复时后者覆盖)。
func WithTreeSelectNodes(nodes []*TreeNode) TreeSelectOption {
	return func(s *TreeSelect) { s.nodes = nodes }
}

// WithTreeSelectValue 设置初始选中值(单选; 按 TreeNode.Value 匹配)。
func WithTreeSelectValue(v string) TreeSelectOption {
	return func(s *TreeSelect) { s.value = v }
}

// WithTreeSelectValues 设置多选初始值(普通多选按选择顺序; 复选级联下传父级值等价于勾选其全部可选叶子)。
func WithTreeSelectValues(vs ...string) TreeSelectOption {
	return func(s *TreeSelect) { s.values = append([]string(nil), vs...) }
}

// WithTreeSelectPlaceholder 设置未选择时的占位文本。
func WithTreeSelectPlaceholder(s string) TreeSelectOption {
	return func(t *TreeSelect) { t.placeholder = s }
}

// WithTreeSelectDisplayText 自定义触发区 / chip 的节点文字(对应 treeNodeLabelProp 的格式化口径):
// 弹层里节点仍显示 Title。传 nil 恢复默认(Title, 空则回落 Value)。
func WithTreeSelectDisplayText(fn func(node *TreeNode) string) TreeSelectOption {
	return func(t *TreeSelect) { t.displayTextFn = fn }
}

// WithTreeSelectMultiple 多选(节点互不关联, 无复选框): 点击标题切换, 触发区 chips 展示。
func WithTreeSelectMultiple() TreeSelectOption {
	return func(s *TreeSelect) { s.multiple = true }
}

// WithTreeSelectCheckable 复选模式(隐含多选): 行首复选框, 父子级联, 值 = 已选叶子集合。
func WithTreeSelectCheckable() TreeSelectOption {
	return func(s *TreeSelect) { s.checkable = true }
}

// WithTreeSelectCheckStrictly 复选且父子不关联(隐含复选模式): 每个节点独立勾选, 值可含父节点。
func WithTreeSelectCheckStrictly() TreeSelectOption {
	return func(s *TreeSelect) { s.strict = true }
}

// WithTreeSelectShowParent 全选父级在触发区收敛为一个 chip(默认)。
func WithTreeSelectShowParent() TreeSelectOption {
	return func(s *TreeSelect) { s.strategy = TreeSelectShowParent }
}

// WithTreeSelectShowChild 触发区只列叶子 chip。
func WithTreeSelectShowChild() TreeSelectOption {
	return func(s *TreeSelect) { s.strategy = TreeSelectShowChild }
}

// WithTreeSelectShowAll 触发区列出全选父级与叶子 chip。
func WithTreeSelectShowAll() TreeSelectOption {
	return func(s *TreeSelect) { s.strategy = TreeSelectShowAll }
}

// WithTreeSelectMaxCount 多选最多可选数量(<=0 不限): 复选级联按叶子计数, 其余按节点数;
// 达到上限后不可再选的节点按禁用态展示(已选项仍可取消)。
func WithTreeSelectMaxCount(n int) TreeSelectOption {
	return func(s *TreeSelect) { s.maxCount = n }
}

// WithTreeSelectMaxTagCount 触发区最多同时显示的 chip 数(<=0 按宽度自适应); 其余折叠为 +N。
func WithTreeSelectMaxTagCount(n int) TreeSelectOption {
	return func(s *TreeSelect) { s.maxTagCount = n }
}

// WithTreeSelectMaxTagTextLength chip 文字最大 rune 数(<=0 不截断); 超出截断加省略号。
func WithTreeSelectMaxTagTextLength(n int) TreeSelectOption {
	return func(s *TreeSelect) { s.maxTagLen = n }
}

// WithTreeSelectSearch 开启 / 关闭触发区搜索(单选默认关, 多选 / 复选默认开)。
// 不传参数 = 开启; 传 false = 显式关闭。
func WithTreeSelectSearch(on ...bool) TreeSelectOption {
	return func(s *TreeSelect) { s.search = treeSelectBoolOpt(on, true); s.searchSet = true }
}

// WithTreeSelectFilter 自定义过滤函数(对应 filterTreeNode 函数形态):
// input 是当前搜索词, node 是候选节点, 返回 true 表示保留(其祖先一并保留)。
func WithTreeSelectFilter(fn func(input string, node *TreeNode) bool) TreeSelectOption {
	return func(s *TreeSelect) { s.filterFn = fn }
}

// WithTreeSelectFilterOff 关闭内置过滤(对应 filterTreeNode=false): 搜索不隐藏任何节点,
// 由 OnSearch + SetNodes 自行决定数据。
func WithTreeSelectFilterOff() TreeSelectOption {
	return func(s *TreeSelect) { s.filterOff = true }
}

// WithTreeSelectFilterProp 设置搜索匹配的字段(对应 treeNodeFilterProp):
// "title" 匹配节点显示文字, "value" 匹配节点值。不传默认两字段都匹配。
func WithTreeSelectFilterProp(props ...string) TreeSelectOption {
	return func(s *TreeSelect) { s.filterProps = append([]string(nil), props...) }
}

// WithTreeSelectNotFound 设置过滤无结果时的空态文案(默认"没有找到结果。")。
func WithTreeSelectNotFound(s string) TreeSelectOption {
	return func(t *TreeSelect) { t.emptyText = s }
}

// WithTreeSelectAutoClearSearch 多选 / 复选切换值后是否自动清空搜索词(默认 true, 对应 autoClearSearchValue)。
func WithTreeSelectAutoClearSearch(on bool) TreeSelectOption {
	return func(s *TreeSelect) { s.autoClearSearch = on }
}

// WithTreeSelectDefaultExpandAll 初始展开全部有子节点的节点(待加载节点除外)。
func WithTreeSelectDefaultExpandAll() TreeSelectOption {
	return func(s *TreeSelect) { s.expandAllDef = true }
}

// WithTreeSelectDefaultExpandedKeys 初始展开的节点值(对应 treeDefaultExpandedKeys)。
func WithTreeSelectDefaultExpandedKeys(keys ...string) TreeSelectOption {
	return func(s *TreeSelect) { s.expandDefaults = append([]string(nil), keys...) }
}

// WithTreeSelectExpandAction 点击节点标题时的展开行为(默认 TreeSelectExpandNone: 点标题选中)。
// TreeSelectExpandClick: 有子节点的标题点击 = 展开 / 收起, 只有叶子能选;
// TreeSelectExpandDoubleClick: 单击仍选中, 双击标题展开 / 收起(单选会在首次点击关闭)。
func WithTreeSelectExpandAction(a TreeSelectExpandAction) TreeSelectOption {
	return func(s *TreeSelect) { s.expandAction = a }
}

// WithTreeSelectLoadData 节点级异步加载(对应 loadData): 没有 Children 且未声明 IsLeaf 的节点
// 视为待加载, 展开它时显示旋转图标并调用 fn; done(children) 可在任意 goroutine 调用,
// 空结果表示没有下级(节点转为叶子)。搜索过滤时不会触发加载。
func WithTreeSelectLoadData(fn func(node *TreeNode, done func([]*TreeNode))) TreeSelectOption {
	return func(s *TreeSelect) { s.loadData = fn }
}

// WithTreeSelectSize 设置触发区尺寸(sm = h-7 = 28)。
func WithTreeSelectSize(s SelectSize) TreeSelectOption {
	return func(t *TreeSelect) { t.size = s }
}

// WithTreeSelectInvalid 设置校验失败态(aria-invalid)。
func WithTreeSelectInvalid() TreeSelectOption {
	return func(s *TreeSelect) { s.invalid = true }
}

// WithTreeSelectDisabled 禁用触发区。
func WithTreeSelectDisabled() TreeSelectOption {
	return func(s *TreeSelect) { s.disabled = true }
}

// WithTreeSelectReadOnly 只读: 弹层仍可打开、展开浏览、搜索, 但选不进去、勾不上、chip 不能移除。
func WithTreeSelectReadOnly() TreeSelectOption {
	return func(s *TreeSelect) { s.readOnly = true }
}

// WithTreeSelectClear 是否显示清除按钮(对应 allowClear, 默认关; 不传参数 = 开)。
// 有值且触发区悬停 / 键盘聚焦时右侧箭头切为 ×, 点击清空并触发 OnClear。
func WithTreeSelectClear(on ...bool) TreeSelectOption {
	return func(s *TreeSelect) { s.clearOn = treeSelectBoolOpt(on, true) }
}

// WithTreeSelectPrefixIcon 触发区内容左侧的 16px 前置图标(lucide 24 网格 path)。
func WithTreeSelectPrefixIcon(icon string) TreeSelectOption {
	return func(s *TreeSelect) { s.prefixIcon = icon }
}

// WithTreeSelectPrefixText 触发区内容左侧的前置文字(muted 色)。
func WithTreeSelectPrefixText(s string) TreeSelectOption {
	return func(t *TreeSelect) { t.prefixText = s }
}

// WithTreeSelectSuffixIcon 用自定义 16px 图标替代右侧默认 chevron-down。
func WithTreeSelectSuffixIcon(icon string) TreeSelectOption {
	return func(s *TreeSelect) { s.suffixIcon = icon }
}

// WithTreeSelectSuffixText 用自定义文字替代右侧默认 chevron-down。
func WithTreeSelectSuffixText(s string) TreeSelectOption {
	return func(t *TreeSelect) { t.suffixText = s }
}

// WithTreeSelectSide 设置弹层相对触发区的方位(默认 PopoverSideBottom, 放不下自动翻转)。
func WithTreeSelectSide(side PopoverSide) TreeSelectOption {
	return func(s *TreeSelect) { s.side = side }
}

// WithTreeSelectAlign 设置弹层与触发区在交叉轴上的对齐(默认 PopoverAlignStart)。
func WithTreeSelectAlign(align PopoverAlign) TreeSelectOption {
	return func(s *TreeSelect) { s.align = align }
}

// WithTreeSelectSideOffset 设置弹层与触发区的间距(默认 4)。
func WithTreeSelectSideOffset(px int32) TreeSelectOption {
	return func(s *TreeSelect) { s.sideOffset = px }
}

// WithTreeSelectAlignOffset 设置沿交叉轴的偏移(默认 0): 上下方位正数向右, 左右方位正数向下。
func WithTreeSelectAlignOffset(px int32) TreeSelectOption {
	return func(s *TreeSelect) { s.alignOffset = px }
}

// WithTreeSelectPopupWidth 固定弹层宽度(px, <=0 恢复默认: max(触发区宽, 192))。
func WithTreeSelectPopupWidth(px int32) TreeSelectOption {
	return func(s *TreeSelect) { s.popupW = px }
}

// WithTreeSelectOnChange 初始注册 OnChange。
func WithTreeSelectOnChange(fn func(nodes []*TreeNode, values []string)) TreeSelectOption {
	return func(s *TreeSelect) { s.OnChange(fn) }
}

// WithTreeSelectOnSelect 初始注册 OnSelect。
func WithTreeSelectOnSelect(fn func(node *TreeNode, selected bool)) TreeSelectOption {
	return func(s *TreeSelect) { s.OnSelect(fn) }
}

// WithTreeSelectOnClear 初始注册 OnClear。
func WithTreeSelectOnClear(fn func()) TreeSelectOption {
	return func(s *TreeSelect) { s.OnClear(fn) }
}

// WithTreeSelectOnSearch 初始注册 OnSearch。
func WithTreeSelectOnSearch(fn func(query string)) TreeSelectOption {
	return func(s *TreeSelect) { s.OnSearch(fn) }
}

// WithTreeSelectOnExpand 初始注册 OnExpand。
func WithTreeSelectOnExpand(fn func(keys []string)) TreeSelectOption {
	return func(s *TreeSelect) { s.OnExpand(fn) }
}

// WithTreeSelectOnOpenChange 初始注册开合回调。
func WithTreeSelectOnOpenChange(fn func(open bool)) TreeSelectOption {
	return func(s *TreeSelect) { s.OnOpenChange(fn) }
}

// WithTreeSelectOnFocus 初始注册获得焦点回调。
func WithTreeSelectOnFocus(fn func()) TreeSelectOption {
	return func(s *TreeSelect) { s.OnFocus(fn) }
}

// WithTreeSelectOnBlur 初始注册失去焦点回调。
func WithTreeSelectOnBlur(fn func()) TreeSelectOption {
	return func(s *TreeSelect) { s.OnBlur(fn) }
}

// WithTreeSelectOnActive 初始注册高亮节点变化回调。
func WithTreeSelectOnActive(fn func(node *TreeNode)) TreeSelectOption {
	return func(s *TreeSelect) { s.OnActive(fn) }
}

// treeSelectModel 应用选项并解析默认值(拆出来便于单测; 不创建任何控件)。
func treeSelectModel(opts ...TreeSelectOption) *TreeSelect {
	s := &TreeSelect{
		size:            SelectSizeDefault,
		strategy:        TreeSelectShowParent,
		side:            PopoverSideBottom,
		align:           PopoverAlignStart,
		sideOffset:      4,
		emptyText:       treeSelectEmptyText,
		autoClearSearch: true,
		expanded:        map[string]bool{},
		checked:         map[*TreeNode]bool{},
		hoverChip:       -1,
		hoverIdx:        -1,
	}
	for _, o := range opts {
		if o != nil {
			o(s)
		}
	}
	if s.strict {
		s.checkable = true
	}
	if s.checkable {
		s.multiple = true
	}
	if !s.searchSet {
		s.search = s.multiple
	}
	if s.maxCount < 0 {
		s.maxCount = 0
	}
	if s.maxTagCount < 0 {
		s.maxTagCount = 0
	}
	if s.maxTagLen < 0 {
		s.maxTagLen = 0
	}
	if s.emptyText == "" {
		s.emptyText = treeSelectEmptyText
	}
	if s.multiple {
		if len(s.values) == 0 && s.value != "" {
			s.values = []string{s.value}
		}
		s.value = ""
	} else {
		if s.value == "" && len(s.values) > 0 {
			s.value = s.values[0]
		}
		s.values = nil
	}
	s.indexNodes()
	s.applyExpandDefaults()
	if s.checkable {
		// 复选模式的初始值要先转进勾选表(级联下父级值展开为叶子), 再走 syncValues 重建状态表
		keys := s.values
		s.values = nil
		s.applyCheckedKeys(keys)
	}
	s.syncValues()
	return s
}

// NewTreeSelect 创建树选择框。cx/cy 传 0: cy 用尺寸档高度, cx 按内容量宽
// (放卡片里通常配 xui.ItemFill 让它铺满)。
func NewTreeSelect(x, y, cx, cy int32, hParent int, opts ...TreeSelectOption) *TreeSelect {
	s := treeSelectModel(opts...)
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
				s.removeNode(s.chipHits[i].node, true)
				return 0
			}
		}
		if s.clearVisible() && treeSelectInRect(treeSelectClearRect(s.triggerRect()), pPt.X, pPt.Y) {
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
		return s.onTriggerKeyDown(wParam, pbHandled)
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
			return 0 // 焦点暂时落在弹层上, 不算离开本控件
		}
		s.notifyFocus(false)
		return 0
	})
	btn.AddEvent_Destroy(func(hEle int, pbHandled *bool) int {
		xui.Spin(hEle, false)
		s.removeKeys()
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

// ===== 键盘挂载 =====

// installKeys 挂窗口级 KeyDown: 可聚焦的 Button / Edit 开了 EnableSwitchFocus 之后,
// xcgui 会把方向键先当成"切换焦点"并在元素回调之前执行 —— 触发区焦点时按 ↑/↓ 会把焦点
// 甩到同窗口其他控件上。窗口级先于元素派发且此时焦点还正确, 按"焦点是不是本组件"分发
// 并置 pbHandled 即可(同 DESIGN 第八节 252)。
func (s *TreeSelect) installKeys() {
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
	// allowAddingMultiple: 同一窗口里可能有很多个 TreeSelect。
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

func (s *TreeSelect) removeKeys() {
	if s.keyID > 0 && s.hWindow != 0 && xc.XC_IsHXCGUI(s.hWindow, xcc.XC_WINDOW) {
		if w := window.NewByHandle(s.hWindow); w != nil {
			w.RemoveEvent(xcc.WM_KEYDOWN, s.keyID)
		}
	}
	s.keyID = 0
}

// onTriggerKeyDown 触发区聚焦(弹层关闭)时的键盘: 方向键 / Enter / Space 打开, Backspace 删末尾 chip。
func (s *TreeSelect) onTriggerKeyDown(wParam uintptr, pbHandled *bool) int {
	if s == nil || s.disabled {
		return 0
	}
	switch wParam {
	case xcc.VK_Up, xcc.VK_Down, xcc.VK_Enter, xcc.VK_Space:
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
		if s.multiple && !s.readOnly && !s.filtering() && s.triggerHasValue() {
			s.removeLast()
			*pbHandled = true
		}
	}
	return 0
}

// onSearchKeyDown 搜索形态: 键盘由触发区 Edit 接收(弹层非激活, 焦点留在 Edit)。
func (s *TreeSelect) onSearchKeyDown(wParam uintptr, pbHandled *bool) int {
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
			s.setActive(s.moveActive(1), true)
		}
		*pbHandled = true
	case xcc.VK_Up:
		if s.IsOpen() {
			s.setActive(s.moveActive(-1), true)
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
			s.searchQuery = ""
			s.setEditTextSilent("")
			s.syncSearchEdit()
			s.Redraw(false)
			*pbHandled = true
		}
	case xcc.VK_Backspace:
		if s.multiple && !s.readOnly && s.searchQuery == "" && s.triggerHasValue() {
			s.removeLast()
			*pbHandled = true
		}
	}
	return 0
}

// panelKeyDown 非搜索形态的弹层键盘(弹层激活, 行是不可聚焦的 Element, 窗口级直接收到)。
func (s *TreeSelect) panelKeyDown(wParam uintptr) bool {
	if wParam == xcc.VK_Esc {
		s.keepFocusClose = true
		return false // 交给 popup 默认的 ESC 关闭, 再走 OnEsc 还焦点
	}
	if s.typeaheadKey(wParam) {
		return true
	}
	switch wParam {
	case xcc.VK_Up:
		s.setActive(s.moveActive(-1), true)
		return true
	case xcc.VK_Down:
		s.setActive(s.moveActive(1), true)
		return true
	case xcc.VK_Home:
		s.setActive(s.firstNavigable(0, 1), true)
		return true
	case xcc.VK_End:
		s.setActive(s.firstNavigable(int32(len(s.flat))-1, -1), true)
		return true
	case xcc.VK_Left:
		s.navLeft()
		return true
	case xcc.VK_Right:
		s.navRight()
		return true
	case xcc.VK_Enter, xcc.VK_Space:
		s.activateActive()
		return true
	case xcc.VK_Backspace:
		if s.multiple && !s.readOnly && s.triggerHasValue() {
			s.removeLast()
			return true
		}
	}
	return false
}

// navLeft ←: 展开的节点收起, 否则回到父节点(过滤态不收起, 只回父级)。
func (s *TreeSelect) navLeft() {
	n := s.active
	if n == nil {
		return
	}
	if s.hasKids(n) && !s.filtering() && s.expanded[n.Value] {
		s.setExpanded(n.Value, false, true)
		return
	}
	if p := s.parentOf[n]; p != nil && s.rowNavigable(p) {
		s.setActive(p, true)
	}
}

// navRight →: 收起的节点展开(待加载先加载), 已展开则进首个可导航子节点。
func (s *TreeSelect) navRight() {
	n := s.active
	if n == nil || s.filtering() {
		return
	}
	if s.hasKids(n) && !s.expanded[n.Value] {
		s.setExpanded(n.Value, true, true) // 待加载节点由 setExpanded 触发加载
		return
	}
	if len(n.Children) == 0 {
		return
	}
	for _, c := range n.Children {
		if c != nil && s.rowNavigable(c) {
			s.setActive(c, true)
			return
		}
	}
}

// activateActive 对高亮节点按 Enter / Space: 复选模式切勾选; 不可选节点只展开; 其余选中 / 切换。
func (s *TreeSelect) activateActive() {
	n := s.active
	if s == nil || n == nil || s.readOnly {
		return
	}
	// 键盘选中后焦点回到触发区: 按 focus-visible 口径画焦点环 / 清除钮(鼠标点击开层不算)
	xui.NoteKeyboard()
	if s.checkable {
		s.toggleCheck(n)
		return
	}
	if !s.selectable(n) {
		if s.hasKids(n) {
			s.toggleExpand(n)
		}
		return
	}
	s.selectNode(n)
}

// ===== typeahead(非搜索形态; 同 Base UI useTypeahead 的桌面等价实现) =====

const treeSelectTypeaheadReset = 750 * time.Millisecond

func (s *TreeSelect) resetTypeahead() {
	if s == nil {
		return
	}
	s.typeBuf = ""
	s.typeAt = time.Time{}
}

// typeaheadKey 处理可打印字符。空格只在已有前缀时续接(单独按空格不算 typeahead)。
func (s *TreeSelect) typeaheadKey(wParam uintptr) bool {
	ch, ok := treeSelectTypeaheadChar(wParam)
	if !ok || (ch == ' ' && s.typeBuf == "") {
		return false
	}
	s.typeahead(ch)
	return true
}

// typeahead 把字符追加到前缀并从"会话起点后一位"开始找首个标题匹配的节点,
// 找到就搬高亮并滚动到可视区。
func (s *TreeSelect) typeahead(ch byte) {
	if s == nil || len(s.flat) == 0 {
		return
	}
	now := time.Now()
	if !s.typeAt.IsZero() && now.Sub(s.typeAt) > treeSelectTypeaheadReset {
		s.typeBuf = ""
	}
	key := string(ch)
	if s.typeBuf == "" {
		s.typePrev = s.active
	}
	// 没有"前两个字母相同"的条目时, 同字符连按视为循环而不是前缀增长
	if s.rapidCycle && s.typeBuf == key {
		s.typeBuf = ""
		s.typePrev = s.typeMatch
	}
	s.typeBuf += key
	s.typeAt = now
	start := int32(0)
	if p := s.rowOf(s.typePrev); p != nil {
		start = p.idx + 1
	}
	if idx := s.treeSelectPrefixMatch(s.flat, s.typeBuf, start); idx >= 0 {
		s.typeMatch = s.flat[idx].node
		s.setActive(s.typeMatch, true)
		return
	}
	if ch != ' ' {
		s.typeBuf = ""
	}
}

// treeSelectTypeaheadChar 把虚拟键码映射成可打印字符(A-Z / 0-9 / 小键盘数字 / 空格)。
func treeSelectTypeaheadChar(vk uintptr) (byte, bool) {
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

// treeSelectPrefixMatch 从 start 起循环查找第一个可导航行, 其标题以 prefix 开头(大小写不敏感)。
func (s *TreeSelect) treeSelectPrefixMatch(rows []*treeSelectRow, prefix string, start int32) int32 {
	n := int32(len(rows))
	if n == 0 || prefix == "" {
		return -1
	}
	p := strings.ToLower(prefix)
	for off := int32(0); off < n; off++ {
		i := (start + off) % n
		r := rows[i]
		if r == nil || r.node == nil || !s.rowNavigable(r.node) {
			continue
		}
		if strings.HasPrefix(strings.ToLower(treeSelectLabel(r.node)), p) {
			return i
		}
	}
	return -1
}

// treeSelectAllowRapidCycle 报告是否允许"同字符连按循环": 只要有任一节点的
// 前两个字符相同, 就必须按前缀匹配, 不能再把连按当循环。
func (s *TreeSelect) treeSelectAllowRapidCycle(rows []*treeSelectRow) bool {
	for _, r := range rows {
		if r == nil || r.node == nil || !s.rowNavigable(r.node) {
			continue
		}
		label := []rune(treeSelectLabel(r.node))
		if len(label) >= 2 && treeSelectLower(label[0]) == treeSelectLower(label[1]) {
			return false
		}
	}
	return true
}

func treeSelectLower(r rune) rune {
	if r >= 'A' && r <= 'Z' {
		return r + ('a' - 'A')
	}
	return r
}

// ===== 搜索 Edit =====

// setupSearchEdit 在触发区上叠一枚透明原生 Edit 承载搜索词(输入法 / 选区 / 粘贴原生)。
func (s *TreeSelect) setupSearchEdit() {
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
func (s *TreeSelect) applyEditTheme(t *xui.Theme) {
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
func (s *TreeSelect) closeOnOutsidePress(hWindow int, pt *xc.POINT) {
	if s == nil || pt == nil || s.edit == nil || s.Button == nil {
		return
	}
	if !xc.XC_IsHXCGUI(s.Handle, xcc.XC_ELE) || xc.XWidget_GetHWINDOW(s.Handle) != hWindow {
		return
	}
	var rc xc.RECT
	xc.XEle_GetWndClientRect(s.Handle, &rc)
	if treeSelectInRect(rc, pt.X, pt.Y) {
		return
	}
	if s.IsOpen() || s.searchQuery != "" {
		s.Close()
	}
}

// onSearchChanged 键入 / 删除搜索词: 回调 OnSearch, 打开或刷新过滤树。
func (s *TreeSelect) onSearchChanged() {
	if s == nil || s.edit == nil || s.suppressEdit {
		return
	}
	text := s.edit.GetText()
	old := s.searchQuery
	s.searchQuery = text
	if old != text {
		for _, fn := range s.searches {
			fn(text)
		}
	}
	s.syncSearchEdit()
	if s.filtering() && !s.IsOpen() {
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

// clearSearchText 清空搜索词(不重建行; 行由 afterModelChange 按需重建)。
func (s *TreeSelect) clearSearchText() {
	s.searchQuery = ""
	s.setEditTextSilent("")
	s.rowsDirty = true
}

func (s *TreeSelect) setEditTextSilent(text string) {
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
func (s *TreeSelect) syncSearchEdit() {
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
	s.edit.SetDefaultText(ph)
	s.applyEditTheme(xui.Current())
	if s.edit.GetText() != s.searchQuery {
		s.setEditTextSilent(s.searchQuery)
	}
	s.syncSearchRect()
	s.edit.Redraw(false)
}

// syncSearchRect 把透明 Edit 摆到内容区(去除前缀与右侧保留区; 多选有 chips 时排在末尾 chip 后)。
func (s *TreeSelect) syncSearchRect() {
	if s == nil || s.edit == nil || s.Button == nil {
		return
	}
	var rc xc.RECT
	xc.XEle_GetClientRect(s.Handle, &rc)
	w, h := rc.Right-rc.Left, rc.Bottom-rc.Top
	if w <= 0 || h <= 0 {
		return
	}
	er := s.searchEditRect(xui.Current(), rc)
	wEdit := er.Right - er.Left
	if wEdit < 12 {
		wEdit = 12
	}
	s.edit.SetRectEx(er.Left, rc.Top, wEdit, h, false, xcc.AdjustLayout_No)
}

func (s *TreeSelect) prefixWidth(t *xui.Theme) int32 {
	if s.prefixIcon != "" {
		return 16 + 6
	}
	if s.prefixText != "" {
		return xui.TextWidth(s.prefixText, xui.FontHandle(t.FontDefault)) + 6
	}
	return 0
}

func (s *TreeSelect) trailingWidth(t *xui.Theme) int32 {
	if s.suffixText != "" {
		w := xui.TextWidth(s.suffixText, xui.FontHandle(t.FontDefault)) + 10 + 8
		if w < treeSelectChipTrk {
			w = treeSelectChipTrk
		}
		return w
	}
	return treeSelectChipTrk
}

// searchEditRect 计算透明 Edit 的矩形(与触发区同坐标系)。
func (s *TreeSelect) searchEditRect(t *xui.Theme, rc xc.RECT) xc.RECT {
	left := rc.Left + 10 + s.prefixWidth(t)
	right := rc.Right - s.trailingWidth(t)
	if right < left+12 {
		right = left + 12
	}
	if s.multiple && s.triggerHasValue() {
		hits := s.layoutChipHits(t, rc)
		if len(hits) > 0 {
			left = hits[len(hits)-1].rc.Right + treeSelectChipGap
		}
		if left > right-16 {
			left = right - 16
		}
		if left < rc.Left+10 {
			left = rc.Left + 10
		}
	}
	if !s.multiple && s.searchQuery == "" {
		// 空搜索词时触发区画已选节点文字 / 图标, 光标放到它们后面, 不压在图标上。
		if n, ok := s.Selected(); ok {
			text := s.displayText(n)
			tx := left
			if n.Icon != "" {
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

// ===== 数据 / 值 =====

// applyExpandDefaults 按默认展开选项重置展开集(数据替换后调用; 不通知不刷新)。
func (s *TreeSelect) applyExpandDefaults() {
	s.expanded = map[string]bool{}
	if s.expandAllDef {
		var walk func(list []*TreeNode)
		walk = func(list []*TreeNode) {
			for _, n := range list {
				if n == nil {
					continue
				}
				if len(n.Children) > 0 {
					s.expanded[n.Value] = true
				}
				walk(n.Children)
			}
		}
		walk(s.nodes)
	}
	for _, k := range s.expandDefaults {
		if n := s.nodeOf(k); n != nil && s.hasKids(n) {
			s.expanded[k] = true
		}
	}
}

// syncValues 清理非法 / 重复值, 丢弃不在树里的勾选并重建复选状态表。
func (s *TreeSelect) syncValues() {
	if s == nil {
		return
	}
	if s.multiple && !s.checkable {
		out := s.values[:0]
		seen := map[string]bool{}
		for _, v := range s.values {
			if v == "" || seen[v] || s.nodeOf(v) == nil {
				continue
			}
			seen[v] = true
			out = append(out, v)
		}
		s.values = out
		return
	}
	if !s.multiple {
		if s.value != "" && s.nodeOf(s.value) == nil {
			s.value = ""
		}
		return
	}
	for n := range s.checked {
		if _, ok := s.parentOf[n]; !ok || n.Disabled || n.DisableCheckbox {
			delete(s.checked, n)
		}
	}
	s.rebuildCheckStates()
}

// SetNodes 替换树数据(保持原值: 匹配不上的丢弃; 展开集按默认展开选项重算, 已选节点的祖先自动展开)。
func (s *TreeSelect) SetNodes(nodes []*TreeNode) *TreeSelect {
	if s == nil {
		return s
	}
	keys := s.Values()
	s.nodes = nodes
	s.loading, s.loadIntent = nil, nil
	s.indexNodes()
	s.applyExpandDefaults()
	s.checked = map[*TreeNode]bool{}
	s.values, s.value = nil, ""
	s.hoverChip = -1
	if s.panel != nil {
		s.detachRows()
		s.panel.Destroy()
		s.panel, s.scroll, s.rows = nil, nil, nil
	}
	s.flat, s.active, s.built = nil, nil, false
	s.rowsDirty = true
	s.SetValues(keys...)
	s.expandToSelection()
	s.afterModelChange()
	return s
}

// Nodes 返回当前树数据。
func (s *TreeSelect) Nodes() []*TreeNode {
	if s == nil {
		return nil
	}
	return s.nodes
}

// SetPlaceholder 运行时替换占位文本(搜索形态同步更新 Edit 占位符)。
func (s *TreeSelect) SetPlaceholder(v string) *TreeSelect {
	if s == nil || s.placeholder == v {
		return s
	}
	s.placeholder = v
	s.syncSearchEdit()
	s.Redraw(false)
	return s
}

// Value 返回当前选中节点的 Value; 多选返回第一个选中值, 未选中为空串。
func (s *TreeSelect) Value() string {
	if s == nil {
		return ""
	}
	if s.multiple {
		vs := s.Values()
		if len(vs) > 0 {
			return vs[0]
		}
		return ""
	}
	return s.value
}

// Values 返回全部选中值: 单选 0 或 1 个; 普通多选按选择顺序; 复选级联 = 已选叶子(树序),
// strictly = 已勾选节点(树序)。
func (s *TreeSelect) Values() []string {
	nodes := s.SelectedNodes()
	if len(nodes) == 0 {
		return nil
	}
	out := make([]string, 0, len(nodes))
	for _, n := range nodes {
		out = append(out, n.Value)
	}
	return out
}

// Selected 返回当前选中节点; 多选返回第一个选中项。直接查源数据而不是可见行。
func (s *TreeSelect) Selected() (*TreeNode, bool) {
	if s == nil {
		return nil, false
	}
	if s.multiple {
		nodes := s.SelectedNodes()
		if len(nodes) > 0 {
			return nodes[0], true
		}
		return nil, false
	}
	if s.value == "" {
		return nil, false
	}
	if n := s.nodeOf(s.value); n != nil {
		return n, true
	}
	return nil, false
}

// SelectedNodes 返回全部选中节点: 单选 0 或 1 个; 普通多选按选择顺序; 复选按树序。
func (s *TreeSelect) SelectedNodes() []*TreeNode {
	if s == nil {
		return nil
	}
	switch {
	case s.checkable && s.strict:
		return s.checkedNodesStrict()
	case s.checkable:
		return s.checkedLeaves()
	case s.multiple:
		out := make([]*TreeNode, 0, len(s.values))
		for _, v := range s.values {
			if n := s.nodeOf(v); n != nil {
				out = append(out, n)
			}
		}
		return out
	default:
		if n, ok := s.Selected(); ok {
			return []*TreeNode{n}
		}
		return nil
	}
}

// SearchValue 返回当前搜索词。
func (s *TreeSelect) SearchValue() string {
	if s == nil {
		return ""
	}
	return s.searchQuery
}

// FieldValue 实现 FieldValueProvider: 必填校验与 Field 校验器读取选中值
// (多选用逗号连接, 空选为空串)。
func (s *TreeSelect) FieldValue() string {
	return strings.Join(s.Values(), ",")
}

// displayText 返回节点在**触发区 / chip** 显示的文字: 自定义格式化优先, 否则 Title 空时回落 Value。
func (s *TreeSelect) displayText(n *TreeNode) string {
	if s == nil || n == nil {
		return ""
	}
	if s.displayTextFn != nil {
		return s.displayTextFn(n)
	}
	return treeSelectLabel(n)
}

// isSelected 节点是否处于选中 / 勾选状态(复选级联下父节点全选也算)。
func (s *TreeSelect) isSelected(n *TreeNode) bool {
	if s == nil || n == nil {
		return false
	}
	switch {
	case s.checkable && s.strict:
		return s.checked[n]
	case s.checkable:
		return s.checkState[n] == treeSelectCheckChecked || s.checked[n]
	default:
		for _, v := range s.Values() {
			if v == n.Value {
				return true
			}
		}
		return false
	}
}

// SetValue 按值设置值(不触发回调; 多选模式等价于 SetValues(v), 空串清空)。
func (s *TreeSelect) SetValue(v string) *TreeSelect {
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
	s.expandToSelection()
	s.afterModelChange()
	return s
}

// SetValues 设置多选值(不触发回调; 单选模式取第一个值)。复选级联下传父级值等价于勾选其全部
// 可选叶子; 不做 maxCount 夹取(程序化写入由调用方保证)。
func (s *TreeSelect) SetValues(vs ...string) *TreeSelect {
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
	if s.checkable {
		s.applyCheckedKeys(vs)
	} else {
		out := make([]string, 0, len(vs))
		seen := map[string]bool{}
		for _, v := range vs {
			if v == "" || seen[v] || !s.selectable(s.nodeOf(v)) {
				continue
			}
			seen[v] = true
			out = append(out, v)
		}
		s.values = out
	}
	s.expandToSelection()
	s.afterModelChange()
	return s
}

// applyCheckedKeys 按值重置勾选表: strictly 下每个值勾自己; 级联下父级值展开为全部可选叶子。
// 丢弃未知 / 不可勾的值, 之后重建状态表。
func (s *TreeSelect) applyCheckedKeys(keys []string) {
	s.checked = map[*TreeNode]bool{}
	for _, v := range keys {
		n := s.nodeOf(v)
		if n == nil || !s.checkableNode(n) {
			continue
		}
		if s.strict {
			s.checked[n] = true
			continue
		}
		for _, l := range s.enabledLeaves(n) {
			s.checked[l] = true
		}
	}
	s.rebuildCheckStates()
}

// expandToSelection 展开已选节点的祖先(选中项可见), 返回展开集是否有变化。
func (s *TreeSelect) expandToSelection() bool {
	changed := false
	for _, n := range s.SelectedNodes() {
		if s.expandTo(n) {
			changed = true
		}
	}
	return changed
}

// afterModelChange 值 / 数据 / 查询变化后的统一刷新: 同步搜索 Edit、按查询重建弹层行、重绘触发区。
func (s *TreeSelect) afterModelChange() {
	if s == nil {
		return
	}
	s.hitsValid = false
	s.syncSearchEdit()
	if s.built && s.panel != nil && s.panel.IsOpen() && s.builtQuery != s.searchQuery {
		s.refreshFilterRows()
		return
	}
	s.redrawRows()
	if s.Button != nil {
		s.Redraw(false)
	}
}

// OnChange 注册值变化回调(单选 0 / 1 个、清除为空; 多选 / 复选回传全量快照; SetValue 不触发)。
func (s *TreeSelect) OnChange(fn func(nodes []*TreeNode, values []string)) *TreeSelect {
	if s == nil || fn == nil {
		return s
	}
	s.changes = append(s.changes, fn)
	return s
}

// OnSelect 注册节点选中 / 取消回调(多选 / 复选切换时触发; 级联导致的后代变化不逐条回调)。
func (s *TreeSelect) OnSelect(fn func(node *TreeNode, selected bool)) *TreeSelect {
	if s == nil || fn == nil {
		return s
	}
	s.selects = append(s.selects, fn)
	return s
}

// OnClear 注册清除钮清空内容时的回调。
func (s *TreeSelect) OnClear(fn func()) *TreeSelect {
	if s == nil || fn == nil {
		return s
	}
	s.clears = append(s.clears, fn)
	return s
}

// OnSearch 注册搜索词变化回调。
func (s *TreeSelect) OnSearch(fn func(query string)) *TreeSelect {
	if s == nil || fn == nil {
		return s
	}
	s.searches = append(s.searches, fn)
	return s
}

// OnExpand 注册用户展开 / 收起后的回调(参数是展开集, 树序; 程序化与搜索引起的展开不回调)。
func (s *TreeSelect) OnExpand(fn func(keys []string)) *TreeSelect {
	if s == nil || fn == nil {
		return s
	}
	s.expands = append(s.expands, fn)
	return s
}

// OnFocus 注册获得焦点回调(逻辑焦点: 弹层打开期间不算失焦)。
func (s *TreeSelect) OnFocus(fn func()) *TreeSelect {
	if s == nil || fn == nil {
		return s
	}
	s.focusCbs = append(s.focusCbs, fn)
	return s
}

// OnBlur 注册失去焦点回调(逻辑焦点: 点外部 / 切走时触发)。
func (s *TreeSelect) OnBlur(fn func()) *TreeSelect {
	if s == nil || fn == nil {
		return s
	}
	s.blurCbs = append(s.blurCbs, fn)
	return s
}

// OnActive 注册高亮节点变化回调。
func (s *TreeSelect) OnActive(fn func(node *TreeNode)) *TreeSelect {
	if s == nil || fn == nil {
		return s
	}
	s.activeCbs = append(s.activeCbs, fn)
	return s
}

func (s *TreeSelect) emitSelect(n *TreeNode, selected bool) {
	for _, fn := range s.selects {
		fn(n, selected)
	}
}

func (s *TreeSelect) emitChange() {
	if len(s.changes) == 0 {
		return
	}
	nodes := s.SelectedNodes()
	values := make([]string, 0, len(nodes))
	for _, n := range nodes {
		values = append(values, n.Value)
	}
	for _, fn := range s.changes {
		fn(nodes, values)
	}
}

func (s *TreeSelect) emitClear() {
	for _, fn := range s.clears {
		fn()
	}
}

// SetInvalid 设置 / 清除校验失败态。
func (s *TreeSelect) SetInvalid(v bool) *TreeSelect {
	if s == nil || s.invalid == v {
		return s
	}
	s.invalid = v
	s.Redraw(false)
	return s
}

// Invalid 返回当前是否处于校验失败态。
func (s *TreeSelect) Invalid() bool { return s != nil && s.invalid }

// SetDisabled 禁用 / 启用触发区(开着时一并关闭弹层; 搜索形态同步禁用 Edit)。
func (s *TreeSelect) SetDisabled(v bool) *TreeSelect {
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
	s.Redraw(false)
	return s
}

// Disabled 返回触发区是否禁用。
func (s *TreeSelect) Disabled() bool { return s != nil && s.disabled }

// SetReadOnly 设置只读: 仍可打开弹层浏览 / 展开 / 搜索, 但选中不落值、勾选与移除 chip 不生效。
func (s *TreeSelect) SetReadOnly(v bool) *TreeSelect {
	if s == nil || s.readOnly == v {
		return s
	}
	s.readOnly = v
	s.Redraw(false)
	return s
}

// ReadOnly 返回是否只读。
func (s *TreeSelect) ReadOnly() bool { return s != nil && s.readOnly }

// SetMaxCount 运行时设置多选最多可选数量(<=0 不限)。
func (s *TreeSelect) SetMaxCount(n int) *TreeSelect {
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

// SetDisplayText 运行时替换触发区文字格式化(语义同 WithTreeSelectDisplayText)。
func (s *TreeSelect) SetDisplayText(fn func(node *TreeNode) string) *TreeSelect {
	if s == nil {
		return s
	}
	s.displayTextFn = fn
	s.syncSearchEdit()
	s.Redraw(false)
	return s
}

// SetFieldState 实现 FieldControl: 由 Field 级联校验失败 / 禁用态。
func (s *TreeSelect) SetFieldState(invalid, disabled bool) {
	if s == nil {
		return
	}
	s.SetInvalid(invalid)
	s.SetDisabled(disabled)
}

// FieldDisabled 实现 FieldControl。
func (s *TreeSelect) FieldDisabled() bool { return s == nil || s.Disabled() }

// FitWidth 按当前内容重新量宽(仅 cx 传 0 创建的触发区)。
func (s *TreeSelect) FitWidth() *TreeSelect {
	if s == nil || s.Button == nil {
		return s
	}
	s.SetWidth(s.naturalWidth())
	s.syncSearchEdit()
	s.Redraw(false)
	return s
}

// Focus 获取焦点(对应 antd focus()): 搜索形态聚焦触发区 Edit, 否则聚焦触发区。
func (s *TreeSelect) Focus() *TreeSelect {
	if s == nil || s.disabled {
		return s
	}
	s.focusTrigger()
	return s
}

// Blur 失去焦点(对应 antd blur()): 关闭弹层并把焦点交还宿主窗口。
func (s *TreeSelect) Blur() *TreeSelect {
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

// ScrollTo 把节点滚进弹层视口(未展开的祖先先展开; 弹层关着时只展开, 打开后可见)。
func (s *TreeSelect) ScrollTo(v string) *TreeSelect {
	if s == nil {
		return s
	}
	n := s.nodeOf(v)
	if n == nil {
		return s
	}
	if s.expandTo(n) {
		s.refreshRows()
	}
	if s.IsOpen() {
		s.revealNode(n)
	}
	return s
}

func (s *TreeSelect) refocusAfterClose() {
	if s == nil || s.disabled {
		return
	}
	s.focusTrigger()
}

func (s *TreeSelect) focusTrigger() {
	if s == nil || s.disabled || s.Button == nil {
		return
	}
	if s.edit != nil && xc.XC_IsHXCGUI(s.edit.Handle, xcc.XC_ELE) {
		s.focusSearchEdit()
		return
	}
	s.SetFocus()
}

func (s *TreeSelect) focusSearchEdit() {
	if s == nil || s.edit == nil || !xc.XC_IsHXCGUI(s.edit.Handle, xcc.XC_ELE) || !s.IsEnable() {
		return
	}
	// 不用状态标志守卫: 选中条目关闭弹层 / 挪动 Edit 矩形后焦点会丢, 而状态标志可能还没来得及翻,
	// 不强制要一次焦点时后续键入就落到宿主窗口上(同 Select)。
	s.edit.SetFocus()
}

func (s *TreeSelect) notifyFocus(on bool) {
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

// ===== 触发区几何 / 悬停 =====

func (s *TreeSelect) triggerRect() xc.RECT {
	var rc xc.RECT
	if s != nil && s.Button != nil {
		xc.XEle_GetClientRect(s.Handle, &rc)
	}
	return rc
}

func (s *TreeSelect) triggerHasValue() bool {
	if s == nil {
		return false
	}
	if s.multiple {
		if s.checkable {
			return len(s.checked) > 0
		}
		return len(s.values) > 0
	}
	return s.value != ""
}

func (s *TreeSelect) triggerFocused() bool {
	if s == nil || s.Button == nil {
		return false
	}
	if s.edit != nil && xc.XC_IsHXCGUI(s.edit.Handle, xcc.XC_ELE) {
		return xui.StateOf(s.edit.Handle).Focused
	}
	return xui.StateOf(s.Handle).Focused
}

func (s *TreeSelect) clearVisible() bool {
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

func treeSelectInRect(rc xc.RECT, x, y int32) bool {
	return x >= rc.Left && x < rc.Right && y >= rc.Top && y < rc.Bottom
}

func treeSelectClearRect(rc xc.RECT) xc.RECT {
	h := rc.Bottom - rc.Top
	return xc.RECT{
		Left:   rc.Right - 30,
		Top:    rc.Top + (h-treeSelectClearSz)/2,
		Right:  rc.Right - 6,
		Bottom: rc.Top + (h+treeSelectClearSz)/2,
	}
}

func (s *TreeSelect) onTriggerMouseMove(x, y int32) {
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

func (s *TreeSelect) onTriggerMouseLeave() {
	if s.hoverClear || s.hoverChip != -1 {
		s.hoverClear, s.hoverChip = false, -1
		s.Redraw(false)
	}
}

// ===== 选中 / 取消 / 清除 =====

// selectNode 标题点击 / Enter 的选中: 单选落值关层; 普通多选切换值并保持打开。
func (s *TreeSelect) selectNode(n *TreeNode) {
	if s == nil || !s.selectable(n) {
		return
	}
	if s.readOnly {
		if !s.multiple {
			s.closeKeepFocus()
		}
		return
	}
	if s.multiple {
		if s.isSelected(n) {
			s.removeNode(n, true)
			return
		}
		if !s.withinMax(1) {
			return
		}
		s.values = append(s.values, n.Value)
		if s.filtering() && s.autoClearSearch {
			s.expandTo(n)
			s.clearSearchText()
		}
		s.afterModelChange()
		s.emitSelect(n, true)
		s.emitChange()
		if s.IsOpen() {
			s.setActive(n, false)
		}
		return
	}
	s.value = n.Value
	s.closeKeepFocus()
	s.afterModelChange()
	s.emitSelect(n, true)
	s.emitChange()
	s.refocusAfterClose()
}

// closeKeepFocus 关闭弹层但不把逻辑焦点算成失焦(单选选中 / 清除后焦点留在控件上)。
func (s *TreeSelect) closeKeepFocus() {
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

// removeNode 多选移除一个值(chip × / 取消): 普通多选移出 values, 复选取消节点下的全部勾选。
func (s *TreeSelect) removeNode(n *TreeNode, notify bool) {
	if s == nil || n == nil || !s.multiple {
		return
	}
	if s.checkable {
		s.uncheck(n, notify)
		return
	}
	idx := -1
	for i, v := range s.values {
		if v == n.Value {
			idx = i
			break
		}
	}
	if idx < 0 {
		return
	}
	s.values = append(s.values[:idx], s.values[idx+1:]...)
	s.afterModelChange()
	if notify {
		s.emitSelect(n, false)
		s.emitChange()
	}
}

// removeLast 多选移除最后一个值(Backspace): 普通多选 = 末尾 chip, 复选 = 树序最后一个已选节点。
func (s *TreeSelect) removeLast() {
	nodes := s.SelectedNodes()
	if len(nodes) == 0 {
		return
	}
	s.removeNode(nodes[len(nodes)-1], true)
}

// clearValues 清空全部选中值(清除钮): 关闭弹层、清空搜索词、按文档顺序回调。
func (s *TreeSelect) clearValues(notify bool) {
	if s == nil {
		return
	}
	if !s.triggerHasValue() && s.searchQuery == "" {
		return
	}
	s.value = ""
	s.values = nil
	s.checked = map[*TreeNode]bool{}
	s.rebuildCheckStates()
	s.closeKeepFocus()
	s.afterModelChange()
	if !notify {
		return
	}
	s.emitChange()
	s.emitClear()
}

// ===== 弹层 =====

// Open 打开弹层(内容按需构建 / 重建; 已选节点的祖先自动展开)。
func (s *TreeSelect) Open() *TreeSelect {
	if s == nil || s.disabled || s.IsOpen() {
		return s
	}
	need := s.expandToSelection()
	if !s.built || s.panel == nil {
		s.built = true
		s.build()
	} else if s.rowsDirty || s.builtQuery != s.searchQuery || need {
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
	// 打开时把高亮在弹层显示**之前**摆好(窗口还隐藏, 重绘不可见): 否则上一次残留的
	// 高亮会先亮一帧再被清掉, 看起来像"闪烁"。高亮是绘制时读的组件状态, ShowAt 显示前
	// 会对整个弹层窗口做一次立即重绘, 所以这里只需要改状态。
	target := s.initialActive()
	s.active = target
	s.snapHighlight() // 清掉关闭时来不及淡出的悬停残留, 高亮按当前状态直接到位
	cw, ch := s.popupSize()
	x, y := popupPositionOffset(s.Handle, cw, ch, s.side, s.align, s.sideOffset, s.alignOffset)
	s.panel.ShowAt(s.Handle, x, y)
	if target != nil {
		s.revealNode(target)
	}
	if s.edit != nil {
		s.focusSearchEdit()
		if s.searchQuery == "" {
			s.syncSearchEdit()
		}
	}
	s.notifyOpen(true)
	s.Redraw(false)
	return s
}

// Close 关闭弹层(并清空搜索词 / 还原触发区显示)。
func (s *TreeSelect) Close() *TreeSelect {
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
	if hadQuery {
		s.searchQuery = ""
		s.setEditTextSilent("")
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
func (s *TreeSelect) IsOpen() bool { return s != nil && s.panel != nil && s.panel.IsOpen() }

// OnOpenChange 注册开合回调: Open 后通知 true; ESC / 失焦 / 点外部 / Close 关闭后通知 false
// (四条路径统一走弹层的 OnHide)。
func (s *TreeSelect) OnOpenChange(fn func(open bool)) *TreeSelect {
	if s == nil || fn == nil {
		return s
	}
	s.opens = append(s.opens, fn)
	return s
}

func (s *TreeSelect) notifyOpen(open bool) {
	if s == nil {
		return
	}
	for _, fn := range s.opens {
		fn(open)
	}
}

func (s *TreeSelect) onPanelHide() {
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
func (s *TreeSelect) build() {
	s.built = true
	s.syncValues()
	s.prepareRows()
	if s.panel != nil {
		s.detachRows()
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
	// 关闭统一走弹层的 OnHide(ESC / 失焦 / 点外部 / Close 都会走), 在这里补开合 / 焦点通知。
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

	// 视口内缩 p-1(4): 行高亮距卡片边缘 4px(同 Select)
	s.scroll = NewScrollArea(treeSelectPad, treeSelectPad, cw-treeSelectPad*2, ch-treeSelectPad*2, panel.Content())
	if s.scroll == nil {
		return
	}
	xui.ItemSize(s.scroll, cw-treeSelectPad*2, ch-treeSelectPad*2)
	s.rows = s.scroll.ContentStack(0)
	s.attachRows()
	if s.rows != nil {
		s.rows.AdjustLayout()
	}
	s.scroll.AdjustLayout()
}

// prepareRows 按当前展开集 / 搜索词生成可见行并计算 top。
func (s *TreeSelect) prepareRows() {
	s.flat = s.visibleRows()
	s.layoutRows()
	s.builtQuery = s.searchQuery
	s.rapidCycle = s.treeSelectAllowRapidCycle(s.flat)
}

// detachRows 销毁弹层里现有的行控件(重建前调用)。
func (s *TreeSelect) detachRows() {
	for _, r := range s.flat {
		if r.ele != nil && xc.XC_IsHXCGUI(r.ele.Handle, xcc.XC_ELE) {
			if r.loading {
				xui.Spin(r.ele.Handle, false)
			}
			r.ele.Destroy()
		}
		r.ele = nil
	}
}

// attachRows 按当前 flat 创建行控件: 全部是普通 Element(高亮由组件状态驱动, 不抢焦点)。
func (s *TreeSelect) attachRows() {
	if s.rows == nil {
		return
	}
	for _, r := range s.flat {
		r := r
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
		if r.node == nil {
			// 空态行: 纯装饰, 不响应鼠标(见 DESIGN 第八节 210)
			ele.EnableMouseThrough(true)
			ele.LayoutItem_SetHeight(xcc.Layout_Size_Fixed, treeSelectEmptyH)
			text := s.emptyText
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
			continue
		}
		ele.LayoutItem_SetHeight(xcc.Layout_Size_Fixed, treeSelectRowH)
		idx := r.idx
		ele.AddEvent_Paint(func(hEle int, hDraw int, pbHandled *bool) int {
			s.paintRow(r, hEle, hDraw, pbHandled)
			return 0
		})
		ele.AddEvent_MouseMove(func(hEle int, nFlags int, pPt *xc.POINT, pbHandled *bool) int {
			s.setHover(idx)
			return 0
		})
		ele.AddEvent_MouseStay(func(hEle int, pbHandled *bool) int {
			s.setHover(idx)
			return 0
		})
		ele.AddEvent_MouseLeave(func(hEle, hEleStay int, pbHandled *bool) int {
			s.setHover(-1)
			return 0
		})
		ele.AddEvent_LButtonUp(func(hEle int, nFlags int, pPt *xc.POINT, pbHandled *bool) int {
			xui.NotePointerPress()
			s.onRowUp(r, pPt)
			return 0
		})
		ele.AddEvent_LButtonDBClick(func(hEle int, nFlags int, pPt *xc.POINT, pbHandled *bool) int {
			s.onRowDoubleClick(r, pPt)
			return 0
		})
	}
}

// onRowUp 行点击: 按 chevron / 复选框 / 标题三个命中区分发。
func (s *TreeSelect) onRowUp(r *treeSelectRow, pPt *xc.POINT) {
	n := r.node
	if n == nil || pPt == nil || s.disabled {
		return
	}
	switch s.rowZone(r, pPt.X) {
	case treeSelectZoneChevron:
		s.toggleExpand(n) // 只读也可展开浏览
		return
	case treeSelectZoneCheck:
		if !s.readOnly {
			s.toggleCheck(n)
		}
		return
	}
	if s.checkable {
		if !s.readOnly {
			s.toggleCheck(n)
		}
		return
	}
	if !s.selectable(n) {
		// Unselectable: 标题只负责展开
		if s.hasKids(n) {
			s.toggleExpand(n)
		}
		return
	}
	if s.expandAction == TreeSelectExpandClick && s.hasKids(n) {
		s.toggleExpand(n)
		return
	}
	s.selectNode(n)
}

// onRowDoubleClick 双击标题: 仅 TreeSelectExpandDoubleClick 下切换展开(单击的那一下已经按选中处理)。
func (s *TreeSelect) onRowDoubleClick(r *treeSelectRow, pPt *xc.POINT) {
	if s.expandAction != TreeSelectExpandDoubleClick || r.node == nil || !r.hasKids || pPt == nil {
		return
	}
	if s.rowZone(r, pPt.X) != treeSelectZoneTitle {
		return
	}
	now := time.Now()
	if s.lastClick == r.node && now.Sub(s.lastClickAt) < 500*time.Millisecond {
		s.toggleExpand(r.node)
	}
	s.lastClick, s.lastClickAt = r.node, now
}

// rowZone 按行内横坐标判定命中区(chevron 槽 / 复选框 / 标题)。
func (s *TreeSelect) rowZone(r *treeSelectRow, x int32) int {
	left := treeSelectRowPad + r.depth*treeSelectIndent
	if r.hasKids && x >= left-treeSelectCheckHit && x < left+treeSelectSlot+treeSelectCheckHit {
		return treeSelectZoneChevron
	}
	if s.checkable {
		cl := left + treeSelectSlot + treeSelectGap
		if x >= cl-treeSelectCheckHit && x < cl+treeSelectSlot+treeSelectCheckHit {
			return treeSelectZoneCheck
		}
	}
	return treeSelectZoneTitle
}

// rebuildRowsOnly 按当前展开集 / 查询重建弹层行(不改变开合状态; 高亮按节点身份恢复)。
func (s *TreeSelect) rebuildRowsOnly() {
	if s == nil || !s.built || s.panel == nil || s.rows == nil {
		return
	}
	wasOpen := s.panel.IsOpen()
	// 悬停行与 active 一样按节点身份跨重建保留: 重建前光标压的是哪个节点, 重建后还是它
	// (节点被收起 / 过滤隐藏了就清空)。**不要按光标位置重新算** —— 弹层长高 / 上翻 / 滚动
	// 都会挪动内容, 鼠标没动却把此时正好落在光标下的另一行点亮, 看起来像"多了一行高亮"。
	var hoverNode *TreeNode
	if s.hoverIdx >= 0 && int(s.hoverIdx) < len(s.flat) {
		hoverNode = s.flat[s.hoverIdx].node
	}
	s.detachRows()
	s.hoverIdx = -1
	s.prepareRows()
	s.attachRows()
	if s.rows != nil {
		s.rows.AdjustLayout()
	}
	s.layoutPopup(wasOpen)
	s.reconcileActive()
	if r := s.rowOf(hoverNode); r != nil {
		s.hoverIdx = r.idx
	}
	// 重建清掉了 hoverIdx, 鼠标不动就不会再有 MouseMove, 压着的那行高亮会一直灭到鼠标再动 ——
	// 所以上面先按节点恢复, 再把各行高亮钉到位。必须钉在下面的整窗重绘之前,
	// 否则那一帧画的是"从 0 起跑"的过渡首帧。
	s.snapHighlight()
	// 弹层开着时窗口刚改过尺寸: 新尺寸的完整帧(卡片底色 + 全部行)一次性画出来提交。
	// 这里必须是**窗口级**立即重绘 —— 行元素各自的立即重绘只会提交局部帧(见 redrawRow)。
	if wasOpen && s.panel.IsOpen() {
		s.panel.win.Redraw(true)
	}
}

// snapHighlight 把各行的高亮过渡值直接钉到当前状态(不播放过渡)。行元素是重建出来的新句柄,
// "新句柄第一次以高亮出现"若按过渡处理会从 0 淡入 —— 高亮先灭一下再 150ms 淡回来, 看起来就是闪;
// 弹层重新显示前也钉一遍, 把关闭时来不及淡出的悬停残留清掉(窗口隐藏期间过渡定时器不走)。
func (s *TreeSelect) snapHighlight() {
	if s == nil {
		return
	}
	for _, r := range s.flat {
		if r.node == nil || r.ele == nil || !xc.XC_IsHXCGUI(r.ele.Handle, xcc.XC_ELE) {
			continue
		}
		lit := (r.node == s.active || r.idx == s.hoverIdx) && !s.rowBlocked(r.node)
		xui.SnapHoverItem(r.ele.Handle, r.idx, lit)
	}
}

// refreshRows 展开集变化后重建弹层行: 弹层开着时保持打开、保持锚定, 高亮节点滚进视口。
func (s *TreeSelect) refreshRows() {
	if s == nil {
		return
	}
	if !s.built || s.panel == nil || s.rows == nil {
		s.rowsDirty = true
		return
	}
	wasOpen := s.panel.IsOpen()
	s.rebuildRowsOnly()
	if wasOpen && s.active != nil {
		s.revealNode(s.active)
	}
	s.redrawRows()
}

// refreshFilterRows 查询变化后重建行、重算弹层尺寸并重定位(弹层开着时滚回顶部)。
func (s *TreeSelect) refreshFilterRows() {
	if s == nil || !s.built || s.panel == nil || s.rows == nil {
		s.rowsDirty = true
		return
	}
	wasOpen := s.panel.IsOpen()
	s.rebuildRowsOnly()
	if wasOpen && s.scroll != nil {
		s.scroll.ScrollPosYV(0)
		if s.active != nil {
			s.revealNode(s.active)
		}
	}
	s.redrawRows()
}

// layoutPopup 按当前行数重算弹层尺寸并重排滚动容器(relocate=true 且已打开时贴回锚点)。
func (s *TreeSelect) layoutPopup(relocate bool) {
	if s == nil || s.panel == nil || s.scroll == nil {
		return
	}
	cw, ch := s.popupSize()
	s.panel.resize(cw, ch)
	// ScrollArea 是 LayoutFrame: 除了元素矩形还要同步布局项尺寸, 否则弹层变高后
	// 滚动视口仍停留在首建时的高度(多出来的行被裁在视口外)。
	xui.ItemSize(s.scroll, cw-treeSelectPad*2, ch-treeSelectPad*2)
	s.scroll.SetRectEx(treeSelectPad, treeSelectPad, cw-treeSelectPad*2, ch-treeSelectPad*2, false, xcc.AdjustLayout_No)
	if s.rows != nil {
		s.rows.AdjustLayout()
	}
	s.scroll.AdjustLayout()
	if relocate && s.panel.IsOpen() {
		x, y := popupPositionOffset(s.Handle, cw, ch, s.side, s.align, s.sideOffset, s.alignOffset)
		s.panel.Relocate(s.Handle, x, y)
	}
}

// popupSize 弹层卡片尺寸: 宽 = 固定宽或 max(触发区宽, 192), 高 = 内容高(有上限)。
func (s *TreeSelect) popupSize() (int32, int32) {
	cw := s.popupW
	if cw <= 0 {
		if s.Button != nil {
			cw = s.GetWidth()
		}
		if cw < treeSelectMinW {
			cw = treeSelectMinW
		}
	}
	ch := s.contentHeight() + treeSelectPad*2
	if ch > treeSelectMaxH {
		ch = treeSelectMaxH
	}
	if ch < treeSelectPad*2 {
		ch = treeSelectPad * 2
	}
	return cw, ch
}

// setActive 设置高亮节点并滚进可视区(高亮行只是重绘, 行元素不可聚焦)。
func (s *TreeSelect) setActive(n *TreeNode, reveal bool) {
	if s == nil {
		return
	}
	prev := s.active
	s.active = n
	if prev != n {
		if r := s.rowOf(prev); r != nil {
			s.redrawRow(r)
		}
	}
	if r := s.rowOf(n); r != nil {
		s.redrawRow(r)
	}
	if reveal && n != nil {
		s.revealNode(n)
	}
	if prev != n && n != nil {
		for _, fn := range s.activeCbs {
			fn(n)
		}
	}
}

// redrawRow 重绘一行。**只用延迟重绘**: 弹层窗口刚 resize 过的那几毫秒里, 元素级
// `Redraw(true)` 只会把这一行的矩形画进新建的窗口缓冲就提交, 卡片底色和其余行还没画 ——
// 屏幕上就是一帧"只剩几行、其余透出背后页面"的闪烁(展开 / 收起必现, 逐帧抓图可见)。
// 延迟重绘由 xcgui 合并成一次完整绘制; 需要立刻落地时对整个弹层窗口 Redraw(true)。
func (s *TreeSelect) redrawRow(r *treeSelectRow) {
	if r != nil && r.ele != nil && xc.XC_IsHXCGUI(r.ele.Handle, xcc.XC_ELE) {
		r.ele.Redraw(false)
	}
}

func (s *TreeSelect) redrawRows() {
	if s == nil {
		return
	}
	for _, r := range s.flat {
		s.redrawRow(r)
	}
}

// setHover 记录鼠标悬停的行下标(-1 = 离开), 并重绘受影响的两行; 可导航的行同时把高亮搬过去
// (不搬的话打开时高亮的选中项会一直亮着, 而悬停行也亮, 看起来像两行都处于悬停态)。
func (s *TreeSelect) setHover(idx int32) {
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
	if r.node != nil && s.rowNavigable(r.node) {
		s.setActive(r.node, false)
	}
}

// revealNode 把节点所在行滚进可视区(视口 = 弹层高 - 上下 p-1)。
func (s *TreeSelect) revealNode(n *TreeNode) {
	if s == nil || s.panel == nil || s.scroll == nil || !s.panel.IsOpen() {
		return
	}
	r := s.rowOf(n)
	if r == nil {
		return
	}
	vh := s.panel.ch - treeSelectPad*2
	pos := xc.XSView_GetViewPosV(s.scroll.Handle) // 当前滚动位(像素)
	h := treeSelectRowHeight(r)
	if r.top < pos {
		s.scroll.ScrollPosYV(r.top)
	} else if r.top+h > pos+vh {
		s.scroll.ScrollPosYV(r.top + h - vh)
	}
}

// ===== 动态加载 =====

// requestLoad 对待加载节点发起 LoadData; expand=true 时加载完成后展开, check=true 时完成勾选。
// 加载中 / 已加载 / 已声明叶子 / 禁用的节点忽略。
func (s *TreeSelect) requestLoad(n *TreeNode, expand, check bool) bool {
	if s == nil || s.loadData == nil || n == nil || n.Disabled || !s.pendingLoad(n) {
		return false
	}
	if s.loading[n] {
		return false
	}
	if s.loading == nil {
		s.loading = map[*TreeNode]bool{}
	}
	if s.loadIntent == nil {
		s.loadIntent = map[*TreeNode]byte{}
	}
	s.loading[n] = true
	var intent byte
	if expand {
		intent |= 1
	}
	if check {
		intent |= 2
	}
	s.loadIntent[n] |= intent
	s.setRowLoading(n, true)
	fn := s.loadData
	var once sync.Once
	fn(n, func(children []*TreeNode) {
		once.Do(func() {
			xc.Auto(func() { s.finishLoad(n, children) })
		})
	})
	return true
}

// finishLoad 是 LoadData 回调 done 的落点(已在 UI 线程): 写入子节点, 停止旋转图标,
// 按发起时的意图展开或切换勾选; 空结果把节点转成叶子。
func (s *TreeSelect) finishLoad(n *TreeNode, children []*TreeNode) {
	if s == nil || n == nil {
		return
	}
	delete(s.loading, n)
	intent := s.loadIntent[n]
	delete(s.loadIntent, n)
	n.Children = children
	if len(children) == 0 {
		n.IsLeaf = true
	}
	s.indexNodes()
	s.setRowLoading(n, false)
	if s.checkable {
		s.rebuildCheckStates()
	}
	if intent&2 != 0 && s.checkable && !s.readOnly {
		s.toggleCheck(n)
	}
	if intent&1 != 0 && len(children) > 0 {
		s.expanded[n.Value] = true
	}
	if s.Button == nil || !xc.XC_IsHXCGUI(s.Handle, xcc.XC_ELE) {
		return
	}
	s.refreshRows()
	s.afterModelChange()
}

// setRowLoading 切换节点行的加载态(chevron 处的旋转图标启停)。
func (s *TreeSelect) setRowLoading(n *TreeNode, on bool) {
	if s == nil {
		return
	}
	r := s.rowOf(n)
	if r == nil {
		return
	}
	r.loading = on
	if !on && r.ele != nil && xc.XC_IsHXCGUI(r.ele.Handle, xcc.XC_ELE) {
		xui.Spin(r.ele.Handle, false)
	}
	s.redrawRow(r)
}

// ===== 触发区绘制 =====

// naturalWidth 量出 w-fit 触发区宽: pl-2.5 + 前缀 + 内容 + 尾部保留 + 2。
func (s *TreeSelect) naturalWidth() int32 {
	t := xui.Current()
	f := xui.FontHandle(t.FontDefault)
	w := int32(10) + s.prefixWidth(t) + s.trailingWidth(t) + 2
	if s.multiple {
		if entries := s.chipEntries(); len(entries) > 0 {
			cf := treeSelectChipFont(t)
			w += treeSelectChipsPad
			for i, e := range entries {
				if i > 0 {
					w += treeSelectChipGap
				}
				w += treeSelectChipWidth(e.label, cf)
			}
			if s.edit != nil {
				w += treeSelectChipGap + treeSelectSearchMin
			}
			return w
		}
		if s.placeholder != "" {
			w += xui.TextWidth(s.placeholder, f)
		} else {
			w += 24
		}
		return w
	}
	if n, ok := s.Selected(); ok {
		text := s.displayText(n)
		if n.Icon != "" {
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

// onPaint 触发区: 与 Select.onPaint 同一套规则(border-input / focus-visible 环 / aria-invalid /
// 暗色 bg-input/30 悬停加深 / disabled) + 前后缀 / chips / 清除。
func (s *TreeSelect) onPaint(hEle int, hDraw int, pbHandled *bool) int {
	p := xui.BeginPaint(hEle, hDraw)
	if p == nil {
		return 0
	}
	*pbHandled = true
	t := xui.Current()
	st := xui.StateOf(hEle)
	if s.edit != nil && xc.XC_IsHXCGUI(s.edit.Handle, xcc.XC_ELE) {
		// 输入区在透明 Edit 上: 焦点 / 悬停状态以 Edit 为准(文本输入聚焦即算 focus-visible)。
		es := xui.StateOf(s.edit.Handle)
		st.Focused = es.Focused
		st.Hover = st.Hover || es.Hover
		st.Pressed = st.Pressed || es.Pressed
	}

	bg, border := t.Card, t.Input
	if st.Disabled {
		// 同 Select / NativeComboBox: disabled:opacity-50 是"整组半透明", 铺在卡片上的底色乘 50%
		// 仍等于卡片色, 所以底色保持 Card, 边框 / 文字 / 图标各乘 50%。
		// **不要用 WithAlpha 覆盖透明度** —— 暗色 input 令牌本身是"白 15% 半透明",
		// 覆盖成 50% 会画出一块发亮的灰饼(见 DESIGN 第八节 61)。
		border = t.Input.ScaleAlpha(0.5)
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
		p.Icon(s.prefixIcon, &box, muted, 2)
		x += 16 + 6
	} else if s.prefixText != "" {
		pw := xui.TextWidth(s.prefixText, f)
		treeSelectDrawText(p, s.prefixText, x, x+pw+2, rc.Top, rc.Bottom, muted)
		x += pw + 6
	}
	contentLeft := x
	contentRight := rc.Right - s.trailingWidth(t)

	if s.multiple && s.triggerHasValue() {
		var client xc.RECT
		xc.XEle_GetClientRect(s.Handle, &client)
		if client.Right <= client.Left {
			client = rc
		}
		s.paintChips(p, t, hEle, client)
	} else {
		show := true
		if s.edit != nil && s.searchQuery != "" {
			show = false // 搜索词由上层 Edit 绘制, 触发区不再画已选节点 / 占位符
		}
		if show {
			if s.multiple {
				if s.edit == nil && s.placeholder != "" {
					treeSelectDrawText(p, s.placeholder, contentLeft, contentRight, rc.Top, rc.Bottom, muted)
				}
			} else if n, ok := s.Selected(); ok {
				tx := contentLeft
				if n.Icon != "" {
					box := xc.RECT{Left: tx, Top: rc.Top + (p.H()-16)/2, Right: tx + 16, Bottom: rc.Top + (p.H()-16)/2 + 16}
					p.Icon(n.Icon, &box, fore, 2)
					tx += 16
					if treeSelectLabel(n) != "" {
						tx += 6
					}
				}
				text := s.displayText(n)
				if text != "" {
					treeSelectDrawText(p, text, tx, contentRight, rc.Top, rc.Bottom, fore)
				}
			} else if s.edit == nil && s.placeholder != "" {
				treeSelectDrawText(p, s.placeholder, contentLeft, contentRight, rc.Top, rc.Bottom, muted)
			}
		}
	}

	// 右侧: 清除钮 > suffix > 默认箭头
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
	case s.suffixIcon != "":
		p.Icon(s.suffixIcon, &iconRC, iconCol, 2)
	case s.suffixText != "":
		sw := xui.TextWidth(s.suffixText, f)
		treeSelectDrawTextRight(p, s.suffixText, rc.Right-10-sw, rc.Right-10, rc.Top, rc.Bottom, iconCol)
	default:
		p.Icon(icons.IconChevronDown, &iconRC, iconCol, 2)
	}
	return 0
}

// treeSelectDrawText 在 [left,right] 内左对齐垂直居中画单行文字。
func treeSelectDrawText(p *xui.Painter, text string, left, right, top, bottom int32, col xui.Color) {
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

func treeSelectDrawTextRight(p *xui.Painter, text string, left, right, top, bottom int32, col xui.Color) {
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

func treeSelectChipFont(t *xui.Theme) int {
	if t == nil {
		return 0
	}
	return xui.FontHandle(xui.FontSpec{Family: t.FontDefault.Family, Size: 12})
}

// treeSelectChipWidth chip 宽: 左右 px-1.5 + 文字 + × (命中 16 + 间距 4 + 2)。
func treeSelectChipWidth(label string, f int) int32 {
	return treeSelectChipPad*2 + xui.TextWidth(label, f) + treeSelectChipGap + treeSelectChipXHit + 2
}

func treeSelectChipCenter(rc xc.RECT, sz int32) xc.RECT {
	cx, cy := (rc.Left+rc.Right)/2, (rc.Top+rc.Bottom)/2
	return xc.RECT{Left: cx - sz/2, Top: cy - sz/2, Right: cx - sz/2 + sz, Bottom: cy - sz/2 + sz}
}

// layoutChipHits 按触发区矩形排 chip: 数量受 maxTagCount 限制, 宽度放不下的折叠成 +N;
// 搜索形态在最右预留最小 Edit 输入区(约 56px)。
func (s *TreeSelect) layoutChipHits(t *xui.Theme, rc xc.RECT) []treeSelectChipHit {
	entries := s.chipEntries()
	if len(entries) == 0 {
		return nil
	}
	f := treeSelectChipFont(t)
	h := treeSelectChipH
	y := rc.Top + (rc.Bottom-rc.Top-h)/2
	right := rc.Right - s.trailingWidth(t)
	if s.edit != nil {
		right -= treeSelectSearchMin
	}
	x := rc.Left + treeSelectChipsPad
	if right < x {
		right = x
	}
	limit := len(entries)
	if s.maxTagCount > 0 && s.maxTagCount < limit {
		limit = s.maxTagCount
	}
	hits := make([]treeSelectChipHit, 0, limit+1)
	for i, e := range entries {
		if i >= limit {
			break
		}
		cw := treeSelectChipWidth(e.label, f)
		need := cw
		if rest := len(entries) - i; rest > 1 {
			need += treeSelectChipGap + treeSelectChipPad*2 + xui.TextWidth("+"+strconv.Itoa(rest), f)
		}
		if x+need > right {
			break
		}
		hit := treeSelectChipHit{
			label: e.label,
			node:  e.node,
			rc:    xc.RECT{Left: x, Top: y, Right: x + cw, Bottom: y + h},
		}
		hit.x = xc.RECT{
			Left:   hit.rc.Right - 2 - treeSelectChipXHit,
			Top:    hit.rc.Top + (h-treeSelectChipXHit)/2,
			Right:  hit.rc.Right - 2,
			Bottom: hit.rc.Top + (h-treeSelectChipXHit)/2 + treeSelectChipXHit,
		}
		hits = append(hits, hit)
		x = hit.rc.Right + treeSelectChipGap
	}
	if hidden := len(entries) - len(hits); hidden > 0 {
		label := "+" + strconv.Itoa(hidden)
		cw := treeSelectChipPad*2 + xui.TextWidth(label, f)
		if x+cw > right {
			cw = right - x
		}
		if cw > 0 {
			hits = append(hits, treeSelectChipHit{
				label: label,
				rc:    xc.RECT{Left: x, Top: y, Right: x + cw, Bottom: y + h},
			})
		}
	}
	return hits
}

// ensureChipHits 在命中块缺失 / 触发区尺寸变化时按当前客户区重算。
func (s *TreeSelect) ensureChipHits() {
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

// chipRemoveAt 返回命中的 chip × 下标(溢出 "+N" 没有移除钮)。
func (s *TreeSelect) chipRemoveAt(x, y int32) int {
	if s == nil || !s.multiple {
		return -1
	}
	s.ensureChipHits()
	for i := range s.chipHits {
		h := &s.chipHits[i]
		if h.node != nil && treeSelectInRect(h.x, x, y) {
			return i
		}
	}
	return -1
}

// paintChips 画触发区 chips: bg-muted + rounded-sm + text-xs; × 默认半透明, 悬停到全色。
func (s *TreeSelect) paintChips(p *xui.Painter, t *xui.Theme, hEle int, rc xc.RECT) {
	hits := s.layoutChipHits(t, rc)
	s.chipHits = hits
	s.hitsW = rc.Right - rc.Left
	s.hitsH = rc.Bottom - rc.Top
	s.hitsValid = true
	if len(hits) == 0 {
		return
	}
	f := treeSelectChipFont(t)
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
			Left:   hit.rc.Left + treeSelectChipPad,
			Top:    hit.rc.Top,
			Right:  hit.rc.Right - treeSelectChipPad,
			Bottom: hit.rc.Bottom,
		}
		if hit.node != nil {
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
		if hit.node != nil {
			glyph := treeSelectChipCenter(hit.x, treeSelectChipXSz)
			p.Icon(icons.IconX, &glyph, xui.Fade(xBase, fore, hv), 2)
		}
	}
	// 画笔字体是接着这个 hDraw 用的, 不还原会把原生绘制也带成 12px。
	if f := xui.FontHandle(t.FontDefault); f != 0 {
		p.Draw.SetFont(f)
	}
}

// ===== 弹层行绘制 =====

// paintRow 自绘树行: 高亮 rounded-sm bg-accent(键盘 / 悬停搬运, 随 xui.Hover 过渡),
// 缩进 + chevron 槽(收起朝右 / 展开朝下 / 加载中旋转) + 可选复选框(三态) + 可选节点图标 + 标题,
// 单选 / 普通多选已选右侧 Check; 禁用 / 超限 50% 预混。文字 / 图标颜色实时取令牌。
func (s *TreeSelect) paintRow(r *treeSelectRow, hEle int, hDraw int, pbHandled *bool) {
	p := xui.BeginPaint(hEle, hDraw)
	if p == nil {
		return
	}
	*pbHandled = true
	t := xui.Current()
	p.FillRound(&p.Rc, t.Popover, 0) // 擦底(透明元素重绘不擦底)
	n := r.node
	if n == nil {
		return
	}
	blocked := s.rowBlocked(n)
	lit := s.active == n || s.hoverIdx == r.idx
	if blocked {
		lit = false
	}
	// 按行下标登记过渡(不是元素级 Hover): 行元素每次重建都是新句柄, 重建后要用
	// SnapHoverItem 把该亮的行直接钉到位(见 snapHighlight), 元素级没有对应的钉法。
	if hv := xui.HoverItem(hEle, r.idx, lit); hv > 0 {
		p.FillRound(&p.Rc, t.Accent.ScaleAlpha(hv), t.RadiusSm())
	}
	fore := t.PopoverForeground
	if blocked {
		fore = fore.Mix(t.Popover, 0.5) // data-disabled:opacity-50
	}
	if f := xui.FontHandle(t.FontDefault); f != 0 {
		p.Draw.SetFont(f)
	}
	x := p.Rc.Left + treeSelectRowPad + r.depth*treeSelectIndent
	cy := (p.Rc.Top + p.Rc.Bottom) / 2
	slot := func() xc.RECT {
		return xc.RECT{Left: x, Top: cy - treeSelectSlot/2, Right: x + treeSelectSlot, Bottom: cy + treeSelectSlot/2}
	}
	// chevron: 有子节点才画, 叶子留空槽位(标题全树对齐); 待加载且加载中换成旋转图标
	if r.hasKids {
		box := slot()
		switch {
		case r.loading:
			p.IconRotated(icons.IconLoaderCircle, &box, t.MutedForeground, 2, xui.Spin(hEle, true)*2*math.Pi)
		case s.expanded[n.Value] || s.filtering():
			p.Icon(icons.IconChevronDown, &box, t.MutedForeground, 2)
		default:
			p.Icon(icons.IconChevronRight, &box, t.MutedForeground, 2)
		}
	}
	x += treeSelectSlot
	if s.checkable {
		x += treeSelectGap
		treeSelectPaintCheckbox(p, t, slot(), s.checkStateOf(n), blocked || !s.checkableNode(n))
		x += treeSelectSlot
	}
	x += treeSelectGap
	if n.Icon != "" {
		ibox := slot()
		p.Icon(n.Icon, &ibox, fore, 2)
		x += treeSelectSlot
		if treeSelectLabel(n) != "" {
			x += 6
		}
	}
	text := treeSelectLabel(n)
	right := p.Rc.Right - 8
	if !s.checkable {
		right = p.Rc.Right - 24 // 给 Check 留位(absolute right-2 size-4)
	}
	if text != "" {
		treeSelectDrawText(p, text, x, right, p.Rc.Top, p.Rc.Bottom, fore)
	}
	if !s.checkable && s.isSelected(n) && !n.Disabled {
		rc := xc.RECT{Left: p.Rc.Right - 24, Top: cy - 8, Right: p.Rc.Right - 8, Bottom: cy + 8}
		col := t.PopoverForeground
		if blocked {
			col = col.Mix(t.Popover, 0.5)
		}
		p.Icon(icons.IconCheck, &rc, col, 2)
	}
}

// treeSelectPaintCheckbox 自绘 16px 复选框(同 Cascader 三态口径): 全选 / 半选 primary 底,
// 未选空心 input 描边(暗色 input/30 底), 禁用置灰。
func treeSelectPaintCheckbox(p *xui.Painter, t *xui.Theme, box xc.RECT, state uint8, disabled bool) {
	if disabled && state != treeSelectCheckChecked && state != treeSelectCheckPartial {
		state = treeSelectCheckDisabled
	}
	switch state {
	case treeSelectCheckChecked, treeSelectCheckPartial:
		p.FillRound(&box, t.Primary, treeSelectRadius)
		if state == treeSelectCheckPartial {
			treeSelectDrawMinus(p.Draw, box, t.PrimaryForeground, 2)
		} else {
			treeSelectDrawCheck(p.Draw, box, t.PrimaryForeground, 2)
		}
	case treeSelectCheckDisabled:
		p.FillRound(&box, t.Popover, treeSelectRadius)
		if t.IsDark() {
			p.FillRound(&box, t.Input.ScaleAlpha(0.15), treeSelectRadius)
		}
		p.StrokeRound(&box, t.Input.Mix(t.Popover, 0.5), treeSelectRadius, 1)
	default:
		p.FillRound(&box, t.Popover, treeSelectRadius)
		if t.IsDark() {
			p.FillRound(&box, t.Input.ScaleAlpha(0.3), treeSelectRadius)
		}
		p.StrokeRound(&box, t.Input, treeSelectRadius, 1)
	}
}

// treeSelectDrawCheck 在复选框内绘制勾号: 几何取 lucide Check 的 24 网格点 (20,6)-(9,17)-(4,12),
// 映射到内缩 1px 的内容区。必须走 DrawLineF: 整型 DrawLine 会把点位截断到左 / 上, 对勾整体偏左。
func treeSelectDrawCheck(d *drawx.Draw, box xc.RECT, color xui.Color, stroke int32) {
	w, h := float32(box.Right-box.Left-2), float32(box.Bottom-box.Top-2)
	x, y := float32(box.Left+1), float32(box.Top+1)
	d.SetLineWidth(stroke)
	d.SetBrushColor(uint32(color))
	d.DrawLineF(x+w*20/24, y+h*6/24, x+w*9/24, y+h*17/24)
	d.DrawLineF(x+w*9/24, y+h*17/24, x+w*4/24, y+h*12/24)
}

// treeSelectDrawMinus 在复选框内绘制减号(半选态), 两端对称于中心。
func treeSelectDrawMinus(d *drawx.Draw, box xc.RECT, color xui.Color, stroke int32) {
	w := float32(box.Right - box.Left)
	y := float32(box.Top+box.Bottom) / 2
	d.SetLineWidth(stroke)
	d.SetBrushColor(uint32(color))
	d.DrawLineF(float32(box.Left)+w*20/100, y, float32(box.Left)+w*80/100, y)
}
