package ui

import (
	"fmt"
	"strings"

	"github.com/twgh/xcgui/widget"
	"github.com/twgh/xcgui/xc"
	"github.com/twgh/xcgui/xcc"
	"github.com/twgh/xui"
)

// 表格几何常量, 逐条对齐 shadcn table.tsx(radix-nova):
//
//	TableHead  = h-10 px-2            → 表头高 40, 水平内边距 8
//	TableCell = p-2 + text-sm(行高 20) → 数据行高 36, 单元格内边距 8
const (
	tableHeaderH  int32 = 40 // h-10
	tableRowH     int32 = 36 // p-2(8×2) + text-sm 行高 20
	tableCellPadX int32 = 8  // px-2 / p-2 的水平内边距
	// 原生 List 的内容区在左侧 / 顶部各留 2 逻辑像素内缩(探针实测): 列宽要减掉它,
	// 表头文本缩进也要补偿它, 否则最后一条底边越过右缘、表头文字与单元格文字错位。
	tableInset int32 = 2
	// 原生纵向滚动条出现时给自适应列让出的宽度: 滚动条元素 scrollBarW(10) + 内容区
	// 左右固有内缩(2×2)的保守值, 否则最后一列会被滚动条盖住(见 DESIGN 第八节 66)。
	tableSBW int32 = 14
)

// DataAlign 单元格文字的水平对齐(只影响原生文本; 自绘单元格自己决定排版)。
type DataAlign int

const (
	DataAlignLeft   DataAlign = iota // 默认, px-2 左对齐
	DataAlignCenter                  // 居中
	DataAlignRight                   // 右对齐(金额 / 数字列)
)

// TableCell 是单元格里的真实控件(TableColumn.Cell 的返回值)。
type TableCell struct {
	// Handle 是控件根元素句柄。
	Handle int
	// Sync 把某行数据刷进控件。row 是 List 行号, col 是 Table 列号。
	// 模板实例新建后、每次复用(滚动)、以及数据刷新时都会调用。
	Sync func(row, col int32)
	// Backdrop 可选: 每帧绘制该行前, 表格把这一行**最终的底色**(表体底 + 悬浮 / 选中
	// 叠加后的不透明色)交给控件。会"铺满自身矩形"的控件(如 Switch 的焦点环内边距)
	// 用它跟随行底色, 否则悬浮行上会露出一块卡片白底。
	// 回调在绘制期调用, 不要在里面触发重绘。
	Backdrop func(bg xui.Color)
}

// TableColumn 表格列定义。
type TableColumn struct {
	Title string
	// Width 列宽(逻辑像素)。<= 0 表示占满剩余宽度: 只有**第一个** <= 0 的列吃剩余宽度
	// (中间的标题列也能自适应), 其余 <= 0 的列按 120 固定宽排。
	Width int32
	// Align 原生文本的对齐方式(默认左对齐)。
	Align DataAlign
	// Cell 用真实控件呈现该列(取代原生文本): 开关 / 下拉 / 输入这类需要焦点、键盘
	// 与弹层的交互用控件, 静态外观仍走文本或调用方自绘。
	//
	// host 是该单元格的宿主 layout 元素句柄(文本列仍是 shapeText, 控件列是空 layout),
	// 每个可见行调用一次; 滚动复用同一实例, 不会重建, 所以控件状态在 Sync 里按当前
	// 行重刷。控件挂在宿主下, 随行滚动、超出表体时由原生 List 裁切。
	Cell func(host int) *TableCell
}

// Table 是 shadcn 风格的多列表格: 表头 + 数据行 + 行悬浮 / 选中。
//
// 载体是**原生 List**(表头、纵向滚动、行选中、项模板复用全部原生), 外观由自绘接管;
// 原生 List 的默认皮肤(灰表头、横竖网格线、系统滚动条、白底)全部被压掉。
//
// 与 shadcn table.tsx 对齐:
//   - 表头: 高 40, 文字 foreground, 只有一条 1px 底边(border);
//   - 数据行: 高 36, 底边 1px border, **最后一行不画**(tbody 的 [&_tr:last-child]:border-0);
//   - 行悬浮 hover:bg-muted/50, 选中 data-[state=selected]:bg-muted;
//   - 表体无外框、无圆角、无纵向网格线(shadcn 的 table 就是 w-full text-sm, 外框由调用方
//     决定: 放进 Card, 或自己套一层圆角描边容器)。
//
// 为什么不直接用原生 Table(Shape 系): 它是无滚动、无虚拟行的"单元格画布"(合并单元格、
// 逐格画线), 与 shadcn 的语义(可滚动的行列表)不符, 详见 DESIGN.md 第八节 40。
type Table struct {
	*widget.List

	cols    []TableColumn
	autoCol int32 // 自适应列的索引, -1 表示各列都是固定宽
	rowH    int32
	onBg    bool
	onSel   func(row int32)
	sbWide  bool  // 当前列宽是否已为滚动条让位
	lastW   int32 // 上次算自适应列宽时元素的宽度, 用于判断"宽度真的变了"(见 relayout)
	// onHeaderExtra 在表头单元格底色/底边之后追加绘制(DataTable 用它画排序图标)。
	// 必须在 onHeaderDrawItem 里调用, **不能**让调用方另注册 AddEvent_List_Header_DrawItem ——
	// AddEvent 后注册的回调先执行, 组件自己的回调后铺不透明底色, 会把追加内容盖掉。
	onHeaderExtra func(p *xui.Painter, rc xc.RECT, col int32)
	// onCellExtra 在单元格底色之后、行底边之前追加绘制(DataTable 用它画勾选列 /
	// 富单元格 / 行操作钮)。参数 col 是**当前可见列**的下标(见 8.167)。
	// 同样必须走组件内部回调: 另注册 AddEvent_List_DrawItem 会被本组件的行底色盖掉。
	// 回调里要自带文字/图标 —— 富单元格的原生文本由调用方清空(见 8.168)。
	onCellExtra func(p *xui.Painter, rc xc.RECT, row, col int32, hover bool)
	// cellTextColor 给普通单元格的原生文本取色(DataTable 的 DataColumn.TextColor):
	// row 是 List 行号, col 是 Table 列号; ok=false 用主题前景色。模板创建 / 复用
	// (滚动)时调用, 所以排序 / 筛选 / 编辑后重建行会自然跟上新值。
	cellTextColor func(row, col int32) (xui.Color, bool)
	// cellWidgets 保存"宿主元素 → 控件实例": 项模板实例在滚动时会被复用(同一个宿主
	// 换成另一行), 所以控件只建一次, 每次复用只把新行数据 Sync 进去。
	cellWidgets map[int]*tableCellEntry
	// customTemplate 记录项模板已经是本组件生成的 XML(一旦用过控件列就常驻):
	// 列重建时要把新列结构重新生成一份, 不能再退回原生默认模板。
	customTemplate bool
	// hdrRects 缓存各表头单元格的矩形(元素客户区坐标), 由 onHeaderDrawItem 填入 ——
	// 表头点击回调不带坐标, 要按点击的列定位弹层(菜单不能跟着鼠标松开处跑)就靠它。
	hdrRects []xc.RECT
	// onHeaderActive 报告该表头列是否可交互(可排序 / 可隐藏)。只有这些列才画
	// 悬停 / 按下底色, 也才允许拖拽换位; 普通文字表头保持无底色。nil = 全不可交互。
	onHeaderActive func(col int32) bool
	// onColumnsMoved 在用户拖拽表头列后回调。from 是 Table 列下标, to 是插入边界
	// (0..列数); 由调用方决定怎么落地(DataTable 会重排显示顺序)。nil = 不启用拖拽。
	onColumnsMoved func(from, to int32)
	// noSelectBk 不画原生"选中行"底色(DataTable 用): 勾选模式下行的底色只能来自
	// 勾选集合, 原生单选只是"刚点过"的残留状态(右键 / 空白处拖动 / 键盘导航都会设它),
	// 画出来就是一个点不掉的高亮行(见 DESIGN 8.219)。
	noSelectBk bool

	headerEle   *widget.Element // 表头元素: 鼠标事件挂在它身上(原生表头悬停不会自己重绘)
	headerHover int32           // 当前悬停的可交互表头列, -1 = 无
	headerDown  int32           // 当前按下的可交互表头列, -1 = 无

	dragFrom  int32 // 拖拽起始表头列, -1 = 未拖拽
	dragTo    int32 // 拖拽插入边界(Table 列下标 0..列数)
	dragDownX int32
	dragMoved bool
	// dragSwallowClick 在拖拽结束的那次松开上置位: 若原生仍补发一次表头点击,
	// 调用方据此吞掉菜单(下一次按下会清掉, 不会误伤后续单击)。
	dragSwallowClick bool

	// 虚表模式(DataTable 的虚拟滚动): 行数据不进原生适配器, 只有可见行创建/复用时
	// 才通过 virtualText 取文本。行数在 virtualRows, Rows() 已做分支。
	virtual     bool
	virtualRows int32
	virtualText func(row, col int32) string

	// caption / footer: 表格之外的两条横带(TableCaption / TableFooter)。
	// 原生 List 的行区是整块客户区, 没有"表外横带"的概念, 所以它们建成**同一个父级里
	// 排在表格之后的兄弟元素**(交由外层竖向布局摆位), 而不是 List 的子元素。
	caption *Label
	footer  *tableFooterBand
}

