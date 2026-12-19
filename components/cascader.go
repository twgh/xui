package ui

import (
	"math"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/twgh/xcgui/drawx"
	"github.com/twgh/xcgui/objectbase"
	"github.com/twgh/xcgui/widget"
	"github.com/twgh/xcgui/xc"
	"github.com/twgh/xcgui/xcc"
	"github.com/twgh/xui"
	"github.com/twgh/xui/icons"
)

// Cascader 自绘级联选择: 单个弹层里横向排列多列, 点父项在右侧展开下一列,
// 叶子提交后关闭。交互语义借鉴 Ant Design Cascader, 视觉全部按 shadcn:
// 触发区同 Select, 弹层同 Popover / Combobox, 条目同 ComboboxItem, 分隔线用 Border。
//
// 已实现的语义:
//   - 路径值: Value 是 []string 路径, 触发区按 separator 拼接显示(可自定义显示);
//   - changeOnSelect: 允许选中任意层级; 单击父项只生成淡色临时值并展开下一列,
//     双击同一父项(500ms 内)或点弹层外部才确认, Esc 取消; 叶子单击直接提交;
//     键盘 Enter 视为明确的确认动作, 直接提交; 否则只有叶子能完成选择;
//   - expandTrigger: 默认点击展开, WithCascaderExpandOnHover 改为悬停预览;
//   - 搜索: 弹层顶部搜索行, 输入后把列视图换成完整路径平铺结果; 多选时结果行带复选框,
//     切换勾选后弹层 / 搜索词 / 焦点保持;
//   - 多选: 行首自绘 16px 复选框(全选 / 半选 / 未选 / 禁用), 父级级联全部可选后代,
//     值始终是叶子路径集合; 触发区按 SHOW_PARENT / SHOW_CHILD 回填 chips(单个移除,
//     溢出 +N); 勾选后弹层不关闭; 忽略 changeOnSelect, 变化走 OnValuesChange;
//   - 动态加载(LoadData): 未加载节点显示展开箭头, 点击 / 悬停 / 键盘展开时异步加载子级,
//     加载中行尾显示旋转图标; 与搜索互斥(同时配置时搜索关闭);
//   - 内嵌面板(NewCascaderPanel): 无浮层, 列 / 搜索直接画在调用方容器里, 复用同一套列与
//     键盘逻辑;
//   - 清除 / 节点禁用 / 整体禁用 / invalid / 只读 / default 与 sm 尺寸;
//   - 键盘: ↑↓ 列内移动, → 进子列, ← 回父列, Home/End 首末, Enter 提交/展开;
//     多选空格切当前行勾选、Enter 展开父项或切换叶子、空搜索框 Backspace 移除末枚 chip;
//   - 定位复用 Popover 的 side / align / sideOffset 与工作区夹取。
type Cascader struct {
	*widget.Button

	nodes       []*CascaderNode
	placeholder string
	separator   string
	displayText func(path []*CascaderNode) string
	size        SelectSize
	invalid     bool
	disabled    bool
	readOnly    bool

	changeOnSelect bool
	expandOnHover  bool
	clearOn        bool
	search         bool
	searchLimit    int

	// 多选: 值始终是叶子路径集合(Values / SetValues 读写), 触发区按 chips 回填。
	multiple        bool
	checkedStrategy CascaderCheckedStrategy
	maxTagCount     int
	checked         map[*cascaderNode]bool
	checkState      map[*cascaderNode]uint8
	multiValues     [][]string
	multiChanges    []func(paths [][]*CascaderNode, values [][]string)

	value      []string
	valueNodes []*CascaderNode

	// changeOnSelect 的临时值: 单击父级先只改触发区显示(淡色), 双击 / 点外部才确认。
	pending      bool
	pendingNodes []*cascaderNode
	lastClickAt  time.Time
	lastClickD   int32
	lastClickI   int32

	side       PopoverSide
	align      PopoverAlign
	sideOffset int32

	panel   *popoverPanel
	built   bool
	lastTop bool

	// chain 是"子列已展开"的父节点链: 链长 + 1 = 当前可见列数。
	// active 是每一列里高亮行的下标; curDepth 是键盘所在列。
	chain    []*CascaderNode
	active   []int32
	curDepth int32
	cols     []*cascaderColumn

	// columns 是列的横向布局宿主; results 是搜索结果的滚动列表(与列互斥显示)。
	columns *widget.LayoutEle
	results *ScrollArea

	// 搜索状态
	searchRow    *widget.LayoutEle
	edit         *widget.Edit
	query        string
	searchMode   bool
	searchWidth  int32
	searchCount  int32
	searchActive int32
	searchRows   []*cascaderSearchRow
	searchEmpty  *widget.Element
	suppressEdit bool

	// 鼠标悬停: 只影响绘制, 不改变 chain(click 模式下点击才展开)。
	// hover 模式下 MouseStay 另外会调用 setCursor。
	hoverDepth int32
	hoverIdx   int32

	clearHover bool

	// 多选 chips 的命中块与悬停态(触发区坐标)
	chipHits  []cascaderChipHit
	hitsW     int32
	hitsH     int32
	hitsValid bool
	hoverChip int32

	changes []func(path []*CascaderNode, values []string)
	opens   []func(open bool)

	// 动态加载(LoadData): 未加载的非叶子节点点击时请求子级, 加载中行尾旋转图标。
	loadData   func(path []*CascaderNode, done func([]*CascaderNode))
	loading    map[*cascaderNode]bool // 正在加载的节点
	loaded     map[*cascaderNode]bool // 已回调过 done 的节点(空结果也算已加载)
	loadExpand map[*cascaderNode]bool // 加载完成后需要展开下一列的节点
	loadCheck  map[*cascaderNode]bool // 多选: 加载完成后要切换勾选的节点

	// 内嵌面板(NewCascaderPanel): 无浮层, 内容直接建在 host 上; panel 保持 nil。
	embedded     bool
	host         *widget.Element
	hostAutoW    bool
	hostAutoH    bool
	hostFixedW   int32
	hostFixedH   int32
	hostW, hostH int32
}

// CascaderNode 级联节点。Value 是程序侧标识, Text 是显示文字(空时回落 Value)。
//
// 动态加载(WithCascaderLoadData)下, IsLeaf 控制节点是否可继续加载:
//   - IsLeaf=true: 叶子(可直接提交);
//   - 有 Children: 父节点, 展开子列;
//   - 无 Children 且 IsLeaf=false: 待加载的非叶子(显示展开箭头, 触发 LoadData);
//   - 回调 done(nil / 空切片) 后该节点按叶子处理, 不需要再设 IsLeaf。
type CascaderNode struct {
	Value    string
	Text     string
	Children []*CascaderNode
	Disabled bool
	IsLeaf   bool
}

// cascaderNode 是内部写法别名(弹层内部一律用小写引用, 避免和公开 API 混在一起读)。
type cascaderNode = CascaderNode

// CascaderCheckedStrategy 是多选时触发区 chips 的回填策略: 值本身始终是叶子路径集合,
// 只影响"完全选中的父级是否收敛成一个父级路径 chip"。
type CascaderCheckedStrategy int

const (
	CascaderShowParent CascaderCheckedStrategy = iota // 完全选中的父级收敛为父级路径(默认)
	CascaderShowChild                                 // 始终按叶子路径逐个显示
)

// 多选节点的聚合勾选状态(rebuildCheckStates 算出供绘制查表)。
const (
	cascaderCheckUnchecked uint8 = iota
	cascaderCheckChecked
	cascaderCheckPartial
	cascaderCheckDisabled // 节点禁用, 或其下没有可选叶子
)

// cascaderColumn 弹层里的一列。
type cascaderColumn struct {
	parent *cascaderNode
	nodes  []*CascaderNode
	scroll *ScrollArea
	stack  *widget.LayoutEle
	sep    *widget.Element // 列分隔线(第一列为 nil)
	rows   []*cascaderRow
	empty  *widget.Element
	width  int32
	built  bool
}

type cascaderRow struct {
	node  *CascaderNode
	depth int32
	idx   int32
	ele   *widget.Element
}

type cascaderSearchRow struct {
	path []*cascaderNode
	idx  int32
	ele  *widget.Element
}

type cascaderChip struct {
	label string
	path  []*cascaderNode
}

type cascaderChipHit struct {
	label string
	path  []*cascaderNode // "+N" 溢出标记为 nil
	hasX  bool
	rc    xc.RECT
	x     xc.RECT
}

// 几何(逻辑像素), 对齐 Combobox / Select:
// 条目 28(selectItemH), 弹层四周 p-1(4), 搜索行 36, 列宽 160~240, 列高上限 320。
const (
	cascaderSearchH      int32 = 36
	cascaderPad          int32 = 4
	cascaderMaxH         int32 = 320
	cascaderMinColW      int32 = 160
	cascaderMaxColW      int32 = 240
	cascaderEmptyH       int32 = 40
	cascaderDefaultLimit       = 50
)

// 多选复选框与 chips 几何(逻辑像素), chips 与 Combobox 同规格。
const (
	cascaderCheckSize int32 = 16
	cascaderRowPad    int32 = 6 // 条目内容左右内距(px-1.5, 与 Select/ComboboxItem 一致)
	// cascaderLabelLeft 是行内文字起点: 左内距 6 + 复选框 16 + 间距 8;
	// 也是行点击时"落在复选框热区"的判定边界。
	cascaderLabelLeft int32 = cascaderRowPad + cascaderCheckSize + 8
	cascaderChipH     int32 = 21
	cascaderChipsPad  int32 = 4
	cascaderChipPad   int32 = 6
	cascaderChipGap   int32 = 4
	cascaderChipXSz   int32 = 12
	cascaderChipXHit  int32 = 16
	cascaderChipTrk   int32 = 30 // 右侧箭头 / 清除钮的预留宽
)

const (
	cascaderDefaultPlaceholder = "请选择..."
	cascaderDefaultSeparator   = " / "
	cascaderEmptyText          = "暂无数据"
	cascaderNoResultText       = "没有找到结果。"
)

// CascaderOption 级联选择配置项。
type CascaderOption func(*Cascader)

// WithCascaderNodes 设置根节点。
func WithCascaderNodes(nodes []*CascaderNode) CascaderOption {
	return func(c *Cascader) { c.nodes = nodes }
}

// WithCascaderValue 设置初始选中路径(按 Value 逐层匹配, 匹配不上则清空)。
func WithCascaderValue(path []string) CascaderOption {
	return func(c *Cascader) { c.value = append([]string(nil), path...) }
}

// WithCascaderPlaceholder 设置未选择时的占位文本。
func WithCascaderPlaceholder(s string) CascaderOption {
	return func(c *Cascader) { c.placeholder = s }
}

// WithCascaderSeparator 设置路径显示的分隔符(默认 " / ")。
func WithCascaderSeparator(s string) CascaderOption {
	return func(c *Cascader) { c.separator = s }
}

// WithCascaderDisplayText 自定义触发区显示(对应 antd 的 displayRender):
// 传 nil 恢复"路径按 separator 拼接"。
func WithCascaderDisplayText(fn func(path []*CascaderNode) string) CascaderOption {
	return func(c *Cascader) { c.displayText = fn }
}

// WithCascaderChangeOnSelect 允许选中任意层级(antd 的 changeOnSelect)。
// 单击父项只产生淡色临时值并展开下一列, 双击同一父项或点弹层外部才确认 ——
// 这样"只选父级"与"展开浏览"在用鼠标时不会互相抢动作。
func WithCascaderChangeOnSelect() CascaderOption {
	return func(c *Cascader) { c.changeOnSelect = true }
}

// WithCascaderExpandOnHover 改为悬停展开子列(默认点击展开)。
// 悬停只切换预览列, 提交仍要点击叶子 / 双击 changeOnSelect 的父项。
func WithCascaderExpandOnHover() CascaderOption {
	return func(c *Cascader) { c.expandOnHover = true }
}

// WithCascaderClear 是否在有值时悬停 / 聚焦显示清除钮(默认 true, 对应 antd 的
// allowClear): 有值时右侧箭头在悬停 / 键盘聚焦时切成 ×, 点击右侧清除区清空.
func WithCascaderClear(on bool) CascaderOption {
	return func(c *Cascader) { c.clearOn = on }
}

// WithCascaderSearch 在弹层顶部显示搜索行(输入即过滤, 以完整路径平铺结果)。
// 与 WithCascaderLoadData 互斥(同时配置时搜索关闭)。
func WithCascaderSearch() CascaderOption {
	return func(c *Cascader) { c.search = true }
}

// WithCascaderSearchLimit 设置搜索结果上限(默认 50, 最大 100)。
func WithCascaderSearchLimit(n int) CascaderOption {
	return func(c *Cascader) { c.searchLimit = n }
}

// WithCascaderMultiple 开启多选: 每行左侧复选框(全选 / 半选 / 未选), 勾选父级级联其下
// 全部可选后代; 值始终是叶子路径集合(Values / SetValues 读写), 触发区按 chips 回填、
// 可单个移除; 勾选后弹层不关闭(搜索结果行带复选框, 切换同样不关)。多选忽略 changeOnSelect;
// 变化走 OnValuesChange(不触发 OnChange)。
func WithCascaderMultiple() CascaderOption {
	return func(c *Cascader) { c.multiple = true }
}

// WithCascaderCheckedStrategy 设置多选时触发区 chips 的回填策略(默认 CascaderShowParent)。
func WithCascaderCheckedStrategy(s CascaderCheckedStrategy) CascaderOption {
	return func(c *Cascader) { c.checkedStrategy = s }
}

// WithCascaderMaxTagCount 限制触发区同时显示的 chip 数(默认 0 = 按宽度自适应),
// 超出的折叠成 "+N"。
func WithCascaderMaxTagCount(n int) CascaderOption {
	return func(c *Cascader) { c.maxTagCount = n }
}

// WithCascaderValues 设置多选的初始已选路径集合(每条是根到叶子的 Value 路径;
// 给父级路径时展开为其下全部可选叶子)。单选模式请用 WithCascaderValue。
func WithCascaderValues(paths [][]string) CascaderOption {
	return func(c *Cascader) { c.multiValues = cascaderCopyPaths(paths) }
}

// WithCascaderSize 设置触发区尺寸(同 Select: default 32 / sm 28)。
func WithCascaderSize(s SelectSize) CascaderOption {
	return func(c *Cascader) { c.size = s }
}

// WithCascaderInvalid 设置校验失败态(aria-invalid)。
func WithCascaderInvalid() CascaderOption {
	return func(c *Cascader) { c.invalid = true }
}

// WithCascaderDisabled 禁用触发区。
func WithCascaderDisabled() CascaderOption {
	return func(c *Cascader) { c.disabled = true }
}

// WithCascaderReadOnly 只读: 可打开浏览 / 高亮, 但选不进去, 外观不置灰。
func WithCascaderReadOnly() CascaderOption {
	return func(c *Cascader) { c.readOnly = true }
}

// WithCascaderSide 设置弹层相对触发区的方位(默认下方)。
func WithCascaderSide(side PopoverSide) CascaderOption {
	return func(c *Cascader) { c.side = side }
}

// WithCascaderAlign 设置弹层与触发区在交叉轴上的对齐(默认起始边对齐)。
func WithCascaderAlign(align PopoverAlign) CascaderOption {
	return func(c *Cascader) { c.align = align }
}

// WithCascaderSideOffset 设置弹层与触发区的间距(默认 4)。
func WithCascaderSideOffset(px int32) CascaderOption {
	return func(c *Cascader) { c.sideOffset = px }
}

// WithCascaderLoadData 配置异步加载子级(对应 antd Cascader 的 loadData + isLeaf)。
// 未加载的非叶子节点显示展开箭头, 点击(或悬停展开 / 键盘展开)时调用 fn(path, done):
// 加载期间行尾显示旋转图标; done(children) 返回后写入 Children 并展开下一列,
// done(nil) / done(空切片) 表示该节点没有下级, 之后按叶子处理。done 可在任意 goroutine 调用。
// 与搜索互斥(antd 同): 同时传 WithCascaderSearch 时搜索关闭。
func WithCascaderLoadData(fn func(path []*CascaderNode, done func([]*CascaderNode))) CascaderOption {
	return func(c *Cascader) { c.loadData = fn }
}

// newCascaderBase 初始化字段并套用配置 / 规范化多选值(不做任何 UI 创建, 供触发区与内嵌面板共用)。
func newCascaderBase(opts ...CascaderOption) *Cascader {
	c := &Cascader{
		placeholder:  cascaderDefaultPlaceholder,
		separator:    cascaderDefaultSeparator,
		size:         SelectSizeDefault,
		clearOn:      true,
		searchLimit:  cascaderDefaultLimit,
		side:         PopoverSideBottom,
		align:        PopoverAlignStart,
		sideOffset:   4,
		hoverDepth:   -1,
		hoverIdx:     -1,
		searchActive: -1,
		hoverChip:    -1,
	}
	for _, o := range opts {
		o(c)
	}
	if c.searchLimit <= 0 {
		c.searchLimit = cascaderDefaultLimit
	}
	if c.searchLimit > 100 {
		c.searchLimit = 100 // 结果行是预先建好的池子, 上限保护
	}
	if c.maxTagCount < 0 {
		c.maxTagCount = 0
	}
	if c.loadData != nil {
		// antd 语义: 动态加载与搜索互斥, 同时配置时搜索关闭。
		c.search = false
	}
	if c.multiple {
		// WithCascaderValue 在多选里也能用: 当作一条初始路径加入集合。
		if len(c.value) > 0 {
			c.multiValues = append(c.multiValues, append([]string(nil), c.value...))
			c.value = nil
		}
	} else if len(c.value) == 0 && len(c.multiValues) > 0 {
		// WithCascaderValues 误用在单选上时取第一条, 不让值静默丢失。
		c.value = append([]string(nil), c.multiValues[0]...)
	}
	c.syncValue()
	c.prepareCursor()
	return c
}

