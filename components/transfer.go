package ui

import (
	"fmt"
	"strings"

	"github.com/twgh/xcgui/drawx"
	"github.com/twgh/xcgui/wapi"
	"github.com/twgh/xcgui/widget"
	"github.com/twgh/xcgui/window"
	"github.com/twgh/xcgui/xc"
	"github.com/twgh/xcgui/xcc"
	"github.com/twgh/xui"
	"github.com/twgh/xui/icons"
)

// Transfer 几何规格(逻辑像素), 视觉对齐 shadcn 的 Card / Checkbox / Input / Button 口径:
// 两栏等宽 + 中间 32 宽操作列(间距 12); 栏内边距 8; 标题行 32; 搜索框 28;
// 列表行 32; 复选框 16; 分页页脚 28; 默认总高 320。
const (
	transferDefaultH     int32 = 320
	transferGap          int32 = 12
	transferPanePad      int32 = 8
	transferHeaderH      int32 = 32
	transferSearchH      int32 = 28
	transferSearchGap    int32 = 6
	transferSearchOutset int32 = 2 // 搜索框相对行内容(复选框 / 计数)左右外扩量
	transferRowH         int32 = 32
	transferRowPad       int32 = 8
	transferCheckSize    int32 = 16
	transferCheckGap     int32 = 8
	transferActionSize   int32 = 32
	transferActionGap    int32 = 8
	transferFooterH      int32 = 28
	transferFooterGap    int32 = 4
	transferPagerBtn     int32 = 24
	transferRemoveSize   int32 = 24
	transferScrollW      int32 = 6  // 滑块宽(可拖拽)
	transferScrollHitW   int32 = 10 // 滚动条命中区宽(贴列表右缘)
	transferScrollMinH   int32 = 24
)

// TransferItem 是穿梭框条目(对应 antd Transfer 的 dataSource 记录):
// Key 唯一标识(必填), Label 是显示文字, Disabled 表示单项禁用(不可选 / 不可移动 / 不参与全选).
type TransferItem struct {
	Key      string
	Label    string
	Disabled bool
}

// TransferDirection 是穿梭框的栏方向(对应 antd direction 的 'left' / 'right').
type TransferDirection int

const (
	TransferLeft  TransferDirection = iota // 源列表(左栏)
	TransferRight                          // 目标列表(右栏)
)

// String 返回方向名("left" / "right").
func (d TransferDirection) String() string {
	if d == TransferRight {
		return "right"
	}
	return "left"
}

// transferCheckState 是复选框三态.
const (
	transferCheckNone uint8 = iota
	transferCheckPartial
	transferCheckChecked
)

// transferHitKind 是命中目标类型.
type transferHitKind int

const (
	transferHitNone transferHitKind = iota
	transferHitSelectAll
	transferHitRow
	transferHitRemove
	transferHitAction
	transferHitPagerPrev
	transferHitPagerNext
	transferHitScrollbar
	transferHitSearch
)

// transferHit 是一次命中测试的结果. index 对行/移除钮是过滤后列表下标(含分页前),
// 对分页钮是目标方向.
type transferHit struct {
	kind  transferHitKind
	side  TransferDirection
	index int
	key   string
}

// transferLayout 是一次布局计算的结果(绘制与命中测试共用同一套矩形).
type transferLayout struct {
	root      xc.RECT
	pane      [2]xc.RECT // 栏分配区(含贴边 1px)
	box       [2]xc.RECT // 栏绘制区(内缩 1px, 描边完整落在客户区内)
	header    [2]xc.RECT
	checkBox  [2]xc.RECT // 16×16 全选复选框
	title     [2]xc.RECT
	count     [2]xc.RECT
	searchBox [2]xc.RECT
	searchIco [2]xc.RECT
	edit      [2]xc.RECT
	list      [2]xc.RECT
	footer    [2]xc.RECT
	pagerPrev [2]xc.RECT
	pagerNext [2]xc.RECT
	pagerText [2]xc.RECT
	actRight  xc.RECT // 右移按钮(上)
	actLeft   xc.RECT // 左移按钮(下; oneWay 为空)
}

// TransferOption 穿梭框配置项, 构造时传入.
type TransferOption func(*Transfer)

// WithTransferItems 设置数据源.
func WithTransferItems(items []TransferItem) TransferOption {
	return func(t *Transfer) { t.items = append([]TransferItem(nil), items...) }
}

// WithTransferTargetKeys 设置初始目标栏键集合(右栏顺序按该切片顺序).
func WithTransferTargetKeys(keys []string) TransferOption {
	return func(t *Transfer) { t.target = append([]string(nil), keys...) }
}

// WithTransferTitles 设置左右标题(默认 "源列表" / "目标列表").
func WithTransferTitles(left, right string) TransferOption {
	return func(t *Transfer) { t.titles = [2]string{left, right} }
}

// WithTransferItemUnit 设置计数单位: 条目数 ≤ 1 用 itemUnit, 否则 itemsUnit(默认 "项" / "项").
func WithTransferItemUnit(itemUnit, itemsUnit string) TransferOption {
	return func(t *Transfer) { t.itemUnit, t.itemsUnit = itemUnit, itemsUnit }
}

// WithTransferNotFound 设置空态文字(默认 "暂无数据").
func WithTransferNotFound(text string) TransferOption {
	return func(t *Transfer) { t.notFound = text }
}

// WithTransferSearchPlaceholder 设置搜索框占位文字(默认 "请输入搜索内容").
func WithTransferSearchPlaceholder(s string) TransferOption {
	return func(t *Transfer) { t.searchPlaceholder = s }
}

// WithTransferSearch 启用双栏搜索框; 不传参默认开启, 传 false 关闭.
func WithTransferSearch(on ...bool) TransferOption {
	return func(t *Transfer) {
		t.search = true
		if len(on) > 0 {
			t.search = on[0]
		}
	}
}

// TransferFilter 自定义搜索匹配: input 是原始搜索词(非空), item 是条目, dir 是所在栏;
// 返回 true 表示可见. 默认匹配 Label 不区分大小写包含(去首尾空白).
type TransferFilter func(input string, item TransferItem, dir TransferDirection) bool

// WithTransferFilter 替换默认搜索匹配.
func WithTransferFilter(fn TransferFilter) TransferOption {
	return func(t *Transfer) { t.filter = fn }
}

// WithTransferOneWay 单向模式: 右栏行尾显示移除钮、无复选框 / 无全选; 只保留右移按钮.
func WithTransferOneWay() TransferOption {
	return func(t *Transfer) { t.oneWay = true }
}

// WithTransferPagination 开启分页: 不传 = 每页 10 条, 传值按该页大小(≤0 关闭).
func WithTransferPagination(pageSize ...int) TransferOption {
	return func(t *Transfer) {
		t.pageSize = 10
		if len(pageSize) > 0 {
			if pageSize[0] <= 0 {
				t.pageSize = 0
			} else {
				t.pageSize = pageSize[0]
			}
		}
	}
}

// WithTransferShowSelectAll 控制表头全选复选框(默认 true).
func WithTransferShowSelectAll(on bool) TransferOption {
	return func(t *Transfer) { t.showSelectAll = on }
}

// WithTransferHeight 设置默认高度(仅构造参数 cy ≤ 0 时生效; 默认 320).
func WithTransferHeight(h int32) TransferOption {
	return func(t *Transfer) { t.height = h }
}

// WithTransferDisabled 初始整体禁用.
func WithTransferDisabled() TransferOption {
	return func(t *Transfer) { t.disabled = true }
}

// WithTransferInvalid 初始校验失败态(两栏边框换 Destructive).
func WithTransferInvalid() TransferOption {
	return func(t *Transfer) { t.invalid = true }
}

// WithTransferOnChange 注册移动回调(targetKeys 为移动后的完整目标键; dir 是移动方向;
// moveKeys 是本次移动的键).
func WithTransferOnChange(fn func(targetKeys []string, dir TransferDirection, moveKeys []string)) TransferOption {
	return func(t *Transfer) {
		if fn != nil {
			t.changes = append(t.changes, fn)
		}
	}
}

// WithTransferOnSelectChange 注册选中变化回调(源栏选中在前, 目标栏选中在后).
func WithTransferOnSelectChange(fn func(sourceSelected, targetSelected []string)) TransferOption {
	return func(t *Transfer) {
		if fn != nil {
			t.selectChanges = append(t.selectChanges, fn)
		}
	}
}

// WithTransferOnSearch 注册搜索词变化回调(用户输入 / Esc 清空时触发; 程序化 SetSearchValue 不触发).
func WithTransferOnSearch(fn func(dir TransferDirection, value string)) TransferOption {
	return func(t *Transfer) {
		if fn != nil {
			t.searches = append(t.searches, fn)
		}
	}
}

// Transfer 双栏穿梭框: 左栏源列表 + 中间移动按钮 + 右栏目标列表.
//
// 形态是单个自绘 Element(两栏 / 行 / 复选框 / 操作钮 / 分页页脚全在 paint 里画),
// 搜索框里的文字输入用两个原生 Edit 子元素承载(输入法 / 选区 / 光标白拿); 不缓存主题色,
// 每次绘制实时取 xui.Current(). 行悬停 / 按钮悬停走 xui.HoverItem(150ms 过渡).
//
// 交互语义(对齐 antd Transfer, 视觉按 shadcn):
//   - 行点击切换勾选; Shift+点击在过滤后的可见列表内做区间选择;
//   - 表头三态全选只统计过滤后可见且未禁用的项, 被过滤隐藏的选中保留;
//   - 中间操作钮: 上 ChevronRight 右移(新移入键前置到 targetKeys), 下 ChevronLeft 左移;
//     仅在对应侧有选中且未禁用项时可点;
//   - 移动后清空该侧选中, 回调顺序: 清选中 → OnSelectChange → OnChange;
//   - 单向模式: 右栏行尾移除钮(无复选框 / 无全选), 只保留右移钮;
//   - 搜索: 两栏独立过滤, 默认大小写不敏感包含 Label, 过滤不清选中; Esc 清空;
//   - 分页: 两栏独立页码, 每页页脚简单分页器;
//   - 键盘: 根元素是 Tab 站点(键盘挂窗口级, 同 DESIGN 第八节 152), ↑↓ 移聚焦行、Home/End
//     首尾、←→ 切栏、Space 切勾选、Enter 移动、Ctrl+A 全选当前栏可见可用项、PageUp/Down 翻页滚动;
//   - 整体禁用: 所有图层 50% 透明(ScaleAlpha 与宿主底混合), 不可交互, 搜索 Edit 一并禁用.
//
// 数据: 左栏按 items 顺序展示不在 targetKeys 里的项, 右栏按 targetKeys 顺序展示 items 里存在的项;
// targetKeys 里不存在于 items 的键在右栏忽略(内部保留). 组件内部持有 targetKeys / 选中集合,
// 用户交互后先更新内部状态再回调; SetTargetKeys / SetSelectedKeys / SetSearchValue 等程序化
// 写入不触发回调.
type Transfer struct {
	*widget.Element

	items     []TransferItem
	index     map[string]int // key -> items 下标(首个同键生效)
	target    []string       // targetKeys(目标栏顺序)
	targetSet map[string]bool
	selLeft   map[string]bool
	selRight  map[string]bool

	titles            [2]string
	itemUnit          string
	itemsUnit         string
	notFound          string
	searchPlaceholder string
	search            bool
	filter            TransferFilter
	oneWay            bool
	pageSize          int
	showSelectAll     bool
	height            int32
	disabled          bool
	invalid           bool

	queries       [2]string
	edits         [2]*widget.Edit
	editRc        [2]xc.RECT
	searchFocused [2]bool
	suppressEdit  bool
	scroll        [2]int32
	pages         [2]int

	focusSide  TransferDirection
	focusIdx   [2]int // 过滤后列表下标(-1 无)
	hover      transferHit
	pressed    transferHit
	dragScroll int // 正在拖滚动条的栏(0/1; -1 = 无)
	dragGrab   int32
	shift      struct {
		valid bool
		side  TransferDirection
		key   string
	}

	filtered    [2][]TransferItem
	filterDirty bool
	filterReady bool

	changes       []func(targetKeys []string, dir TransferDirection, moveKeys []string)
	selectChanges []func(sourceSelected, targetSelected []string)
	searches      []func(dir TransferDirection, value string)
}