// HeaderCellRect 返回表头第 col 列的单元格矩形(元素客户区坐标)。只在表头画过之后有效;
// 没有任何表头绘制过时 ok=false。
func (t *Table) HeaderCellRect(col int32) (rc xc.RECT, ok bool) {
	if col < 0 || int(col) >= len(t.hdrRects) {
		return rc, false
	}
	r := t.hdrRects[col]
	if r.Right <= r.Left || r.Bottom <= r.Top {
		return rc, false
	}
	return r, true
}

// RowHeight 返回数据行高(逻辑像素)。DataTable 的内联编辑用它算单元格矩形。
func (t *Table) RowHeight() int32 { return t.rowH }

// TableOption 组件配置项。
type TableOption func(*Table)

// WithTableRowHeight 覆盖数据行高(默认 36, 即 shadcn 的 p-2 + text-sm)。
func WithTableRowHeight(h int32) TableOption {
	return func(t *Table) {
		if h > 0 {
			t.rowH = h
		}
	}
}

// withTableVirtual 启用原生虚表(仅 DataTable 的虚拟滚动模式使用): 行数由
// setVirtualRows 提供, 行文本在可见行创建时按需填充, 不把数据复制进原生适配器。
func withTableVirtual() TableOption {
	return func(t *Table) { t.virtual = true }
}

// WithTableOnBackground 让表体底色跟随 Background 令牌(默认跟随 Card)。
// 组件默认按"放在 Card 上"设计(表体透明等价于 Card 色, 同 NativeComboBox); 直接把表格放在
// 窗口背景上时用本选项, 否则暗色下表格底色会比窗口底色亮一档。
func WithTableOnBackground() TableOption {
	return func(t *Table) { t.onBg = true }
}

// NewTable 创建表格。cy 传 0 时使用"表头 + 5 行"的默认高度。
func NewTable(x, y, cx, cy int32, hParent int, cols []TableColumn, opts ...TableOption) *Table {
	if len(cols) == 0 {
		cols = []TableColumn{{Title: ""}}
	}
	t := &Table{
		List:        widget.NewList(x, y, cx, cy, hParent),
		cols:        append([]TableColumn(nil), cols...), // 归一化 Width 时不要改到调用方的切片
		autoCol:     -1,
		rowH:        tableRowH,
		lastW:       -1,
		headerHover: -1,
		headerDown:  -1,
		dragFrom:    -1,
		dragTo:      -1,
	}
	if t.List == nil {
		return nil
	}
	for _, o := range opts {
		o(t)
	}
	if cy <= 0 {
		t.SetHeight(tableHeaderH + tableInset*2 + t.rowH*5)
	}
	t.pickAutoCol()

	// 控件列需要自定义项模板(每列一个单元格宿主), 必须在 CreateAdapter 之前设好;
	// 没有控件列时保留原生默认模板, 不改变既有表格的行为。
	t.applyCellTemplate()
	// 数据适配器: 表头与列表项各一个(List 不挂适配器就是空壳)
	t.CreateAdapterHeader()
	t.CreateAdapter(int32(len(cols)))
	// 虚表必须在加列之前启用(官方示例的顺序), 否则列/模板按普通表初始化。
	if t.virtual {
		t.EnableVirtualTable(true)
	}

	// 几何: 表头高 / 行高 / 行间距 0(原生默认行间距 1px, shadcn 的行是紧贴的)
	t.SetHeaderHeight(tableHeaderH)
	t.SetRowHeightDefault(t.rowH, t.rowH)
	t.SetRowSpace(0)

	// 原生皮肤全压掉: 行底与分割线交给自绘, 表体真透明(露出宿主底色)
	t.SetDrawRowBkFlags(xcc.List_DrawItemBk_Flag_Nothing)
	t.SetSplitLineColor(0)
	t.EnableBkTransparent(true)
	t.EnableDrawBorder(false)
	t.EnableDrawFocus(false)

	// 滚动条: 细条(shadcn 规格, 见 scrollbar.go) + 内容不溢出时隐藏; 横向不需要(列宽由本组件算好)
	t.SetScrollBarSize(scrollBarW)
	t.EnableAutoShowScrollBar(true)
	t.ShowSBarH(false)
	showScrollBarOnHover(t.Handle, t.GetScrollBarVObj())

	font := xui.FontHandle(xui.Current().FontDefault)
	if font != 0 {
		t.SetFont(font)
	}
	for i, c := range cols {
		t.AddColumnText(t.colWidth(int32(i), cx, false), fmt.Sprintf("name%d", i+1), c.Title)
	}

	// 表头元素也要透明(shadcn 的表头没有底色, 只有一条底边), 并灭掉原生焦点框。
	// 原生表头悬停 / 按下只改项状态、**不会重绘**(见 DESIGN 8.176), 所以悬停底色与
	// 列拖拽都要自己订阅表头元素的鼠标事件, 在事件里改状态并主动重绘表头。
	if h := t.GetHeaderHELE(); h > 0 {
		if hd := widget.NewElementByHandle(h); hd != nil {
			hd.EnableBkTransparent(true)
			hd.EnableDrawBorder(false)
			hd.EnableDrawFocus(false)
			t.headerEle = hd
			hd.AddEvent_MouseMove(t.onHeaderMouseMove)
			hd.AddEvent_MouseLeave(t.onHeaderMouseLeave)
			hd.AddEvent_LButtonDown(t.onHeaderMouseDown)
			hd.AddEvent_LButtonUp(t.onHeaderMouseUp)
		}
	}

	t.AddEvent_List_Temp_Create_End(t.onTempCreate)
	t.AddEvent_List_Temp_Destroy(t.onTempDestroy)
	t.AddEvent_List_Header_Temp_Create_End(t.onHeaderTempCreate)
	t.AddEvent_List_DrawItem(t.onDrawItem)
	t.AddEvent_List_Header_DrawItem(t.onHeaderDrawItem)
	t.AddEvent_List_Select(func(hEle int, iItem int32, pbHandled *bool) int {
		if t.onSel != nil {
			t.onSel(iItem)
		}
		return 0
	})

	t.applyTheme(xui.Current())
	xui.OnThemeChangeFor(t.Handle, func(th *xui.Theme) { t.applyTheme(th) })

	// 自适应列宽依赖"元素当前宽度", 而宽度是布局算出来的: 创建时(窗口 Show 之前)拿到的是 0,
	// 算出的列宽会退化成最小值(表头与单元格文本被裁成 "...")。订阅元素自身的尺寸事件,
	// 一旦拿到真实宽度就重算 —— 组件自愈, 调用方不必记着手动调 FitColumns。
	t.AddEvent_Size(func(hEle int, nFlags xcc.AdjustLayout_, nAdjustNo uint32, pbHandled *bool) int {
		t.relayout(true)
		return 0
	})

	xui.AttachWindow(t.Handle)
	return t
}