// NewCascader 创建级联选择。cx/cy 传 0: cy 用尺寸档高度, cx 按内容量宽
// (放卡片里通常配 xui.ItemFill 让它铺满)。
func NewCascader(x, y, cx, cy int32, hParent int, opts ...CascaderOption) *Cascader {
	c := newCascaderBase(opts...)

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
		btn.SetWidth(c.naturalWidth())
	}
	btn.EnableBkTransparent(true)
	btn.SetTextColor(0) // 文字自绘
	btn.AddEvent_Paint(c.onPaint)
	btn.AddEvent_LButtonUp(func(hEle int, nFlags int, pPt *xc.POINT, pbHandled *bool) int {
		if !c.IsEnable() {
			return 0
		}
		xui.NotePointerPress()
		if c.multiple && c.clearOn && !c.readOnly {
			if i := c.chipRemoveAt(pPt.X, pPt.Y); i >= 0 && i < len(c.chipHits) {
				c.uncheckPath(c.chipHits[i].path)
				return 0
			}
		}
		if c.clearOn && c.triggerHasValue() && !c.readOnly {
			rc := c.triggerClearRect()
			if cascaderInRect(rc, pPt.X, pPt.Y) {
				c.clearValue(true)
				return 0
			}
		}
		// 弹层开着时点触发区: 弹层先因失焦关闭(更新了 lastClose), 这里不再重开 ——
		// 否则会出现"点两次才关掉"(同 Select / DatePicker)。
		if c.panel != nil && (c.panel.IsOpen() || c.panel.RecentlyClosed()) {
			return 0
		}
		c.Open()
		return 0
	})
	btn.AddEvent_KeyDown(func(hEle int, wParam, lParam uintptr, pbHandled *bool) int {
		if !c.IsEnable() {
			return 0
		}
		switch wParam {
		case xcc.VK_Down, xcc.VK_Enter, xcc.VK_Space:
			if !c.IsOpen() && (c.panel == nil || !c.panel.RecentlyClosed()) {
				c.Open()
			}
			*pbHandled = true
		}
		return 0
	})
	btn.AddEvent_MouseMove(func(hEle int, nFlags int, pPt *xc.POINT, pbHandled *bool) int {
		// 与其它输入 / 选择控件统一: 有值时悬停整个触发区就把右侧箭头切成清除钮,
		// 点击右侧清除区清空、点击其余区域照常展开(antd Select/Cascader 口径).
		hover := c.clearOn && !c.readOnly && c.IsEnable() && c.triggerHasValue()
		chip := int32(-1)
		if c.multiple && !c.readOnly {
			if i := c.chipRemoveAt(pPt.X, pPt.Y); i >= 0 {
				chip = int32(i)
			}
		}
		if hover != c.clearHover || chip != c.hoverChip {
			c.clearHover, c.hoverChip = hover, chip
			c.Redraw(false)
		}
		return 0
	})
	btn.AddEvent_MouseLeave(func(hEle, hEleStay int, pbHandled *bool) int {
		if c.clearHover || c.hoverChip >= 0 {
			c.clearHover, c.hoverChip = false, -1
			c.Redraw(false)
		}
		return 0
	})
	btn.AddEvent_SetFocus(func(hEle int, pbHandled *bool) int {
		c.Redraw(false)
		return 0
	})
	btn.AddEvent_KillFocus(func(hEle int, pbHandled *bool) int {
		c.Redraw(false)
		return 0
	})
	btn.AddEvent_Destroy(func(hEle int, pbHandled *bool) int {
		wasOpen := c.IsOpen()
		c.stopAllSpins()
		if c.panel != nil {
			c.panel.Destroy()
		}
		c.panel, c.columns, c.results, c.searchRow, c.edit = nil, nil, nil, nil, nil
		c.cols, c.searchRows, c.searchEmpty = nil, nil, nil
		c.built = false
		if wasOpen {
			c.notifyOpen(false)
		}
		return 0
	})
	if c.disabled {
		c.SetDisabled(true)
	}
	xui.AttachWindow(btn.Handle)
	return c
}

// refresh 重绘组件可见内容: 触发区模式下重绘按钮, 内嵌面板重绘卡片宿主与全部条目。
func (c *Cascader) refresh() {
	if c == nil {
		return
	}
	if c.embedded {
		if c.host != nil && xc.XC_IsHXCGUI(c.host.Handle, xcc.XC_ELE) {
			c.host.Redraw(false)
			c.redrawColumns()
			c.redrawSearchRows()
		}
		return
	}
	if c.Button != nil {
		c.Button.Redraw(false)
	}
}

// focusSelf 把键盘焦点交给组件根元素(触发区或内嵌面板卡片)。
func (c *Cascader) focusSelf() {
	if c == nil {
		return
	}
	if c.embedded {
		if c.host != nil {
			c.host.SetFocus()
		}
		return
	}
	if c.Button != nil {
		c.Button.SetFocus()
	}
}

// triggerWidth 返回触发区宽度(内嵌面板用卡片宿主宽), 搜索态据此决定结果区最小宽度。
func (c *Cascader) triggerWidth() int32 {
	if c == nil {
		return 0
	}
	if c.embedded {
		if c.host != nil {
			if w := c.host.GetWidth(); w > 0 {
				return w
			}
		}
		return c.hostW
	}
	if c.Button != nil {
		return c.Button.GetWidth()
	}
	return 0
}

// contentHost 返回弹层 / 内嵌面板里承载列与搜索结果的元素句柄。
func (c *Cascader) contentHost() int {
	if c == nil {
		return 0
	}
	if c.embedded {
		if c.host != nil && xc.XC_IsHXCGUI(c.host.Handle, xcc.XC_ELE) {
			return c.host.Handle
		}
		return 0
	}
	if c.panel == nil {
		return 0
	}
	return c.panel.Content()
}

// contentSize 返回内容卡片尺寸(弹层卡片或内嵌面板宿主)。
func (c *Cascader) contentSize() (int32, int32) {
	if c == nil {
		return 0, 0
	}
	if c.embedded {
		return c.hostW, c.hostH
	}
	if c.panel == nil {
		return 0, 0
	}
	return c.panel.cw, c.panel.ch
}

// ===== 数据与值 =====

// SetNodes 替换根节点并重建弹层(保持能匹配上的 value, 匹配不上就清空)。
func (c *Cascader) SetNodes(nodes []*CascaderNode) *Cascader {
	if c == nil {
		return nil
	}
	wasOpen := c.IsOpen()
	c.cancelPending()
	c.nodes = nodes
	c.loading, c.loaded, c.loadExpand, c.loadCheck = nil, nil, nil, nil
	c.syncValue()
	c.prepareCursor()
	c.destroyPopup()
	if c.embedded {
		if c.host != nil && xc.XC_IsHXCGUI(c.host.Handle, xcc.XC_ELE) {
			c.build()
		}
	} else if wasOpen {
		c.notifyOpen(false)
	}
	c.refresh()
	return c
}

// Nodes 返回当前根节点(调用方不要原地修改 Children, 改完请重新 SetNodes)。
func (c *Cascader) Nodes() []*CascaderNode {
	if c == nil {
		return nil
	}
	return c.nodes
}

// SetValue 按路径选中(不触发 OnChange); 匹配不上时清空。多选时清空其它已选并只选这一条路径。
func (c *Cascader) SetValue(path []string) *Cascader {
	if c == nil {
		return nil
	}
	if c.multiple {
		if len(path) == 0 {
			return c.SetValues(nil)
		}
		return c.SetValues([][]string{path})
	}
	c.cancelPending()
	c.value = append([]string(nil), path...)
	c.syncValue()
	c.prepareCursor()
	if c.built {
		c.syncColumns()
		c.redrawColumns()
		c.updatePopupSize()
	}
	c.refresh()
	return c
}

// SetValues 设置多选的已选叶子路径集合(不触发 OnValuesChange); 每条是根到叶子的 Value 路径,
// 给父级路径会展开成其下全部可选叶子, 匹配不上的忽略。单选时等价于 SetValue(取第一条)。
func (c *Cascader) SetValues(paths [][]string) *Cascader {
	if c == nil {
		return nil
	}
	if !c.multiple {
		if len(paths) > 0 {
			return c.SetValue(paths[0])
		}
		return c.SetValue(nil)
	}
	c.cancelPending()
	c.multiValues = cascaderCopyPaths(paths)
	c.syncValue()
	c.prepareCursor()
	if c.built {
		c.syncColumns()
		c.redrawColumns()
		c.redrawSearchRows()
		c.updatePopupSize()
	}
	c.refresh()
	return c
}

// Value 返回当前选中路径的副本(单选值; 多选返回第一条已选叶子路径, 全部值用 Values)。
func (c *Cascader) Value() []string {
	if c == nil || len(c.value) == 0 {
		return nil
	}
	return append([]string(nil), c.value...)
}

// Values 返回全部已选叶子路径的副本(树序); 单选时至多一条。
func (c *Cascader) Values() [][]string {
	if c == nil {
		return nil
	}
	if c.multiple {
		return cascaderCopyPaths(c.multiValues)
	}
	if len(c.value) == 0 {
		return nil
	}
	return [][]string{append([]string(nil), c.value...)}
}

// SelectedPath 返回当前选中路径的节点链(未选中为空; 多选为首条已选叶子路径)。
func (c *Cascader) SelectedPath() []*CascaderNode {
	if c == nil || len(c.valueNodes) == 0 {
		return nil
	}
	return append([]*CascaderNode(nil), c.valueNodes...)
}

// HasPending 返回 changeOnSelect 下是否已有"单击父级但尚未确认"的临时值。
func (c *Cascader) HasPending() bool { return c != nil && c.pending }

// PendingValue 返回临时值(尚未确认, 不算选中); 没有时返回 nil。
func (c *Cascader) PendingValue() []string {
	if c == nil || !c.pending {
		return nil
	}
	return cascaderPathValues(c.pendingNodes)
}

// FieldValue 实现 FieldValueProvider: 必填校验与 Field 校验器读取选中值。
// 多选时各叶子路径用 "," 连接(路径内部用 "/" 连接)。
func (c *Cascader) FieldValue() string {
	if c == nil {
		return ""
	}
	if c.multiple {
		parts := make([]string, 0, len(c.multiValues))
		for _, p := range c.multiValues {
			parts = append(parts, strings.Join(p, "/"))
		}
		return strings.Join(parts, ",")
	}
	return strings.Join(c.value, "/")
}

// OnChange 注册选定回调(叶子提交 / changeOnSelect 父项双击或点外部确认 / 清除时触发; SetValue 不触发)。
// changeOnSelect 下单击父级只产生临时值(触发区淡色显示), 不算选中, 不触发本回调。
// 清除时 path 与 values 都是空。多选模式用 OnValuesChange, 不触发本回调。
func (c *Cascader) OnChange(fn func(path []*CascaderNode, values []string)) *Cascader {
	if c == nil || fn == nil {
		return c
	}
	c.changes = append(c.changes, fn)
	return c
}

// OnValuesChange 注册多选变化回调(勾选 / 取消 / 移除 chip / 清除时触发; SetValues 不触发)。
// paths 与 values 都是全部已选叶子路径(树序), 清空时为空。
func (c *Cascader) OnValuesChange(fn func(paths [][]*CascaderNode, values [][]string)) *Cascader {
	if c == nil || fn == nil {
		return c
	}
	c.multiChanges = append(c.multiChanges, fn)
	return c
}

// SetPlaceholder 运行时替换占位文本。
func (c *Cascader) SetPlaceholder(s string) *Cascader {
	if c == nil {
		return nil
	}
	c.placeholder = s
	c.refresh()
	return c
}

// FitWidth 按当前显示文字重新量宽(仅 cx 传 0 创建的触发区)。
func (c *Cascader) FitWidth() *Cascader {
	if c == nil {
		return nil
	}
	if !c.embedded && c.Button != nil {
		c.Button.SetWidth(c.naturalWidth())
	}
	c.refresh()
	return c
}

// SetInvalid 设置/清除校验失败态。
func (c *Cascader) SetInvalid(v bool) *Cascader {
	if c == nil || c.invalid == v {
		return c
	}
	c.invalid = v
	c.refresh()
	return c
}

// Invalid 返回当前是否处于校验失败态。
func (c *Cascader) Invalid() bool { return c != nil && c.invalid }

// SetDisabled 禁用/启用触发区(开着时一并关闭弹层)。
func (c *Cascader) SetDisabled(v bool) *Cascader {
	if c == nil {
		return nil
	}
	c.disabled = v
	if c.Button != nil {
		c.Enable(!v)
	}
	if v {
		c.cancelPending()
		c.Close()
	}
	c.refresh()
	return c
}

// Disabled 返回触发区是否禁用。
func (c *Cascader) Disabled() bool { return c != nil && c.disabled }

// SetReadOnly 设置只读: 仍可打开弹层浏览与高亮, 但选中不落值、不触发 OnChange。
func (c *Cascader) SetReadOnly(v bool) *Cascader {
	if c == nil {
		return c
	}
	c.readOnly = v
	c.refresh()
	return c
}

// ReadOnly 返回是否只读。
func (c *Cascader) ReadOnly() bool { return c != nil && c.readOnly }

// SetFieldState 实现 FieldControl: 由 Field 级联校验失败/禁用态。
func (c *Cascader) SetFieldState(invalid, disabled bool) {
	if c == nil {
		return
	}
	c.SetInvalid(invalid)
	c.SetDisabled(disabled)
}

// FieldDisabled 实现 FieldControl。
func (c *Cascader) FieldDisabled() bool { return c == nil || c.Disabled() }

// syncValue 按 value 逐层解析出节点链; 任一层匹配不上就清空值。多选按 multiValues 重建勾选表。
func (c *Cascader) syncValue() {
	if c.multiple {
		c.syncMulti()
		return
	}
	c.valueNodes = cascaderResolve(c.nodes, c.value)
	if len(c.value) > 0 && c.valueNodes == nil {
		c.value = nil
	}
}

// ===== 多选 =====

// cascaderCopyPaths 深拷贝路径集合。
func cascaderCopyPaths(paths [][]string) [][]string {
	if len(paths) == 0 {
		return nil
	}
	out := make([][]string, len(paths))
	for i, p := range paths {
		out[i] = append([]string(nil), p...)
	}
	return out
}

// cascaderEnabledLeaves 返回节点下全部可选叶子(跳过禁用子树, 静态树口径)。
func cascaderEnabledLeaves(n *cascaderNode) []*cascaderNode {
	if n == nil || n.Disabled {
		return nil
	}
	if len(n.Children) == 0 {
		return []*cascaderNode{n}
	}
	var out []*cascaderNode
	for _, ch := range n.Children {
		out = append(out, cascaderEnabledLeaves(ch)...)
	}
	return out
}

// nodeIsLeaf 判断节点当前是否叶子:
//   - IsLeaf 显式 true → 叶子;
//   - 有 Children → 非叶子;
//   - 未配置 LoadData → 无 Children 即叶子;
//   - 配置 LoadData 且节点未加载过 → 非叶子(显示展开箭头, 可触发加载);
//   - 已回调过 done 且仍无 Children → 叶子(没有下级)。
func (c *Cascader) nodeIsLeaf(n *cascaderNode) bool {
	if n == nil {
		return true
	}
	if n.IsLeaf {
		return true
	}
	if len(n.Children) > 0 {
		return false
	}
	if c == nil || c.loadData == nil {
		return true
	}
	if c.loaded != nil && c.loaded[n] {
		return true
	}
	return false
}

// enabledLeaves 返回节点下全部可选叶子; 动态加载模式下未加载的子树不算叶子。
func (c *Cascader) enabledLeaves(n *cascaderNode) []*cascaderNode {
	if c == nil || c.loadData == nil {
		return cascaderEnabledLeaves(n)
	}
	if n == nil || n.Disabled {
		return nil
	}
	if c.nodeIsLeaf(n) {
		return []*cascaderNode{n}
	}
	var out []*cascaderNode
	for _, ch := range n.Children {
		out = append(out, c.enabledLeaves(ch)...)
	}
	return out
}

// syncMulti 按 multiValues(叶子路径集合)重建勾选表与聚合状态: 非法路径丢弃并回写规范化值。
func (c *Cascader) syncMulti() {
	checked := make(map[*cascaderNode]bool)
	for _, p := range c.multiValues {
		path := cascaderResolve(c.nodes, p)
		if len(path) == 0 || !cascaderPathEnabled(path) {
			continue
		}
		last := path[len(path)-1]
		if c.nodeIsLeaf(last) {
			checked[last] = true
			continue
		}
		for _, leaf := range c.enabledLeaves(last) {
			checked[leaf] = true
		}
	}
	c.checked = checked
	vals, _ := c.multiCheckedPaths()
	c.multiValues = vals
	c.rebuildCheckStates()
	c.applyFirstCheckedValue()
	c.invalidateChipHits()
}