// NewTransfer 创建穿梭框. cx ≤ 0 宽度铺满父级(Fill); cy ≤ 0 用默认高度 320(或 WithTransferHeight).
func NewTransfer(x, y, cx, cy int32, hParent int, opts ...TransferOption) *Transfer {
	t := &Transfer{
		titles:            [2]string{"源列表", "目标列表"},
		itemUnit:          "项",
		itemsUnit:         "项",
		notFound:          "暂无数据",
		searchPlaceholder: "请输入搜索内容",
		showSelectAll:     true,
		height:            transferDefaultH,
		focusSide:         TransferLeft,
		dragScroll:        -1,
	}
	t.focusIdx = [2]int{-1, -1}
	for _, o := range opts {
		o(t)
	}
	if t.height <= 0 {
		t.height = transferDefaultH
	}
	if cy <= 0 {
		cy = t.height
	}
	ele := widget.NewElement(x, y, cx, cy, hParent)
	if ele == nil {
		return nil
	}
	t.Element = ele
	t.buildIndex()
	t.setTargetInternal(t.target)
	t.selLeft = map[string]bool{}
	t.selRight = map[string]bool{}
	t.syncSelection()
	t.markFilterDirty()

	ele.EnableBkTransparent(true)
	ele.EnableDrawBorder(false)
	ele.EnableFocus(true)
	ele.EnableSwitchFocus(true)
	xc.XEle_EnableDrawFocus(ele.Handle, false)
	ele.EnableEvent_XE_MOUSEWHEEL(true)
	ele.SetCursor(controlCursor(t.disabled))
	if cx <= 0 {
		ele.LayoutItem_SetWidth(xcc.Layout_Size_Fill, 0)
	} else {
		ele.LayoutItem_SetWidth(xcc.Layout_Size_Fixed, cx)
	}
	ele.LayoutItem_SetHeight(xcc.Layout_Size_Fixed, cy)

	if t.search {
		t.buildEdits()
	}

	ele.AddEvent_Paint(t.onPaint)
	ele.AddEvent_MouseMove(func(hEle int, nFlags int, pPt *xc.POINT, pbHandled *bool) int {
		if t.disabled {
			return 0
		}
		if t.dragScroll >= 0 {
			t.dragScrollTo(TransferDirection(t.dragScroll), pPt.Y)
			t.Redraw(false)
			return 0
		}
		h := t.hitAt(pPt.X, pPt.Y)
		if h != t.hover {
			t.hover = h
			t.Redraw(false)
		}
		return 0
	})
	ele.AddEvent_MouseLeave(func(hEle, hEleStay int, pbHandled *bool) int {
		if t.dragScroll >= 0 {
			return 0 // 拖拽中(已捕获鼠标)不清悬停/按下
		}
		if t.hover.kind != transferHitNone || t.pressed.kind != transferHitNone {
			t.hover = transferHit{}
			t.pressed = transferHit{}
			t.Redraw(false)
		}
		return 0
	})
	down := func(hEle int, nFlags int, pPt *xc.POINT, pbHandled *bool) int {
		if t.disabled {
			return 0
		}
		xui.NotePointerPress()
		h := t.hitAt(pPt.X, pPt.Y)
		if h.kind == transferHitScrollbar {
			t.pressed = transferHit{}
			t.hover = h
			t.beginScrollDrag(h.side, pPt.Y)
			t.Redraw(false)
			return 0
		}
		// 点在搜索框里不要抢焦点: 子 Edit 自己会拿到焦点, 这里再 ele.SetFocus() 会把
		// 焦点从 Edit 抢回根元素(随后键入的字没人收); 点图标区由抬起时 activate 聚焦 Edit.
		if h.kind != transferHitSearch {
			ele.SetFocus()
		}
		t.pressed = h
		if t.hover != h {
			t.hover = h
		}
		t.Redraw(false)
		return 0
	}
	ele.AddEvent_LButtonDown(down)
	// 快速连点同一位置时, 第 2 / 4... 次按下的窗口消息是 WM_LBUTTONDBLCLK,
	// xcgui 不会派发 LButtonDown(同 Pagination / Input 的处理): 按下逻辑必须共用.
	ele.AddEvent_LButtonDBClick(down)
	ele.AddEvent_LButtonUp(func(hEle int, nFlags int, pPt *xc.POINT, pbHandled *bool) int {
		if t.dragScroll >= 0 {
			t.endScrollDrag()
			t.Redraw(false)
			return 0
		}
		if t.disabled {
			t.pressed = transferHit{}
			return 0
		}
		hit := t.hitAt(pPt.X, pPt.Y)
		idx := t.pressed
		t.pressed = transferHit{}
		if idx.kind != transferHitNone && idx == hit {
			t.activate(idx, wapi.GetAsyncKeyState(xcc.VK_Shift) < 0)
		}
		t.Redraw(false)
		return 0
	})
	ele.AddEvent_MouseWheel(func(hEle int, nFlags int, pPt *xc.POINT, pbHandled *bool) int {
		delta := int32(int16(uint16(nFlags >> 16)))
		if delta == 0 {
			return 0
		}
		// XE_MOUSEWHEEL 回调里的 pPt 是**屏幕物理坐标**(WM_MOUSEWHEEL 的 lParam),
		// 不是元素内逻辑坐标(见 DESIGN 第八节 247); 先换算再按栏命中.
		lx, ly, ok := transferWheelLocal(hEle, pPt)
		if !ok {
			lx, ly = pPt.X, pPt.Y
		}
		lc := t.layout()
		side := -1
		if transferPointIn(lc.pane[0], lx, ly) {
			side = 0
		} else if transferPointIn(lc.pane[1], lx, ly) {
			side = 1
		}
		if side < 0 {
			// 指针在操作列 / 两栏间隙: 交回外层滚动容器
			if t.forwardWheel(delta) {
				*pbHandled = true
			}
			return 0
		}
		step := transferRowH * 3
		old := t.scroll[side]
		if delta > 0 {
			t.scroll[side] = old - step
		} else {
			t.scroll[side] = old + step
		}
		t.clampScrollSide(TransferDirection(side))
		if t.scroll[side] != old {
			t.Redraw(false)
			*pbHandled = true
			return 0
		}
		// 列表已滚到边界或内容不足: 根元素开了 XE_MOUSEWHEEL, 框架不会再把滚轮冒泡给
		// 外层 ScrollArea(LayoutFrame), 这里手动转发一档(3 行 = 60px), 否则指针停在
		// 穿梭框上时整个页面滚不动.
		if t.forwardWheel(delta) {
			*pbHandled = true
		}
		return 0
	})
	ele.AddEvent_Size(func(hEle int, nFlags xcc.AdjustLayout_, nAdjustNo uint32, pbHandled *bool) int {
		t.syncEdits()
		return 0
	})
	ele.AddEvent_SetFocus(func(hEle int, pbHandled *bool) int {
		if t.focusIdx[t.focusSide] < 0 || t.focusIdx[t.focusSide] >= len(t.filteredItems(t.focusSide)) {
			t.focusFirstEnabled(t.focusSide)
		}
		if idx := t.focusIdx[t.focusSide]; idx >= 0 {
			t.ensureVisible(t.focusSide, idx)
		}
		t.Redraw(false)
		return 0
	})
	ele.AddEvent_KillFocus(func(hEle int, pbHandled *bool) int {
		t.Redraw(false)
		return 0
	})
	// 键盘处理必须挂在窗口级: 根元素开了 EnableSwitchFocus(Tab 才能进入)后, 框架会把
	// 方向键当"切换焦点"在元素 KeyDown 之前执行 —— 窗口 KeyDown 先于元素派发且此时
	// 焦点还正确, 按"当前焦点是不是根元素"分派并置 pbHandled(同 Pagination / DESIGN 152).
	if hWindow := xui.HostWindowOf(ele.Handle); hWindow != 0 {
		if w := window.NewByHandle(hWindow); w != nil {
			id := w.AddEvent_KeyDown(func(hWin int, wParam, lParam uintptr, pbHandled *bool) int {
				if xc.XWnd_GetFocusEle(hWin) != ele.Handle {
					return 0
				}
				return t.onKeyDown(wParam, pbHandled)
			})
			ele.AddEvent_Destroy(func(hEle int, pbHandled *bool) int {
				if t.dragScroll >= 0 {
					xc.XEle_SetCapture(hEle, false)
					t.dragScroll = -1
				}
				if id > 0 {
					if xc.XC_IsHXCGUI(hWindow, xcc.XC_WINDOW) {
						w.RemoveEvent(xcc.WM_KEYDOWN, id)
					}
					id = 0
				}
				return 0
			})
		}
	}
	xui.OnThemeChangeFor(ele.Handle, func(th *xui.Theme) { t.applyTheme(th) })
	t.applyTheme(xui.Current())
	t.syncEdits()
	if t.disabled {
		t.SetDisabled(true)
	}
	xui.AttachWindow(ele.Handle, true)
	return t
}

// buildEdits 建两个透明原生 Edit 承载搜索框文字(壳体由父级 paint 画).
func (t *Transfer) buildEdits() {
	for i := 0; i < 2; i++ {
		side := TransferDirection(i)
		e := widget.NewEdit(0, 0, 0, transferSearchH-2, t.Handle)
		if e == nil {
			continue
		}
		e.EnableBkTransparent(true)
		e.EnableDrawBorder(false).EnableDrawFocus(false)
		e.EnableAutoSelAll(false)
		e.SetBorderSize(0, 0, 0, 0)
		e.SetTextAlign(xcc.Edit_TextAlign_Flag_Left | xcc.Edit_TextAlign_Flag_Center_V)
		e.SetDefaultText(t.searchPlaceholder)
		edit := e
		e.AddEvent_Edit_Changed(func(hEle int, pbHandled *bool) int {
			if t.suppressEdit {
				return 0
			}
			t.onEditChanged(side, edit.GetText())
			return 0
		})
		e.AddEvent_KeyDown(func(hEle int, wParam, lParam uintptr, pbHandled *bool) int {
			if wParam == xcc.VK_Esc {
				if t.SearchValue(side) != "" {
					t.clearSearchByUser(side)
				}
				*pbHandled = true
			}
			return 0
		})
		e.AddEvent_SetFocus(func(hEle int, pbHandled *bool) int {
			t.searchFocused[side] = true
			t.Redraw(false)
			return 0
		})
		e.AddEvent_KillFocus(func(hEle int, pbHandled *bool) int {
			t.searchFocused[side] = false
			t.Redraw(false)
			return 0
		})
		t.edits[i] = e
	}
}