// ===== 数据 API =====

// AddRow 添加一行, 返回行索引。cells 依次对应各列。
func (t *Table) AddRow(cells ...string) int32 {
	first := ""
	if len(cells) > 0 {
		first = cells[0]
	}
	idx := t.AddRowText(first)
	for i := 1; i < len(cells) && i < len(t.cols); i++ {
		t.SetItemText(idx, int32(i), cells[i])
	}
	t.relayout(false)
	return idx
}

// SetCell 更新某个单元格的文本(row/col 越界时忽略)。
func (t *Table) SetCell(row, col int32, text string) *Table {
	if row < 0 || row >= t.Rows() || col < 0 || col >= int32(len(t.cols)) {
		return t
	}
	t.SetItemText(row, col, text)
	t.RefreshRow(row)
	t.syncRowWidgets(row, false)
	t.Redraw(false)
	return t
}

// SetRow 覆盖整行文本。
func (t *Table) SetRow(row int32, cells ...string) *Table {
	for i, s := range cells {
		t.SetCell(row, int32(i), s)
	}
	return t
}

// CellText 读取单元格文本。
func (t *Table) CellText(row, col int32) string {
	if t.virtual && t.virtualText != nil {
		return t.virtualText(row, col)
	}
	return t.GetItemText(row, col)
}

// Rows 返回行数。虚表模式下是外部提供的总行数(原生适配器里没有行数据)。
func (t *Table) Rows() int32 {
	if t.virtual {
		return t.virtualRows
	}
	return t.GetCount_AD()
}

// setVirtualRows 更新虚表的总行数与可见行文本来源。行数不变时只刷新模板文本
// (排序/筛选后复用同一批可见行)。
func (t *Table) setVirtualRows(n int32, cellText func(row, col int32) string) *Table {
	if !t.virtual {
		return t
	}
	if n < 0 {
		n = 0
	}
	if n != t.virtualRows {
		t.virtualRows = n
		t.SetVirtualRowCount(n)
	}
	t.virtualText = cellText
	t.RefreshData()
	t.syncCellWidgets()
	t.relayout(false)
	t.Redraw(false)
	return t
}

// refreshVirtual 重新给当前可见行填文本(编辑期间清空格子 / 数据原地变化)。
func (t *Table) refreshVirtual() *Table {
	if !t.virtual {
		return t
	}
	t.RefreshData()
	t.syncCellWidgets()
	t.Redraw(false)
	return t
}

// Columns 返回列数。
func (t *Table) Columns() int32 { return int32(len(t.cols)) }

// Clear 清空所有行。
func (t *Table) Clear() *Table {
	t.DeleteRowAll()
	t.clearCellWidgets() // 模板实例随行删除, 宿主句柄全部作废
	t.relayout(false)
	t.Redraw(false)
	return t
}

// Selected 返回选中行索引, 未选中返回 -1。
func (t *Table) Selected() int32 { return t.GetSelectRow() }

// Select 选中指定行(传 -1 取消选中)并滚动到可见。
func (t *Table) Select(row int32) *Table {
	if row < 0 {
		t.CancelSelectAll()
	} else {
		t.SetSelectRow(row)
		t.VisibleRow(row)
	}
	t.Redraw(false)
	return t
}

// OnSelect 注册行选中回调。
func (t *Table) OnSelect(fn func(row int32)) *Table {
	t.onSel = fn
	return t
}

// SetCaption 设置表格下方的说明文字(对应 TableCaption 的 caption-bottom), 传空串隐藏。
//
// 说明文字是**表格的兄弟元素**, 建在表格所在的父容器里、排在表格之后(外层是竖向布局时
// 自然落在表格下方)。原生 List 的行区铺满整块客户区, 没有"表外横带"可画。
func (t *Table) SetCaption(text string) *Label {
	if t == nil {
		return nil
	}
	if t.caption == nil {
		p := t.GetParentEle()
		if p == 0 {
			return nil
		}
		l := NewLabel(0, 0, 0, 20, "", p).SetMuted()
		if l == nil {
			return nil
		}
		xui.ItemFill(l)
		xui.ItemMarginTop(l, 6) // 与表格之间留 6px(上游 caption 的 mt)
		l.EnableFocus(false)    // 纯展示: 不进 Tab 链、不画焦点框
		l.EnableDrawFocus(false)
		t.caption = l
	}
	t.caption.SetText(text)
	t.caption.Show(text != "")
	if p := t.GetParentEle(); p != 0 {
		xc.XEle_AdjustLayout(p)
	}
	return t.caption
}