// applyFirstCheckedValue 把第一条已选叶子路径同步到单选字段 value / valueNodes:
// Value / SelectedPath 与打开时沿已选路径恢复列继续可用。
func (c *Cascader) applyFirstCheckedValue() {
	if len(c.multiValues) > 0 {
		c.value = append([]string(nil), c.multiValues[0]...)
		c.valueNodes = cascaderResolve(c.nodes, c.value)
		return
	}
	c.value, c.valueNodes = nil, nil
}

// multiCheckedPaths 按树序收集已勾选叶子的值路径与节点路径。
func (c *Cascader) multiCheckedPaths() ([][]string, [][]*cascaderNode) {
	var vals [][]string
	var paths [][]*cascaderNode
	var walk func(list []*cascaderNode, path []*cascaderNode)
	walk = func(list []*cascaderNode, path []*cascaderNode) {
		for _, n := range list {
			if n == nil || n.Disabled {
				continue
			}
			p := append(path, n)
			if c.nodeIsLeaf(n) {
				if c.checked[n] {
					vals = append(vals, cascaderPathValues(p))
					paths = append(paths, append([]*cascaderNode(nil), p...))
				}
				continue
			}
			walk(n.Children, p)
		}
	}
	walk(c.nodes, nil)
	return vals, paths
}

// rebuildCheckStates 按勾选表算每个节点的聚合状态(全选 / 半选 / 未选 / 禁用)供绘制查表。
func (c *Cascader) rebuildCheckStates() {
	c.checkState = make(map[*cascaderNode]uint8)
	var walk func(n *cascaderNode) (total, hit int)
	walk = func(n *cascaderNode) (int, int) {
		if n == nil {
			return 0, 0
		}
		if n.Disabled {
			c.checkState[n] = cascaderCheckDisabled
			return 0, 0
		}
		if c.nodeIsLeaf(n) {
			if c.checked[n] {
				c.checkState[n] = cascaderCheckChecked
				return 1, 1
			}
			c.checkState[n] = cascaderCheckUnchecked
			return 1, 0
		}
		if len(n.Children) == 0 {
			// 动态加载的未加载节点: 还不知道有没有可选后代, 复选框保持未选、不禁用。
			c.checkState[n] = cascaderCheckUnchecked
			return 0, 0
		}
		total, hit := 0, 0
		unknown := false
		for _, ch := range n.Children {
			t, h := walk(ch)
			if t == 0 && ch != nil && !ch.Disabled && c.loadData != nil && !c.nodeIsLeaf(ch) {
				unknown = true
			}
			total += t
			hit += h
		}
		if total == 0 {
			if unknown {
				c.checkState[n] = cascaderCheckUnchecked
			} else {
				c.checkState[n] = cascaderCheckDisabled
			}
			return 0, 0
		}
		if unknown {
			// 还有未加载的分支: 即使已知叶子全选也不能算"全选"(分支内可能还有未选叶子)。
			if hit == 0 {
				c.checkState[n] = cascaderCheckUnchecked
			} else {
				c.checkState[n] = cascaderCheckPartial
			}
			return total, hit
		}
		switch {
		case hit == 0:
			c.checkState[n] = cascaderCheckUnchecked
		case hit == total:
			c.checkState[n] = cascaderCheckChecked
		default:
			c.checkState[n] = cascaderCheckPartial
		}
		return total, hit
	}
	for _, n := range c.nodes {
		walk(n)
	}
}

// toggleNode 勾选 / 取消一条路径末节点: 叶子只切自己, 父级级联其下全部可选叶子
// (已全选则全取消, 否则全勾选); 勾选后不关闭弹层。未加载的动态节点先触发加载,
// 加载完成后自动完成本次勾选。
func (c *Cascader) toggleNode(path []*cascaderNode) {
	if c == nil || c.readOnly || !c.multiple || len(path) == 0 || !cascaderPathEnabled(path) {
		return
	}
	last := path[len(path)-1]
	if c.loadData != nil && !c.nodeIsLeaf(last) && len(last.Children) == 0 {
		c.requestLoad(last, path, false, true)
		return
	}
	leaves := c.enabledLeaves(last)
	if len(leaves) == 0 {
		return
	}
	all := true
	for _, l := range leaves {
		if !c.checked[l] {
			all = false
			break
		}
	}
	for _, l := range leaves {
		if all {
			delete(c.checked, l)
		} else {
			c.checked[l] = true
		}
	}
	c.afterMultiChange()
}

// uncheckPath 取消一条路径末节点下的全部勾选(chip 的 × / Backspace 移除 chip)。
func (c *Cascader) uncheckPath(path []*cascaderNode) {
	if c == nil || c.readOnly || !c.multiple || len(path) == 0 || !cascaderPathEnabled(path) {
		return
	}
	leaves := c.enabledLeaves(path[len(path)-1])
	if len(leaves) == 0 {
		return
	}
	for _, l := range leaves {
		delete(c.checked, l)
	}
	c.afterMultiChange()
}

// afterMultiChange 勾选变化后: 规范化值、重建状态表、刷新弹层与触发区并通知 OnValuesChange。
func (c *Cascader) afterMultiChange() {
	if c == nil {
		return
	}
	vals, paths := c.multiCheckedPaths()
	c.multiValues = vals
	c.rebuildCheckStates()
	c.applyFirstCheckedValue()
	c.invalidateChipHits()
	if c.built {
		c.redrawColumns()
		c.redrawSearchRows()
	}
	c.refresh()
	c.emitMultiChange(paths)
}

func (c *Cascader) redrawSearchRows() {
	for _, r := range c.searchRows {
		if r != nil && r.ele != nil {
			r.ele.Redraw(false)
		}
	}
}

// chipEntries 按回填策略列出触发区全部 chip(未截断): SHOW_PARENT 下完全选中的父级收敛为
// 一个父级路径 chip, 其余 / SHOW_CHILD 按叶子路径逐个给出; 均为树序。
func (c *Cascader) chipEntries() []cascaderChip {
	if c == nil || !c.multiple || len(c.checked) == 0 {
		return nil
	}
	var out []cascaderChip
	var walk func(list []*cascaderNode, path []*cascaderNode)
	walk = func(list []*cascaderNode, path []*cascaderNode) {
		for _, n := range list {
			if n == nil || n.Disabled {
				continue
			}
			p := append(path, n)
			if c.nodeIsLeaf(n) {
				if c.checked[n] {
					out = append(out, cascaderChip{label: c.pathLabel(p), path: append([]*cascaderNode(nil), p...)})
				}
				continue
			}
			if c.checkedStrategy == CascaderShowParent && c.checkState[n] == cascaderCheckChecked {
				out = append(out, cascaderChip{label: c.pathLabel(p), path: append([]*cascaderNode(nil), p...)})
				continue
			}
			walk(n.Children, p)
		}
	}
	walk(c.nodes, nil)
	return out
}

// pathLabel 按 displayText / separator 格式化一条路径的显示文字。
func (c *Cascader) pathLabel(path []*cascaderNode) string {
	if len(path) == 0 {
		return ""
	}
	if c.displayText != nil {
		return c.displayText(path)
	}
	parts := make([]string, 0, len(path))
	for _, n := range path {
		parts = append(parts, cascaderLabel(n))
	}
	return strings.Join(parts, c.separator)
}

func (c *Cascader) emitMultiChange(paths [][]*cascaderNode) {
	for _, fn := range c.multiChanges {
		ps := make([][]*CascaderNode, len(paths))
		vs := make([][]string, len(paths))
		for i, p := range paths {
			ps[i] = append([]*CascaderNode(nil), p...)
			vs[i] = cascaderPathValues(p)
		}
		fn(ps, vs)
	}
}

// prepareCursor 把 chain / active / curDepth 复位到当前值(无值时落在第一列首个可用项)。
func (c *Cascader) prepareCursor() {
	c.chain = c.chain[:0]
	c.active = c.active[:0]
	c.hoverDepth, c.hoverIdx = -1, -1
	c.curDepth = 0
	if len(c.valueNodes) > 0 {
		list := c.nodes
		for d, n := range c.valueNodes {
			idx := cascaderIndex(list, n)
			if idx < 0 {
				c.value = nil
				c.valueNodes = nil
				c.active = c.active[:0]
				break
			}
			c.active = append(c.active, int32(idx))
			c.curDepth = int32(d)
			if d < len(c.valueNodes)-1 {
				c.chain = append(c.chain, n)
				list = n.Children
			}
		}
	}
	if len(c.active) == 0 {
		// 没值时打开不预高亮第一行(antd 同): 避免看起来像已经选中; 按 ↓ 才落到首个可用项。
		c.active = append(c.active, -1)
	}
}

// clearValue 清空选中(notify=false 时不触发 OnChange, 仅内部复位)。
func (c *Cascader) clearValue(notify bool) {
	if c == nil {
		return
	}
	if c.multiple {
		c.multiValues, c.checked = nil, make(map[*cascaderNode]bool)
		c.rebuildCheckStates()
		c.value, c.valueNodes = nil, nil
		c.prepareCursor()
		c.invalidateChipHits()
		c.Close()
		c.focusSelf()
		if c.built {
			c.redrawColumns()
			c.redrawSearchRows()
		}
		c.refresh()
		if notify {
			c.emitMultiChange(nil)
		}
		return
	}
	c.pending, c.pendingNodes = false, nil
	c.value, c.valueNodes = nil, nil
	c.prepareCursor()
	c.Close()
	c.focusSelf()
	c.refresh()
	if notify {
		c.emitChange(nil, nil)
	}
}

func (c *Cascader) emitChange(path []*CascaderNode, values []string) {
	for _, fn := range c.changes {
		fn(append([]*CascaderNode(nil), path...), append([]string(nil), values...))
	}
}

// ===== 开合 =====

// Open 打开弹层(按当前值恢复列路径)。
func (c *Cascader) Open() *Cascader {
	if c == nil || c.embedded || c.disabled || c.IsOpen() {
		return c
	}
	c.cancelPending()
	c.prepareCursor()
	if !c.built {
		c.build()
	} else {
		c.syncColumns()
	}
	if c.panel == nil {
		return c
	}
	c.resetSearchOnOpen()
	c.updatePopupSize()
	cw, ch := c.panel.cw, c.panel.ch
	x, y := popupPosition(c.Handle, cw, ch, c.side, c.align, c.sideOffset)
	c.lastTop = c.anchorAbove(y, ch)
	c.panel.ShowAt(c.Handle, x, y)
	c.redrawColumns()
	if c.edit != nil {
		c.edit.SetFocus()
	}
	c.notifyOpen(true)
	return c
}

// Close 关闭弹层(内嵌面板无浮层, 不处理)。
func (c *Cascader) Close() *Cascader {
	if c == nil {
		return nil
	}
	if !c.embedded && c.panel != nil {
		c.panel.Hide()
	}
	c.hoverDepth, c.hoverIdx = -1, -1
	return c
}

// IsOpen 返回弹层是否打开。
func (c *Cascader) IsOpen() bool { return c != nil && c.panel != nil && c.panel.IsOpen() }

// OnOpenChange 注册开合回调: 打开后 true, ESC / 失焦 / 点外部 / Close 关闭后 false。
func (c *Cascader) OnOpenChange(fn func(open bool)) *Cascader {
	if c == nil || fn == nil {
		return c
	}
	c.opens = append(c.opens, fn)
	return c
}

func (c *Cascader) notifyOpen(open bool) {
	for _, fn := range c.opens {
		fn(open)
	}
}

// destroyPopup 销毁弹层 / 内嵌内容与全部子元素(不触发开合通知)。
func (c *Cascader) destroyPopup() {
	c.stopAllSpins()
	if c.embedded {
		// 内嵌面板只销毁内容子元素, host 卡片本身保留。
		if c.columns != nil {
			c.columns.Destroy()
		}
		if c.results != nil {
			c.results.Destroy()
		}
		if c.searchRow != nil {
			c.searchRow.Destroy()
		}
	} else if c.panel != nil {
		c.panel.Destroy()
	}
	c.panel, c.columns, c.results, c.searchRow, c.edit = nil, nil, nil, nil, nil
	c.pending, c.pendingNodes = false, nil
	c.cols, c.searchRows, c.searchEmpty = nil, nil, nil
	c.built = false
	c.query, c.searchMode, c.searchCount, c.searchActive, c.searchWidth = "", false, 0, -1, 0
}

// handleKey 键盘分发: 先处理 changeOnSelect 临时值取消 / 搜索态, 再交给列导航。
func (c *Cascader) handleKey(wParam uintptr) bool {
	if wParam == xcc.VK_Esc && c.pending && !c.searchMode {
		c.cancelPending()
		c.Close()
		c.focusSelf()
		return true
	}
	if c.searchMode {
		return c.searchKey(wParam)
	}
	return c.columnsKey(wParam)
}

// ===== 弹层构建 =====

// build 构建弹层 / 内嵌面板内容: 搜索行(可选) + 横向列宿主 + 搜索结果列表。
func (c *Cascader) build() {
	c.destroyPopup()
	c.built = true
	if !c.embedded {
		cw, ch := c.popupSize()
		panel := newPopoverPanel(cw, ch, c.Handle)
		if panel == nil {
			c.built = false
			return
		}
		c.panel = panel
		panel.OnHide = func() {
			c.hoverDepth, c.hoverIdx = -1, -1
			c.notifyOpen(false)
			// 单击父级产生的临时值: 点外部 / 失焦关闭即确认(antd changeOnSelect 的"点外面提交")。
			if c.pending {
				c.confirmPending(false)
			}
		}
		panel.OnEsc = func() { c.focusSelf() }
		panel.OnKeyDown = func(wParam uintptr) bool { return c.handleKey(wParam) }
	}
	c.buildContent()
}

// buildContent 在弹层卡片 / 内嵌宿主里建列与搜索结果。
func (c *Cascader) buildContent() {
	host := c.contentHost()
	if host == 0 {
		return
	}
	cw, _ := c.contentSize()
	searchH := int32(0)
	if c.search {
		searchH = cascaderSearchH
	}
	bodyY := cascaderPad + searchH
	if searchH > 0 {
		bodyY += cascaderPad // 搜索行底线与列表之间留 4px 空隙
	}

	// 列宿主: 横向布局, 列与列之间夹 1px 分隔线。
	c.columns = widget.NewLayoutEle(cascaderPad, bodyY, cw-cascaderPad*2, cascaderMaxH, host)
	if c.columns != nil {
		c.columns.EnableHorizon(true)
		c.columns.EnableLayout(true)
		c.columns.EnableAutoWrap(false)
		c.columns.EnableBkTransparent(true)
		c.columns.EnableDrawBorder(false)
		c.columns.EnableFocus(false)
		c.columns.EnableDrawFocus(false)
		c.columns.EnableSwitchFocus(false)
		c.columns.SetAlignV(xcc.Layout_Align_Top)
		c.columns.SetSpace(0)
	}

	// 搜索结果列表: 与列宿主同位置, 互斥显示(只有开了搜索才建)。
	if c.search {
		c.results = NewScrollArea(cascaderPad, bodyY, cw-cascaderPad*2, cascaderMaxH, host)
		if c.results != nil {
			c.results.Show(false)
		}
		c.buildSearchResults()
		c.buildSearchRow(cw)
	}
	c.syncColumns()
	c.layoutPopup()
	c.updatePopupSize()
}

// buildSearchRow 建弹层顶部搜索行: 搜索图标 + 无边框 Edit + 底部分隔线。
func (c *Cascader) buildSearchRow(cw int32) {
	row := widget.NewLayoutEle(cascaderPad, cascaderPad, cw-cascaderPad*2, cascaderSearchH, c.contentHost())
	if row == nil {
		return
	}
	c.searchRow = row
	row.EnableHorizon(true)
	row.EnableLayout(true)
	row.EnableAutoWrap(false)
	row.EnableBkTransparent(true)
	row.EnableDrawBorder(false)
	row.EnableFocus(false)
	row.EnableDrawFocus(false)
	row.EnableSwitchFocus(false)
	row.SetAlignV(xcc.Layout_Align_Center)
	row.SetSpace(6)
	row.SetPadding(8, 0, 8, 0)
	row.AddEvent_Paint(func(hEle int, hDraw int, pbHandled *bool) int {
		p := xui.BeginPaint(hEle, hDraw)
		if p == nil {
			return 0
		}
		*pbHandled = true
		rc := p.Rc
		rc.Top = rc.Bottom - 1
		p.FillRound(&rc, xui.Current().Border, 0)
		return 0
	})

	icon := widget.NewElement(0, 0, 16, 16, row.Handle)
	if icon != nil {
		icon.EnableBkTransparent(true)
		icon.EnableDrawBorder(false)
		icon.EnableFocus(false)
		icon.EnableDrawFocus(false)
		icon.EnableSwitchFocus(false)
		icon.EnableMouseThrough(true)
		icon.LayoutItem_SetWidth(xcc.Layout_Size_Fixed, 16)
		icon.LayoutItem_SetHeight(xcc.Layout_Size_Fixed, 16)
		icon.AddEvent_Paint(func(hEle int, hDraw int, pbHandled *bool) int {
			p := xui.BeginPaint(hEle, hDraw)
			if p == nil {
				return 0
			}
			*pbHandled = true
			p.Icon(icons.IconSearch, &p.Rc, xui.Current().MutedForeground, 2)
			return 0
		})
	}

	c.edit = widget.NewEdit(0, 0, 0, cascaderSearchH, row.Handle)
	if c.edit == nil {
		return
	}
	c.edit.EnableBkTransparent(true)
	c.edit.EnableDrawBorder(false).EnableDrawFocus(false)
	c.edit.EnableAutoSelAll(false)
	c.edit.SetBorderSize(0, 0, 0, 0)
	c.edit.SetTextAlign(xcc.Edit_TextAlign_Flag_Left | xcc.Edit_TextAlign_Flag_Center_V)
	t := xui.Current()
	if f := xui.FontHandle(t.FontDefault); f != 0 {
		c.edit.SetFont(f)
	}
	c.edit.SetDefaultText("搜索...")
	c.applyEditTheme(t)
	c.edit.LayoutItem_SetWidth(xcc.Layout_Size_Weight, 1)
	c.edit.LayoutItem_SetHeight(xcc.Layout_Size_Fixed, cascaderSearchH)
	c.edit.AddEvent_Edit_Changed(func(hEle int, pbHandled *bool) int {
		if c.suppressEdit {
			return 0
		}
		c.query = c.edit.GetText()
		c.applySearch()
		return 0
	})
	c.edit.AddEvent_KeyDown(c.onSearchKeyDown)
	// 弹层小窗的 Edit 不在主题管理器的重绘清单里: 切主题时要自己换字色/占位色。
	xui.OnThemeChangeFor(c.edit.Handle, func(t *xui.Theme) {
		c.applyEditTheme(t)
		c.edit.Redraw(false)
	})
}