// ===== 选项 / 运行时方法 =====

// Items 返回数据源副本.
func (t *Transfer) Items() []TransferItem {
	if t == nil {
		return nil
	}
	return append([]TransferItem(nil), t.items...)
}

// SetItems 替换数据源(程序化, 不回调). targetKeys 保持原样(右栏只显示 items 里存在的键);
// 选中集合按左右栏存在且未禁用收敛; 页码与滚动夹回有效范围.
func (t *Transfer) SetItems(items []TransferItem) *Transfer {
	if t == nil {
		return t
	}
	t.items = append([]TransferItem(nil), items...)
	t.buildIndex()
	t.syncSelection()
	t.resetShift()
	t.markFilterDirty()
	t.clampScrolls()
	t.redraw()
	return t
}

// TargetKeys 返回目标栏键集合副本(按右栏顺序).
func (t *Transfer) TargetKeys() []string {
	if t == nil {
		return nil
	}
	return append([]string(nil), t.target...)
}

// SetTargetKeys 程序化设置目标栏键集合(不触发回调; 去重保序; 选中集合按新栏成员收敛).
func (t *Transfer) SetTargetKeys(keys []string) *Transfer {
	if t == nil {
		return t
	}
	t.setTargetInternal(keys)
	t.syncSelection()
	t.resetShift()
	t.markFilterDirty()
	t.clampScrolls()
	t.redraw()
	return t
}

// SourceSelectedKeys 返回源栏当前选中键(按源栏顺序; 副本).
func (t *Transfer) SourceSelectedKeys() []string {
	if t == nil {
		return nil
	}
	return t.selectedKeysOf(TransferLeft)
}

// TargetSelectedKeys 返回目标栏当前选中键(按目标栏顺序; 副本; 单向模式恒空).
func (t *Transfer) TargetSelectedKeys() []string {
	if t == nil {
		return nil
	}
	return t.selectedKeysOf(TransferRight)
}

// SetSelectedKeys 程序化设置左右选中键(不触发回调; 不存在 / 禁用 / 不在对应栏的键忽略;
// 单向模式忽略目标栏选中).
func (t *Transfer) SetSelectedKeys(source, target []string) *Transfer {
	if t == nil {
		return t
	}
	t.ensureIndex()
	t.selLeft = map[string]bool{}
	t.selRight = map[string]bool{}
	for _, k := range source {
		idx, ok := t.index[k]
		if !ok {
			continue
		}
		it := t.items[idx]
		if it.Disabled || t.isTarget(k) {
			continue
		}
		t.selLeft[k] = true
	}
	if !t.oneWay {
		for _, k := range target {
			idx, ok := t.index[k]
			if !ok {
				continue
			}
			it := t.items[idx]
			if it.Disabled || !t.isTarget(k) {
				continue
			}
			t.selRight[k] = true
		}
	}
	t.resetShift()
	t.redraw()
	return t
}

// SearchValue 返回某一栏当前搜索词.
func (t *Transfer) SearchValue(dir TransferDirection) string {
	if t == nil || (dir != TransferLeft && dir != TransferRight) {
		return ""
	}
	return t.queries[dir]
}

// SetSearchValue 程序化设置某一栏搜索词并立即过滤(不触发 OnSearch; 页码归 1、滚动归顶).
func (t *Transfer) SetSearchValue(dir TransferDirection, s string) *Transfer {
	if t == nil || (dir != TransferLeft && dir != TransferRight) {
		return t
	}
	t.queries[dir] = s
	if e := t.edits[dir]; e != nil {
		t.suppressEdit = true
		e.SetText(s)
		t.suppressEdit = false
	}
	t.pages[dir] = 1
	t.scroll[dir] = 0
	t.focusIdx[dir] = -1
	t.resetShift()
	t.markFilterDirty()
	t.redraw()
	return t
}

// SetDisabled 整体禁用 / 启用(50% 透明、不可交互、不进 Tab, 搜索 Edit 一并禁用).
func (t *Transfer) SetDisabled(v bool) *Transfer {
	if t == nil {
		return t
	}
	t.disabled = v
	if t.Element != nil {
		t.Enable(!v)
		t.EnableFocus(!v)
		t.EnableSwitchFocus(!v)
		t.SetCursor(controlCursor(v))
		if v {
			t.hover = transferHit{}
			t.pressed = transferHit{}
		}
	}
	for _, e := range t.edits {
		if e != nil {
			e.Enable(!v)
		}
	}
	t.applyTheme(xui.Current())
	t.redraw()
	return t
}

// Disabled 返回是否整体禁用.
func (t *Transfer) Disabled() bool { return t == nil || t.disabled }

// SetInvalid 设置 / 清除校验失败态(两栏边框换 Destructive).
func (t *Transfer) SetInvalid(v bool) *Transfer {
	if t == nil {
		return t
	}
	if t.invalid == v {
		return t
	}
	t.invalid = v
	t.redraw()
	return t
}

// Invalid 返回是否校验失败态.
func (t *Transfer) Invalid() bool { return t != nil && t.invalid }

// OnChange 注册移动回调(nil 安全, 传 nil 清空? 忽略 nil 并追加).
func (t *Transfer) OnChange(fn func(targetKeys []string, dir TransferDirection, moveKeys []string)) *Transfer {
	if t == nil {
		return t
	}
	if fn == nil {
		t.changes = nil
		return t
	}
	t.changes = append(t.changes, fn)
	return t
}

// OnSelectChange 注册选中变化回调.
func (t *Transfer) OnSelectChange(fn func(sourceSelected, targetSelected []string)) *Transfer {
	if t == nil {
		return t
	}
	if fn == nil {
		t.selectChanges = nil
		return t
	}
	t.selectChanges = append(t.selectChanges, fn)
	return t
}

// OnSearch 注册搜索词变化回调.
func (t *Transfer) OnSearch(fn func(dir TransferDirection, value string)) *Transfer {
	if t == nil {
		return t
	}
	if fn == nil {
		t.searches = nil
		return t
	}
	t.searches = append(t.searches, fn)
	return t
}

// FieldValue 实现 FieldValueProvider: 目标栏键用 "," 连接.
func (t *Transfer) FieldValue() string {
	if t == nil {
		return ""
	}
	return strings.Join(t.TargetKeys(), ",")
}

// SetFieldState 实现 FieldControl: 级联校验失败 / 禁用态.
func (t *Transfer) SetFieldState(invalid, disabled bool) {
	if t == nil {
		return
	}
	t.SetInvalid(invalid)
	t.SetDisabled(disabled)
}

// FieldDisabled 实现 FieldControl.
func (t *Transfer) FieldDisabled() bool { return t == nil || t.disabled }

// ===== 内部状态 =====

func (t *Transfer) buildIndex() {
	t.index = make(map[string]int, len(t.items))
	for i := range t.items {
		if _, ok := t.index[t.items[i].Key]; !ok {
			t.index[t.items[i].Key] = i
		}
	}
}

func (t *Transfer) ensureIndex() {
	if t.index == nil {
		t.buildIndex()
	}
}

func (t *Transfer) setTargetInternal(keys []string) {
	seen := make(map[string]bool, len(keys))
	out := make([]string, 0, len(keys))
	for _, k := range keys {
		if seen[k] {
			continue
		}
		seen[k] = true
		out = append(out, k)
	}
	t.target = out
	t.targetSet = seen
}

func (t *Transfer) isTarget(key string) bool {
	if t.targetSet == nil {
		for _, k := range t.target {
			if k == key {
				return true
			}
		}
		return false
	}
	return t.targetSet[key]
}

func (t *Transfer) itemByKey(key string) (TransferItem, bool) {
	t.ensureIndex()
	if idx, ok := t.index[key]; ok && idx >= 0 && idx < len(t.items) {
		return t.items[idx], true
	}
	return TransferItem{}, false
}

func (t *Transfer) selMap(side TransferDirection) map[string]bool {
	if side == TransferRight {
		return t.selRight
	}
	return t.selLeft
}

func (t *Transfer) isSelected(side TransferDirection, key string) bool {
	m := t.selMap(side)
	return m != nil && m[key]
}

// syncSelection 按当前栏成员与禁用状态收敛选中集合(程序化, 不回调).
func (t *Transfer) syncSelection() {
	if t.selLeft == nil {
		t.selLeft = map[string]bool{}
	}
	if t.selRight == nil {
		t.selRight = map[string]bool{}
	}
	t.ensureIndex()
	validL := make(map[string]bool, len(t.selLeft))
	for _, it := range t.items {
		if it.Disabled || t.isTarget(it.Key) {
			continue
		}
		validL[it.Key] = true
	}
	for k := range t.selLeft {
		if !validL[k] {
			delete(t.selLeft, k)
		}
	}
	if t.oneWay {
		for k := range t.selRight {
			delete(t.selRight, k)
		}
		return
	}
	validR := make(map[string]bool, len(t.selRight))
	for _, k := range t.target {
		idx, ok := t.index[k]
		if !ok {
			continue
		}
		if !t.items[idx].Disabled {
			validR[k] = true
		}
	}
	for k := range t.selRight {
		if !validR[k] {
			delete(t.selRight, k)
		}
	}
}

// sideItemsAll 返回某一栏的全部条目(不过滤): 左栏按 items 顺序, 右栏按 targetKeys 顺序.
func (t *Transfer) sideItemsAll(side TransferDirection) []TransferItem {
	t.ensureIndex()
	out := make([]TransferItem, 0, len(t.items))
	if side == TransferLeft {
		for _, it := range t.items {
			if t.isTarget(it.Key) {
				continue
			}
			out = append(out, it)
		}
		return out
	}
	for _, k := range t.target {
		if idx, ok := t.index[k]; ok {
			out = append(out, t.items[idx])
		}
	}
	return out
}

// selectedKeysOf 返回某一栏选中键(按栏顺序, 只含存在且未禁用项).
func (t *Transfer) selectedKeysOf(side TransferDirection) []string {
	if t == nil {
		return nil
	}
	if side == TransferRight && t.oneWay {
		return nil
	}
	sel := t.selMap(side)
	if len(sel) == 0 {
		return nil
	}
	out := make([]string, 0, len(sel))
	for _, it := range t.sideItemsAll(side) {
		if it.Disabled {
			continue
		}
		if sel[it.Key] {
			out = append(out, it.Key)
		}
	}
	return out
}

func (t *Transfer) markFilterDirty() { t.filterDirty = true }

func (t *Transfer) matchQuery(it TransferItem, dir TransferDirection) bool {
	raw := t.queries[dir]
	if strings.TrimSpace(raw) == "" {
		return true
	}
	if t.filter != nil {
		return t.filter(raw, it, dir)
	}
	return strings.Contains(strings.ToLower(it.Label), strings.ToLower(strings.TrimSpace(raw)))
}