// Caption 返回说明文字元素(未设置时 nil)。
func (t *Table) Caption() *Label {
	if t == nil {
		return nil
	}
	return t.caption
}

// SetFooter 设置表格底部的合计行(对应 TableFooter 示例: border-t + bg-muted/50);
// 传空 = 隐藏。cells 按列顺序给文本, 缺的列留空; 对齐方式跟随列定义(TableColumn.Align)。
//
// 与 SetCaption 一样, 合计行是与表格同父、排在表格之后的兄弟元素, 高度 = 数据行高。
func (t *Table) SetFooter(cells ...string) *tableFooterBand {
	if t == nil {
		return nil
	}
	if t.footer == nil {
		p := t.GetParentEle()
		if p == 0 {
			return nil
		}
		band := newTableFooterBand(t, p)
		if band == nil {
			return nil
		}
		t.footer = band
	}
	t.footer.setCells(cells)
	t.footer.Show(len(cells) > 0)
	// 同时用了说明文字时把它压到最下面: 上游 TableCaption 是表格的**最后一个**子节点
	// (caption-bottom), 合计行在它上面。布局按 z 序排兄弟项, 所以把说明抬到顶层即可。
	if t.caption != nil {
		t.caption.SetZOrderEx(0, xcc.Zorder_Top)
	}
	if p := t.GetParentEle(); p != 0 {
		xc.XEle_AdjustLayout(p)
	}
	return t.footer
}

// Footer 返回合计行元素(未设置时 nil), 可继续改底色/字体。
func (t *Table) Footer() *tableFooterBand {
	if t == nil {
		return nil
	}
	return t.footer
}

// Refresh 重新加载全部行(批量改完数据后调用)。
func (t *Table) Refresh() *Table {
	if t.virtual {
		return t.refreshVirtual()
	}
	t.relayout(false)
	t.RefreshData()
	t.syncCellWidgets()
	t.Redraw(false)
	return t
}

// ===== 控件列(单元格里的真实控件) =====
//
// 原生 List 的单元格模板默认只有 shapeText; 要让开关 / 下拉这类真实控件落进单元格,
// 需要两类支持:
//   - 项模板: 每列一个 layoutEleUI 宿主, 控件列不铺文本 —— 由本组件按列生成 XML
//     (cellItemTemplateXML), 必须在 CreateAdapter / AddColumnText 之前设好;
//   - 生命周期: 模板实例按可见行创建、滚动时复用(同一宿主换行), 所以控件只建一次,
//     之后每次"新建 / 复用 / 数据刷新"都把当前行数据 Sync 进控件。

// tableCellEntry 是一条"宿主 → 控件"的实例记录。
type tableCellEntry struct {
	cell    *TableCell
	lastRow int32 // 上一次同步的行, 用于识别"实例被复用到了另一行"
}

// hasCellColumns 报告是否有列声明了真实控件。
func (t *Table) hasCellColumns() bool {
	for i := range t.cols {
		if t.cols[i].Cell != nil {
			return true
		}
	}
	return false
}

// applyCellTemplate 在需要时把项模板换成按当前列结构生成的 XML。
// 调用点必须在 CreateAdapter / AddColumnText 之前(原生要求), 且 customTemplate 一旦
// 置位就不再退回默认模板 —— 列重建后要能继续用同一份结构, 否则控件列会被旧模板吃掉。
func (t *Table) applyCellTemplate() {
	if !t.hasCellColumns() && !t.customTemplate {
		return
	}
	if t.SetItemTemplateXMLFromString(t.cellItemTemplateXML()) {
		t.customTemplate = true
	}
}

// cellItemTemplateXML 按当前列生成 List 项模板: 每个可见列一个 layoutEleUI;
// 文本列铺 shapeText(itemID=1, 绑定 nameN), 控件列只留空宿主。
//
// <list_Item> 显式写 widthT/heightT(= t.rowH): 换了自定义模板后行高不该再靠"内容把行
// 撑开"来定, 写死与 t.rowH 一致, 表头 / 行几何才和自绘的 36 逻辑像素完全对齐。
func (t *Table) cellItemTemplateXML() string {
	var b strings.Builder
	fmt.Fprintf(&b, "<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n<head />\n<xc_template_list>\n\t<listHeader_item>\n")
	for i := range t.cols {
		b.WriteString("\t\t<layoutEleUI enableCanvas=\"false\" drawBorder=\"false\" mouseThrough=\"true\" layout.horizon=\"true\" layout.alignH=\"left\" layout.alignV=\"center\" layout.width=\"fill\" layout.height=\"fill\">\n")
		fmt.Fprintf(&b, "\t\t\t<shapeText itemID=\"1\" content=\"{binding field=name%d}\" layout.width=\"fill\" layout.height=\"fill\" />\n", i+1)
		b.WriteString("\t\t</layoutEleUI>\n")
	}
	fmt.Fprintf(&b, "\t</listHeader_item>\n\t<list_Item widthT=\"300\" heightT=\"%d\">\n", t.rowH)
	for i, c := range t.cols {
		if c.Cell != nil {
			// 控件宿主: 不铺文本, 控件由 Go 侧建在这层 layout 下(见 syncRowWidgets)。
			// enableFocus/drawFocus 必须关: 宿主是普通 Element, 点击控件后焦点落到它身上会
			// 在单元格上画一圈系统焦点框(见 DESIGN 8.210).
			// 里面仍留一个 0×0 的空 shapeText(itemID=1): 原生 AddRowText 只往"首列"的
			// itemID=1 写文本, 找不到就不建行 —— 首列是控件列时整表会一行都加不进去
			// (见 DESIGN 8.227)。
			b.WriteString("\t\t<layoutEleUI enableCanvas=\"false\" drawBorder=\"false\" mouseThrough=\"false\" enableFocus=\"false\" drawFocus=\"false\" layout.horizon=\"false\" layout.alignH=\"center\" layout.alignV=\"center\" layout.width=\"fill\" layout.height=\"fill\">\n")
			fmt.Fprintf(&b, "\t\t\t<shapeText itemID=\"1\" content=\"{binding field=name%d}\" layout.width=\"0\" layout.height=\"0\" />\n", i+1)
			b.WriteString("\t\t</layoutEleUI>\n")
			continue
		}
		b.WriteString("\t\t<layoutEleUI enableCanvas=\"false\" drawBorder=\"false\" mouseThrough=\"true\" layout.horizon=\"true\" layout.alignH=\"left\" layout.alignV=\"center\" layout.width=\"fill\" layout.height=\"fill\">\n")
		fmt.Fprintf(&b, "\t\t\t<shapeText itemID=\"1\" content=\"{binding field=name%d}\" layout.width=\"fill\" layout.height=\"fill\" />\n", i+1)
		b.WriteString("\t\t</layoutEleUI>\n")
	}
	b.WriteString("\t</list_Item>\n</xc_template_list>")
	return b.String()
}