func (c *Cascader) applyEditTheme(t *xui.Theme) {
	if c == nil || c.edit == nil || t == nil {
		return
	}
	c.edit.SetDefaultTextColor(uint32(t.MutedForeground))
	c.edit.SetTextColor(uint32(t.Foreground))
	// 插入符色不会跟随主题: 暗色下不显式下发会沿用浅色底色的插入符, 在深底上看不见。
	c.edit.SetCaretColor(uint32(t.Primary))
}

// buildSearchResults 建搜索结果行池(上限 searchLimit)与空状态。
func (c *Cascader) buildSearchResults() {
	if c.results == nil || !c.search {
		return
	}
	stack := c.results.ContentStack(0)
	if stack == nil {
		return
	}
	c.searchEmpty = widget.NewElement(0, 0, 0, cascaderEmptyH, stack.Handle)
	if c.searchEmpty != nil {
		xui.ItemFill(c.searchEmpty)
		c.searchEmpty.LayoutItem_SetHeight(xcc.Layout_Size_Fixed, cascaderEmptyH)
		c.searchEmpty.EnableBkTransparent(true)
		c.searchEmpty.EnableDrawBorder(false)
		c.searchEmpty.EnableFocus(false)
		c.searchEmpty.EnableDrawFocus(false)
		c.searchEmpty.EnableSwitchFocus(false)
		c.searchEmpty.EnableMouseThrough(true)
		c.searchEmpty.AddEvent_Paint(func(hEle int, hDraw int, pbHandled *bool) int {
			p := xui.BeginPaint(hEle, hDraw)
			if p == nil {
				return 0
			}
			*pbHandled = true
			t := xui.Current()
			p.FillRound(&p.Rc, t.Popover, 0) // 擦底
			if f := xui.FontHandle(t.FontDefault); f != 0 {
				p.Draw.SetFont(f)
			}
			p.TextCenter(cascaderNoResultText, t.MutedForeground)
			return 0
		})
		c.searchEmpty.Show(false)
	}

	c.searchRows = c.searchRows[:0]
	for i := 0; i < c.searchLimit; i++ {
		i := i
		r := &cascaderSearchRow{idx: int32(i)}
		ele := widget.NewElement(0, 0, 0, selectItemH, stack.Handle)
		if ele == nil {
			continue
		}
		r.ele = ele
		xui.ItemFill(ele)
		ele.LayoutItem_SetHeight(xcc.Layout_Size_Fixed, selectItemH)
		ele.EnableBkTransparent(true)
		ele.EnableDrawBorder(false)
		ele.EnableFocus(false)
		ele.EnableDrawFocus(false)
		ele.EnableSwitchFocus(false)
		ele.AddEvent_Paint(func(hEle int, hDraw int, pbHandled *bool) int {
			c.paintSearchRow(r, hEle, hDraw, pbHandled)
			return 0
		})
		ele.AddEvent_MouseMove(func(hEle int, nFlags int, pPt *xc.POINT, pbHandled *bool) int {
			c.setSearchActive(int32(i))
			return 0
		})
		ele.AddEvent_MouseStay(func(hEle int, pbHandled *bool) int {
			c.setSearchActive(int32(i))
			return 0
		})
		ele.AddEvent_LButtonUp(func(hEle int, nFlags int, pPt *xc.POINT, pbHandled *bool) int {
			c.commitSearchRow(r)
			return 0
		})
		ele.Show(false)
		c.searchRows = append(c.searchRows, r)
	}
}

// newColumn 建一列(分隔线 + 滚动视口 + 行宿主)。行在 rebuildColumn 里按数据重建。
func (c *Cascader) newColumn(depth int) {
	if c.columns == nil {
		return
	}
	var sep *widget.Element
	if depth > 0 {
		sep = widget.NewElement(0, 0, 1, 10, c.columns.Handle)
		if sep != nil {
			sep.EnableBkTransparent(true)
			sep.EnableDrawBorder(false)
			sep.EnableFocus(false)
			sep.EnableDrawFocus(false)
			sep.EnableSwitchFocus(false)
			sep.EnableMouseThrough(true)
			sep.LayoutItem_SetWidth(xcc.Layout_Size_Fixed, 1)
			sep.LayoutItem_SetHeight(xcc.Layout_Size_Fixed, 10)
			// 分隔线左右各留 4px: 相邻列的高亮行不贴住分隔线, 与弹层外边距保持同宽。
			xc.XWidget_LayoutItem_SetMargin(sep.Handle, cascaderPad, 4, cascaderPad, 4)
			sep.AddEvent_Paint(func(hEle int, hDraw int, pbHandled *bool) int {
				p := xui.BeginPaint(hEle, hDraw)
				if p == nil {
					return 0
				}
				*pbHandled = true
				p.FillRound(&p.Rc, xui.Current().Border, 0)
				return 0
			})
		}
	}
	sa := NewScrollArea(0, 0, cascaderMinColW, cascaderMaxH, c.columns.Handle)
	if sa == nil {
		if sep != nil {
			sep.Destroy()
		}
		return
	}
	sa.LayoutItem_SetWidth(xcc.Layout_Size_Fixed, cascaderMinColW)
	sa.LayoutItem_SetHeight(xcc.Layout_Size_Fixed, cascaderMaxH)
	stack := sa.ContentStack(0)
	if stack == nil {
		sa.Destroy()
		if sep != nil {
			sep.Destroy()
		}
		return
	}
	c.cols = append(c.cols, &cascaderColumn{
		scroll: sa,
		stack:  stack,
		sep:    sep,
		width:  cascaderMinColW,
	})
}

// syncColumns 按 chain 计算可见列, 数据换了 parent 的列重建行。
func (c *Cascader) syncColumns() {
	if c == nil || c.columns == nil {
		return
	}
	widths := c.visibleColumnWidths()
	n := len(widths)
	for len(c.cols) < n {
		c.newColumn(len(c.cols))
	}
	for d := 0; d < len(c.cols); d++ {
		col := c.cols[d]
		visible := d < n
		col.scroll.Show(visible)
		if col.sep != nil {
			col.sep.Show(visible)
		}
		if !visible {
			continue
		}
		var parent *cascaderNode
		var nodes []*CascaderNode
		if d == 0 {
			nodes = c.nodes
		} else {
			parent = c.chain[d-1]
			nodes = parent.Children
		}
		col.width = widths[d]
		if !col.built || col.parent != parent {
			c.rebuildColumn(d, parent, nodes)
		}
	}
	for len(c.active) < n {
		c.active = append(c.active, -1)
	}
	if len(c.active) > n {
		c.active = c.active[:n]
	}
	if c.curDepth >= int32(n) {
		c.curDepth = int32(n) - 1
	}
	c.layoutPopup()
}

// rebuildColumn 换掉一列的行(列容器/滚动视口保留, 避免整列重建导致弹层闪)。
func (c *Cascader) rebuildColumn(depth int, parent *cascaderNode, nodes []*CascaderNode) {
	if depth < 0 || depth >= len(c.cols) {
		return
	}
	col := c.cols[depth]
	for _, r := range col.rows {
		if r.ele != nil {
			xui.Spin(r.ele.Handle, false)
			r.ele.Destroy()
		}
	}
	col.rows = col.rows[:0]
	if col.empty != nil {
		col.empty.Destroy()
		col.empty = nil
	}
	col.parent, col.nodes, col.built = parent, nodes, true

	if len(nodes) == 0 {
		empty := widget.NewElement(0, 0, 0, cascaderEmptyH, col.stack.Handle)
		if empty != nil {
			xui.ItemFill(empty)
			empty.LayoutItem_SetHeight(xcc.Layout_Size_Fixed, cascaderEmptyH)
			empty.EnableBkTransparent(true)
			empty.EnableDrawBorder(false)
			empty.EnableFocus(false)
			empty.EnableDrawFocus(false)
			empty.EnableSwitchFocus(false)
			empty.EnableMouseThrough(true)
			empty.AddEvent_Paint(func(hEle int, hDraw int, pbHandled *bool) int {
				p := xui.BeginPaint(hEle, hDraw)
				if p == nil {
					return 0
				}
				*pbHandled = true
				t := xui.Current()
				p.FillRound(&p.Rc, t.Popover, 0)
				if f := xui.FontHandle(t.FontDefault); f != 0 {
					p.Draw.SetFont(f)
				}
				p.TextCenter(cascaderEmptyText, t.MutedForeground)
				return 0
			})
			col.empty = empty
		}
	}
	for i, n := range nodes {
		i, n := i, n
		r := &cascaderRow{node: n, depth: int32(depth), idx: int32(i)}
		ele := widget.NewElement(0, 0, 0, selectItemH, col.stack.Handle)
		if ele == nil {
			continue
		}
		r.ele = ele
		xui.ItemFill(ele)
		ele.LayoutItem_SetHeight(xcc.Layout_Size_Fixed, selectItemH)
		ele.EnableBkTransparent(true)
		ele.EnableDrawBorder(false)
		ele.EnableFocus(false)
		ele.EnableDrawFocus(false)
		ele.EnableSwitchFocus(false)
		ele.AddEvent_Paint(func(hEle int, hDraw int, pbHandled *bool) int {
			c.paintRow(r, hEle, hDraw, pbHandled)
			return 0
		})
		ele.AddEvent_MouseMove(func(hEle int, nFlags int, pPt *xc.POINT, pbHandled *bool) int {
			c.hoverRow(r.depth, r.idx)
			return 0
		})
		ele.AddEvent_MouseStay(func(hEle int, pbHandled *bool) int {
			c.hoverRow(r.depth, r.idx)
			return 0
		})
		ele.AddEvent_LButtonUp(func(hEle int, nFlags int, pPt *xc.POINT, pbHandled *bool) int {
			var x int32
			if pPt != nil {
				x = pPt.X
			}
			c.clickRow(r.depth, r.idx, x)
			return 0
		})
		col.rows = append(col.rows, r)
	}
	col.stack.AdjustLayout()
}

// visibleColumnWidths 按当前 chain 算各可见列的宽度(与 newColumn/col.width 同一公式)。
func (c *Cascader) visibleColumnWidths() []int32 {
	widths := []int32{cascaderColumnWidth(c.nodes)}
	for _, p := range c.chain {
		if p == nil {
			widths = append(widths, cascaderMinColW)
			continue
		}
		widths = append(widths, cascaderColumnWidth(p.Children))
	}
	return widths
}

// popupSize 弹层卡片尺寸: 列宽累加 + 分隔线(含两侧空隙) + 四周 p-1; 搜索时用搜索宽度。
func (c *Cascader) popupSize() (int32, int32) {
	searchH := int32(0)
	if c.search {
		searchH = cascaderSearchH
	}
	bodyGap := int32(0)
	if searchH > 0 {
		bodyGap = cascaderPad
	}
	if c.searchMode {
		w := c.searchWidth
		if w <= 0 {
			w = 320
		}
		return w, cascaderPad*2 + searchH + bodyGap + c.searchBodyHeight()
	}
	widths := c.visibleColumnWidths()
	w := cascaderPad * 2
	for i, cw := range widths {
		w += cw
		if i > 0 {
			w += 1 + cascaderPad*2 // 1px 分隔线 + 两侧各 4px 空隙
		}
	}
	return w, cascaderPad*2 + searchH + bodyGap + c.visibleBodyHeight()
}

func (c *Cascader) visibleBodyHeight() int32 {
	maxRows := len(c.nodes)
	for _, p := range c.chain {
		if p != nil && len(p.Children) > maxRows {
			maxRows = len(p.Children)
		}
	}
	h := int32(maxRows) * selectItemH
	if h < cascaderEmptyH {
		h = cascaderEmptyH
	}
	if h > cascaderMaxH {
		h = cascaderMaxH
	}
	return h
}

func (c *Cascader) searchBodyHeight() int32 {
	h := c.searchCount * selectItemH
	if h < cascaderEmptyH {
		h = cascaderEmptyH
	}
	if h > cascaderMaxH {
		h = cascaderMaxH
	}
	return h
}

// layoutPopup 按弹层 / 内嵌宿主当前尺寸摆放搜索行 / 列宿主 / 结果列表。
func (c *Cascader) layoutPopup() {
	if c.embedded {
		if c.host == nil {
			return
		}
	} else if c.panel == nil {
		return
	}
	cw, ch := c.contentSize()
	searchH := int32(0)
	if c.search {
		searchH = cascaderSearchH
	}
	bodyY := cascaderPad + searchH
	if searchH > 0 {
		bodyY += cascaderPad // 搜索行底线与列表之间留 4px 空隙
	}
	bodyH := ch - bodyY - cascaderPad
	if bodyH < 1 {
		bodyH = 1
	}
	innerW := cw - cascaderPad*2
	if innerW < 1 {
		innerW = 1
	}
	if c.searchRow != nil {
		c.searchRow.SetRect(&xc.RECT{
			Left: cascaderPad, Top: cascaderPad,
			Right: cascaderPad + innerW, Bottom: cascaderPad + cascaderSearchH,
		}, false, xcc.AdjustLayout_No)
	}
	if c.columns != nil {
		c.columns.SetRect(&xc.RECT{
			Left: cascaderPad, Top: bodyY,
			Right: cascaderPad + innerW, Bottom: bodyY + bodyH,
		}, false, xcc.AdjustLayout_No)
	}
	if c.results != nil {
		c.results.SetRect(&xc.RECT{
			Left: cascaderPad, Top: bodyY,
			Right: cascaderPad + innerW, Bottom: bodyY + bodyH,
		}, false, xcc.AdjustLayout_No)
	}
	for _, col := range c.cols {
		if col.scroll == nil {
			continue
		}
		col.scroll.LayoutItem_SetWidth(xcc.Layout_Size_Fixed, col.width)
		col.scroll.LayoutItem_SetHeight(xcc.Layout_Size_Fixed, bodyH)
		col.scroll.SetHeight(bodyH)
		if col.sep != nil {
			col.sep.LayoutItem_SetHeight(xcc.Layout_Size_Fixed, bodyH-8)
			if bodyH-8 < 1 {
				col.sep.LayoutItem_SetHeight(xcc.Layout_Size_Fixed, 1)
			}
		}
	}
	if c.columns != nil {
		c.columns.AdjustLayout()
	}
	if c.results != nil {
		c.results.AdjustLayout()
	}
	if c.searchRow != nil {
		c.searchRow.AdjustLayout()
	}
}

// updatePopupSize 按当前可见列/搜索结果重算弹层尺寸; 已打开时保持原弹出方向重定位。
// 内嵌面板则更新卡片宿主尺寸并通知祖先流式容器重排。
func (c *Cascader) updatePopupSize() {
	if c == nil {
		return
	}
	if c.embedded {
		c.updateEmbeddedSize()
		return
	}
	if c.panel == nil {
		return
	}
	cw, ch := c.popupSize()
	if cw == c.panel.cw && ch == c.panel.ch {
		c.layoutPopup()
		return
	}
	c.panel.resize(cw, ch)
	c.layoutPopup()
	if !c.panel.IsOpen() {
		return
	}
	side := PopoverSideBottom
	if c.lastTop {
		side = PopoverSideTop
	}
	x, y := popupPosition(c.Handle, cw, ch, side, c.align, c.sideOffset)
	c.lastTop = c.anchorAbove(y, ch)
	c.panel.Relocate(c.Handle, x, y)
}