// ensureFiltered 重建左右栏过滤结果(带缓存; 绘制 / 命中 / 计数共用).
func (t *Transfer) ensureFiltered() {
	if t.filterReady && !t.filterDirty {
		return
	}
	t.filterDirty = false
	t.filterReady = true
	t.ensureIndex()
	left := make([]TransferItem, 0, len(t.items))
	for _, it := range t.items {
		if t.isTarget(it.Key) {
			continue
		}
		if !t.matchQuery(it, TransferLeft) {
			continue
		}
		left = append(left, it)
	}
	right := make([]TransferItem, 0, len(t.target))
	for _, k := range t.target {
		idx, ok := t.index[k]
		if !ok {
			continue
		}
		it := t.items[idx]
		if !t.matchQuery(it, TransferRight) {
			continue
		}
		right = append(right, it)
	}
	t.filtered[TransferLeft] = left
	t.filtered[TransferRight] = right
	t.clampPages()
}

func (t *Transfer) filteredItems(side TransferDirection) []TransferItem {
	t.ensureFiltered()
	if side == TransferRight {
		return t.filtered[TransferRight]
	}
	return t.filtered[TransferLeft]
}

func (t *Transfer) pageCount(side TransferDirection) int {
	n := len(t.filteredItems(side))
	if t.pageSize <= 0 {
		return 1
	}
	pages := (n + t.pageSize - 1) / t.pageSize
	if pages < 1 {
		pages = 1
	}
	return pages
}

func (t *Transfer) pageOf(side TransferDirection) int {
	p := t.pages[side]
	if p < 1 {
		p = 1
	}
	if max := t.pageCount(side); p > max {
		p = max
	}
	t.pages[side] = p
	return p
}

func (t *Transfer) clampPages() {
	for i := 0; i < 2; i++ {
		side := TransferDirection(i)
		if t.pages[i] < 1 {
			t.pages[i] = 1
		}
		if max := t.pageCount(side); t.pages[i] > max {
			t.pages[i] = max
		}
	}
}

// pageStart 返回当前页在过滤后列表里的起始下标.
func (t *Transfer) pageStart(side TransferDirection) int {
	if t.pageSize <= 0 {
		return 0
	}
	p := t.pageOf(side)
	return (p - 1) * t.pageSize
}

// pageItems 返回当前页要渲染的条目切片.
func (t *Transfer) pageItems(side TransferDirection) []TransferItem {
	items := t.filteredItems(side)
	if t.pageSize <= 0 {
		return items
	}
	start := t.pageStart(side)
	if start > len(items) {
		start = len(items)
	}
	end := start + t.pageSize
	if end > len(items) {
		end = len(items)
	}
	return items[start:end]
}

func (t *Transfer) resetShift() { t.shift.valid = false }

func (t *Transfer) redraw() {
	if t == nil || t.Element == nil {
		return
	}
	t.Redraw(false)
}

// ===== 回调 =====

func (t *Transfer) emitChange(keys []string, dir TransferDirection, move []string) {
	for _, fn := range t.changes {
		fn(append([]string(nil), keys...), dir, append([]string(nil), move...))
	}
}

func (t *Transfer) emitSelectChange() {
	if len(t.selectChanges) == 0 {
		return
	}
	src := t.SourceSelectedKeys()
	tgt := t.TargetSelectedKeys()
	for _, fn := range t.selectChanges {
		fn(append([]string(nil), src...), append([]string(nil), tgt...))
	}
}

func (t *Transfer) emitSearch(dir TransferDirection, value string) {
	for _, fn := range t.searches {
		fn(dir, value)
	}
}

// ===== 交互动作 =====

func (t *Transfer) hasEnabledSelection(side TransferDirection) bool {
	for _, it := range t.sideItemsAll(side) {
		if it.Disabled {
			continue
		}
		if t.isSelected(side, it.Key) {
			return true
		}
	}
	return false
}

// actionEnabled 报告某方向移动按钮是否可用(对应侧有选中且未禁用项, 且未整体禁用).
func (t *Transfer) actionEnabled(dir TransferDirection) bool {
	if t == nil || t.disabled {
		return false
	}
	if dir == TransferLeft {
		if t.oneWay {
			return false
		}
		return t.hasEnabledSelection(TransferRight)
	}
	return t.hasEnabledSelection(TransferLeft)
}

// checkState 计算某一栏全选复选框的三态与可用可见项数(只统计当前过滤结果).
func (t *Transfer) checkState(side TransferDirection) (state uint8, enabled int) {
	selected := 0
	for _, it := range t.filteredItems(side) {
		if it.Disabled {
			continue
		}
		enabled++
		if t.isSelected(side, it.Key) {
			selected++
		}
	}
	switch {
	case enabled == 0 || selected == 0:
		return transferCheckNone, enabled
	case selected == enabled:
		return transferCheckChecked, enabled
	default:
		return transferCheckPartial, enabled
	}
}

// toggleRow 切换某一行的勾选. shift=true 时在过滤后的可见列表内做区间选择.
func (t *Transfer) toggleRow(side TransferDirection, idx int, shift bool) {
	if t == nil || t.disabled {
		return
	}
	if t.oneWay && side == TransferRight {
		return
	}
	items := t.filteredItems(side)
	if idx < 0 || idx >= len(items) {
		return
	}
	it := items[idx]
	if it.Disabled {
		return
	}
	sel := t.selMap(side)
	if sel == nil {
		if side == TransferRight {
			t.selRight = map[string]bool{}
			sel = t.selRight
		} else {
			t.selLeft = map[string]bool{}
			sel = t.selLeft
		}
	}
	next := !sel[it.Key]
	changed := false
	apply := func(key string, on bool) {
		if on {
			if !sel[key] {
				sel[key] = true
				changed = true
			}
		} else if sel[key] {
			delete(sel, key)
			changed = true
		}
	}
	anchorIdx := -1
	if shift && t.shift.valid && t.shift.side == side {
		for i := range items {
			if items[i].Key == t.shift.key {
				anchorIdx = i
				break
			}
		}
	}
	if anchorIdx >= 0 {
		lo, hi := anchorIdx, idx
		if lo > hi {
			lo, hi = hi, lo
		}
		for i := lo; i <= hi; i++ {
			if items[i].Disabled {
				continue
			}
			apply(items[i].Key, next)
		}
	} else {
		apply(it.Key, next)
		t.shift.valid = true
		t.shift.side = side
		t.shift.key = it.Key
	}
	if changed {
		t.emitSelectChange()
	}
	t.focusSide = side
	t.focusIdx[side] = idx
	t.redraw()
}

// toggleSelectAll 切换某一栏可见可用项的全选状态(不动被过滤隐藏的选中项).
func (t *Transfer) toggleSelectAll(side TransferDirection) {
	if t == nil || t.disabled {
		return
	}
	if t.oneWay && side == TransferRight {
		return
	}
	state, enabled := t.checkState(side)
	if enabled == 0 {
		return
	}
	sel := t.selMap(side)
	if sel == nil {
		if side == TransferRight {
			t.selRight = map[string]bool{}
			sel = t.selRight
		} else {
			t.selLeft = map[string]bool{}
			sel = t.selLeft
		}
	}
	changed := false
	for _, it := range t.filteredItems(side) {
		if it.Disabled {
			continue
		}
		if state == transferCheckChecked {
			if sel[it.Key] {
				delete(sel, it.Key)
				changed = true
			}
		} else if !sel[it.Key] {
			sel[it.Key] = true
			changed = true
		}
	}
	t.resetShift()
	if changed {
		t.emitSelectChange()
	}
	t.redraw()
}

// moveTo 把源侧选中且未禁用的项移到对侧.
func (t *Transfer) moveTo(dir TransferDirection) bool {
	if t == nil || t.disabled {
		return false
	}
	if dir != TransferLeft && dir != TransferRight {
		return false
	}
	if dir == TransferLeft && t.oneWay {
		return false
	}
	src := TransferLeft
	if dir == TransferLeft {
		src = TransferRight
	}
	// 选中集合已按未禁用收敛, 这里仍过滤一次禁用项(防程序化直接改结构体).
	moveKeys := make([]string, 0, len(t.selMap(src)))
	for _, it := range t.sideItemsAll(src) {
		if it.Disabled {
			continue
		}
		if t.isSelected(src, it.Key) {
			moveKeys = append(moveKeys, it.Key)
		}
	}
	if len(moveKeys) == 0 {
		return false
	}
	var newTarget []string
	if dir == TransferRight {
		newTarget = make([]string, 0, len(moveKeys)+len(t.target))
		newTarget = append(newTarget, moveKeys...)
		newTarget = append(newTarget, t.target...)
	} else {
		move := make(map[string]bool, len(moveKeys))
		for _, k := range moveKeys {
			move[k] = true
		}
		newTarget = make([]string, 0, len(t.target))
		for _, k := range t.target {
			if !move[k] {
				newTarget = append(newTarget, k)
			}
		}
	}
	// 清空源侧选中(antd 清空整侧, 不只移走的键).
	if src == TransferLeft {
		t.selLeft = map[string]bool{}
	} else {
		t.selRight = map[string]bool{}
	}
	t.setTargetInternal(newTarget)
	t.syncSelection()
	t.resetShift()
	t.markFilterDirty()
	t.clampScrolls()
	t.emitSelectChange()
	t.emitChange(t.TargetKeys(), dir, moveKeys)
	t.redraw()
	return true
}

// removeTargetKey 单向模式下移除目标栏单个条目(移回源栏).
func (t *Transfer) removeTargetKey(key string) bool {
	if t == nil || t.disabled {
		return false
	}
	it, ok := t.itemByKey(key)
	if !ok || it.Disabled || !t.isTarget(key) {
		return false
	}
	newTarget := make([]string, 0, len(t.target))
	for _, k := range t.target {
		if k != key {
			newTarget = append(newTarget, k)
		}
	}
	hadSelection := len(t.selRight) > 0
	if hadSelection {
		t.selRight = map[string]bool{}
	}
	t.setTargetInternal(newTarget)
	t.syncSelection()
	t.resetShift()
	t.markFilterDirty()
	t.clampScrolls()
	if hadSelection {
		t.emitSelectChange()
	}
	t.emitChange(t.TargetKeys(), TransferLeft, []string{key})
	t.redraw()
	return true
}

// onEditChanged 用户键入导致搜索词变化.
func (t *Transfer) onEditChanged(side TransferDirection, text string) {
	if t == nil {
		return
	}
	if t.queries[side] == text {
		return
	}
	t.queries[side] = text
	t.pages[side] = 1
	t.scroll[side] = 0
	t.focusIdx[side] = -1
	t.resetShift()
	t.markFilterDirty()
	t.emitSearch(side, text)
	t.redraw()
}

// clearSearchByUser Esc 清空搜索框(回调 OnSearch(dir, "")).
func (t *Transfer) clearSearchByUser(side TransferDirection) {
	if t == nil {
		return
	}
	t.queries[side] = ""
	if e := t.edits[side]; e != nil {
		t.suppressEdit = true
		e.SetText("")
		t.suppressEdit = false
	}
	t.pages[side] = 1
	t.scroll[side] = 0
	t.focusIdx[side] = -1
	t.resetShift()
	t.markFilterDirty()
	t.emitSearch(side, "")
	t.redraw()
}