// syncRowWidgets 为一行里所有控件列建/同步控件。reused 表示本次是模板复用
// (不是新建), 用来在实例已经换行时把焦点交回表格。
func (t *Table) syncRowWidgets(row int32, reused bool) {
	if row < 0 || row >= t.Rows() {
		return
	}
	for i := range t.cols {
		col := t.cols[i]
		if col.Cell == nil {
			continue
		}
		host := t.GetTemplateObject(row, int32(i), 0)
		if host == 0 || !xc.XC_IsHELE(host) {
			continue
		}
		if t.cellWidgets == nil {
			t.cellWidgets = make(map[int]*tableCellEntry)
		}
		e := t.cellWidgets[host]
		// 宿主句柄可能被回收: List 销毁旧模板实例后, 同一个句柄值会分给新实例,
		// 映射里留着的是已销毁的控件。再碰它就会触发 XCGUI 内部错误弹窗
		// (虚表快速滚动时必现, 见 DESIGN 8.225), 所以用前先验句柄。
		if e != nil && (e.cell.Handle == 0 || !xc.XC_IsHELE(e.cell.Handle)) {
			delete(t.cellWidgets, host)
			e = nil
		}
		if e == nil {
			cell := col.Cell(host)
			if cell == nil || cell.Handle == 0 {
				continue
			}
			e = &tableCellEntry{cell: cell, lastRow: -1}
			t.cellWidgets[host] = e
		}
		if e.cell.Sync != nil {
			e.cell.Sync(row, int32(i))
		}
		// 复用的是"另一个数据行": 焦点若还留在控件上会跟着实例跑到新行, 交回表格。
		if reused && e.lastRow >= 0 && e.lastRow != row && xc.XEle_IsFocus(e.cell.Handle) {
			t.SetFocus()
		}
		e.lastRow = row
	}
}

// applyCellBackdrop 把一行的最终底色交给该行的单元格控件(由 onDrawItem 在每帧
// 绘制行底时调用; 控件在模板子元素阶段绘制, 读到的是最新值)。
func (t *Table) applyCellBackdrop(row int32, bg xui.Color) {
	for _, e := range t.cellWidgets {
		if e.lastRow == row && e.cell.Backdrop != nil {
			e.cell.Backdrop(bg)
		}
	}
}

// syncCellWidgets 把当前可见行的控件状态重刷一遍(数据原地变化 / 刷新后调用)。
// 只扫可视行: 不可见行没有模板实例, 滚动进来时会在 onTempCreate 里同步。
func (t *Table) syncCellWidgets() {
	if len(t.cellWidgets) == 0 {
		return
	}
	start, end := int32(0), int32(-1)
	t.GetVisibleRowRange(&start, &end)
	if start < 0 {
		start = 0
	}
	if end >= t.Rows() {
		end = t.Rows() - 1
	}
	for r := start; r <= end; r++ {
		t.syncRowWidgets(r, false)
	}
}

// clearCellWidgets 丢掉实例表。模板实例已被删除(清行 / 重建列)或即将被替换时调用,
// 控件本身随模板实例一起销毁, 这里只清引用。
func (t *Table) clearCellWidgets() {
	t.cellWidgets = nil
}

// ===== 布局 / 主题 =====

// tableDefaultColW 是"多余的自适应列"的兜底宽度: 只有**第一个** Width<=0 的列
// 吃掉剩余宽度(同 shadcn 里只有一个 `w-full` 的列), 其余 Width<=0 的列按固定宽排,
// 否则每列都会算出同一份剩余宽度、把表格撑出可视区。
const tableDefaultColW int32 = 120

// pickAutoCol 选出占满剩余宽度的列(第一个 Width<=0 的), 其余 Width<=0 的列归一成固定宽。
func (t *Table) pickAutoCol() {
	t.autoCol = -1
	for i, c := range t.cols {
		if c.Width > 0 {
			continue
		}
		if t.autoCol < 0 {
			t.autoCol = int32(i)
			continue
		}
		t.cols[i].Width = tableDefaultColW
	}
}

// SetColumns 重建列结构(列显隐 / 动态列)。行数据会被清空 —— 调用方随后要重新
// AddRow(DataTable 的 render 就是这么做的)。
//
// 不能只 DeleteColumnAll + AddColumnText: 原生 List 的**行数据适配器**仍按旧列数
// 工作, 新加的第 4 列写进去会被丢掉(探针实测 rows 不变、GetItemText(0,3) 恒为空)。
// 必须 DeleteColumnAll 之后重新 CreateAdapter(新列数)(见 DESIGN 8.169)。
func (t *Table) SetColumns(cols []TableColumn) *Table {
	if len(cols) == 0 {
		cols = []TableColumn{{Title: ""}}
	}
	t.cols = append([]TableColumn(nil), cols...)
	t.pickAutoCol()
	t.hdrRects = nil // 列结构变了, 旧的表头矩形作废(下次绘制重新填)
	t.headerHover, t.headerDown = -1, -1
	t.resetHeaderDrag()
	t.dragSwallowClick = false
	t.DeleteRowAll()
	t.DeleteColumnAll()
	t.clearCellWidgets() // 旧模板实例已随行列删除
	// 列结构变了, 控件宿主也要按新列重排; 顺序必须是"删完列之后、加列之前"。
	t.applyCellTemplate()
	w := t.GetWidth()
	for i, c := range cols {
		t.AddColumnText(t.colWidth(int32(i), w, t.sbWide), fmt.Sprintf("name%d", i+1), c.Title)
	}
	t.CreateAdapter(int32(len(cols)))
	if t.virtual {
		// DeleteColumnAll/重建适配器之后虚表行数要重新下发(否则滚动范围变 0)。
		t.SetVirtualRowCount(t.virtualRows)
	}
	t.lastW = -1
	t.applyTheme(xui.Current()) // 重设表头/单元格字体、边距与对齐
	t.relayout(true)
	t.Redraw(false)
	return t
}

// colWidth 计算第 i 列的宽度。scrolling 为 true 时给滚动条让出宽度。
func (t *Table) colWidth(i int32, cx int32, scrolling bool) int32 {
	if w := t.cols[i].Width; w > 0 {
		return w
	}
	var used int32
	for j, c := range t.cols {
		if int32(j) != i && c.Width > 0 {
			used += c.Width
		}
	}
	rest := cx - tableInset*2 - used
	if scrolling {
		rest -= tableSBW
	}
	if rest < 20 {
		rest = 20
	}
	return rest
}

// needScroll 报告当前行数是否装不下(需要纵向滚动条)。
func (t *Table) needScroll() bool {
	vis := (t.GetHeight() - tableHeaderH - tableInset*2) / t.rowH
	return t.Rows() > vis
}