// updateEmbeddedSize 把内容尺寸同步到内嵌面板宿主: 构造时传 0 的轴按内容自适应,
// 传正数的轴保持调用方给定尺寸。
func (c *Cascader) updateEmbeddedSize() {
	if c == nil || !c.embedded || c.host == nil || !xc.XC_IsHXCGUI(c.host.Handle, xcc.XC_ELE) {
		return
	}
	nw, nh := c.popupSize()
	if nw < 1 {
		nw = 1
	}
	if nh < 1 {
		nh = 1
	}
	cw, ch := c.hostW, c.hostH
	if c.hostAutoW {
		cw = nw
	} else if w := c.host.GetWidth(); w > 0 {
		cw = w
	} else if c.hostFixedW > 0 {
		cw = c.hostFixedW
	}
	if c.hostAutoH {
		ch = nh
	} else if h := c.host.GetHeight(); h > 0 {
		ch = h
	} else if c.hostFixedH > 0 {
		ch = c.hostFixedH
	}
	changed := cw != c.hostW || ch != c.hostH
	if changed {
		// 缩小后新矩形之外的旧像素不会被元素自身重绘覆盖(弹层边框 / 列分隔线会留残影),
		// 先记录旧矩形, 重排后整窗重绘一次。
		var oldRc xc.RECT
		xc.XEle_GetWndClientRect(c.host.Handle, &oldRc)
		c.hostW, c.hostH = cw, ch
		if c.hostAutoW {
			c.host.LayoutItem_SetWidth(xcc.Layout_Size_Fixed, cw)
			c.host.SetWidth(cw)
		}
		if c.hostAutoH {
			c.host.LayoutItem_SetHeight(xcc.Layout_Size_Fixed, ch)
			c.host.SetHeight(ch)
		}
		c.layoutPopup()
		c.adjustAncestors()
		var newRc xc.RECT
		xc.XEle_GetWndClientRect(c.host.Handle, &newRc)
		if oldRc.Left != newRc.Left || oldRc.Top != newRc.Top ||
			oldRc.Right != newRc.Right || oldRc.Bottom != newRc.Bottom {
			if hwnd := xc.XWidget_GetHWND(c.host.Handle); hwnd != 0 {
				if hw := xc.XC_hWindowFromHWnd(hwnd); hw != 0 {
					xc.XWnd_Redraw(hw, true)
				}
			}
		}
		return
	}
	if c.hostAutoW {
		c.host.LayoutItem_SetWidth(xcc.Layout_Size_Fixed, cw)
		c.host.SetWidth(cw)
	}
	if c.hostAutoH {
		c.host.LayoutItem_SetHeight(xcc.Layout_Size_Fixed, ch)
		c.host.SetHeight(ch)
	}
	c.layoutPopup()
}

// adjustAncestors 从内嵌面板宿主开始逐级通知祖先容器重排(高度 / 宽度变化后,
// Auto 高的卡片与 ScrollArea 的滚动范围才会跟着更新)。
func (c *Cascader) adjustAncestors() {
	if c == nil || c.host == nil {
		return
	}
	h := c.host.Handle
	xc.XEle_AdjustLayout(h)
	for p := xc.XWidget_GetParentEle(h); p != 0; p = xc.XWidget_GetParentEle(p) {
		if xc.XC_IsHXCGUI(p, xcc.XC_LAYOUT_FRAME) {
			xc.XEle_AdjustLayout(p)
			break
		}
		if pp := xc.XWidget_GetParentEle(p); pp != 0 && xc.XC_IsHXCGUI(pp, xcc.XC_LAYOUT_FRAME) {
			xc.XEle_AdjustLayout(pp)
			break
		}
		if xc.XC_IsHXCGUI(p, xcc.XC_ELE) {
			xc.XEle_AdjustLayout(p)
			continue
		}
		if xc.XC_IsHXCGUI(p, xcc.XC_WINDOW) {
			xc.XWnd_AdjustLayout(p)
		}
		break
	}
}

// anchorAbove 记录弹层是否翻到了触发区上方(尺寸变化时保持同侧)。
func (c *Cascader) anchorAbove(y, h int32) bool {
	var rc, wr xc.RECT
	xc.XEle_GetWndClientRect(c.Handle, &rc)
	hWnd := xc.XWidget_GetHWINDOW(c.Handle)
	if hWnd <= 0 {
		return false
	}
	xc.XWnd_GetRect(hWnd, &wr)
	return y+h <= wr.Top+rc.Top+2
}

// ===== 列与光标 =====

func (c *Cascader) colNodes(depth int32) []*CascaderNode {
	if depth == 0 {
		return c.nodes
	}
	if depth < 0 || int(depth) > len(c.chain) {
		return nil
	}
	p := c.chain[depth-1]
	if p == nil {
		return nil
	}
	return p.Children
}

func (c *Cascader) nodeAt(depth, idx int32) *cascaderNode {
	nodes := c.colNodes(depth)
	if idx < 0 || int(idx) >= len(nodes) {
		return nil
	}
	return nodes[idx]
}

func (c *Cascader) activeAt(depth int32) int32 {
	if depth < 0 || int(depth) >= len(c.active) {
		return -1
	}
	return c.active[depth]
}

func (c *Cascader) activeNode() *cascaderNode {
	if c == nil || c.curDepth < 0 {
		return nil
	}
	return c.nodeAt(c.curDepth, c.activeAt(c.curDepth))
}

func (c *Cascader) firstEnabledAt(depth int32, dir int32) int32 {
	nodes := c.colNodes(depth)
	if dir >= 0 {
		for i, n := range nodes {
			if n != nil && !n.Disabled {
				return int32(i)
			}
		}
		return -1
	}
	for i := len(nodes) - 1; i >= 0; i-- {
		if nodes[i] != nil && !nodes[i].Disabled {
			return int32(i)
		}
	}
	return -1
}

// setCursor 把光标放到 (depth, idx): 截断 chain 到该层, 该节点有子节点就展开它的子列。
func (c *Cascader) setCursor(depth, idx int32) {
	n := c.nodeAt(depth, idx)
	if n == nil || n.Disabled {
		return
	}
	if depth < 0 || int(depth) > len(c.chain) {
		return
	}
	c.chain = c.chain[:depth]
	for len(c.active) <= int(depth) {
		c.active = append(c.active, -1)
	}
	c.active = c.active[:depth+1]
	c.active[depth] = idx
	if len(n.Children) > 0 {
		c.chain = append(c.chain, n)
	}
	c.curDepth = depth
	c.syncColumns()
	c.redrawColumns()
	c.revealRow(depth, idx)
	c.updatePopupSize()
}

// hoverRow 鼠标悬停高亮; hover 模式下同时切换预览列。
// 禁用项不参与悬停高亮(antd 同); 换列时必须整列重绘 —— 否则该列原来"已选 / 路径"
// 那一行的底色不会跟着消失, 看起来像选中项和悬停项同时高亮。
func (c *Cascader) hoverRow(depth, idx int32) {
	if c == nil {
		return
	}
	n := c.nodeAt(depth, idx)
	if n == nil || n.Disabled {
		return
	}
	if c.hoverDepth == depth && c.hoverIdx == idx {
		return
	}
	oldD, oldI := c.hoverDepth, c.hoverIdx
	c.hoverDepth, c.hoverIdx = depth, idx
	if oldD == depth {
		c.redrawRow(oldD, oldI)
		c.redrawRow(depth, idx)
	} else {
		c.redrawColumn(oldD)
		c.redrawColumn(depth)
	}
	if c.expandOnHover {
		if c.loadData != nil && !c.nodeIsLeaf(n) && len(n.Children) == 0 {
			c.requestLoad(n, c.pathTo(depth, n), true, false)
		} else {
			c.setCursor(depth, idx)
		}
	}
}

// clickRow 点一行: 叶子提交; changeOnSelect 的父项单击先落临时值(淡色)+展开,
// 双击同一父项(500ms 内)才确认; 非 changeOnSelect 的父项只展开。
// 多选: 落在复选框热区(行左侧 cascaderLabelLeft)任意节点切换勾选并级联;
// 点叶子行其它位置同样切换勾选; 点父项文字只展开子列; 勾选后弹层不关闭。
func (c *Cascader) clickRow(depth, idx int32, x int32) {
	n := c.nodeAt(depth, idx)
	if n == nil || n.Disabled {
		return
	}
	if c.embedded {
		c.focusSelf()
	}
	needLoad := c.loadData != nil && !c.nodeIsLeaf(n) && len(n.Children) == 0
	if c.multiple {
		if c.readOnly {
			if needLoad {
				c.requestLoad(n, c.pathTo(depth, n), true, false)
				return
			}
			if len(n.Children) > 0 {
				c.setCursor(depth, idx)
			}
			return
		}
		if needLoad {
			// 复选框热区: 加载完成后切换级联勾选; 文字区: 加载完成后展开子列。
			if x < cascaderLabelLeft {
				c.requestLoad(n, c.pathTo(depth, n), false, true)
			} else {
				c.requestLoad(n, c.pathTo(depth, n), true, false)
			}
			return
		}
		if x < cascaderLabelLeft || c.nodeIsLeaf(n) {
			c.toggleNode(c.pathTo(depth, n))
			return
		}
		c.setCursor(depth, idx)
		return
	}
	if c.readOnly {
		c.Close()
		c.focusSelf()
		return
	}
	if needLoad {
		c.requestLoad(n, c.pathTo(depth, n), true, false)
		return
	}
	if c.nodeIsLeaf(n) {
		c.commit(c.pathTo(depth, n))
		return
	}
	if len(n.Children) == 0 {
		// 正在加载中: 不展开也不落 changeOnSelect 临时值。
		return
	}
	if !c.changeOnSelect {
		c.setCursor(depth, idx)
		return
	}
	now := time.Now()
	dbl := c.pending && c.lastClickD == depth && c.lastClickI == idx &&
		now.Sub(c.lastClickAt) <= 500*time.Millisecond
	c.lastClickAt, c.lastClickD, c.lastClickI = now, depth, idx
	if dbl {
		c.confirmPending(true)
		return
	}
	c.setPending(c.pathTo(depth, n))
	c.setCursor(depth, idx)
}

// pathTo 取"根 → 当前父链 → node"的路径。
func (c *Cascader) pathTo(depth int32, n *cascaderNode) []*cascaderNode {
	p := make([]*cascaderNode, 0, int(depth)+1)
	if depth > 0 {
		if int(depth) > len(c.chain) {
			depth = int32(len(c.chain))
		}
		p = append(p, c.chain[:depth]...)
	}
	return append(p, n)
}

// setPending 记录 changeOnSelect 的临时值: 触发区立刻显示(淡色), 但不算选中。
func (c *Cascader) setPending(path []*cascaderNode) {
	c.pending = true
	c.pendingNodes = append([]*cascaderNode(nil), path...)
	c.refresh()
}

// confirmPending 把临时值转成正式值; close=true 时同时收起弹层并聚焦触发区。
func (c *Cascader) confirmPending(close bool) {
	if c == nil || !c.pending {
		return
	}
	path := append([]*cascaderNode(nil), c.pendingNodes...)
	c.pending, c.pendingNodes = false, nil
	c.valueNodes = path
	c.value = cascaderPathValues(path)
	c.syncActiveToPath(path)
	if c.built {
		c.syncColumns()
		c.redrawColumns()
		c.updatePopupSize()
	}
	if close {
		c.Close()
		c.focusSelf()
	}
	c.refresh()
	c.emitChange(c.valueNodes, c.value)
}

// cancelPending 丢弃临时值, 触发区回到已确认值。
func (c *Cascader) cancelPending() {
	if c == nil || !c.pending {
		return
	}
	c.pending, c.pendingNodes = false, nil
	c.refresh()
}

// syncActiveToPath 把 active / chain / curDepth 对齐到一条完整路径: 提交后让当前操作路径
// (含末节点)继续强高亮; 内嵌面板不关闭弹层, 不像浮层那样可以靠重新打开时 prepareCursor 恢复。
func (c *Cascader) syncActiveToPath(path []*cascaderNode) {
	if c == nil || len(path) == 0 {
		return
	}
	n := len(path)
	if cap(c.active) < n {
		c.active = make([]int32, n)
	} else {
		c.active = c.active[:n]
	}
	list := c.nodes
	chain := c.chain[:0]
	for d, node := range path {
		idx := cascaderIndex(list, node)
		if idx < 0 {
			c.active[d] = -1
			continue
		}
		c.active[d] = int32(idx)
		if d < n-1 {
			chain = append(chain, node)
			list = node.Children
		}
	}
	c.chain = chain
	c.curDepth = int32(n - 1)
}

func (c *Cascader) commit(path []*cascaderNode) {
	if len(path) == 0 || !cascaderPathEnabled(path) {
		return
	}
	c.pending, c.pendingNodes = false, nil
	c.valueNodes = append([]*cascaderNode(nil), path...)
	c.value = cascaderPathValues(path)
	c.syncActiveToPath(path)
	c.Close()
	c.focusSelf()
	if c.built {
		c.syncColumns()
		c.redrawColumns()
		c.updatePopupSize()
	}
	c.refresh()
	c.emitChange(c.valueNodes, c.value)
}

// ===== 键盘 =====

func (c *Cascader) columnsKey(vk uintptr) bool {
	switch vk {
	case xcc.VK_Up, xcc.VK_Down, xcc.VK_Left, xcc.VK_Right,
		xcc.VK_Home, xcc.VK_End, xcc.VK_Enter, xcc.VK_Space:
	case xcc.VK_Backspace:
		if !c.multiple {
			return false
		}
	default:
		return false
	}
	// 键盘接管: 先清掉"留在最后悬停行"的鼠标高亮, 否则它会压住键盘光标。
	c.hoverDepth, c.hoverIdx = -1, -1
	c.redrawColumns()
	switch vk {
	case xcc.VK_Up:
		c.moveColumn(-1)
	case xcc.VK_Down:
		c.moveColumn(1)
	case xcc.VK_Left:
		c.navLeft()
	case xcc.VK_Right:
		c.navRight()
	case xcc.VK_Home:
		c.jumpColumn(1)
	case xcc.VK_End:
		c.jumpColumn(-1)
	case xcc.VK_Enter:
		c.activate()
	case xcc.VK_Space:
		if c.multiple {
			c.toggleActiveCheck()
		} else {
			c.activate()
		}
	case xcc.VK_Backspace:
		c.removeLastChip()
	}
	return true
}

// toggleActiveCheck 多选键盘空格: 切换当前高亮行的勾选(父级级联全部可选后代), 弹层不关。
func (c *Cascader) toggleActiveCheck() {
	n := c.activeNode()
	if n == nil || n.Disabled || c.readOnly {
		return
	}
	if c.loadData != nil && !c.nodeIsLeaf(n) && len(n.Children) == 0 {
		c.requestLoad(n, c.pathTo(c.curDepth, n), false, true)
		return
	}
	c.toggleNode(c.pathTo(c.curDepth, n))
}

// removeLastChip 多选且搜索框为空时按 Backspace: 移除末枚 chip 对应的勾选(弹层不关)。
func (c *Cascader) removeLastChip() {
	if c == nil || !c.multiple || c.readOnly {
		return
	}
	entries := c.chipEntries()
	if len(entries) == 0 {
		return
	}
	c.uncheckPath(entries[len(entries)-1].path)
}

func (c *Cascader) moveColumn(dir int32) {
	if c == nil || c.curDepth < 0 {
		return
	}
	nodes := c.colNodes(c.curDepth)
	n := int32(len(nodes))
	if n == 0 {
		return
	}
	i := c.activeAt(c.curDepth)
	if i < 0 {
		if dir > 0 {
			i = -1
		} else {
			i = n
		}
	}
	for {
		i += dir
		if i < 0 || i >= n {
			return
		}
		if nodes[i] != nil && !nodes[i].Disabled {
			c.setCursor(c.curDepth, i)
			return
		}
	}
}

func (c *Cascader) jumpColumn(dir int32) {
	if c == nil || c.curDepth < 0 {
		return
	}
	if i := c.firstEnabledAt(c.curDepth, dir); i >= 0 {
		c.setCursor(c.curDepth, i)
	}
}

// navLeft 回到上一层: 隐藏最深一列, 高亮留在父项。
func (c *Cascader) navLeft() {
	if c == nil || c.curDepth <= 0 {
		return
	}
	c.curDepth--
	c.chain = c.chain[:c.curDepth]
	if len(c.active) > int(c.curDepth)+1 {
		c.active = c.active[:c.curDepth+1]
	}
	if c.activeAt(c.curDepth) < 0 {
		if int(c.curDepth) < len(c.active) {
			c.active[c.curDepth] = c.firstEnabledAt(c.curDepth, 1)
		}
	}
	c.syncColumns()
	c.redrawColumns()
	if i := c.activeAt(c.curDepth); i >= 0 {
		c.revealRow(c.curDepth, i)
	}
	c.updatePopupSize()
}

// navRight 进入子列; 子列还没展开时先把当前父项展开。
func (c *Cascader) navRight() {
	if c == nil || c.curDepth < 0 {
		return
	}
	if int(c.curDepth) >= len(c.chain) {
		n := c.activeNode()
		if n == nil {
			return
		}
		if c.loadData != nil && !c.nodeIsLeaf(n) && len(n.Children) == 0 {
			c.requestLoad(n, c.pathTo(c.curDepth, n), true, false)
			return
		}
		if len(n.Children) == 0 {
			return
		}
		c.setCursor(c.curDepth, c.activeAt(c.curDepth))
	}
	if int(c.curDepth) >= len(c.chain) {
		return
	}
	c.curDepth++
	for len(c.active) <= int(c.curDepth) {
		c.active = append(c.active, -1)
	}
	if c.activeAt(c.curDepth) < 0 {
		c.active[c.curDepth] = c.firstEnabledAt(c.curDepth, 1)
	}
	c.redrawColumns()
	if i := c.activeAt(c.curDepth); i >= 0 {
		c.revealRow(c.curDepth, i)
	}
}