// activate 响应一次点击命中.
func (t *Transfer) activate(h transferHit, shift bool) {
	switch h.kind {
	case transferHitSelectAll:
		t.toggleSelectAll(h.side)
	case transferHitRow:
		t.toggleRow(h.side, h.index, shift)
	case transferHitRemove:
		t.removeTargetKey(h.key)
	case transferHitAction:
		t.moveTo(h.side)
	case transferHitPagerPrev, transferHitPagerNext:
		delta := -1
		if h.kind == transferHitPagerNext {
			delta = 1
		}
		p := t.pageOf(h.side) + delta
		max := t.pageCount(h.side)
		if p < 1 {
			p = 1
		}
		if p > max {
			p = max
		}
		if p != t.pages[h.side] {
			t.pages[h.side] = p
			t.scroll[h.side] = 0
			t.focusIdx[h.side] = -1
			t.resetShift()
			t.redraw()
		}
	case transferHitSearch:
		if e := t.edits[h.side]; e != nil && !t.disabled {
			e.SetFocus()
		}
	}
}

// ===== 滚动 =====

func (t *Transfer) scrollMetrics(side TransferDirection) (contentH, viewH int32) {
	lc := t.layout()
	viewH = lc.list[side].Bottom - lc.list[side].Top
	if viewH < 0 {
		viewH = 0
	}
	contentH = int32(len(t.pageItems(side))) * transferRowH
	return contentH, viewH
}

// clampScrollSide 把某一栏滚动偏移夹回 [0, max], 返回是否发生变化.
func (t *Transfer) clampScrollSide(side TransferDirection) bool {
	contentH, viewH := t.scrollMetrics(side)
	max := contentH - viewH
	if max < 0 {
		max = 0
	}
	cur := t.scroll[side]
	if cur < 0 {
		cur = 0
	}
	if cur > max {
		cur = max
	}
	if cur == t.scroll[side] {
		return false
	}
	t.scroll[side] = cur
	return true
}

// forwardWheel 把滚轮增量转发给外层滚动容器(ScrollArea / 原生 ScrollView).
func (t *Transfer) forwardWheel(delta int32) bool {
	if t == nil || t.Element == nil {
		return false
	}
	step := int32(60)
	if delta > 0 {
		step = -60
	}
	for p := xc.XWidget_GetParentEle(t.Handle); p != 0; p = xc.XWidget_GetParentEle(p) {
		if !xc.XC_IsHXCGUI(p, xcc.XC_LAYOUT_FRAME) && !xc.XC_IsHXCGUI(p, xcc.XC_SCROLLVIEW) {
			continue
		}
		cur := xc.XSView_GetViewPosV(p)
		xc.XSView_ScrollPosYV(p, cur+step)
		if xc.XSView_GetViewPosV(p) != cur {
			return true
		}
	}
	return false
}

// clampScrolls 把两栏滚动偏移夹回有效范围.
func (t *Transfer) clampScrolls() {
	if t.Element == nil {
		return
	}
	t.clampScrollSide(TransferLeft)
	t.clampScrollSide(TransferRight)
}

// ensureVisible 把聚焦行滚入视口.
func (t *Transfer) ensureVisible(side TransferDirection, filteredIdx int) {
	if t.Element == nil {
		return
	}
	start := t.pageStart(side)
	row := filteredIdx - start
	if row < 0 {
		return
	}
	lc := t.layout()
	viewH := lc.list[side].Bottom - lc.list[side].Top
	if viewH <= 0 {
		return
	}
	contentH := int32(len(t.pageItems(side))) * transferRowH
	top := int32(row) * transferRowH
	bottom := top + transferRowH
	cur := t.scroll[side]
	if cur < 0 {
		cur = 0
	}
	max := contentH - viewH
	if max < 0 {
		max = 0
	}
	if cur > max {
		cur = max
	}
	if top < cur {
		cur = top
	} else if bottom > cur+viewH {
		cur = bottom - viewH
	}
	if cur < 0 {
		cur = 0
	}
	if cur > max {
		cur = max
	}
	t.scroll[side] = cur
}

// ===== 键盘 / 焦点 =====

func (t *Transfer) focusFirstEnabled(side TransferDirection) {
	items := t.filteredItems(side)
	t.focusIdx[side] = -1
	for i := range items {
		if !items[i].Disabled {
			t.focusIdx[side] = i
			return
		}
	}
}

// moveFocus 在聚焦栏的可见行间移动聚焦行(跳过禁用项, 到端点不循环).
func (t *Transfer) moveFocus(delta int) {
	items := t.filteredItems(t.focusSide)
	n := len(items)
	if n == 0 {
		return
	}
	cur := t.focusIdx[t.focusSide]
	if cur < 0 || cur >= n {
		if delta >= 0 {
			for i := 0; i < n; i++ {
				if !items[i].Disabled {
					t.focusIdx[t.focusSide] = i
					t.ensureVisible(t.focusSide, i)
					return
				}
			}
		} else {
			for i := n - 1; i >= 0; i-- {
				if !items[i].Disabled {
					t.focusIdx[t.focusSide] = i
					t.ensureVisible(t.focusSide, i)
					return
				}
			}
		}
		return
	}
	step := 1
	if delta < 0 {
		step = -1
	}
	for i := cur + step; i >= 0 && i < n; i += step {
		if !items[i].Disabled {
			t.focusIdx[t.focusSide] = i
			t.ensureVisible(t.focusSide, i)
			return
		}
	}
}

func (t *Transfer) focusEdge(last bool) {
	items := t.filteredItems(t.focusSide)
	n := len(items)
	if n == 0 {
		return
	}
	if !last {
		for i := 0; i < n; i++ {
			if !items[i].Disabled {
				t.focusIdx[t.focusSide] = i
				t.ensureVisible(t.focusSide, i)
				return
			}
		}
		return
	}
	for i := n - 1; i >= 0; i-- {
		if !items[i].Disabled {
			t.focusIdx[t.focusSide] = i
			t.ensureVisible(t.focusSide, i)
			return
		}
	}
}

func (t *Transfer) switchFocusSide(to TransferDirection) {
	if to == t.focusSide {
		return
	}
	t.focusSide = to
	if t.focusIdx[to] < 0 || t.focusIdx[to] >= len(t.filteredItems(to)) {
		t.focusFirstEnabled(to)
	}
	if t.focusIdx[to] >= 0 {
		t.ensureVisible(to, t.focusIdx[to])
	}
}

// onKeyDown 处理根元素聚焦时的键盘操作.
func (t *Transfer) onKeyDown(wParam uintptr, pbHandled *bool) int {
	if t == nil || t.disabled {
		return 0
	}
	// 鼠标点过行后再按方向键/空格, 焦点环也要按 focus-visible 画出来(同 Calendar / Steps).
	xui.NoteKeyboard()
	switch wParam {
	case xcc.VK_Up:
		t.moveFocus(-1)
		*pbHandled = true
	case xcc.VK_Down:
		t.moveFocus(1)
		*pbHandled = true
	case xcc.VK_Home:
		t.focusEdge(false)
		*pbHandled = true
	case xcc.VK_End:
		t.focusEdge(true)
		*pbHandled = true
	case xcc.VK_Left:
		t.switchFocusSide(TransferLeft)
		*pbHandled = true
	case xcc.VK_Right:
		t.switchFocusSide(TransferRight)
		*pbHandled = true
	case xcc.VK_Space:
		idx := t.focusIdx[t.focusSide]
		if idx >= 0 && idx < len(t.filteredItems(t.focusSide)) {
			t.toggleRow(t.focusSide, idx, false)
		}
		*pbHandled = true
	case xcc.VK_Enter:
		if t.focusSide == TransferLeft {
			t.moveTo(TransferRight)
		} else if !t.oneWay {
			t.moveTo(TransferLeft)
		}
		*pbHandled = true
	case xcc.VK_PageUp, xcc.VK_PageDown:
		dir := 1
		if wParam == xcc.VK_PageUp {
			dir = -1
		}
		lc := t.layout()
		viewH := lc.list[t.focusSide].Bottom - lc.list[t.focusSide].Top
		rows := int(viewH / transferRowH)
		if rows < 1 {
			rows = 1
		}
		for i := 0; i < rows; i++ {
			t.moveFocus(dir)
		}
		*pbHandled = true
	case 'A':
		if wapi.GetAsyncKeyState(0x11) < 0 { // VK_CONTROL
			if t.oneWay && t.focusSide == TransferRight {
				break
			}
			state, enabled := t.checkState(t.focusSide)
			if enabled > 0 && state != transferCheckChecked {
				t.toggleSelectAll(t.focusSide)
			}
			*pbHandled = true
		}
	default:
		return 0
	}
	t.Redraw(false)
	return 0
}

// ===== 布局与命中 =====

func (t *Transfer) rootRect() xc.RECT {
	if t == nil || t.Element == nil {
		return xc.RECT{}
	}
	var rc xc.RECT
	xc.XEle_GetClientRect(t.Handle, &rc)
	return rc
}

// layout 按当前元素客户区计算布局(命中测试 / 滚动夹取用).
func (t *Transfer) layout() transferLayout {
	return t.computeLayout(t.rootRect())
}