// relayout 在"是否需要滚动条"翻转、或元素宽度真的变了时重新分配自适应列宽 —— 滚动条出现后
// 不让出宽度的话最后一列会被盖住, 没滚动条时白留空隙同样难看。force 为 true 时跳过"不变就返回"
// 的短路。宽度没变的重复调用会被 lastW 挡掉, 因此元素尺寸事件里调用不会来回震荡。
func (t *Table) relayout(force bool) {
	if t.autoCol < 0 {
		return
	}
	w := t.GetWidth()
	need := t.needScroll()
	if !force && t.sbWide == need && t.lastW == w {
		return
	}
	t.sbWide, t.lastW = need, w
	t.SetColumnWidth(t.autoCol, t.colWidth(t.autoCol, w, need))
	t.Redraw(false)
}

// FitColumns 按元素**当前**宽度重算自适应列宽。
// 元素尺寸变化已由组件内部(尺寸事件)自动处理, 一般不需要手动调用; 保留它是为了在
// 特殊时序下(例如批量改完数据后立刻量宽度)能强制重算一次。
func (t *Table) FitColumns() *Table {
	t.relayout(true)
	return t
}

// surface 返回表体底色令牌。
func (t *Table) surface(th *xui.Theme) xui.Color {
	if t.onBg {
		return th.Background
	}
	return th.Card
}

// applyTheme 只刷新"必须同步给原生对象"的颜色与字体: 形状文本(单元格 / 表头)的字色字体、
// 滚动条配色。行底、表头底、边框都在绘制回调里实时取令牌, 换肤零成本, 无需在此处理。
func (t *Table) applyTheme(th *xui.Theme) {
	if !xc.XC_IsHXCGUI(t.Handle, xcc.XC_ELE) {
		return // 元素已销毁(窗口关闭), 句柄失效
	}
	font := xui.FontHandle(th.FontDefault)
	color := uint32(th.Foreground)
	t.SetTextColor(color)
	if font != 0 {
		t.SetFont(font)
	}
	for i := int32(0); i < t.Columns(); i++ {
		if h := t.GetHeaderTemplateObject(i, 1); h != 0 {
			xc.XShapeText_SetTextColor(h, color)
			if font != 0 {
				xc.XShapeText_SetFont(h, font)
			}
			xc.XWidget_LayoutItem_SetMargin(h, tableCellPadX-tableInset, 0, 0, 0)
		}
	}
	start, end := int32(0), int32(-1)
	t.GetVisibleRowRange(&start, &end)
	if start < 0 {
		start = 0 // 没有可视行时原生可能返回 -1
	}
	for r := start; r <= end && r < t.Rows(); r++ {
		for c := int32(0); c < t.Columns(); c++ {
			t.styleCell(r, c, th)
		}
	}
	t.styleScrollBars(th)
	t.relayout(false)
	t.Redraw(false)
}

// onTempCreate 单元格模板实例化 / 复用时同步文字样式。
// 复用(nFlag=2)也要设: 实例可能来自另一种状态, 或主题刚换过。
func (t *Table) onTempCreate(hEle int, pItem *xc.List_Item_, nFlag int32, pbHandled *bool) int {
	if pItem == nil {
		return 0
	}
	th := xui.Current()
	for i := range t.cols {
		t.styleCell(pItem.Index, int32(i), th)
		// 虚表没有数据适配器, 行文本只能在模板创建/复用时填。
		if t.virtual && t.virtualText != nil && pItem.Index >= 0 && pItem.Index < t.virtualRows {
			if h := t.GetTemplateObject(pItem.Index, int32(i), 1); h != 0 {
				xc.XShapeText_SetText(h, t.virtualText(pItem.Index, int32(i)))
			}
		}
	}
	// 控件列: 新建实例时建控件, 复用 / 数据刷新时只同步当前行。
	if t.hasCellColumns() {
		t.syncRowWidgets(pItem.Index, nFlag == 2)
	}
	return 0
}

// onTempDestroy 在 List 销毁项模板实例时清掉它的"宿主 → 控件"记录。
// 控件随实例一起销毁, 但宿主 / 控件句柄会被后续实例复用; 不清掉的话映射里会留下
// 一批死条目, 新实例还可能撞上旧句柄, 再同步就是往已销毁的控件上写(见 DESIGN 8.225)。
func (t *Table) onTempDestroy(hEle int, pItem *xc.List_Item_, nFlag int32, pbHandled *bool) int {
	if pItem == nil || len(t.cellWidgets) == 0 {
		return 0
	}
	// 销毁事件里不再碰模板对象(句柄可能已失效), 按"上次同步的行"认领即可:
	// 一个可见行同时只有一个模板实例。
	for host, e := range t.cellWidgets {
		if e.lastRow == pItem.Index {
			delete(t.cellWidgets, host)
		}
	}
	return 0
}

// styleCell 把主题字体/字色/对齐下发给某一格的形状文本。
// 对齐按列(TableColumn.Align)设置: 右/居中对齐时对侧也留 px-2 内边距,
// 否则贴到单元格边缘(与表头 px-2 的观感不一致)。
func (t *Table) styleCell(row, col int32, th *xui.Theme) {
	h := t.GetTemplateObject(row, col, 1)
	if h == 0 {
		return
	}
	font := xui.FontHandle(th.FontDefault)
	color := th.Foreground
	if t.cellTextColor != nil {
		if c, ok := t.cellTextColor(row, col); ok {
			color = c
		}
	}
	xc.XShapeText_SetTextColor(h, uint32(color))
	if font != 0 {
		xc.XShapeText_SetFont(h, font)
	}
	align := xcc.TextAlignFlag_Left | xcc.TextAlignFlag_Vcenter
	padLeft, padRight := tableCellPadX, int32(0)
	if col >= 0 && int(col) < len(t.cols) {
		switch t.cols[col].Align {
		case DataAlignRight:
			align = xcc.TextAlignFlag_Right | xcc.TextAlignFlag_Vcenter
			padRight = tableCellPadX
		case DataAlignCenter:
			align = xcc.TextAlignFlag_Center | xcc.TextAlignFlag_Vcenter
			padRight = tableCellPadX
		}
	}
	xc.XShapeText_SetTextAlign(h, align)
	xc.XWidget_LayoutItem_SetMargin(h, padLeft, 0, padRight, 0) // p-2
}

// onHeaderTempCreate 表头模板实例化时同步文字样式。
// 表头单元格的横坐标比数据单元格靠左 tableInset(原生 List 的怪癖), 用文本缩进补回来,
// 表头文字才能与列内文字左对齐。
func (t *Table) onHeaderTempCreate(hEle int, pItem *xc.List_Header_Item_, pbHandled *bool) int {
	th := xui.Current()
	font := xui.FontHandle(th.FontDefault)
	for i := range t.cols {
		h := t.GetHeaderTemplateObject(int32(i), 1)
		if h == 0 {
			continue
		}
		xc.XShapeText_SetTextColor(h, uint32(th.Foreground))
		if font != 0 {
			xc.XShapeText_SetFont(h, font)
		}
		xc.XWidget_LayoutItem_SetMargin(h, tableCellPadX-tableInset, 0, 0, 0)
	}
	return 0
}