// activate Enter: 叶子提交; changeOnSelect 下 Enter 视为明确确认, 直接提交
// (鼠标单击父项只落临时值, 键盘没有第二个键可表达"确认"); 其余父项展开并进入子列。
// 多选: 父项展开子列(不提交), 叶子切换勾选; 弹层不关。
func (c *Cascader) activate() {
	n := c.activeNode()
	if n == nil || n.Disabled {
		return
	}
	needLoad := c.loadData != nil && !c.nodeIsLeaf(n) && len(n.Children) == 0
	if c.multiple {
		if needLoad {
			c.requestLoad(n, c.pathTo(c.curDepth, n), true, false)
			return
		}
		if !c.nodeIsLeaf(n) {
			c.navRight()
			return
		}
		if !c.readOnly {
			c.toggleNode(c.pathTo(c.curDepth, n))
		}
		return
	}
	if c.readOnly {
		c.Close()
		c.focusSelf()
		return
	}
	if needLoad {
		c.requestLoad(n, c.pathTo(c.curDepth, n), true, false)
		return
	}
	if c.nodeIsLeaf(n) {
		c.commit(c.pathTo(c.curDepth, n))
		return
	}
	if len(n.Children) == 0 {
		return
	}
	if c.changeOnSelect {
		c.commit(c.pathTo(c.curDepth, n))
		return
	}
	c.navRight()
}

func (c *Cascader) revealRow(depth, idx int32) {
	if c == nil || depth < 0 || int(depth) >= len(c.cols) || idx < 0 {
		return
	}
	col := c.cols[depth]
	if col.scroll == nil {
		return
	}
	view := col.scroll.GetViewHeight()
	if view <= 0 {
		view = col.scroll.GetHeight()
	}
	if view <= 0 {
		return
	}
	pos := col.scroll.GetViewPosV()
	top := idx * selectItemH
	if top < pos {
		col.scroll.ScrollPosYV(top)
	} else if top+selectItemH > pos+view {
		col.scroll.ScrollPosYV(top + selectItemH - view)
	}
}

// ===== 搜索 =====

func (c *Cascader) resetSearchOnOpen() {
	if c == nil {
		return
	}
	c.query = ""
	c.searchMode = false
	c.searchCount = 0
	c.searchActive = -1
	if c.edit != nil {
		c.suppressEdit = true
		c.edit.SetText("")
		c.suppressEdit = false
	}
	if c.columns != nil {
		c.columns.Show(true)
	}
	if c.results != nil {
		c.results.Show(false)
	}
	if c.searchEmpty != nil {
		c.searchEmpty.Show(false)
	}
	for _, r := range c.searchRows {
		r.path = nil
		if r.ele != nil {
			r.ele.Show(false)
		}
	}
}

func (c *Cascader) onSearchKeyDown(hEle int, wParam, lParam uintptr, pbHandled *bool) int {
	if c == nil {
		return 0
	}
	if c.searchMode {
		if c.searchKey(wParam) {
			*pbHandled = true
		}
		return 0
	}
	if wParam == xcc.VK_Esc {
		c.Close()
		c.focusSelf()
		*pbHandled = true
		return 0
	}
	if c.columnsKey(wParam) {
		*pbHandled = true
	}
	return 0
}

func (c *Cascader) searchKey(vk uintptr) bool {
	switch vk {
	case xcc.VK_Up:
		c.moveSearch(-1)
		return true
	case xcc.VK_Down:
		c.moveSearch(1)
		return true
	case xcc.VK_Home:
		c.setSearchActive(c.firstSearchEnabled(1))
		return true
	case xcc.VK_End:
		c.setSearchActive(c.firstSearchEnabled(-1))
		return true
	case xcc.VK_Enter:
		if row := c.searchRowAt(c.searchActive); row != nil {
			c.commitSearchRow(row)
		}
		return true
	case xcc.VK_Esc:
		if strings.TrimSpace(c.query) != "" {
			c.setQuery("")
			return true
		}
		c.cancelPending()
		c.Close()
		c.focusSelf()
		return true
	}
	return false
}

func (c *Cascader) setQuery(q string) {
	c.query = q
	if c.edit != nil {
		c.suppressEdit = true
		c.edit.SetText(q)
		c.edit.MoveEnd()
		c.suppressEdit = false
	}
	c.applySearch()
	if c.edit != nil {
		c.edit.SetFocus()
	}
}

// applySearch 按搜索词切换"列 ↔ 平铺结果"。
func (c *Cascader) applySearch() {
	if c == nil || !c.built {
		return
	}
	q := strings.TrimSpace(c.query)
	was := c.searchMode
	c.searchMode = q != ""
	if c.searchMode && !was {
		w := c.triggerWidth()
		if w < 320 {
			w = 320
		}
		if c.panel != nil && c.panel.cw > w {
			w = c.panel.cw
		}
		c.searchWidth = w
	}
	if c.searchMode {
		c.fillSearchResults(q)
		if c.columns != nil {
			c.columns.Show(false)
		}
		if c.results != nil {
			c.results.Show(true)
		}
	} else {
		if c.columns != nil {
			c.columns.Show(true)
		}
		if c.results != nil {
			c.results.Show(false)
		}
		c.searchCount = 0
		c.searchActive = -1
	}
	c.updatePopupSize()
	c.redrawColumns()
}

func (c *Cascader) fillSearchResults(q string) {
	// 多选只有叶子能成为值(没有 changeOnSelect 的父级临时值), 结果只列叶子。
	matches := cascaderSearch(c.nodes, q, c.searchLimit, c.changeOnSelect && !c.multiple)
	c.searchCount = int32(len(matches))
	for i, row := range c.searchRows {
		if i < len(matches) {
			row.path = matches[i]
			if row.ele != nil {
				row.ele.Show(true)
				row.ele.Redraw(false)
			}
		} else {
			row.path = nil
			if row.ele != nil {
				row.ele.Show(false)
			}
		}
	}
	if c.searchEmpty != nil {
		c.searchEmpty.Show(len(matches) == 0)
	}
	if c.results != nil {
		c.results.AdjustLayout()
		c.results.ScrollPosYV(0)
	}
	c.searchActive = c.firstSearchEnabled(1)
}

func (c *Cascader) searchRowAt(idx int32) *cascaderSearchRow {
	if idx < 0 || int(idx) >= len(c.searchRows) || idx >= c.searchCount {
		return nil
	}
	return c.searchRows[idx]
}

func (c *Cascader) firstSearchEnabled(dir int32) int32 {
	n := int32(c.searchCount)
	if n <= 0 {
		return -1
	}
	if dir >= 0 {
		for i := int32(0); i < n; i++ {
			if row := c.searchRowAt(i); row != nil && cascaderPathEnabled(row.path) {
				return i
			}
		}
		return -1
	}
	for i := n - 1; i >= 0; i-- {
		if row := c.searchRowAt(i); row != nil && cascaderPathEnabled(row.path) {
			return i
		}
	}
	return -1
}

func (c *Cascader) moveSearch(dir int32) {
	n := c.searchCount
	if n <= 0 {
		return
	}
	i := c.searchActive
	if i < 0 || i >= n {
		c.setSearchActive(c.firstSearchEnabled(dir))
		return
	}
	for {
		i += dir
		if i < 0 || i >= n {
			return
		}
		row := c.searchRowAt(i)
		if row == nil || !cascaderPathEnabled(row.path) {
			continue
		}
		c.setSearchActive(i)
		return
	}
}

func (c *Cascader) setSearchActive(idx int32) {
	if c == nil || c.searchActive == idx {
		return
	}
	prev := c.searchActive
	c.searchActive = idx
	c.redrawSearchRow(prev)
	c.redrawSearchRow(idx)
	c.revealSearchRow(idx)
}

func (c *Cascader) redrawSearchRow(idx int32) {
	if idx < 0 || int(idx) >= len(c.searchRows) {
		return
	}
	if r := c.searchRows[idx]; r != nil && r.ele != nil {
		r.ele.Redraw(false)
	}
}

func (c *Cascader) revealSearchRow(idx int32) {
	if c == nil || c.results == nil || idx < 0 {
		return
	}
	view := c.results.GetViewHeight()
	if view <= 0 {
		view = c.results.GetHeight()
	}
	if view <= 0 {
		return
	}
	pos := c.results.GetViewPosV()
	top := idx * selectItemH
	if top < pos {
		c.results.ScrollPosYV(top)
	} else if top+selectItemH > pos+view {
		c.results.ScrollPosYV(top + selectItemH - view)
	}
}

func (c *Cascader) commitSearchRow(row *cascaderSearchRow) {
	if row == nil || len(row.path) == 0 || !cascaderPathEnabled(row.path) {
		return
	}
	// 多选: 点结果行 = 切换该叶子(或父级)的勾选, 弹层、搜索词与焦点都留在原处。
	if c.multiple {
		if c.readOnly {
			return
		}
		c.toggleNode(row.path)
		if c.edit != nil {
			c.edit.SetFocus()
		}
		return
	}
	if c.readOnly {
		c.Close()
		c.focusSelf()
		return
	}
	c.commit(row.path)
}

// ===== 内嵌面板 =====

// CascaderPanel 内嵌级联面板(对应 antd Cascader.Panel): 没有浮层, 多列与搜索直接画在
// 调用方容器里, 适合放表单 / Dialog。值与回调 API 由内嵌的 *Cascader 提供, 与触发区
// 形态完全一致(Value / SetValue / Values / SetValues / OnChange / OnValuesChange / SetNodes
// / FieldValue / SetFieldState 等); 排版方法转发到卡片宿主, 可直接用 xui.ItemFill 等。
type CascaderPanel struct {
	*Cascader
}

// NewCascaderPanel 创建内嵌级联面板。cx / cy 传 0 的轴按内容自适应(随可见列 / 搜索态变化
// 自动调整并通知祖先流式容器重排), 传正数则固定该轴尺寸。
func NewCascaderPanel(x, y, cx, cy int32, hParent int, opts ...CascaderOption) *CascaderPanel {
	c := newCascaderBase(opts...)
	c.embedded = true
	c.hostAutoW, c.hostAutoH = cx <= 0, cy <= 0
	if !c.hostAutoW {
		c.hostFixedW = cx
	}
	if !c.hostAutoH {
		c.hostFixedH = cy
	}
	cw, ch := c.popupSize()
	if !c.hostAutoW {
		cw = cx
	}
	if !c.hostAutoH {
		ch = cy
	}
	if cw <= 0 {
		cw = cascaderMinColW + cascaderPad*2
	}
	if ch <= 0 {
		ch = cascaderEmptyH + cascaderPad*2
	}
	c.hostW, c.hostH = cw, ch

	host := widget.NewElement(x, y, cw, ch, hParent)
	if host == nil {
		return nil
	}
	c.host = host
	host.EnableBkTransparent(true)
	host.EnableFocus(true)
	host.EnableSwitchFocus(true)
	host.EnableDrawFocus(false)
	host.AddEvent_Paint(func(hEle int, hDraw int, pbHandled *bool) int {
		p := xui.BeginPaint(hEle, hDraw)
		if p == nil {
			return 0
		}
		*pbHandled = true
		t := xui.Current()
		radius := t.RadiusLg()
		p.FillRound(&p.Rc, t.Popover, radius)
		border := t.Foreground.WithAlpha(26)
		if st := xui.StateOf(hEle); st.Focused && xui.FocusedByKeyboard() {
			border = t.Ring
		}
		p.StrokeRound(&p.Rc, border, radius, 1)
		return 0
	})
	host.AddEvent_LButtonDown(func(hEle int, nFlags int, pPt *xc.POINT, pbHandled *bool) int {
		xui.NotePointerPress()
		host.SetFocus()
		return 0
	})
	host.AddEvent_SetFocus(func(hEle int, pbHandled *bool) int {
		host.Redraw(false)
		return 0
	})
	host.AddEvent_KillFocus(func(hEle int, pbHandled *bool) int {
		host.Redraw(false)
		return 0
	})
	host.AddEvent_Size(func(hEle int, nFlags xcc.AdjustLayout_, nAdjustNo uint32, pbHandled *bool) int {
		if c.host == nil {
			return 0
		}
		w, h := c.host.GetWidth(), c.host.GetHeight()
		if w > 0 && h > 0 && (w != c.hostW || h != c.hostH) {
			c.hostW, c.hostH = w, h
			c.layoutPopup()
			c.refresh()
		}
		return 0
	})
	host.AddEvent_KeyDown(func(hEle int, wParam, lParam uintptr, pbHandled *bool) int {
		if c.handleKey(wParam) {
			*pbHandled = true
		}
		return 0
	})
	host.AddEvent_Destroy(func(hEle int, pbHandled *bool) int {
		c.stopAllSpins()
		c.host = nil
		c.built = false
		c.columns, c.results, c.searchRow, c.edit = nil, nil, nil, nil
		c.cols, c.searchRows, c.searchEmpty = nil, nil, nil
		return 0
	})
	xui.AttachWindow(host.Handle, true)
	c.build()
	return &CascaderPanel{Cascader: c}
}

// Handle 返回内嵌面板卡片宿主的元素句柄。
func (p *CascaderPanel) Handle() int {
	if p == nil || p.Cascader == nil || p.host == nil {
		return 0
	}
	return p.host.Handle
}

// LayoutItem_SetWidth 转发到卡片宿主的布局项。
func (p *CascaderPanel) LayoutItem_SetWidth(nType xcc.Layout_Size_, nWidth int32) *objectbase.Widget {
	return p.host.LayoutItem_SetWidth(nType, nWidth)
}

// LayoutItem_SetHeight 转发到卡片宿主的布局项。
func (p *CascaderPanel) LayoutItem_SetHeight(nType xcc.Layout_Size_, nHeight int32) *objectbase.Widget {
	return p.host.LayoutItem_SetHeight(nType, nHeight)
}

// LayoutItem_GetMargin 转发到卡片宿主的布局项。
func (p *CascaderPanel) LayoutItem_GetMargin(pMargin *xc.RECT) *objectbase.Widget {
	return p.host.LayoutItem_GetMargin(pMargin)
}

// LayoutItem_SetMargin 转发到卡片宿主的布局项。
func (p *CascaderPanel) LayoutItem_SetMargin(left, top, right, bottom int32) *objectbase.Widget {
	return p.host.LayoutItem_SetMargin(left, top, right, bottom)
}

// LayoutItem_SetMinSize 转发到卡片宿主的布局项。
func (p *CascaderPanel) LayoutItem_SetMinSize(width, height int32) *objectbase.Widget {
	return p.host.LayoutItem_SetMinSize(width, height)
}

// LayoutItem_SetPosition 转发到卡片宿主的布局项。
func (p *CascaderPanel) LayoutItem_SetPosition(left, top, right, bottom int32) *objectbase.Widget {
	return p.host.LayoutItem_SetPosition(left, top, right, bottom)
}

// LayoutItem_EnableFloat 转发到卡片宿主的布局项。
func (p *CascaderPanel) LayoutItem_EnableFloat(bFloat ...bool) *objectbase.Widget {
	return p.host.LayoutItem_EnableFloat(bFloat...)
}

// LayoutItem_EnableWrap 转发到卡片宿主的布局项。
func (p *CascaderPanel) LayoutItem_EnableWrap(bWrap ...bool) *objectbase.Widget {
	return p.host.LayoutItem_EnableWrap(bWrap...)
}

// LayoutItem_EnableSwap 转发到卡片宿主的布局项。
func (p *CascaderPanel) LayoutItem_EnableSwap(bEnable ...bool) *objectbase.Widget {
	return p.host.LayoutItem_EnableSwap(bEnable...)
}

// Redraw 重绘内嵌面板卡片与内容。
func (p *CascaderPanel) Redraw(bImmediate ...bool) *CascaderPanel {
	if p != nil && p.Cascader != nil && p.host != nil {
		p.host.Redraw(bImmediate...)
		p.refresh()
	}
	return p
}

// SetWidth 设置卡片宿主宽度。
func (p *CascaderPanel) SetWidth(w int32) *CascaderPanel {
	if p != nil && p.Cascader != nil && p.host != nil {
		p.host.LayoutItem_SetWidth(xcc.Layout_Size_Fixed, w)
		p.host.SetWidth(w)
		p.hostW = w
		p.layoutPopup()
		p.adjustAncestors()
	}
	return p
}

// SetHeight 设置卡片宿主高度。
func (p *CascaderPanel) SetHeight(h int32) *CascaderPanel {
	if p != nil && p.Cascader != nil && p.host != nil {
		p.host.LayoutItem_SetHeight(xcc.Layout_Size_Fixed, h)
		p.host.SetHeight(h)
		p.hostH = h
		p.layoutPopup()
		p.adjustAncestors()
	}
	return p
}

// GetWidth 返回卡片宿主当前宽度。
func (p *CascaderPanel) GetWidth() int32 {
	if p == nil || p.Cascader == nil || p.host == nil {
		return 0
	}
	return p.host.GetWidth()
}

// GetHeight 返回卡片宿主当前高度。
func (p *CascaderPanel) GetHeight() int32 {
	if p == nil || p.Cascader == nil || p.host == nil {
		return 0
	}
	return p.host.GetHeight()
}

// ===== 动态加载 =====

// locateNode 在当前可见列里找节点, 返回 (列深度, 行下标, 是否可见)。
func (c *Cascader) locateNode(n *cascaderNode) (int32, int32, bool) {
	if c == nil || n == nil {
		return 0, 0, false
	}
	if idx := cascaderIndex(c.nodes, n); idx >= 0 {
		return 0, int32(idx), true
	}
	for i, p := range c.chain {
		if p == nil {
			continue
		}
		if idx := cascaderIndex(p.Children, n); idx >= 0 {
			return int32(i + 1), int32(idx), true
		}
	}
	return 0, 0, false
}