func (t *Transfer) computeLayout(rc xc.RECT) transferLayout {
	var lc transferLayout
	lc.root = rc
	w := rc.Right - rc.Left
	h := rc.Bottom - rc.Top
	if w < 0 {
		w = 0
	}
	if h < 0 {
		h = 0
	}
	avail := w - 2*transferGap - transferActionSize
	if avail < 0 {
		avail = 0
	}
	paneW := avail / 2
	if paneW < 0 {
		paneW = 0
	}
	leftPane := xc.RECT{Left: rc.Left, Top: rc.Top, Right: rc.Left + paneW, Bottom: rc.Bottom}
	actX := leftPane.Right + transferGap
	actCol := xc.RECT{Left: actX, Top: rc.Top, Right: actX + transferActionSize, Bottom: rc.Bottom}
	rightX := actCol.Right + transferGap
	if rightX > rc.Right {
		rightX = rc.Right
	}
	rightPane := xc.RECT{Left: rightX, Top: rc.Top, Right: rc.Right, Bottom: rc.Bottom}
	lc.pane[TransferLeft] = leftPane
	lc.pane[TransferRight] = rightPane

	for i := 0; i < 2; i++ {
		side := TransferDirection(i)
		box := transferInset(lc.pane[i], 1)
		if box.Right < box.Left {
			box.Right = box.Left
		}
		if box.Bottom < box.Top {
			box.Bottom = box.Top
		}
		lc.box[i] = box
		innerL := box.Left + transferPanePad
		innerR := box.Right - transferPanePad
		if innerR < innerL {
			innerR = innerL
		}
		header := xc.RECT{Left: innerL, Top: box.Top + transferPanePad, Right: innerR, Bottom: box.Top + transferPanePad + transferHeaderH}
		if header.Bottom > box.Bottom {
			header.Bottom = box.Bottom
		}
		lc.header[i] = header

		showAll := t.showSelectAll && !(t.oneWay && side == TransferRight)
		titleLeft := innerL + transferRowPad
		if showAll {
			boxL := innerL + transferRowPad
			cb := xc.RECT{
				Left:   boxL,
				Top:    header.Top + (transferHeaderH-transferCheckSize)/2,
				Right:  boxL + transferCheckSize,
				Bottom: header.Top + (transferHeaderH-transferCheckSize)/2 + transferCheckSize,
			}
			lc.checkBox[i] = cb
			titleLeft = cb.Right + transferCheckGap
		}
		countW := int32(80)
		if innerR-innerL < countW+40 {
			countW = (innerR - innerL) / 3
			if countW < 0 {
				countW = 0
			}
		}
		lc.count[i] = xc.RECT{Left: innerR - countW, Top: header.Top, Right: innerR, Bottom: header.Bottom}
		titleRight := innerR - countW - 4
		if titleRight < titleLeft {
			titleRight = titleLeft
		}
		lc.title[i] = xc.RECT{Left: titleLeft, Top: header.Top, Right: titleRight, Bottom: header.Bottom}

		listTop := header.Bottom + 4
		if t.search {
			sbTop := header.Bottom + 4
			// 搜索框在行内复选框 / 计数对齐(内缩 transferRowPad)的基础上, 左右再各向外扩 2px
			sbL := innerL + transferRowPad - transferSearchOutset
			sbR := innerR - transferRowPad + transferSearchOutset
			if sbR < sbL {
				sbR = sbL
			}
			sb := xc.RECT{Left: sbL, Top: sbTop, Right: sbR, Bottom: sbTop + transferSearchH}
			lc.searchBox[i] = sb
			icoTop := sb.Top + (transferSearchH-14)/2
			lc.searchIco[i] = xc.RECT{Left: sb.Left + 8, Top: icoTop, Right: sb.Left + 8 + 14, Bottom: icoTop + 14}
			editL := lc.searchIco[i].Right + 6
			editR := sb.Right - 8
			if editR < editL {
				editR = editL
			}
			lc.edit[i] = xc.RECT{Left: editL, Top: sb.Top + 1, Right: editR, Bottom: sb.Bottom - 1}
			listTop = sb.Bottom + transferSearchGap
		}

		listBottom := box.Bottom - transferPanePad
		if t.pageSize > 0 {
			footer := xc.RECT{
				Left:   innerL,
				Top:    box.Bottom - transferPanePad - transferFooterH,
				Right:  innerR,
				Bottom: box.Bottom - transferPanePad,
			}
			if footer.Top < listTop {
				footer.Top = listTop
				footer.Bottom = footer.Top + transferFooterH
			}
			lc.footer[i] = footer
			listBottom = footer.Top - transferFooterGap
			pages := t.pageCount(side)
			page := t.pageOf(side)
			label := fmt.Sprintf("%d/%d", page, pages)
			tw := int32(len(label)+1) * 7
			if tw < 28 {
				tw = 28
			}
			if tw > 72 {
				tw = 72
			}
			groupW := transferPagerBtn*2 + tw + 8
			x0 := innerL + (innerR-innerL-groupW)/2
			btnTop := footer.Top + (transferFooterH-transferPagerBtn)/2
			lc.pagerPrev[i] = xc.RECT{Left: x0, Top: btnTop, Right: x0 + transferPagerBtn, Bottom: btnTop + transferPagerBtn}
			lc.pagerText[i] = xc.RECT{Left: lc.pagerPrev[i].Right + 4, Top: footer.Top, Right: lc.pagerPrev[i].Right + 4 + tw, Bottom: footer.Bottom}
			lc.pagerNext[i] = xc.RECT{Left: lc.pagerText[i].Right + 4, Top: btnTop, Right: lc.pagerText[i].Right + 4 + transferPagerBtn, Bottom: btnTop + transferPagerBtn}
		}
		if listBottom < listTop {
			listBottom = listTop
		}
		lc.list[i] = xc.RECT{Left: innerL, Top: listTop, Right: innerR, Bottom: listBottom}
	}

	if t.oneWay {
		y := rc.Top + (h-transferActionSize)/2
		lc.actRight = xc.RECT{Left: actCol.Left, Top: y, Right: actCol.Right, Bottom: y + transferActionSize}
	} else {
		totalH := transferActionSize*2 + transferActionGap
		y := rc.Top + (h-totalH)/2
		lc.actRight = xc.RECT{Left: actCol.Left, Top: y, Right: actCol.Right, Bottom: y + transferActionSize}
		y2 := lc.actRight.Bottom + transferActionGap
		lc.actLeft = xc.RECT{Left: actCol.Left, Top: y2, Right: actCol.Right, Bottom: y2 + transferActionSize}
	}
	return lc
}

func transferInset(rc xc.RECT, d int32) xc.RECT {
	rc.Left += d
	rc.Top += d
	rc.Right -= d
	rc.Bottom -= d
	return rc
}

func transferPointIn(rc xc.RECT, x, y int32) bool {
	return x >= rc.Left && x < rc.Right && y >= rc.Top && y < rc.Bottom
}

// hitAt 返回元素客户区内 (x,y) 命中的交互目标.
func (t *Transfer) hitAt(x, y int32) transferHit {
	if t == nil || t.disabled {
		return transferHit{}
	}
	return t.hitAtLayout(t.layout(), x, y)
}

func (t *Transfer) hitAtLayout(lc transferLayout, x, y int32) transferHit {
	if t == nil || t.disabled {
		return transferHit{}
	}
	// 操作按钮
	if t.actionEnabled(TransferRight) && transferPointIn(lc.actRight, x, y) {
		return transferHit{kind: transferHitAction, side: TransferRight}
	}
	if !t.oneWay && t.actionEnabled(TransferLeft) && transferPointIn(lc.actLeft, x, y) {
		return transferHit{kind: transferHitAction, side: TransferLeft}
	}
	for i := 0; i < 2; i++ {
		side := TransferDirection(i)
		// 全选复选框(命中区 24×24 居中扩出)
		showAll := t.showSelectAll && !(t.oneWay && side == TransferRight)
		if showAll {
			_, enabled := t.checkState(side)
			if enabled > 0 {
				hit := xc.RECT{
					Left:   lc.checkBox[i].Left - 4,
					Top:    lc.checkBox[i].Top - 4,
					Right:  lc.checkBox[i].Right + 4,
					Bottom: lc.checkBox[i].Bottom + 4,
				}
				if transferPointIn(hit, x, y) {
					return transferHit{kind: transferHitSelectAll, side: side}
				}
			}
		}
		// 搜索框(点壳体 / 图标区聚焦 Edit)
		if t.search && transferPointIn(lc.searchBox[i], x, y) {
			return transferHit{kind: transferHitSearch, side: side}
		}
		// 分页按钮
		if t.pageSize > 0 {
			pages := t.pageCount(side)
			page := t.pageOf(side)
			if page > 1 && transferPointIn(lc.pagerPrev[i], x, y) {
				return transferHit{kind: transferHitPagerPrev, side: side}
			}
			if page < pages && transferPointIn(lc.pagerNext[i], x, y) {
				return transferHit{kind: transferHitPagerNext, side: side}
			}
		}
		// 列表行 / 单向移除钮
		listRc := lc.list[i]
		if !transferPointIn(listRc, x, y) {
			continue
		}
		if _, _, _, _, _, ok := t.scrollbarMetricsIn(listRc, side); ok && x >= listRc.Right-transferScrollHitW {
			return transferHit{kind: transferHitScrollbar, side: side}
		}
		items := t.pageItems(side)
		scroll := t.scroll[i]
		row := int((y - listRc.Top + scroll) / transferRowH)
		if row < 0 || row >= len(items) {
			continue
		}
		it := items[row]
		rowTop := listRc.Top - scroll + int32(row)*transferRowH
		rowRc := xc.RECT{Left: listRc.Left, Top: rowTop, Right: listRc.Right, Bottom: rowTop + transferRowH}
		if t.oneWay && side == TransferRight {
			if it.Disabled {
				continue
			}
			rm := xc.RECT{
				Left:   rowRc.Right - transferRowPad - transferRemoveSize,
				Top:    rowRc.Top + (transferRowH-transferRemoveSize)/2,
				Right:  rowRc.Right - transferRowPad,
				Bottom: rowRc.Top + (transferRowH-transferRemoveSize)/2 + transferRemoveSize,
			}
			if transferPointIn(rm, x, y) {
				return transferHit{kind: transferHitRemove, side: side, index: t.pageStart(side) + row, key: it.Key}
			}
			continue
		}
		if it.Disabled {
			continue
		}
		return transferHit{kind: transferHitRow, side: side, index: t.pageStart(side) + row, key: it.Key}
	}
	return transferHit{}
}

// scrollbarMetricsIn 计算某一栏列表的滚动条几何(与绘制 / 命中 / 拖拽共用同一套):
// contentH / viewH / max 滚动上限 / thumbH 滑块高 / thumbTop 滑块顶(逻辑像素).
// ok=false 表示内容未超出视口, 不需要滚动条.
func (t *Transfer) scrollbarMetricsIn(listRc xc.RECT, side TransferDirection) (contentH, viewH, max, thumbH, thumbTop int32, ok bool) {
	viewH = listRc.Bottom - listRc.Top
	contentH = int32(len(t.pageItems(side))) * transferRowH
	if viewH <= 0 || contentH <= viewH {
		return 0, 0, 0, 0, 0, false
	}
	max = contentH - viewH
	scroll := t.scroll[side]
	if scroll < 0 {
		scroll = 0
	}
	if scroll > max {
		scroll = max
	}
	thumbH = viewH * viewH / contentH
	if thumbH < transferScrollMinH {
		thumbH = transferScrollMinH
	}
	if thumbH > viewH {
		thumbH = viewH
	}
	thumbTop = listRc.Top
	if track := viewH - thumbH; track > 0 {
		thumbTop += scroll * track / max
	}
	return contentH, viewH, max, thumbH, thumbTop, true
}

// beginScrollDrag 按下滚动条: 点在滑块上保留抓取偏移; 点在轨道上先把滑块中心跳到点击处.
func (t *Transfer) beginScrollDrag(side TransferDirection, y int32) {
	lc := t.layout()
	listRc := lc.list[side]
	_, _, _, thumbH, thumbTop, ok := t.scrollbarMetricsIn(listRc, side)
	if !ok {
		return
	}
	thumb := xc.RECT{Left: listRc.Right - transferScrollW, Top: thumbTop, Right: listRc.Right, Bottom: thumbTop + thumbH}
	onThumb := y >= thumb.Top && y < thumb.Bottom
	grab := thumbH / 2
	if onThumb {
		grab = y - thumb.Top
	}
	t.dragScroll = int(side)
	t.dragGrab = grab
	if t.Element != nil {
		xc.XEle_SetCapture(t.Handle, true)
	}
	if !onThumb {
		t.dragScrollTo(side, y)
	}
}

// dragScrollTo 按拖拽指针位置更新该栏滚动偏移.
func (t *Transfer) dragScrollTo(side TransferDirection, y int32) {
	lc := t.layout()
	listRc := lc.list[side]
	_, viewH, max, thumbH, _, ok := t.scrollbarMetricsIn(listRc, side)
	if !ok {
		return
	}
	track := viewH - thumbH
	if track <= 0 {
		t.scroll[side] = 0
		return
	}
	top := y - t.dragGrab - listRc.Top
	if top < 0 {
		top = 0
	}
	if top > track {
		top = track
	}
	s := top * max / track
	if s < 0 {
		s = 0
	}
	if s > max {
		s = max
	}
	t.scroll[side] = s
}

func (t *Transfer) endScrollDrag() {
	if t.dragScroll < 0 {
		return
	}
	t.dragScroll = -1
	t.dragGrab = 0
	if t.Element != nil {
		xc.XEle_SetCapture(t.Handle, false)
	}
}