// onDrawItem 自绘单元格: 行底色(悬浮 / 选中) + 行底边。
// 绘制回调按"单元格"触发(同一行各列的 NState 相同), 单元格矩形首尾相接, 因此逐格填充
// 拼出的就是整行底色, 逐格画线拼出的就是整行分割线。
func (t *Table) onDrawItem(hEle, hDraw int, pItem *xc.List_Item_, pbHandled *bool) int {
	p := xui.BeginPaint(hEle, hDraw)
	if p == nil || pItem == nil {
		return 0
	}
	*pbHandled = true
	th := xui.Current()
	rc := pItem.RcItem

	// 行底: 先铺一层不透明的宿主底色(透明元素重绘不擦底, 见 DESIGN 第八节 28),
	// 悬停色叠在它上面并按过渡值淡入淡出(行上的 transition-colors, 见 table.tsx);
	// 选中态立即到位(点击结果不该有延迟)。
	bg := t.surface(th)
	p.FillRound(&rc, bg, 0)
	hover := pItem.NState == xcc.List_Item_State_Stay
	if pItem.NState == xcc.List_Item_State_Select && !t.noSelectBk {
		bg = th.Muted           // data-[state=selected]:bg-muted
		p.FillRound(&rc, bg, 0) //
	} else if hv := xui.HoverItem(hEle, pItem.Index, hover); hv > 0 {
		// hover:bg-muted/50: 画的是半透明叠加, 交给控件的底色要换成合成后的不透明色。
		bg = bg.Mix(th.Muted, 0.5*hv)
		p.FillRound(&rc, th.Muted.ScaleAlpha(0.5*hv), 0)
	}
	// 这一行里"会铺自身矩形"的控件(如 Switch)跟着行底色走, 悬浮时不露出白块。
	t.applyCellBackdrop(pItem.Index, bg)
	// 富单元格: 在底色之上、行底边之下(底边不能被单元格内容盖住)。
	if t.onCellExtra != nil {
		t.onCellExtra(p, rc, pItem.Index, pItem.ISubItem, hover)
	}
	// 行底边: 最后一行不画(tbody 的 [&_tr:last-child]:border-0)
	if pItem.Index < t.Rows()-1 {
		p.Line(rc.Left, rc.Bottom-1, rc.Right, rc.Bottom-1, th.Border, 1)
	}
	return 0
}

// ===== 表头交互(悬停底色 / 列拖拽) =====

// tableHeaderDragMin 是列拖拽的起判距离: 小于它按单击处理(打开列头菜单)。
const tableHeaderDragMin int32 = 4

// headerColAt 返回表头内 x 坐标命中的列, -1 = 落在列缝或表头之外。
func (t *Table) headerColAt(x int32) int32 {
	for i, rc := range t.hdrRects {
		if x >= rc.Left && x < rc.Right {
			return int32(i)
		}
	}
	return -1
}

// headerDropIndex 把表头内 x 坐标翻成插入边界(0..列数): 越过某列中线 = 插到它右侧。
func (t *Table) headerDropIndex(x int32) int32 {
	for i, rc := range t.hdrRects {
		if rc.Right <= rc.Left {
			continue
		}
		if x < (rc.Left+rc.Right)/2 {
			return int32(i)
		}
	}
	return int32(len(t.cols))
}

// headerActive 报告该表头列是否可交互(悬停底色 / 按下 / 拖拽共用这一口径)。
func (t *Table) headerActive(col int32) bool {
	return col >= 0 && t.onHeaderActive != nil && t.onHeaderActive(col)
}

func (t *Table) redrawHeader() {
	if t.headerEle != nil {
		t.headerEle.Redraw(false)
	}
}

func (t *Table) resetHeaderDrag() {
	t.dragFrom, t.dragTo, t.dragDownX, t.dragMoved = -1, -1, 0, false
}

func (t *Table) onHeaderMouseMove(hEle int, nFlags int, pPt *xc.POINT, pbHandled *bool) int {
	if pPt == nil {
		return 0
	}
	if t.dragFrom >= 0 {
		// 松手发生在表头之外时收不到 Up: 回到表头时左键已经不在了, 顺手收掉拖拽状态。
		if nFlags&0x0001 == 0 {
			t.resetHeaderDrag()
			t.headerDown = -1
			t.redrawHeader()
			return 0
		}
		if !t.dragMoved {
			dx := pPt.X - t.dragDownX
			if dx < 0 {
				dx = -dx
			}
			if dx < tableHeaderDragMin {
				return 0
			}
			t.dragMoved = true
			// 在起拖时就置位: 原生的表头点击可能先于 Up 处理器派发, 等 Up 再置位就晚了。
			t.dragSwallowClick = true
			t.headerHover = -1
		}
		if to := t.headerDropIndex(pPt.X); to != t.dragTo {
			t.dragTo = to
			t.redrawHeader()
		}
		return 0
	}
	col := t.headerColAt(pPt.X)
	if !t.headerActive(col) {
		col = -1
	}
	if col != t.headerHover {
		t.headerHover = col
		t.redrawHeader()
	}
	return 0
}

func (t *Table) onHeaderMouseLeave(hEle, hEleStay int, pbHandled *bool) int {
	if t.headerHover != -1 || t.headerDown != -1 {
		t.headerHover, t.headerDown = -1, -1
		t.redrawHeader()
	}
	return 0
}

func (t *Table) onHeaderMouseDown(hEle int, nFlags int, pPt *xc.POINT, pbHandled *bool) int {
	if pPt == nil {
		return 0
	}
	t.dragSwallowClick = false
	col := t.headerColAt(pPt.X)
	if !t.headerActive(col) {
		if t.headerDown != -1 {
			t.headerDown = -1
			t.redrawHeader()
		}
		return 0
	}
	t.headerDown, t.headerHover = col, col
	if t.onColumnsMoved != nil {
		t.dragFrom, t.dragTo, t.dragDownX, t.dragMoved = col, col, pPt.X, false
	}
	t.redrawHeader()
	return 0
}

func (t *Table) onHeaderMouseUp(hEle int, nFlags int, pPt *xc.POINT, pbHandled *bool) int {
	t.headerDown = -1
	if t.dragFrom >= 0 && t.dragMoved {
		from, to := t.dragFrom, t.dragTo
		// 拖拽结束后原生可能仍补发一次表头点击: 标记吞掉它(下一次按下会清掉)。
		t.dragSwallowClick = true
		t.resetHeaderDrag()
		if t.onColumnsMoved != nil && to != from && to != from+1 {
			t.onColumnsMoved(from, to)
		}
	} else {
		t.resetHeaderDrag()
	}
	t.redrawHeader()
	return 0
}