// pathOf 从根 DFS 找节点的完整路径(节点不在树里返回 nil)。
func (c *Cascader) pathOf(n *cascaderNode) []*cascaderNode {
	if c == nil || n == nil {
		return nil
	}
	var walk func(list []*cascaderNode, path []*cascaderNode) []*cascaderNode
	walk = func(list []*cascaderNode, path []*cascaderNode) []*cascaderNode {
		for _, it := range list {
			if it == nil {
				continue
			}
			p := append(path, it)
			if it == n {
				return append([]*cascaderNode(nil), p...)
			}
			if len(it.Children) > 0 {
				if got := walk(it.Children, p); got != nil {
					return got
				}
			}
		}
		return nil
	}
	return walk(c.nodes, nil)
}

// stopSpinForNode 停掉指定节点所在行的旋转图标定时器。
func (c *Cascader) stopSpinForNode(n *cascaderNode) {
	depth, idx, ok := c.locateNode(n)
	if !ok || depth < 0 || int(depth) >= len(c.cols) {
		return
	}
	col := c.cols[depth]
	if int(idx) < len(col.rows) && col.rows[idx] != nil && col.rows[idx].ele != nil {
		xui.Spin(col.rows[idx].ele.Handle, false)
	}
}

// redrawNodeRow 重绘节点所在行(仅当节点当前可见)。
func (c *Cascader) redrawNodeRow(n *cascaderNode) {
	depth, idx, ok := c.locateNode(n)
	if !ok || depth < 0 || int(depth) >= len(c.cols) {
		return
	}
	col := c.cols[depth]
	if int(idx) < len(col.rows) && col.rows[idx] != nil && col.rows[idx].ele != nil {
		col.rows[idx].ele.Redraw(false)
	}
}

// stopAllSpins 停掉所有行上的旋转图标定时器(销毁 / 重建列前调用)。
func (c *Cascader) stopAllSpins() {
	if c == nil {
		return
	}
	for _, col := range c.cols {
		if col == nil {
			continue
		}
		for _, r := range col.rows {
			if r != nil && r.ele != nil {
				xui.Spin(r.ele.Handle, false)
			}
		}
	}
}

// requestLoad 对未加载节点发起 LoadData 请求; 加载中 / 已加载 / 叶子 / 禁用节点忽略。
// expand=true 时加载完成后展开下一列; check=true 时多选加载完成后切换该节点勾选。
func (c *Cascader) requestLoad(n *cascaderNode, path []*cascaderNode, expand, check bool) bool {
	if c == nil || c.loadData == nil || n == nil || n.Disabled {
		return false
	}
	if c.nodeIsLeaf(n) || len(n.Children) > 0 {
		return false
	}
	if c.loading[n] || (c.loaded != nil && c.loaded[n]) {
		return false
	}
	if c.loading == nil {
		c.loading = make(map[*cascaderNode]bool)
	}
	if c.loadExpand == nil {
		c.loadExpand = make(map[*cascaderNode]bool)
	}
	if c.loadCheck == nil {
		c.loadCheck = make(map[*cascaderNode]bool)
	}
	c.loading[n] = true
	if expand {
		c.loadExpand[n] = true
	}
	if check {
		c.loadCheck[n] = true
	}
	p := append([]*CascaderNode(nil), path...)
	if len(p) == 0 {
		p = c.pathOf(n)
	}
	c.redrawNodeRow(n)
	fn := c.loadData
	var once sync.Once
	fn(p, func(children []*CascaderNode) {
		once.Do(func() {
			xc.Auto(func() { c.finishLoad(n, children) })
		})
	})
	return true
}

// finishLoad 是 LoadData 回调 done 的落点(已在 UI 线程): 写入子节点, 停止旋转图标,
// 按发起时的意图展开子列或切换多选勾选。
func (c *Cascader) finishLoad(n *cascaderNode, children []*CascaderNode) {
	if c == nil || n == nil {
		return
	}
	delete(c.loading, n)
	if c.loaded == nil {
		c.loaded = make(map[*cascaderNode]bool)
	}
	c.loaded[n] = true
	n.Children = children
	expandWanted := c.loadExpand[n]
	delete(c.loadExpand, n)
	checkWanted := c.loadCheck[n]
	delete(c.loadCheck, n)
	if c.multiple {
		c.rebuildCheckStates()
	}
	alive := false
	if c.embedded {
		alive = c.host != nil && xc.XC_IsHXCGUI(c.host.Handle, xcc.XC_ELE)
	} else {
		alive = c.Button != nil && xc.XC_IsHXCGUI(c.Handle, xcc.XC_ELE)
	}
	if !alive || !c.built {
		return
	}
	depth, idx, visible := c.locateNode(n)
	if !visible {
		return
	}
	c.stopSpinForNode(n)
	if checkWanted && c.multiple && !c.readOnly {
		if path := c.pathOf(n); len(path) > 0 {
			c.toggleNode(path)
			c.refresh()
		}
	}
	if expandWanted {
		// 有子列则展开; 回调返回空时同样把光标落到该节点并收掉右侧旧列(它已变成叶子)。
		c.setCursor(depth, idx)
		return
	}
	c.redrawNodeRow(n)
	c.refresh()
}

// ===== 绘制 =====

func (c *Cascader) naturalWidth() int32 {
	t := xui.Current()
	if c.multiple {
		if entries := c.chipEntries(); len(entries) > 0 {
			f := cascaderChipFont(t)
			w := cascaderChipsPad + cascaderChipTrk
			for i, e := range entries {
				if i > 0 {
					w += cascaderChipGap
				}
				w += cascaderChipWidth(e.label, f, true)
			}
			if w < 100 {
				w = 100
			}
			return w
		}
	}
	f := xui.FontHandle(t.FontDefault)
	w := int32(10 + 30) // pl-2.5 + 右侧箭头/清除预留
	text := c.display()
	if text == "" {
		text = c.placeholder
	}
	if text != "" {
		w += xui.TextWidth(text, f)
	} else {
		w += 24
	}
	if w < 100 {
		w = 100
	}
	return w
}

// displayNodes 返回触发区当前要显示的节点链: changeOnSelect 的临时值优先。
func (c *Cascader) displayNodes() []*cascaderNode {
	if c == nil {
		return nil
	}
	if c.pending {
		return c.pendingNodes
	}
	return c.valueNodes
}

// triggerHasValue 返回触发区当前是否有值(多选看勾选表, 单选看临时值 / 已选路径)。
func (c *Cascader) triggerHasValue() bool {
	if c == nil {
		return false
	}
	if c.multiple {
		return len(c.checked) > 0
	}
	return len(c.displayNodes()) > 0
}

// display 返回触发区的完整显示文字(自定义格式化优先, 否则按 separator 拼接)。
func (c *Cascader) display() string {
	return c.pathLabel(c.displayNodes())
}