// transferWheelLocal 把 XE_MOUSEWHEEL 的屏幕物理坐标换算成元素内逻辑坐标
// (与 colorPickerCursorLocal 同一套: 屏幕物理 − 窗口客户区屏幕原点 − 元素物理矩形, 再除 DPI).
func transferWheelLocal(hEle int, pPt *xc.POINT) (int32, int32, bool) {
	if hEle == 0 || pPt == nil {
		return 0, 0, false
	}
	hwnd := xc.XWidget_GetHWND(hEle)
	if hwnd == 0 {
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
	x := float64(pPt.X-origin.X-rc.Left) / scale
	y := float64(pPt.Y-origin.Y-rc.Top) / scale
	return int32(x), int32(y), true
}

// ===== 绘制 =====

func (t *Transfer) onPaint(hEle int, hDraw int, pbHandled *bool) int {
	p := xui.BeginPaint(hEle, hDraw)
	if p == nil {
		return 0
	}
	*pbHandled = true
	th := xui.Current()
	lc := t.computeLayout(p.Rc)
	fontDefault := xui.FontHandle(th.FontDefault)
	if fontDefault != 0 {
		p.Draw.SetFont(fontDefault)
	}
	disabled := t.disabled
	focusedByKey := xui.StateOf(hEle).Focused && xui.FocusedByKeyboard() && !disabled

	// 两栏
	for i := 0; i < 2; i++ {
		side := TransferDirection(i)
		box := lc.box[i]
		if box.Right <= box.Left || box.Bottom <= box.Top {
			continue
		}
		radius := th.RadiusLg()
		p.FillRound(&box, th.Card, radius)
		border := th.Border
		if t.invalid {
			border = th.Destructive
			if th.IsDark() {
				border = th.Destructive.WithAlpha(128)
			}
		}
		if disabled {
			border = border.ScaleAlpha(0.5)
		}
		p.StrokeRound(&box, border, radius, 1)

		t.paintHeader(p, th, lc, side, disabled, fontDefault)
		if t.search {
			t.paintSearch(p, th, lc, side, disabled)
		}
		t.paintList(p, th, lc, side, disabled, focusedByKey, fontDefault)
		if t.pageSize > 0 {
			t.paintPager(p, th, lc, side, disabled)
		}
	}

	// 操作列
	t.paintAction(p, th, lc.actRight, TransferRight, disabled)
	if !t.oneWay {
		t.paintAction(p, th, lc.actLeft, TransferLeft, disabled)
	}

	if fontDefault != 0 {
		p.Draw.SetFont(fontDefault)
	}
	return 0
}

func (t *Transfer) paintHeader(p *xui.Painter, th *xui.Theme, lc transferLayout, side TransferDirection, disabled bool, fontDefault int) {
	i := int(side)
	showAll := t.showSelectAll && !(t.oneWay && side == TransferRight)
	if showAll {
		state, enabled := t.checkState(side)
		box := lc.checkBox[i]
		transferPaintCheckbox(p, th, box, state, disabled || enabled == 0)
	}
	title := t.titles[side]
	if title != "" {
		if fontDefault != 0 {
			p.Draw.SetFont(fontDefault)
		}
		col := th.Foreground
		if disabled {
			col = col.ScaleAlpha(0.5)
		}
		rc := lc.title[i]
		p.Text(title, &rc, col, xcc.TextAlignFlag_Left|xcc.TextAlignFlag_Vcenter|xcc.TextFormatFlag_NoWrap|xcc.TextTrimming_EllipsisCharacter)
	}
	count := t.countText(side)
	if count != "" {
		f12 := transferFont(th, 12)
		if f12 != 0 {
			p.Draw.SetFont(f12)
		}
		col := th.MutedForeground
		if disabled {
			col = col.ScaleAlpha(0.5)
		}
		rc := lc.count[i]
		p.Text(count, &rc, col, xcc.TextAlignFlag_Right|xcc.TextAlignFlag_Vcenter|xcc.TextFormatFlag_NoWrap)
	}
}

func (t *Transfer) paintSearch(p *xui.Painter, th *xui.Theme, lc transferLayout, side TransferDirection, disabled bool) {
	i := int(side)
	sb := lc.searchBox[i]
	if sb.Right <= sb.Left || sb.Bottom <= sb.Top {
		return
	}
	radius := th.RadiusMd()
	focused := t.searchFocused[i] && !disabled
	if focused {
		halo := sb
		halo.Left -= 3
		halo.Top -= 3
		halo.Right += 3
		halo.Bottom += 3
		p.FillRound(&halo, th.Ring.WithAlpha(128), radius+3)
	}
	p.FillRound(&sb, th.Background, radius)
	border := th.Input
	if focused {
		border = th.Ring
	}
	if disabled {
		border = border.ScaleAlpha(0.5)
	}
	p.StrokeRound(&sb, border, radius, 1)
	icoCol := th.MutedForeground
	if disabled {
		icoCol = icoCol.ScaleAlpha(0.5)
	}
	ico := lc.searchIco[i]
	p.Icon(icons.IconSearch, &ico, icoCol, 2)
}

func (t *Transfer) paintList(p *xui.Painter, th *xui.Theme, lc transferLayout, side TransferDirection, disabled, focusedByKey bool, fontDefault int) {
	i := int(side)
	listRc := lc.list[i]
	if listRc.Right <= listRc.Left || listRc.Bottom <= listRc.Top {
		return
	}
	items := t.pageItems(side)
	if len(items) == 0 {
		if t.notFound != "" {
			f := fontDefault
			if f == 0 {
				f = transferFont(th, 14)
			}
			if f != 0 {
				p.Draw.SetFont(f)
			}
			col := th.MutedForeground
			if disabled {
				col = col.ScaleAlpha(0.5)
			}
			p.Text(t.notFound, &listRc, col,
				xcc.TextAlignFlag_Center|xcc.TextAlignFlag_Vcenter|xcc.TextFormatFlag_NoWrap)
		}
		return
	}
	contentH := int32(len(items)) * transferRowH
	viewH := listRc.Bottom - listRc.Top
	maxScroll := contentH - viewH
	if maxScroll < 0 {
		maxScroll = 0
	}
	scroll := t.scroll[i]
	if scroll < 0 {
		scroll = 0
	}
	if scroll > maxScroll {
		scroll = maxScroll
	}
	start := int(scroll / transferRowH)
	offset := scroll % transferRowH
	firstY := listRc.Top - offset
	rowFont := fontDefault
	if rowFont == 0 {
		rowFont = transferFont(th, 14)
	}
	if rowFont != 0 {
		p.Draw.SetFont(rowFont)
	}
	p.Draw.SetClipRect(&listRc)
	for j := start; j < len(items); j++ {
		rowTop := firstY + int32(j-start)*transferRowH
		if rowTop >= listRc.Bottom {
			break
		}
		rowRc := xc.RECT{Left: listRc.Left, Top: rowTop, Right: listRc.Right, Bottom: rowTop + transferRowH}
		if rowRc.Bottom <= listRc.Top {
			continue
		}
		it := items[j]
		filteredIdx := t.pageStart(side) + j
		hoverRow := !disabled && t.hover.side == side && (t.hover.kind == transferHitRow || t.hover.kind == transferHitRemove) && t.hover.index == filteredIdx
		hoverRemove := !disabled && t.hover.kind == transferHitRemove && t.hover.side == side && t.hover.index == filteredIdx
		selected := !it.Disabled && t.isSelected(side, it.Key)
		hv := xui.HoverItem(t.Handle, transferRowHoverKey(side, filteredIdx), hoverRow && !it.Disabled)

		// 行底色: 选中 bg-muted, 悬停 bg-accent(150ms 过渡)
		var bg xui.Color
		if selected {
			bg = xui.Fade(th.Muted, th.Accent, hv)
		} else {
			bg = xui.Fade(xui.None, th.Accent, hv)
		}
		if disabled {
			bg = bg.ScaleAlpha(0.5)
		}
		if !bg.IsNone() {
			p.FillRound(&rowRc, bg, th.RadiusSm())
		}

		fore := th.Foreground
		if it.Disabled || disabled {
			fore = fore.ScaleAlpha(0.5)
		}
		x := rowRc.Left + transferRowPad
		if !(t.oneWay && side == TransferRight) {
			cb := xc.RECT{
				Left:   x,
				Top:    rowRc.Top + (transferRowH-transferCheckSize)/2,
				Right:  x + transferCheckSize,
				Bottom: rowRc.Top + (transferRowH-transferCheckSize)/2 + transferCheckSize,
			}
			state := transferCheckNone
			if selected {
				state = transferCheckChecked
			}
			transferPaintCheckbox(p, th, cb, state, it.Disabled || disabled)
			x = cb.Right + transferCheckGap
		}
		rightPad := transferRowPad + 2
		if t.oneWay && side == TransferRight {
			// 行尾移除钮
			rm := xc.RECT{
				Left:   rowRc.Right - transferRowPad - transferRemoveSize,
				Top:    rowRc.Top + (transferRowH-transferRemoveSize)/2,
				Right:  rowRc.Right - transferRowPad,
				Bottom: rowRc.Top + (transferRowH-transferRemoveSize)/2 + transferRemoveSize,
			}
			rmHv := xui.HoverItem(t.Handle, transferRemoveHoverKey(filteredIdx), hoverRemove && !it.Disabled && !disabled)
			if !it.Disabled && !disabled {
				if rmBg := xui.Fade(xui.None, th.Muted, rmHv); !rmBg.IsNone() {
					p.FillRound(&rm, rmBg, th.RadiusSm())
				}
			}
			rmCol := th.MutedForeground
			if it.Disabled || disabled {
				rmCol = rmCol.ScaleAlpha(0.5)
			} else {
				rmCol = xui.Fade(th.MutedForeground, th.Foreground, rmHv)
			}
			ico := xc.RECT{
				Left:   rm.Left + (transferRemoveSize-14)/2,
				Top:    rm.Top + (transferRemoveSize-14)/2,
				Right:  rm.Left + (transferRemoveSize-14)/2 + 14,
				Bottom: rm.Top + (transferRemoveSize-14)/2 + 14,
			}
			p.Icon(icons.IconX, &ico, rmCol, 2)
			rightPad = transferRowPad + transferRemoveSize + 4
		}
		textRc := xc.RECT{Left: x, Top: rowRc.Top, Right: rowRc.Right - rightPad, Bottom: rowRc.Bottom}
		if it.Label != "" && textRc.Right > textRc.Left {
			dy := textVDy(it.Label)
			rf := xc.RECTF{
				Left:   float32(textRc.Left),
				Top:    float32(textRc.Top) - dy,
				Right:  float32(textRc.Right),
				Bottom: float32(textRc.Bottom) - dy,
			}
			p.TextF(it.Label, &rf, fore,
				xcc.TextAlignFlag_Left|xcc.TextAlignFlag_Vcenter|xcc.TextFormatFlag_NoWrap|
					xcc.TextTrimming_EllipsisCharacter)
		}
		// 键盘焦点行: 内缩 1px 的 2px Ring 描边
		if focusedByKey && t.focusSide == side && t.focusIdx[i] == filteredIdx {
			ring := transferInset(rowRc, 1)
			p.StrokeRound(&ring, th.Ring, th.RadiusSm(), 2)
		}
	}
	// 滚动条滑块(可拖拽: 命中区贴列表右缘, 拖动改 t.scroll)
	if _, _, _, thumbH, thumbTop, ok := t.scrollbarMetricsIn(listRc, side); ok {
		thumb := xc.RECT{
			Left:   listRc.Right - transferScrollW,
			Top:    thumbTop,
			Right:  listRc.Right,
			Bottom: thumbTop + thumbH,
		}
		active := t.dragScroll == i || (t.hover.kind == transferHitScrollbar && t.hover.side == side)
		hv := xui.HoverItem(t.Handle, transferScrollbarHoverKey(side), active && !disabled)
		a0, a1 := 0.45, 0.61
		if th.IsDark() {
			a0, a1 = 0.22, 0.35
		}
		col := th.Foreground.ScaleAlpha(a0 + (a1-a0)*hv)
		if disabled {
			col = col.ScaleAlpha(0.5)
		}
		p.FillRound(&thumb, col, transferScrollW/2)
	}
	p.Draw.ClearClip()
}

func (t *Transfer) paintPager(p *xui.Painter, th *xui.Theme, lc transferLayout, side TransferDirection, disabled bool) {
	i := int(side)
	pages := t.pageCount(side)
	page := t.pageOf(side)
	f12 := transferFont(th, 12)
	if f12 != 0 {
		p.Draw.SetFont(f12)
	}
	// 上一页 / 下一页钮
	prevOn := page > 1 && !disabled
	nextOn := page < pages && !disabled
	t.paintPagerBtn(p, th, lc.pagerPrev[i], icons.IconChevronLeft, prevOn, disabled, transferPagerHoverKey(side, 0))
	t.paintPagerBtn(p, th, lc.pagerNext[i], icons.IconChevronRight, nextOn, disabled, transferPagerHoverKey(side, 1))
	// 页码文字
	if f12 != 0 {
		p.Draw.SetFont(f12)
	}
	col := th.MutedForeground
	if disabled {
		col = col.ScaleAlpha(0.5)
	}
	label := fmt.Sprintf("%d/%d", page, pages)
	rc := lc.pagerText[i]
	p.Text(label, &rc, col, xcc.TextAlignFlag_Center|xcc.TextAlignFlag_Vcenter|xcc.TextFormatFlag_NoWrap)
}

func (t *Transfer) paintPagerBtn(p *xui.Painter, th *xui.Theme, rc xc.RECT, path string, on, disabled bool, key int32) {
	hovered := !disabled && t.hover.kind != transferHitNone && transferHitHoverKey(t.hover) == key
	hv := xui.HoverItem(t.Handle, key, hovered && on)
	if on {
		if bg := xui.Fade(xui.None, th.Muted, hv); !bg.IsNone() {
			p.FillRound(&rc, bg, th.RadiusSm())
		}
	}
	col := th.Foreground
	if !on {
		col = th.MutedForeground
	}
	if disabled || !on {
		col = col.ScaleAlpha(0.5)
	}
	ico := xc.RECT{
		Left:   rc.Left + (rc.Right-rc.Left-14)/2,
		Top:    rc.Top + (rc.Bottom-rc.Top-14)/2,
		Right:  rc.Left + (rc.Right-rc.Left-14)/2 + 14,
		Bottom: rc.Top + (rc.Bottom-rc.Top-14)/2 + 14,
	}
	p.Icon(path, &ico, col, 2)
}

func (t *Transfer) paintAction(p *xui.Painter, th *xui.Theme, rc xc.RECT, dir TransferDirection, disabled bool) {
	if rc.Right <= rc.Left || rc.Bottom <= rc.Top {
		return
	}
	on := t.actionEnabled(dir)
	hovered := on && t.hover.kind == transferHitAction && t.hover.side == dir
	hv := xui.HoverItem(t.Handle, transferActionHoverKey(dir), hovered)
	radius := th.RadiusMd()
	bg := xui.Fade(th.Background, th.Muted, hv)
	if !on || disabled {
		bg = th.Background
	}
	border := th.Input
	iconCol := th.Foreground
	if !on || disabled {
		border = border.ScaleAlpha(0.5)
		iconCol = iconCol.ScaleAlpha(0.5)
	}
	p.FillRound(&rc, bg, radius)
	p.StrokeRound(&rc, border, radius, 1)
	path := icons.IconChevronRight
	if dir == TransferLeft {
		path = icons.IconChevronLeft
	}
	ico := xc.RECT{
		Left:   rc.Left + (rc.Right-rc.Left-16)/2,
		Top:    rc.Top + (rc.Bottom-rc.Top-16)/2,
		Right:  rc.Left + (rc.Right-rc.Left-16)/2 + 16,
		Bottom: rc.Top + (rc.Bottom-rc.Top-16)/2 + 16,
	}
	p.Icon(path, &ico, iconCol, 2)
}

// countText 返回某栏表头右侧计数文本: 可见可用选中数 > 0 时 "选中/总数 单位", 否则 "总数 单位".
func (t *Transfer) countText(side TransferDirection) string {
	items := t.filteredItems(side)
	total := len(items)
	selected := 0
	for _, it := range items {
		if it.Disabled {
			continue
		}
		if t.isSelected(side, it.Key) {
			selected++
		}
	}
	unit := t.itemUnit
	if total > 1 {
		unit = t.itemsUnit
	}
	num := fmt.Sprintf("%d", total)
	if selected > 0 {
		num = fmt.Sprintf("%d/%d", selected, total)
	}
	if unit == "" {
		return num
	}
	return num + " " + unit
}

// ===== 悬停键(单元素里逐项过渡用稳定下标键) =====

const (
	transferHoverActionRight   int32 = 1
	transferHoverActionLeft    int32 = 2
	transferHoverPagerBase     int32 = 10
	transferHoverScrollbarBase int32 = 20
	transferHoverRowBase       int32 = 1000
	transferHoverRemoveBase    int32 = 1000000
)

func transferActionHoverKey(dir TransferDirection) int32 {
	if dir == TransferLeft {
		return transferHoverActionLeft
	}
	return transferHoverActionRight
}

func transferPagerHoverKey(side TransferDirection, which int) int32 {
	return transferHoverPagerBase + int32(side)*2 + int32(which)
}

func transferScrollbarHoverKey(side TransferDirection) int32 {
	return transferHoverScrollbarBase + int32(side)
}

func transferRowHoverKey(side TransferDirection, filteredIdx int) int32 {
	return transferHoverRowBase + int32(side)*100000 + int32(filteredIdx)
}

func transferRemoveHoverKey(filteredIdx int) int32 {
	return transferHoverRemoveBase + int32(filteredIdx)
}

func transferHitHoverKey(h transferHit) int32 {
	switch h.kind {
	case transferHitAction:
		return transferActionHoverKey(h.side)
	case transferHitPagerPrev:
		return transferPagerHoverKey(h.side, 0)
	case transferHitPagerNext:
		return transferPagerHoverKey(h.side, 1)
	case transferHitScrollbar:
		return transferScrollbarHoverKey(h.side)
	case transferHitRow:
		return transferRowHoverKey(h.side, h.index)
	case transferHitRemove:
		return transferRemoveHoverKey(h.index)
	}
	return -1
}

// ===== 主题 / 搜索框同步 / 绘制助手 =====

func (t *Transfer) applyTheme(th *xui.Theme) {
	if t == nil || th == nil {
		return
	}
	if t.edits[0] == nil && t.edits[1] == nil {
		return
	}
	f := xui.FontHandle(th.FontDefault)
	for i := 0; i < 2; i++ {
		e := t.edits[i]
		if e == nil {
			continue
		}
		if f != 0 {
			e.SetFont(f)
		}
		tc, mc, cc := th.Foreground, th.MutedForeground, th.Primary
		if t.disabled {
			tc = tc.ScaleAlpha(0.5)
			mc = mc.ScaleAlpha(0.5)
			cc = cc.ScaleAlpha(0.5)
		}
		e.SetDefaultText(t.searchPlaceholder)
		e.SetDefaultTextColor(uint32(mc))
		e.SetTextColor(uint32(tc))
		e.SetCaretColor(uint32(cc))
		e.Redraw(false)
	}
}

// syncEdits 把两个搜索 Edit 定位到当前布局的搜索框内.
func (t *Transfer) syncEdits() {
	if t == nil || t.Element == nil || !t.search {
		return
	}
	lc := t.layout()
	for i := 0; i < 2; i++ {
		e := t.edits[i]
		if e == nil {
			continue
		}
		rc := lc.edit[i]
		if rc == t.editRc[i] {
			continue
		}
		t.editRc[i] = rc
		e.SetRect(&rc, false, xcc.AdjustLayout_No)
	}
}

// transferFont 返回指定字号的主题字体句柄(size ≤ 0 用主题默认).
func transferFont(th *xui.Theme, size int32) int {
	spec := th.FontDefault
	if size > 0 {
		spec.Size = size
	}
	return xui.FontHandle(spec)
}

// transferPaintCheckbox 在矩形内画 16px 复选框(视觉对齐 Checkbox 组件:
// rounded-[4px] border-input, 选中/半选 bg-primary + 白勾/白减号, 暗色未选叠 input/30;
// 禁用态各层 50% 透明, 与宿主底混合).
func transferPaintCheckbox(p *xui.Painter, th *xui.Theme, box xc.RECT, state uint8, disabled bool) {
	const radius int32 = 4
	fill := xui.None
	if th.IsDark() {
		fill = th.Input.ScaleAlpha(0.30)
	}
	border := th.Input
	if state == transferCheckChecked || state == transferCheckPartial {
		fill = th.Primary
		border = th.Primary
	}
	if disabled {
		fill = fill.ScaleAlpha(0.5)
		border = border.ScaleAlpha(0.5)
	}
	if !fill.IsNone() {
		p.FillRound(&box, fill, radius)
	}
	p.StrokeRound(&box, border, radius, 1)
	if state == transferCheckChecked || state == transferCheckPartial {
		alpha := byte(255)
		if disabled {
			alpha = 128
		}
		glyph := th.PrimaryForeground.WithAlpha(alpha)
		if state == transferCheckPartial {
			transferDrawMinus(p.Draw, box, glyph, 2)
		} else {
			transferDrawCheck(p.Draw, box, glyph, 2)
		}
	}
}

// transferDrawCheck 在复选框内绘制勾号(lucide Check 24 网格点 (20,6)-(9,17)-(4,12),
// 映射到内缩 1px 的内容区; 必须走 DrawLineF, 整型 DrawLine 会截断导致勾号偏左).
func transferDrawCheck(d *drawx.Draw, box xc.RECT, color xui.Color, stroke int32) {
	w, h := float32(box.Right-box.Left-2), float32(box.Bottom-box.Top-2)
	x, y := float32(box.Left+1), float32(box.Top+1)
	d.SetLineWidth(stroke)
	d.SetBrushColor(uint32(color))
	d.DrawLineF(x+w*20/24, y+h*6/24, x+w*9/24, y+h*17/24)
	d.DrawLineF(x+w*9/24, y+h*17/24, x+w*4/24, y+h*12/24)
}

// transferDrawMinus 在复选框内绘制减号(半选态), 两端对称于中心.
func transferDrawMinus(d *drawx.Draw, box xc.RECT, color xui.Color, stroke int32) {
	w := float32(box.Right - box.Left)
	y := float32(box.Top+box.Bottom) / 2
	d.SetLineWidth(stroke)
	d.SetBrushColor(uint32(color))
	d.DrawLineF(float32(box.Left)+w*20/100, y, float32(box.Left)+w*80/100, y)
}