// onHeaderDrawItem 自绘表头单元格: 底色 + 底边(横向铺满).
func (t *Table) onHeaderDrawItem(hEle, hDraw int, pItem *xc.List_Header_Item_, pbHandled *bool) int {
	p := xui.BeginPaint(hEle, hDraw)
	if p == nil || pItem == nil {
		return 0
	}
	*pbHandled = true
	th := xui.Current()
	rc := pItem.RcItem
	if idx := int(pItem.Index); idx >= 0 {
		if idx >= len(t.hdrRects) {
			t.hdrRects = append(t.hdrRects, make([]xc.RECT, idx+1-len(t.hdrRects))...)
		}
		t.hdrRects[idx] = rc
	}
	p.FillRound(&rc, t.surface(th), 0)
	// 可交互表头的悬停 / 按下底色: 原生表头不重绘, 悬停值由表头元素上的鼠标事件驱动
	// (见 8.176); 底色只铺在单元格内侧, 与 shadcn 的表头按钮观感一致。
	if t.headerActive(pItem.Index) {
		active := t.headerHover == pItem.Index || t.headerDown == pItem.Index
		// 过渡必须挂在**表头元素**上: 表头绘制回调的 hEle 是 List 本体, 与行悬停
		// 共用动画键(owner + 索引) —— 悬停第 N 个表头会把第 N 行点亮(实测)。
		hoverOwner := hEle
		if t.headerEle != nil {
			hoverOwner = t.headerEle.Handle
		}
		hv := xui.HoverItem(hoverOwner, pItem.Index, active)
		alpha := 0.5 * hv
		if t.headerDown == pItem.Index {
			alpha = 1 // 按下立即到位, 不等过渡
		}
		if alpha > 0 {
			bg := rc
			bg.Left += 2
			bg.Right -= 2
			bg.Top += 4
			bg.Bottom -= 4
			if bg.Right > bg.Left && bg.Bottom > bg.Top {
				p.FillRound(&bg, th.Muted.ScaleAlpha(alpha), 6)
			}
		}
	}
	p.Line(rc.Left, rc.Bottom-1, rc.Right, rc.Bottom-1, th.Border, 1)
	if t.onHeaderExtra != nil {
		t.onHeaderExtra(p, rc, pItem.Index)
	}
	// 列拖拽插入位置: 边界处画一条主色竖线(最后一列的右边界单独处理)。
	if t.dragMoved {
		x := int32(-1)
		if pItem.Index == t.dragTo {
			x = rc.Left + 1
		} else if t.dragTo >= int32(len(t.cols)) && pItem.Index == int32(len(t.cols))-1 {
			x = rc.Right - 1
		}
		if x >= 0 {
			p.Line(x, rc.Top+4, x, rc.Bottom-4, th.Primary, 2)
		}
	}
	return 0
}

// styleScrollBars 把纵向滚动条收成细条 + 主题色(几何/圆角/配色见 scrollbar.go: 10px 轨道 +
// 8px 圆头滑块; 嵌入式皮肤 = 前景色淡化 + 悬停加深)。滚动条颜色只能通过背景管理器下发
// 给原生对象, 因此换肤要重刷一遍(Clear 后重加, 不会累积超过炫彩的 20 个背景对象上限)。
func (t *Table) styleScrollBars(th *xui.Theme) {
	styleScrollBar(t.GetScrollBarVObj(), uint32(t.surface(th)), embedScrollBarSkin(th))
}

// tableFooterBand 是表格底部的合计行(对应 TableFooter 的 border-t + bg-muted/50):
// 与表格同父、排在表格之后的横带, 高 = 数据行高, 各列文本的对齐跟随列定义。
type tableFooterBand struct {
	*widget.Element
	t     *Table
	cells []string
}

// newTableFooterBand 创建合计行横带(宽度铺满父级, 高度固定为数据行高)。
func newTableFooterBand(t *Table, hParent int) *tableFooterBand {
	e := widget.NewElement(0, 0, 0, tableRowH, hParent)
	if e == nil {
		return nil
	}
	fb := &tableFooterBand{Element: e, t: t}
	e.EnableBkTransparent(true)
	e.EnableDrawBorder(false)
	e.EnableFocus(false)
	e.EnableDrawFocus(false)
	e.LayoutItem_SetWidth(xcc.Layout_Size_Fill, 0)
	e.LayoutItem_SetHeight(xcc.Layout_Size_Fixed, tableRowH)
	e.AddEvent_Paint(fb.onPaint)
	xui.AttachWindow(e.Handle)
	// 底色与文字色实时取令牌, 但元素不在表格的重绘链上: 切主题要自己重绘一次。
	xui.OnThemeChangeFor(e.Handle, func(*xui.Theme) { e.Redraw(false) })
	return fb
}

// setCells 更新各列文本。
func (f *tableFooterBand) setCells(cells []string) {
	if f == nil {
		return
	}
	f.cells = append([]string(nil), cells...)
	f.Redraw(false)
}

// Cells 返回当前各列文本。
func (f *tableFooterBand) Cells() []string {
	if f == nil {
		return nil
	}
	return append([]string(nil), f.cells...)
}

// SetCell 改某一列的文本。
func (f *tableFooterBand) SetCell(col int32, text string) *tableFooterBand {
	if f == nil || col < 0 {
		return f
	}
	for int32(len(f.cells)) <= col {
		f.cells = append(f.cells, "")
	}
	f.cells[col] = text
	f.Redraw(false)
	return f
}

func (f *tableFooterBand) onPaint(hEle int, hDraw int, pbHandled *bool) int {
	p := xui.BeginPaint(hEle, hDraw)
	if p == nil {
		return 0
	}
	*pbHandled = true
	th := xui.Current()
	// bg-muted/50: 在令牌自身 alpha 上乘(暗色 muted 自带 alpha, 覆盖会变成实色)
	p.FillRound(&p.Rc, th.Muted.ScaleAlpha(0.5), 0)
	p.Line(p.Rc.Left, p.Rc.Top, p.Rc.Right, p.Rc.Top, th.Border, 1)

	font := xui.FontHandle(th.FontDefault)
	if font != 0 {
		p.Draw.SetFont(font)
	}
	// 列起点与表格一致: 原生内容区左侧缩进 tableInset, 单元格内边距 tableCellPadX。
	x := p.Rc.Left + tableInset
	cx := f.t.GetWidth()
	for i := range f.t.cols {
		w := f.t.colWidth(int32(i), cx, f.t.sbWide)
		rc := xc.RECT{Left: x + tableCellPadX, Top: p.Rc.Top, Right: x + w, Bottom: p.Rc.Bottom}
		align := xcc.TextAlignFlag_Left | xcc.TextAlignFlag_Vcenter
		switch f.t.cols[i].Align {
		case DataAlignRight:
			align = xcc.TextAlignFlag_Right | xcc.TextAlignFlag_Vcenter
			rc.Right -= tableCellPadX
		case DataAlignCenter:
			align = xcc.TextAlignFlag_Center | xcc.TextAlignFlag_Vcenter
			rc.Right -= tableCellPadX
		}
		if rc.Right > rc.Left && i < len(f.cells) && f.cells[i] != "" {
			p.Text(f.cells[i], &rc, th.Foreground, align)
		}
		x += w
	}
	return 0
}