// onPaint 触发区: 与 Select 同一套 border-input / focus-visible 环 / invalid / 暗色悬停。
func (c *Cascader) onPaint(hEle int, hDraw int, pbHandled *bool) int {
	p := xui.BeginPaint(hEle, hDraw)
	if p == nil {
		return 0
	}
	*pbHandled = true
	t := xui.Current()
	st := xui.StateOf(hEle)

	bg, border := t.Card, t.Input
	if st.Disabled {
		// disabled:opacity-50 是整组半透明: 底色保持 Card, 边框乘 50%(同 NativeComboBox/Combobox)。
		// 不要用 WithAlpha 覆盖透明度 —— 暗色 input 令牌本身是半透明白, 覆盖成 50% 会画出发亮灰饼。
		border = t.Input.ScaleAlpha(0.5)
	}
	radius := t.RadiusLg()
	if c.size == SelectSizeSm {
		if md := t.RadiusMd(); md < 10 {
			radius = md
		} else {
			radius = 10
		}
	}
	corners := xui.UniformCorners(radius)
	const inset = int32(3)
	switch {
	case c.invalid && !st.Disabled:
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

	f := xui.FontHandle(t.FontDefault)
	if f != 0 {
		p.Draw.SetFont(f)
	}
	fore := t.Foreground
	if st.Disabled {
		fore = fore.Mix(t.Card, 0.5)
	} else if c.pending {
		// 临时值用淡色, 与已确认值区分。
		fore = t.MutedForeground
	}
	rc := xc.RECTF{
		Left:   float32(p.Rc.Left + 10),
		Top:    float32(p.Rc.Top),
		Right:  float32(p.Rc.Right - 30),
		Bottom: float32(p.Rc.Bottom),
	}
	if !c.triggerHasValue() {
		ph := t.MutedForeground
		if st.Disabled {
			ph = ph.Mix(t.Card, 0.5)
		}
		if c.placeholder != "" {
			p.TextF(c.placeholder, &rc, ph,
				xcc.TextAlignFlag_Left|xcc.TextAlignFlag_Vcenter|xcc.TextFormatFlag_NoWrap)
		}
	} else if c.multiple {
		c.paintTriggerChips(p, t, hEle)
	} else if c.displayText != nil {
		p.TextF(c.display(), &rc, fore,
			xcc.TextAlignFlag_Left|xcc.TextAlignFlag_Vcenter|xcc.TextFormatFlag_NoWrap)
	} else {
		muted := t.MutedForeground
		if st.Disabled {
			muted = muted.Mix(t.Card, 0.5)
		}
		c.paintTriggerPath(p, rc, fore, muted)
	}

	// 右侧图标: 有值且悬停 / 键盘聚焦时显示 ×, 否则 chevron-down.
	icon := icons.IconChevronDown
	if c.clearOn && !c.readOnly && c.triggerHasValue() &&
		(c.clearHover || (st.Focused && xui.FocusedByKeyboard())) {
		icon = icons.IconX
	}
	iconCol := t.MutedForeground
	if st.Disabled {
		iconCol = iconCol.Mix(t.Card, 0.5)
	}
	iconRC := xc.RECT{
		Left:   p.Rc.Right - 26,
		Top:    p.Rc.Top + (p.H()-16)/2,
		Right:  p.Rc.Right - 10,
		Bottom: p.Rc.Top + (p.H()-16)/2 + 16,
	}
	p.Icon(icon, &iconRC, iconCol, 2)
	return 0
}

// paintTriggerPath 逐段绘制路径: 段名 foreground, 分隔符 muted。
func (c *Cascader) paintTriggerPath(p *xui.Painter, rc xc.RECTF, fore, muted xui.Color) {
	f := xui.FontHandle(xui.Current().FontDefault)
	x := rc.Left
	for i, n := range c.displayNodes() {
		if i > 0 {
			w := xui.TextWidth(c.separator, f)
			if x >= rc.Right {
				return
			}
			r := xc.RECTF{Left: x, Top: rc.Top - textVDy(c.separator), Bottom: rc.Bottom - textVDy(c.separator)}
			r.Right = cascaderMinF32(x+float32(w)+2, rc.Right)
			p.TextF(c.separator, &r, muted,
				xcc.TextAlignFlag_Left|xcc.TextAlignFlag_Vcenter|xcc.TextFormatFlag_NoWrap)
			x += float32(w)
		}
		label := cascaderLabel(n)
		w := xui.TextWidth(label, f)
		if x >= rc.Right {
			return
		}
		r := xc.RECTF{Left: x, Top: rc.Top - textVDy(label), Bottom: rc.Bottom - textVDy(label)}
		r.Right = cascaderMinF32(x+float32(w)+2, rc.Right)
		p.TextF(label, &r, fore,
			xcc.TextAlignFlag_Left|xcc.TextAlignFlag_Vcenter|xcc.TextFormatFlag_NoWrap)
		x += float32(w)
	}
}

func (c *Cascader) triggerClearRect() xc.RECT {
	var rc xc.RECT
	xc.XEle_GetClientRect(c.Handle, &rc)
	h := rc.Bottom - rc.Top
	return xc.RECT{
		Left:   rc.Right - 30,
		Top:    rc.Top + (h-24)/2,
		Right:  rc.Right - 6,
		Bottom: rc.Top + (h+24)/2,
	}
}

// ===== 多选触发区 chips 与复选框 =====

// cascaderChipFont 是 chip 文字字体(text-xs: 12px)。
func cascaderChipFont(t *xui.Theme) int {
	if t == nil {
		return 0
	}
	return xui.FontHandle(xui.FontSpec{Family: t.FontDefault.Family, Size: 12})
}

// cascaderChipWidth 返回一个 chip 的宽度: 左右 px-1.5 + 文字 + (移除钮: gap 4 + 16 命中块 + 2 右距)。
func cascaderChipWidth(label string, f int, remove bool) int32 {
	w := cascaderChipPad*2 + xui.TextWidth(label, f)
	if remove {
		w += cascaderChipGap + cascaderChipXHit + 2
	}
	return w
}

// cascaderChipCenter 返回 rc 中心处边长 sz 的正方形。
func cascaderChipCenter(rc xc.RECT, sz int32) xc.RECT {
	cx, cy := (rc.Left+rc.Right)/2, (rc.Top+rc.Bottom)/2
	return xc.RECT{Left: cx - sz/2, Top: cy - sz/2, Right: cx - sz/2 + sz, Bottom: cy - sz/2 + sz}
}

func (c *Cascader) invalidateChipHits() {
	if c == nil {
		return
	}
	c.chipHits = nil
	c.hitsW, c.hitsH = 0, 0
	c.hitsValid = false
	c.hoverChip = -1
}

// layoutChipHits 按触发区矩形排 chip: 数量受 maxTagCount 限制, 宽度放不下的折叠成 "+N"。
func (c *Cascader) layoutChipHits(t *xui.Theme, rc xc.RECT, entries []cascaderChip) []cascaderChipHit {
	if len(entries) == 0 {
		return nil
	}
	f := cascaderChipFont(t)
	h := cascaderChipH
	y := rc.Top + (rc.Bottom-rc.Top-h)/2
	right := rc.Right - cascaderChipTrk
	x := rc.Left + cascaderChipsPad
	limit := len(entries)
	if c.maxTagCount > 0 && c.maxTagCount < limit {
		limit = c.maxTagCount
	}
	hits := make([]cascaderChipHit, 0, limit+1)
	for i, e := range entries {
		if i >= limit {
			break
		}
		cw := cascaderChipWidth(e.label, f, true)
		need := cw
		if rest := len(entries) - i; rest > 1 {
			need += cascaderChipGap + cascaderChipWidth("+"+strconv.Itoa(rest), f, false)
		}
		if x+need > right {
			break
		}
		hit := cascaderChipHit{
			label: e.label, path: e.path, hasX: true,
			rc: xc.RECT{Left: x, Top: y, Right: x + cw, Bottom: y + h},
		}
		hit.x = xc.RECT{
			Left:   hit.rc.Right - 2 - cascaderChipXHit,
			Top:    hit.rc.Top + (h-cascaderChipXHit)/2,
			Right:  hit.rc.Right - 2,
			Bottom: hit.rc.Top + (h-cascaderChipXHit)/2 + cascaderChipXHit,
		}
		hits = append(hits, hit)
		x = hit.rc.Right + cascaderChipGap
	}
	if hidden := len(entries) - len(hits); hidden > 0 {
		label := "+" + strconv.Itoa(hidden)
		cw := cascaderChipWidth(label, f, false)
		if x+cw > right {
			cw = right - x
		}
		if cw > 0 {
			hits = append(hits, cascaderChipHit{
				label: label,
				rc:    xc.RECT{Left: x, Top: y, Right: x + cw, Bottom: y + h},
			})
		}
	}
	return hits
}

// ensureChipHits 在命中块缺失 / 触发区尺寸变化时按当前客户区重算。
func (c *Cascader) ensureChipHits() {
	if c == nil || !c.multiple || c.Button == nil {
		return
	}
	var rc xc.RECT
	xc.XEle_GetClientRect(c.Handle, &rc)
	w, h := rc.Right-rc.Left, rc.Bottom-rc.Top
	if w <= 0 || h <= 0 {
		return
	}
	if c.hitsValid && w == c.hitsW && h == c.hitsH {
		return
	}
	c.chipHits = c.layoutChipHits(xui.Current(), rc, c.chipEntries())
	c.hitsW, c.hitsH, c.hitsValid = w, h, true
}

// chipRemoveAt 返回命中的 chip × 下标(仅带移除钮的 chip; 溢出 "+N" 无移除钮)。
func (c *Cascader) chipRemoveAt(x, y int32) int {
	if c == nil || !c.multiple {
		return -1
	}
	c.ensureChipHits()
	for i := range c.chipHits {
		h := &c.chipHits[i]
		if h.hasX && cascaderInRect(h.x, x, y) {
			return i
		}
	}
	return -1
}

// paintTriggerChips 画触发区 chips: bg-muted + rounded-sm + text-xs; × 默认半透明, 悬停到全色。
func (c *Cascader) paintTriggerChips(p *xui.Painter, t *xui.Theme, hEle int) {
	entries := c.chipEntries()
	if len(entries) == 0 {
		return
	}
	var rc xc.RECT
	xc.XEle_GetClientRect(c.Handle, &rc)
	if rc.Right <= rc.Left || rc.Bottom <= rc.Top {
		return
	}
	hits := c.layoutChipHits(t, rc, entries)
	c.chipHits, c.hitsW, c.hitsH, c.hitsValid = hits, rc.Right-rc.Left, rc.Bottom-rc.Top, true
	f := cascaderChipFont(t)
	if f != 0 {
		p.Draw.SetFont(f)
	}
	disabled := !c.IsEnable()
	chipBg := t.Muted
	if t.IsDark() {
		// 暗色触发区自带 input/30 叠加底(约 #202020), 与 Muted(#262626) 几乎同色, 标签底边界
		// 看不出来; 掺一点前景色把 chip 底抬亮一档, 保持与亮色一致的"淡底标签"观感。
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
		hv := xui.HoverItem(hEle, int32(i), !disabled && c.hoverChip == int32(i))
		p.FillRound(&hit.rc, chipBg, t.RadiusSm())
		tr := xc.RECT{
			Left:   hit.rc.Left + cascaderChipPad,
			Top:    hit.rc.Top,
			Right:  hit.rc.Right - cascaderChipPad,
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
			glyph := cascaderChipCenter(hit.x, cascaderChipXSz)
			p.Icon(icons.IconX, &glyph, xui.Fade(xBase, fore, hv), 2)
		}
	}
	// 画笔字体是接着这个 hDraw 用的, 不还原会把原生绘制也带成 12px。
	if f := xui.FontHandle(t.FontDefault); f != 0 {
		p.Draw.SetFont(f)
	}
}

// cascaderPaintCheckbox 在矩形内画一个 16px 复选框(全选 / 半选 / 未选 / 禁用),
// 视觉对齐 Checkbox 组件: rounded-[4px] border-input, 选中 / 半选 bg-primary + 白勾 / 白减号,
// 暗色未选 bg-input/30; 禁用态各层乘 50%。
//
// 未选 / 禁用态先用 Popover 面板色打底再描边: 当前操作路径行的强高亮底
// (accent 混 6% 前景色)与 border-input 几乎同色, 不打底时复选框在那行会"消失"。
func cascaderPaintCheckbox(p *xui.Painter, t *xui.Theme, box xc.RECT, state uint8) {
	const radius int32 = 4
	switch state {
	case cascaderCheckChecked, cascaderCheckPartial:
		p.FillRound(&box, t.Primary, radius)
		if state == cascaderCheckPartial {
			cascaderDrawMinus(p.Draw, box, t.PrimaryForeground, 2)
		} else {
			cascaderDrawCheck(p.Draw, box, t.PrimaryForeground, 2)
		}
	case cascaderCheckDisabled:
		p.FillRound(&box, t.Popover, radius)
		if t.IsDark() {
			p.FillRound(&box, t.Input.ScaleAlpha(0.15), radius)
		}
		p.StrokeRound(&box, t.Input.Mix(t.Popover, 0.5), radius, 1)
	default:
		p.FillRound(&box, t.Popover, radius)
		if t.IsDark() {
			p.FillRound(&box, t.Input.ScaleAlpha(0.3), radius)
		}
		p.StrokeRound(&box, t.Input, radius, 1)
	}
}

// cascaderDrawCheck 在复选框内绘制勾号: 几何取 lucide Check 的 24 网格点
// (20,6)-(9,17)-(4,12), 映射到内缩 1px 的内容区。
// 必须走 DrawLineF: 整型 DrawLine 会把 20/24*14 这类点位截断到左/上,
// 折线各丢 0~1px, 对勾整体偏左(与 Checkbox 组件同一做法)。
func cascaderDrawCheck(d *drawx.Draw, box xc.RECT, color xui.Color, stroke int32) {
	w, h := float32(box.Right-box.Left-2), float32(box.Bottom-box.Top-2)
	x, y := float32(box.Left+1), float32(box.Top+1)
	d.SetLineWidth(stroke)
	d.SetBrushColor(uint32(color))
	d.DrawLineF(x+w*20/24, y+h*6/24, x+w*9/24, y+h*17/24)
	d.DrawLineF(x+w*9/24, y+h*17/24, x+w*4/24, y+h*12/24)
}

// cascaderDrawMinus 在复选框内绘制减号(半选态), 两端对称于中心。
func cascaderDrawMinus(d *drawx.Draw, box xc.RECT, color xui.Color, stroke int32) {
	w := float32(box.Right - box.Left)
	y := float32(box.Top+box.Bottom) / 2
	d.SetLineWidth(stroke)
	d.SetBrushColor(uint32(color))
	d.DrawLineF(float32(box.Left)+w*20/100, y, float32(box.Left)+w*80/100, y)
}

// paintRow 列条目: 路径/悬停/键盘高亮 bg-accent; 父项右侧 chevron, 叶子选中右侧 check。
// 多选时行左侧画复选框(三态), 父项展开箭头保留, 叶子不再在右侧画勾。
func (c *Cascader) paintRow(r *cascaderRow, hEle int, hDraw int, pbHandled *bool) {
	p := xui.BeginPaint(hEle, hDraw)
	if p == nil {
		return
	}
	*pbHandled = true
	t := xui.Current()
	p.FillRound(&p.Rc, t.Popover, 0) // 擦底
	// 当前操作路径用 accent 混一点前景色(更实); 鼠标悬停的另一项用标准 accent。
	// 已提交值不再参与底色 —— 点另一个父项后, 旧路径的选中底色必须消失, 只留勾。
	active, hovered := c.rowFill(r)
	if hv := xui.Hover(hEle, active || hovered); hv > 0 {
		bg := t.Accent
		if active {
			bg = t.Accent.Mix(t.PopoverForeground, 0.06)
		}
		p.FillRound(&p.Rc, bg.ScaleAlpha(hv), t.RadiusSm())
	}

	fore := t.PopoverForeground
	if r.node != nil && r.node.Disabled {
		fore = fore.Mix(t.Popover, 0.5)
	}
	if f := xui.FontHandle(t.FontDefault); f != 0 {
		p.Draw.SetFont(f)
	}
	x := p.Rc.Left + cascaderRowPad
	if c.multiple {
		box := xc.RECT{
			Left:   x,
			Top:    (p.Rc.Top + p.Rc.Bottom - cascaderCheckSize) / 2,
			Right:  x + cascaderCheckSize,
			Bottom: (p.Rc.Top+p.Rc.Bottom-cascaderCheckSize)/2 + cascaderCheckSize,
		}
		cascaderPaintCheckbox(p, t, box, c.checkState[r.node])
		x = box.Right + 8
	}
	label := cascaderLabel(r.node)
	textRight := p.Rc.Right - (cascaderRowPad + 16)
	if label != "" {
		dy := textVDy(label)
		rc := xc.RECTF{
			Left:   float32(x),
			Top:    float32(p.Rc.Top) - dy,
			Right:  float32(textRight),
			Bottom: float32(p.Rc.Bottom) - dy,
		}
		p.TextF(label, &rc, fore,
			xcc.TextAlignFlag_Left|xcc.TextAlignFlag_Vcenter|xcc.TextFormatFlag_NoWrap)
	}
	iconRC := xc.RECT{
		Left:   textRight,
		Top:    (p.Rc.Top + p.Rc.Bottom - 16) / 2,
		Right:  textRight + 16,
		Bottom: (p.Rc.Top + p.Rc.Bottom + 16) / 2,
	}
	loading := c.loading != nil && r.node != nil && c.loading[r.node]
	chevCol := t.MutedForeground
	if r.node != nil && r.node.Disabled {
		chevCol = chevCol.Mix(t.Popover, 0.5)
	}
	if c.multiple {
		switch {
		case loading:
			p.IconRotated(icons.IconLoaderCircle, &iconRC, chevCol, 2, xui.Spin(hEle, true)*2*math.Pi)
		case r.node != nil && !c.nodeIsLeaf(r.node):
			p.Icon(icons.IconChevronRight, &iconRC, chevCol, 2)
		}
		return
	}
	switch {
	case c.isSelectedNode(r.depth, r.node):
		p.Icon(icons.IconCheck, &iconRC, fore, 2)
	case loading:
		p.IconRotated(icons.IconLoaderCircle, &iconRC, chevCol, 2, xui.Spin(hEle, true)*2*math.Pi)
	case r.node != nil && !c.nodeIsLeaf(r.node):
		p.Icon(icons.IconChevronRight, &iconRC, chevCol, 2)
	}
}

// rowFill 返回该行是否为当前操作路径(强高亮)以及是否被鼠标悬停(弱高亮)。
func (c *Cascader) rowFill(r *cascaderRow) (active, hovered bool) {
	if r == nil {
		return false, false
	}
	// 强高亮只跟当前操作路径(点击 / 键盘 / 打开时按已选路径恢复): 光标移开后旧行
	// 立刻恢复, 否则方向键往下一格, 上面那格会一直亮着。已选值只由 isSelectedNode
	// 画的勾表示(changeOnSelect 的临时值优先), 不再留底色。
	active = c.activeAt(r.depth) == r.idx
	hovered = c.hoverDepth == r.depth && c.hoverIdx == r.idx
	return active, hovered
}

// isSelectedNode 只有选中路径的末节点(真正提交 / 待确认的那一层)才算选中, 祖先仍显示展开箭头。
func (c *Cascader) isSelectedNode(depth int32, n *cascaderNode) bool {
	path := c.selectedNodes()
	if n == nil || depth < 0 || int(depth) != len(path)-1 {
		return false
	}
	return path[depth] == n
}

// selectedNodes 返回当前应在列表里打勾的路径: changeOnSelect 的临时值优先。
func (c *Cascader) selectedNodes() []*cascaderNode {
	if c.pending {
		return c.pendingNodes
	}
	return c.valueNodes
}

// paintSearchRow 搜索结果: 祖先段 muted、末段 foreground, 选中路径右侧 check; 高亮 bg-accent。
// 多选时行首画复选框(勾选态随勾选表变化), 右侧不再画勾。
func (c *Cascader) paintSearchRow(r *cascaderSearchRow, hEle int, hDraw int, pbHandled *bool) {
	p := xui.BeginPaint(hEle, hDraw)
	if p == nil {
		return
	}
	*pbHandled = true
	t := xui.Current()
	p.FillRound(&p.Rc, t.Popover, 0)
	if r.path == nil {
		return
	}
	if c.searchActive == r.idx {
		if hv := xui.Hover(hEle, true); hv > 0 {
			p.FillRound(&p.Rc, t.Accent.ScaleAlpha(hv), t.RadiusSm())
		}
	} else {
		_ = xui.Hover(hEle, false)
	}
	f := xui.FontHandle(t.FontDefault)
	if f != 0 {
		p.Draw.SetFont(f)
	}
	x := p.Rc.Left + cascaderRowPad
	right := p.Rc.Right - (cascaderRowPad + 16)
	if c.multiple {
		last := r.path[len(r.path)-1]
		box := xc.RECT{
			Left:   x,
			Top:    (p.Rc.Top + p.Rc.Bottom - cascaderCheckSize) / 2,
			Right:  x + cascaderCheckSize,
			Bottom: (p.Rc.Top+p.Rc.Bottom-cascaderCheckSize)/2 + cascaderCheckSize,
		}
		cascaderPaintCheckbox(p, t, box, c.checkState[last])
		x = box.Right + 8
		right = p.Rc.Right - cascaderRowPad
	}
	for i, n := range r.path {
		if i > 0 {
			w := xui.TextWidth(c.separator, f)
			if x >= right {
				break
			}
			r2 := xc.RECTF{Left: float32(x), Top: float32(p.Rc.Top) - textVDy(c.separator),
				Bottom: float32(p.Rc.Bottom) - textVDy(c.separator)}
			r2.Right = cascaderMinF32(float32(x)+float32(w)+2, float32(right))
			p.TextF(c.separator, &r2, t.MutedForeground,
				xcc.TextAlignFlag_Left|xcc.TextAlignFlag_Vcenter|xcc.TextFormatFlag_NoWrap)
			x += w
		}
		label := cascaderLabel(n)
		w := xui.TextWidth(label, f)
		if x >= right {
			break
		}
		fore := t.MutedForeground
		if i == len(r.path)-1 {
			fore = t.PopoverForeground
		}
		if n != nil && n.Disabled {
			fore = fore.Mix(t.Popover, 0.5)
		}
		r2 := xc.RECTF{Left: float32(x), Top: float32(p.Rc.Top) - textVDy(label),
			Bottom: float32(p.Rc.Bottom) - textVDy(label)}
		r2.Right = cascaderMinF32(float32(x)+float32(w)+2, float32(right))
		p.TextF(label, &r2, fore,
			xcc.TextAlignFlag_Left|xcc.TextAlignFlag_Vcenter|xcc.TextFormatFlag_NoWrap)
		x += w
	}
	if !c.multiple && c.pathSelected(r.path) {
		iconRC := xc.RECT{
			Left:   p.Rc.Right - (cascaderRowPad + 16),
			Top:    (p.Rc.Top + p.Rc.Bottom - 16) / 2,
			Right:  p.Rc.Right - cascaderRowPad,
			Bottom: (p.Rc.Top + p.Rc.Bottom + 16) / 2,
		}
		p.Icon(icons.IconCheck, &iconRC, t.PopoverForeground, 2)
	}
}

func (c *Cascader) pathSelected(path []*cascaderNode) bool {
	sel := c.selectedNodes()
	if len(path) == 0 || len(path) != len(sel) {
		return false
	}
	for i := range path {
		if path[i] != sel[i] {
			return false
		}
	}
	return true
}

func (c *Cascader) redrawColumns() {
	for _, col := range c.cols {
		for _, r := range col.rows {
			if r.ele != nil {
				r.ele.Redraw(false)
			}
		}
	}
}

func (c *Cascader) redrawColumn(depth int32) {
	if depth < 0 || int(depth) >= len(c.cols) {
		return
	}
	for _, r := range c.cols[depth].rows {
		if r.ele != nil {
			r.ele.Redraw(false)
		}
	}
}

func (c *Cascader) redrawRow(depth, idx int32) {
	if depth < 0 || int(depth) >= len(c.cols) || idx < 0 {
		return
	}
	col := c.cols[depth]
	if int(idx) >= len(col.rows) {
		return
	}
	if r := col.rows[idx]; r != nil && r.ele != nil {
		r.ele.Redraw(false)
	}
}

// ===== 纯助手 =====

func cascaderLabel(n *cascaderNode) string {
	if n == nil {
		return ""
	}
	if n.Text != "" {
		return n.Text
	}
	return n.Value
}

func cascaderIndex(list []*cascaderNode, n *cascaderNode) int {
	for i, it := range list {
		if it == n {
			return i
		}
	}
	return -1
}

// cascaderResolve 按 values 逐层匹配节点; 任一层匹配不上返回 nil。
func cascaderResolve(nodes []*CascaderNode, values []string) []*CascaderNode {
	if len(values) == 0 {
		return nil
	}
	out := make([]*CascaderNode, 0, len(values))
	list := nodes
	for _, v := range values {
		var found *CascaderNode
		for _, n := range list {
			if n != nil && n.Value == v {
				found = n
				break
			}
		}
		if found == nil {
			return nil
		}
		out = append(out, found)
		list = found.Children
	}
	return out
}

func cascaderPathValues(path []*CascaderNode) []string {
	out := make([]string, 0, len(path))
	for _, n := range path {
		if n == nil {
			continue
		}
		out = append(out, n.Value)
	}
	return out
}

func cascaderPathEnabled(path []*cascaderNode) bool {
	for _, n := range path {
		if n == nil || n.Disabled {
			return false
		}
	}
	return len(path) > 0
}

// cascaderColumnWidth 按该列最长文字量列宽: 左侧内距 6, 右侧内距 6 + 图标 16,
// 再给滚动条留 12, 夹在 160~240。
func cascaderColumnWidth(nodes []*CascaderNode) int32 {
	t := xui.Current()
	f := xui.FontHandle(t.FontDefault)
	max := int32(0)
	for _, n := range nodes {
		w := xui.TextWidth(cascaderLabel(n), f)
		if w > max {
			max = w
		}
	}
	w := max + cascaderRowPad + (cascaderRowPad + 16) + 12
	if w < cascaderMinColW {
		w = cascaderMinColW
	}
	if w > cascaderMaxColW {
		w = cascaderMaxColW
	}
	return w
}

// cascaderSearch 返回匹配的路径(默认叶子; changeOnSelect 时另外包含自身匹配的父项)。
// 匹配口径同 antd: 路径任一段文字包含关键词(不区分大小写)。
func cascaderSearch(nodes []*CascaderNode, query string, limit int, includeParents bool) [][]*cascaderNode {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" || limit <= 0 {
		return nil
	}
	out := make([][]*cascaderNode, 0, limit)
	var walk func(list []*CascaderNode, path []*cascaderNode) bool
	walk = func(list []*CascaderNode, path []*cascaderNode) bool {
		for _, n := range list {
			// 禁用节点的整棵子树都不可选(antd 同): 搜索结果里也不出现。
			if n == nil || n.Disabled {
				continue
			}
			p := append(path, n)
			pathMatch := cascaderPathMatch(p, q)
			selfMatch := strings.Contains(strings.ToLower(cascaderLabel(n)), q)
			if len(n.Children) == 0 {
				if pathMatch {
					out = append(out, append([]*cascaderNode(nil), p...))
					if len(out) >= limit {
						return false
					}
				}
			} else if includeParents && selfMatch {
				out = append(out, append([]*cascaderNode(nil), p...))
				if len(out) >= limit {
					return false
				}
			}
			if len(n.Children) > 0 {
				if !walk(n.Children, p) {
					return false
				}
			}
		}
		return true
	}
	walk(nodes, nil)
	return out
}

func cascaderPathMatch(path []*cascaderNode, q string) bool {
	for _, n := range path {
		if strings.Contains(strings.ToLower(cascaderLabel(n)), q) {
			return true
		}
	}
	return false
}

func cascaderInRect(rc xc.RECT, x, y int32) bool {
	return x >= rc.Left && x < rc.Right && y >= rc.Top && y < rc.Bottom
}

func cascaderMinF32(a, b float32) float32 {
	if a < b {
		return a
	}
	return b
}
